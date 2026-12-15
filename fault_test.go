package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAuthOutcomes(t *testing.T) {
	t.Setenv("TEST_AUTH", "1")
	for _, tc := range []struct {
		id, code, flag string
		http           int
	}{{"BADKEY", "EARLY_RESULT", "usage_zero", 401}, {"FORBID", "EARLY_RPC_ERROR", "rpc_error", 403}} {
		r := run(context.Background(), conf(), tc.id)
		b, _ := json.Marshal(r)
		if r.Status != "CHECK" || r.Code != tc.code || r.Facts[tc.flag] != 1 || len(r.Trace) != 1 || r.Trace[0].HTTP != tc.http || strings.Contains(string(b), "do-not-export") {
			t.Fatal(r)
		}
		if _, ok := r.Facts["cancel_ms"]; ok {
			t.Fatal("early response marked cancelled")
		}
	}
}
func TestResidualHTTP(t *testing.T) {
	t.Setenv("TEST_CANCEL", "1")
	t.Setenv("TEST_RESIDUAL", "1")
	r := run(context.Background(), conf(), "HANG")
	if r.Code != "RESIDUAL_HTTP" || r.Facts["active_end"] != 1 || r.Facts["resume_ok"] != 1 || r.Trace[0].EndMS != -1 {
		t.Fatal(r)
	}
}
func TestTimeline(t *testing.T) {
	var tr timeline
	tr.beginTurn(1)
	p := tr.arrive()
	tr.classify(p, Row{"messages": []any{Row{"role": "system", "content": "private-text"}, Row{"role": "user", "content": []any{Row{"text": samplePrompt}}}}, "model": "private-text", "tools": []any{Row{"name": "private-text"}}}, "HANG")
	tr.markCancel()
	tr.markAck()
	q := tr.arrive()
	tr.classify(q, Row{}, "ERROR")
	tr.finish(q)
	tr.finish(p)
	r := pass("HANG")
	tr.prepareRecovery(r)
	tr.snapshot(&r)
	b, _ := json.Marshal(r)
	if strings.Contains(string(b), "private-text") || len(r.Trace) != 2 || r.Trace[0].Kind != "sample" || r.Trace[0].Tools != 1 || r.Trace[0].Users != 1 || r.Facts["new_after_ack"] != 1 || r.Facts["peak"] != 2 || r.Facts["active_end"] != 0 {
		t.Fatal(r)
	}
	for i := 0; i < 40; i++ {
		tr.finish(tr.arrive())
	}
	capped := pass("HANG")
	tr.snapshot(&capped)
	if len(capped.Trace) != maxTrace || capped.Facts["trace_omitted"] != 10 {
		t.Fatal(capped)
	}
}
func TestObservationStopsOnModelChange(t *testing.T) {
	a := client{messages: make(chan Row, 1)}
	a.messages <- Row{"method": "session/update", "params": Row{"sessionId": "test", "update": Row{"sessionUpdate": "config_option_update", "configOptions": []any{Row{"id": "model", "currentValue": "w3/other"}}}}}
	if a.observe(context.Background(), time.Second, "test", pass("HANG")) != "MODEL_CHANGED" {
		t.Fatal("unsafe recovery")
	}
}
func TestStopReasonAllowlist(t *testing.T) {
	r := pass("ERROR")
	annotateReply(r, Row{"stopReason": "secret-text", "usage": Row{"totalTokens": float64(11)}}, "EARLY_REPLY")
	b, _ := json.Marshal(r)
	if strings.Contains(string(b), "secret-text") || r.Facts["stop_other"] != 1 || r.Facts["usage_nonzero"] != 1 {
		t.Fatal(r)
	}
}
