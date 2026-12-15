package main

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"time"
)

const titleProbe = "P3TitleCheck104"

func scale(id string) bool     { return id == "SCALE_HANG" || id == "SCALE_IDLE" }
func reap(id string) bool      { return id == "REAP_HANG" || id == "REAP_IDLE" }
func splitCase(id string) bool { return id == "SPLIT_OK" || id == "SPLIT_AUX" || id == "SPLIT_MAIN" }

func (a *client) split(ctx context.Context, m *mockServer, sid string, r Result, c Config) (out Result) {
	a.probeSID = sid
	defer func() { out.fact("title_hits", a.titleHits).fact("requests", int(m.calls.Load())) }()
	aux, main := 0, 0
	for i := 1; i <= 3; i++ {
		label := fmt.Sprintf("r%d", i)
		m.trace.roundStart(i)
		before := a.chunks
		v, err := a.call(ctx, "session/prompt", prompt(sid, samplePrompt), time.Duration(c.CancelSec)*time.Second)
		if err != "" && err != "EARLY_REPLY" {
			return outcome(r, "CHECK", "SPLIT_"+err)
		}
		if why := a.checkLocal(sid); why != "" {
			return outcome(r, "FAIL", why)
		}
		if why := a.observe(ctx, time.Second, sid, r); why != "" {
			return outcome(r, "CHECK", why)
		}
		m.trace.point(r, label)
		events, ok := m.trace.eventsCopy()
		if !ok {
			return outcome(r, "CHECK", "TRACE_TRUNCATED")
		}
		x, y := 0, 0
		for _, e := range events {
			if e.Turn != i {
				continue
			}
			if e.Kind == "unknown" {
				return outcome(r, "CHECK", "UNKNOWN_REQUEST")
			}
			if e.Tools == 0 {
				x++
			} else {
				y++
			}
		}
		aux += x
		main += y
		r.fact(label+"_aux_calls", x).fact(label+"_main_calls", y).fact("aux_calls", aux).fact("main_calls", main)
		if v["stopReason"] == "cancelled" && err == "" {
			r.fact(label+"_cancelled", 1)
			if r.ID != "SPLIT_MAIN" {
				return outcome(r, "CHECK", "MAIN_NOT_FINISHED")
			}
		} else if v["stopReason"] == "end_turn" && a.chunks > before && err == "EARLY_REPLY" {
			r.fact(label+"_reply", 1)
			if r.ID == "SPLIT_MAIN" {
				return outcome(r, "CHECK", "UNEXPECTED_REPLY")
			}
		} else {
			return outcome(r, "CHECK", "SPLIT_UNCONFIRMED")
		}
		if y == 0 {
			return outcome(r, "CHECK", "NO_MAIN_REQUEST")
		}
	}
	if aux == 0 {
		return outcome(r, "CHECK", "NO_AUX_REQUEST")
	}
	if r.Facts["r3_open"] > 0 {
		return outcome(r, "CHECK", "PENDING_HTTP")
	}
	if a.titleHits > 0 {
		return outcome(r, "PASS", "TITLE_MATCH")
	}
	return outcome(r, "CHECK", "TITLE_UNCONFIRMED")
}

// Keep the mock alive through process exit. Only its client can end a
// hanging request during these samples. Stop only the child started here.
func (a *client) collect(ctx context.Context, sid string, r Result, supported bool, in io.Closer, cmd *exec.Cmd, waited *bool) Result {
	t := a.trace
	natural := t.point(r, "natural")
	r.fact("close_supported", 0)
	if supported {
		r.fact("close_supported", 1)
		sub, cancel := context.WithTimeout(ctx, 4*time.Second)
		_, why := a.call(sub, "session/close", Row{"sessionId": sid}, 0)
		cancel()
		r.fact("close_ok", 0)
		if why == "" {
			r.fact("close_ok", 1)
		}
		if err := a.observe(ctx, 2*time.Second, sid, r); err != "" {
			return outcome(r, "CHECK", err)
		}
		t.point(r, "closed")
	}
	if ctx.Err() != nil {
		return outcome(r, "CHECK", "INTERRUPTED")
	}
	t.point(r, "pre_exit")
	start := time.Now()
	in.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	*waited = true
	r.fact("forced", 0)
	var err error
	select {
	case err = <-done:
	case <-time.After(4 * time.Second):
		r.fact("forced", 1)
		stopProcess(cmd)
		err = <-done
	}
	r.fact("exit_ms", int(time.Since(start).Milliseconds())).fact("exit_ok", 0)
	if err == nil {
		r.fact("exit_ok", 1)
	}
	t.point(r, "exited")
	select {
	case <-ctx.Done():
		return outcome(r, "CHECK", "INTERRUPTED")
	case <-time.After(time.Second):
	}
	left := t.point(r, "post_exit")
	if _, ok := t.eventsCopy(); !ok {
		return outcome(r, "CHECK", "TRACE_TRUNCATED")
	}
	if left > 0 {
		return outcome(r, "CHECK", "OPEN_AFTER_EXIT")
	}
	if err != nil || r.Facts["forced"] != 0 {
		return outcome(r, "CHECK", "EXIT_UNCLEAN")
	}
	if supported && r.Facts["close_ok"] == 0 {
		return outcome(r, "CHECK", "CLOSE_UNCONFIRMED")
	}
	if natural > 0 {
		if r.Facts["pre_exit_open"] == 0 {
			return outcome(r, "CHECK", "CLEARED_AFTER_CLOSE")
		}
		return outcome(r, "CHECK", "CLEARED_AFTER_EXIT")
	}
	if r.Facts["aux_calls"] == 0 {
		return outcome(r, "CHECK", "NO_AUX_REQUEST")
	}
	if r.Facts["r1_active_cancel"] == 0 {
		return outcome(r, "CHECK", "NO_ACTIVE_REQUEST")
	}
	return outcome(r, "PASS", "CLEARED_IN_WINDOW")
}
