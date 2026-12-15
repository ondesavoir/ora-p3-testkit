package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func billing(id string) bool  { return id == "BILL7" || id == "BILL13" }
func residual(id string) bool { return scale(id) || reap(id) || id == "TAIL_HANG" || id == "TAIL_IDLE" }

// Hints are independent booleans, never copies of instructions. A tool-free
// request is only a candidate for auxiliary work, not a proven billable class.
func instructionHints(messages []any) (h [3]bool) {
	for _, msg := range messages {
		v := as(msg)
		if v["role"] != "system" && v["role"] != "developer" {
			continue
		}
		scan := func(text string) {
			s := strings.ToLower(text)
			for i, keys := range [][]string{{"title", "标题"}, {"summary", "summariz", "摘要", "总结"}, {"classif", "categorize", "分类", "意图识别"}} {
				for _, k := range keys {
					if strings.Contains(s, k) {
						h[i] = true
						break
					}
				}
			}
		}
		scan(str(v["content"]))
		parts, _ := v["content"].([]any)
		for _, p := range parts {
			scan(str(as(p)["text"]))
		}
	}
	return
}
func (t *timeline) sent(e *RequestEvent, n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	e.Tokens = n
}
func (t *timeline) eventsCopy() ([]RequestEvent, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]RequestEvent, 0, len(t.events))
	for _, e := range t.events {
		out = append(out, *e)
	}
	return out, len(out) == t.total
}
func (t *timeline) compare(r Result, rounds int) Result {
	ev, complete := t.eventsCopy()
	aux, main := 0, 0
	acpSum, withAux, mainOnly, perTurn, perAll := 0, true, true, true, true
	valid := complete && r.Facts["chunks"] >= int64(rounds)
	for _, e := range ev {
		if e.Turn < 1 || e.Turn > rounds || e.Kind == "unknown" || e.EndMS < 0 || e.Tokens == 0 {
			valid = false
		}
	}
	for i := 1; i <= rounds; i++ {
		x, y, count := 0, 0, 0
		for _, e := range ev {
			if e.Turn != i {
				continue
			}
			if e.Tools == 0 {
				x += e.Tokens
			} else {
				y += e.Tokens
				count++
			}
		}
		if count != 1 || y != 17 {
			valid = false
		}
		aux += x
		main += y
		r.fact(fmt.Sprintf("aux%d", i), x).fact(fmt.Sprintf("main%d", i), y)
		v, ok := r.Facts[fmt.Sprintf("t%d", i)]
		if !ok {
			valid = false
		}
		acpSum += int(v)
		mainOnly = mainOnly && int(v) == main
		withAux = withAux && int(v) == main+aux
		perTurn = perTurn && int(v) == y
		perAll = perAll && int(v) == x+y
	}
	r.fact("http_sum", main+aux).fact("aux_sum", aux).fact("main_sum", main)
	r.Status = "CHECK"
	switch {
	case !valid || aux == 0:
		r.Code = "INSUFFICIENT_EVIDENCE"
	case mainOnly:
		r.Code = "MAIN_ONLY_CUMULATIVE"
	case withAux:
		r.Code = "ALL_CUMULATIVE"
		r.Status = "PASS"
	case perTurn:
		r.Code = "MAIN_ONLY_PER_TURN"
	case perAll:
		r.Code = "ALL_PER_TURN"
		r.Status = "PASS"
	default:
		r.Code = "USAGE_MISMATCH"
		return r
	}
	if valid && aux > 0 {
		if mainOnly || withAux {
			acpSum = int(r.Facts[fmt.Sprintf("t%d", rounds)])
		}
		r.fact("acp_sum", acpSum).fact("gap", main+aux-acpSum)
	}
	return r
}
func (a *client) bill(ctx context.Context, m *mockServer, sid string, r Result, c Config) Result {
	for i := 1; i <= c.Rounds; i++ {
		m.trace.beginTurn(i)
		v, err := a.call(ctx, "session/prompt", prompt(sid, samplePrompt), 0)
		r.fact("requests", int(m.calls.Load())).fact("chunks", a.chunks)
		if err != "" {
			return outcome(r, "FAIL", "PROMPT_"+err)
		}
		if v["stopReason"] != "end_turn" {
			return outcome(r, "CHECK", "UNEXPECTED_STOP")
		}
		if reason := a.checkLocal(sid); reason != "" {
			return outcome(r, "FAIL", reason)
		}
		usage(r, as(v["usage"]), i)
		// Allow short background work to finish before the next prompt.
		if reason := a.observe(ctx, 400*time.Millisecond, sid, r); reason != "" {
			return outcome(r, "CHECK", reason)
		}
	}
	r.fact("requests", int(m.calls.Load()))
	return m.trace.compare(r, c.Rounds)
}
func prompt(sid, text string) Row {
	return Row{"sessionId": sid, "prompt": []Row{{"type": "text", "text": text}}}
}
func outcome(r Result, status, code string) Result { r.Status = status; r.Code = code; return r }
func (a *client) checkLocal(sid string) string {
	if a.tools > 0 {
		return "UNEXPECTED_TOOL"
	}
	if a.updateSID == sid && inspect(a.update, nil, nil).id != localID {
		return "MODEL_CHANGED"
	}
	return ""
}

func (t *timeline) roundStart(i int) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.start.IsZero() {
		t.start = time.Now()
	}
	t.turn = i
	t.ackAt = time.Time{}
	t.cancelAt = time.Time{}
	t.postAck = 0
	t.postCancel = 0
	return t.total
}

func (t *timeline) point(r Result, label string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	aux, main := 0, 0
	for _, e := range t.events {
		if e.EndMS == -1 {
			if e.Tools == 0 {
				aux++
			} else {
				main++
			}
		}
	}
	r.fact(label+"_open", t.active).fact(label+"_aux", aux).fact(label+"_main", main)
	return t.active
}

func (a *client) tail(ctx context.Context, m *mockServer, sid string, r Result, c Config) Result {
	t := &m.trace
	anyResidual, stacked := false, false
	for i := 1; i <= c.Rounds; i++ {
		label := fmt.Sprintf("r%d", i)
		before := t.roundStart(i)
		v, err := a.call(ctx, "session/prompt", prompt(sid, samplePrompt), time.Duration(c.CancelSec)*time.Second)
		r.fact("requests", int(m.calls.Load()))
		if err != "" {
			return outcome(r, "CHECK", "TAIL_"+err)
		}
		if v["stopReason"] != "cancelled" || t.ackAt.IsZero() {
			return outcome(r, "FAIL", "CANCEL_UNCONFIRMED")
		}
		if reason := a.checkLocal(sid); reason != "" {
			return outcome(r, "FAIL", reason)
		}
		t.mu.Lock()
		r.fact(label+"_active_cancel", t.atCancel).fact(label+"_active_ack", t.atAck).fact(label+"_requests", t.total-before)
		r.Facts[label+"_ack_ms"] = t.ackAt.Sub(t.cancelAt).Milliseconds()
		r.Facts[label+"_cancel_ms"] = t.cancelAt.Sub(t.start).Milliseconds()
		ack := t.ackAt
		t.mu.Unlock()
		if scale(r.ID) || reap(r.ID) {
			events, complete := t.eventsCopy()
			if !complete {
				return outcome(r, "CHECK", "TRACE_TRUNCATED")
			}
			x, y := 0, 0
			for _, e := range events {
				if e.Turn == i && e.Kind != "unknown" {
					if e.Tools == 0 {
						x++
					} else {
						y++
					}
				}
			}
			r.fact(label+"_aux_calls", x).fact(label+"_main_calls", y)
			r.Facts["aux_calls"] += int64(x)
			r.Facts["main_calls"] += int64(y)
			r.fact("rounds_done", i)
		}
		if r.Facts[label+"_requests"] == 0 {
			return outcome(r, "CHECK", "NO_LOCAL_REQUEST")
		}
		window := time.Duration(c.ObserveMS) * time.Millisecond
		for _, offset := range []time.Duration{window, 10 * time.Second, 30 * time.Second, 60 * time.Second, 120 * time.Second, 180 * time.Second, 240 * time.Second, 300 * time.Second} {
			if offset != window && i != c.Rounds {
				break
			}
			if offset > window && offset > time.Duration(c.TailSec)*time.Second {
				break
			}
			if offset < window {
				continue
			}
			if err := a.observe(ctx, time.Until(ack.Add(offset)), sid, r); err != "" {
				return outcome(r, "FAIL", err)
			}
			key := label
			if offset != window {
				key = fmt.Sprintf("at%d", int(offset.Seconds()))
			}
			open := t.point(r, key)
			if open > 0 {
				anyResidual = true
			}
			if open > 1 {
				events, _ := t.eventsCopy()
				seen := map[int]bool{}
				for _, e := range events {
					if e.EndMS < 0 {
						seen[e.Turn] = true
					}
				}
				if len(seen) > 1 {
					stacked = true
				}
			}
			if i == c.Rounds {
				r.Facts["watch_ms"] = time.Since(ack).Milliseconds()
			}
		}
		t.mu.Lock()
		r.fact(label+"_new", t.postAck)
		if t.postAck > 0 {
			anyResidual = true
		}
		t.mu.Unlock()
	}
	if reap(r.ID) {
		return outcome(r, "CHECK", "WATCH_DONE")
	}
	t.prepareRecovery(r)
	t.beginTurn(c.Rounds + 1)
	before := a.chunks
	v, err := a.call(ctx, "session/prompt", prompt(sid, resumePrompt), 0)
	if err != "" {
		return outcome(r, "FAIL", "RESUME_"+err)
	}
	r.fact("resume_chunks", a.chunks-before)
	if reason := a.checkLocal(sid); reason != "" {
		return outcome(r, "FAIL", reason)
	}
	if v["stopReason"] != "end_turn" || a.chunks <= before {
		return outcome(r, "FAIL", "RESUME_NO_OUTPUT")
	}
	t.mu.Lock()
	hits := t.recoveryHits
	t.mu.Unlock()
	if hits == 0 {
		return outcome(r, "CHECK", "RESUME_UNVERIFIED")
	}
	r.fact("resume_ok", 1)
	if _, complete := t.eventsCopy(); !complete {
		return outcome(r, "CHECK", "TRACE_TRUNCATED")
	}
	if scale(r.ID) && r.Facts["aux_calls"] == 0 {
		return outcome(r, "CHECK", "NO_AUX_REQUEST")
	}
	if stacked {
		return outcome(r, "CHECK", "CROSS_ROUND_RESIDUAL")
	}
	if anyResidual {
		return outcome(r, "CHECK", "RESIDUAL_HTTP")
	}
	return outcome(r, "PASS", "CANCEL_AND_RESUME")
}
