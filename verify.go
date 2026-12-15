package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

func verifyCase(id string) bool {
	return handshakeRun(id) || diagnosis(id) || id == "W3_ONLY" || id == "W3_FIRST" || id == "SWITCH_VERIFY"
}

type replyProbe struct {
	sid                   string
	chunks, updates, used int
	text                  string
	overflow              bool
}

func (p *replyProbe) capture(params Row) {
	if params["sessionId"] != p.sid {
		return
	}
	u := as(params["update"])
	switch u["sessionUpdate"] {
	case "agent_message_chunk":
		p.chunks++
		content := as(u["content"])
		s := str(content["text"])
		if content["type"] != "text" || len(p.text)+len(s) > 2048 {
			p.overflow = true
			return
		}
		p.text += s
	case "usage_update":
		p.updates++
		p.used = number(u, "used")
	}
}

// Report result.usage independently from context-window updates. Never
// infer a missing total by adding fields with unknown overlap.
func measure(r Result, reply Row, i int) int {
	key := fmt.Sprintf("r%d_", i)
	raw, present := reply["usage"]
	u := as(raw)
	switch {
	case !present:
		r.fact(key+"missing", 1)
		return -1
	case raw == nil:
		r.fact(key+"null", 1)
		return -1
	case u == nil:
		r.fact(key+"invalid", 1)
		return -1
	}
	r.fact(key+"usage", 1)
	if len(u) == 0 {
		r.fact(key+"empty", 1)
	}
	for _, names := range [][]string{
		{"input", "inputTokens", "input_tokens", "prompt_tokens"},
		{"output", "outputTokens", "output_tokens", "completion_tokens"},
		{"read", "cachedReadTokens", "cached_read_tokens", "cacheReadInputTokens"},
		{"write", "cachedWriteTokens", "cached_write_tokens", "cacheCreationInputTokens"},
		{"reason", "reasoningTokens", "reasoning_tokens", "thoughtTokens"},
		{"t", "totalTokens", "total_tokens", "total"},
	} {
		value := -1
		for _, name := range names[1:] {
			if _, exists := u[name]; !exists {
				continue
			}
			n := number(u, name)
			if n < 0 || (value >= 0 && n != value) {
				r.fact(key+"invalid", 1)
				value = -1
				break
			}
			value = n
		}
		if value >= 0 {
			r.fact(fmt.Sprintf("%s%d", names[0], i), value)
		}
		if names[0] == "t" {
			return value
		}
	}
	return -1
}

func (a *client) verify(ctx context.Context, c Config, sid string, state modelState, r Result) Result {
	last := -1
	code := "REPLY_VERIFIED"
	rounds := 3
	if diagnosis(r.ID) || handshakeRun(r.ID) {
		rounds = 1
	}
	for i := 1; i <= rounds; i++ {
		k := fmt.Sprintf("r%d_", i)
		w3 := handshakeRun(r.ID) || diagnosis(r.ID) || r.ID == "W3_ONLY" || (r.ID == "W3_FIRST" && i != 2) || (r.ID == "SWITCH_VERIFY" && i == 2)
		desired := c.PrivateModel
		if w3 {
			desired = c.CompanyModel
			r.fact(k+"w3", 1)
		} else {
			r.fact(k+"w3", 0)
		}
		if state.conflict || state.ambiguous {
			return outcome(r, "FAIL", "MODEL_CONFLICT")
		}
		if state.id != desired {
			var why string
			state, why = a.selectTarget(ctx, sid, desired, k+"set_", state, r)
			if why != "" {
				return outcome(r, "FAIL", why)
			}
			r.Facts["switches"]++
		}
		if a.tools > 0 {
			return outcome(r, "FAIL", "UNEXPECTED_TOOL")
		}
		r.fact(k+"selected", 1)
		// The full expected response is absent from the prompt, so a prompt echo cannot pass.
		var random [5]byte
		if _, err := rand.Read(random[:]); err != nil {
			return outcome(r, "FAIL", "NONCE")
		}
		nonce := fmt.Sprintf("%X", random)
		expected := "P3_" + nonce
		question := fmt.Sprintf("Join the following two strings without spaces. Reply only with the joined string, no quotes or formatting. Do not use tools or access files. First string: P3_%s Second string: %s", nonce[:5], nonce[5:])
		probe := &replyProbe{sid: sid, used: -1}
		w := a.startWatch(sid, desired, k+"prompt_", state, r)
		if w.evidence != nil {
			w.evidence.full = state.id == desired
		}
		a.probe = probe
		start := time.Now()
		v, why := a.call(ctx, "session/prompt", prompt(sid, question), 0)
		duration := time.Since(start)
		if why == "" {
			why = a.settle(ctx, w, 600*time.Millisecond)
		} else {
			a.watch = nil
		}
		a.probe = nil
		a.logLocal.add("reply", Row{"round": i, "text": probe.text, "overflow": probe.overflow, "target": desired})
		r.fact(fmt.Sprintf("turn_ms%d", i), int(duration.Milliseconds())).fact(k+"chunks", probe.chunks).fact(k+"updates", probe.updates)
		if probe.used >= 0 {
			r.fact(k+"context_used", probe.used)
		}
		if why != "" {
			return outcome(r, "FAIL", "PROMPT_"+why)
		}
		total := measure(r, v, i)
		if i > 1 {
			for _, field := range []string{"input", "output"} {
				old, previous := r.Facts[fmt.Sprintf("%s%d", field, i-1)]
				current, exists := r.Facts[fmt.Sprintf("%s%d", field, i)]
				if previous && exists {
					r.Facts[k+field+"_delta"] = current - old
				}
			}
		}
		if total >= 0 && last >= 0 {
			r.fact(k+"delta", total-last)
		}
		r.fact(k+"match", 0)
		if !probe.overflow && strings.TrimSpace(probe.text) == expected {
			r.fact(k+"match", 1)
		}
		if a.tools > 0 {
			return outcome(r, "FAIL", "UNEXPECTED_TOOL")
		}
		if r.Facts[k+"match"] == 0 {
			if probe.text == "" {
				r.fact(k+"no_text", 1)
			} else {
				r.fact(k+"hint_"+hint(probe.text), 1)
			}
			if probe.overflow {
				r.fact(k+"overflow", 1)
			}
		}
		if v["stopReason"] == "end_turn" {
			r.fact(k+"end", 1)
		}
		if reason := w.evidence.result(r, k+"prompt_"); reason != "" {
			return outcome(r, "CHECK", reason)
		}
		if w.conflict {
			return outcome(r, "FAIL", "MODEL_CHANGED")
		}
		if v["stopReason"] != "end_turn" {
			return outcome(r, "CHECK", "UNEXPECTED_STOP")
		}
		r.fact(k+"end", 1)
		if r.Facts[k+"match"] == 0 {
			return outcome(r, "CHECK", "REPLY_UNVERIFIED")
		}
		r.Facts["verified"]++
		if w3 {
			r.Facts["w3_verified"]++
			switch {
			case total < 0 || r.Facts[k+"invalid"] == 1:
				r.Facts["w3_incomplete"]++
			case total == 0:
				r.Facts["w3_zero"]++
			case total == last:
				r.Facts["w3_unchanged"]++
			case last >= 0 && total < last:
				r.Facts["w3_decreased"]++
			}
		}
		switch {
		case total < 0 || r.Facts[k+"invalid"] == 1:
			code = "USAGE_INCOMPLETE"
		case code == "USAGE_INCOMPLETE":
		case total == 0:
			code = "ZERO_TOTAL"
		case last == total && code == "REPLY_VERIFIED":
			code = "TOTAL_UNCHANGED"
		case last > total && code == "REPLY_VERIFIED":
			code = "COUNTER_DECREASE"
		}
		last = total
	}
	if code != "REPLY_VERIFIED" {
		return outcome(r, "CHECK", code)
	}
	return outcome(r, "PASS", code)
}
