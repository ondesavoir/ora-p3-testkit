package main

import (
	"context"
	"encoding/json"
	"time"
)

// Map every CLI string to a finite local vocabulary. No raw error text,
// stop reason, request content, or model identity is included.
func annotateReply(r Result, v Row, why string) {
	switch why {
	case "RPC_ERROR":
		r.fact("rpc_error", 1)
	case "", "EARLY_REPLY":
		r.fact("rpc_result", 1)
	default:
		r.fact("no_result", 1)
	}
	stop := str(v["stopReason"])
	switch stop {
	case "end_turn", "cancelled", "max_tokens", "max_turn_requests", "refusal":
		r.fact("stop_"+stop, 1)
	case "":
		r.fact("stop_missing", 1)
	default:
		r.fact("stop_other", 1)
	}
	u := as(v["usage"])
	if u == nil {
		r.fact("usage_missing", 1)
		return
	}
	total := usage(r, u, 1)
	if total < 0 {
		r.fact("usage_unknown", 1)
		return
	}
	zero := total == 0
	for _, k := range []string{"input1", "output1", "read1", "write1", "reason1"} {
		if r.Facts[k] > 0 {
			zero = false
		}
	}
	if zero {
		r.fact("usage_zero", 1)
	} else {
		r.fact("usage_nonzero", 1)
	}
}
func (a *client) observe(ctx context.Context, window time.Duration, sid string, r Result) string {
	timer := time.NewTimer(window)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return "OBSERVE_TIMEOUT"
		case <-timer.C:
			return ""
		case msg, ok := <-a.messages:
			if !ok {
				return "CLI_EXIT_AFTER_ACK"
			}
			a.logLocal.received(msg)
			if msg["method"] == "session/update" {
				a.capture(msg)
				a.track(msg, "late")
				if a.probe != nil {
					a.probe.capture(as(msg["params"]))
				}
				params := as(msg["params"])
				if params["sessionId"] == sid {
					r.Facts["late_updates"]++
					update := as(params["update"])
					switch update["sessionUpdate"] {
					case "tool_call":
						return "UNEXPECTED_TOOL"
					case "config_option_update":
						if a.watch == nil && inspect(update, nil, nil).id != localID {
							return "MODEL_CHANGED"
						}
					}
				}
			}
			if msg["method"] != nil && msg["id"] != nil {
				if msg["method"] == "session/request_permission" {
					a.permissionRequests++
				}
				if json.NewEncoder(a.in).Encode(Row{"jsonrpc": "2.0", "id": msg["id"], "error": Row{"code": -32601, "message": "unsupported by test host"}}) != nil {
					return "PIPE"
				}
			}
		}
	}
}
func (a *client) fault(ctx context.Context, m *mockServer, sid string, r Result, v Row, why string, wait time.Duration) Result {
	end := func(status, code string) Result { r.Status = status; r.Code = code; return r }
	annotateReply(r, v, why)
	if r.ID != "REFUSE" && m.calls.Load() == 0 {
		return end("FAIL", "NO_LOCAL_REQUEST")
	}
	if why == "RPC_ERROR" {
		if m.trace.cancelAt.IsZero() {
			return end("CHECK", "EARLY_RPC_ERROR")
		}
		return end("CHECK", "CANCEL_RPC_ERROR")
	}
	if why == "EARLY_REPLY" {
		return end("CHECK", "EARLY_RESULT")
	}
	if why != "" || v["stopReason"] != "cancelled" {
		return end("FAIL", "CANCEL_UNCONFIRMED")
	}
	if a.updateSID == sid && inspect(a.update, nil, nil).id != localID {
		return end("CHECK", "MODEL_CHANGED")
	}
	start := time.Now()
	err := a.observe(ctx, wait, sid, r)
	r.fact("observe_ms", int(time.Since(start).Milliseconds()))
	if err != "" {
		return end("FAIL", err)
	}
	m.trace.prepareRecovery(r)
	if r.ID == "REFUSE" {
		r.fact("refusal_blind", 1)
		if !m.restore() {
			return end("CHECK", "RESTORE_BIND_FAILED")
		}
	}
	before := a.chunks
	start = time.Now()
	follow, err := a.call(ctx, "session/prompt", Row{"sessionId": sid, "prompt": []Row{{"type": "text", "text": resumePrompt}}}, 0)
	r.fact("resume_ms", int(time.Since(start).Milliseconds())).fact("resume_chunks", a.chunks-before)
	if a.tools > 0 {
		return end("FAIL", "UNEXPECTED_TOOL")
	}
	if err != "" {
		return end("FAIL", "RESUME_"+err)
	}
	if follow["stopReason"] != "end_turn" || a.chunks <= before {
		return end("FAIL", "RESUME_NO_OUTPUT")
	}
	m.trace.mu.Lock()
	hits := m.trace.recoveryHits
	m.trace.mu.Unlock()
	if hits == 0 {
		return end("CHECK", "RESUME_UNVERIFIED")
	}
	r.fact("resume_ok", 1)
	if r.ID == "REFUSE" {
		return end("CHECK", "REFUSAL_UNOBSERVED")
	}
	if r.Facts["active_end"] != 0 || r.Facts["new_after_cancel"] != 0 {
		return end("CHECK", "RESIDUAL_HTTP")
	}
	return end("PASS", "CANCEL_AND_RESUME")
}
