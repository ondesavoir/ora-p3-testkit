package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

const samplePrompt = "Reply only OK. Do not use tools or access files."
const resumeMarker = "P3_RECOVERY_CHECK"
const resumePrompt = resumeMarker + ". Reply only OK. Do not use tools or access files."
const maxTrace = 32

// Only numeric observations and fixed categories cross the local API.
type RequestEvent struct {
	Tokens                                             int `json:",omitempty"`
	Hints                                              [3]bool
	StartMS, EndMS                                     int64
	Turn, Active, Messages, Users, Tools, Stream, HTTP int
	Kind                                               string
}
type timeline struct {
	mu                                   sync.Mutex
	start                                time.Time
	turn, active, peak, total            int
	events                               []*RequestEvent
	cancelAt, ackAt                      time.Time
	atCancel, atAck, postCancel, postAck int
	recovering                           bool
	recoveryHits                         int
}

func (t *timeline) beginTurn(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.turn = n
	if t.start.IsZero() {
		t.start = time.Now()
	}
}
func (t *timeline) arrive() *RequestEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.start.IsZero() {
		t.start = time.Now()
	}
	t.active++
	t.total++
	if t.active > t.peak {
		t.peak = t.active
	}
	if !t.cancelAt.IsZero() && !t.recovering {
		t.postCancel++
	}
	if !t.ackAt.IsZero() && !t.recovering {
		t.postAck++
	}
	e := &RequestEvent{StartMS: time.Since(t.start).Milliseconds(), EndMS: -1, Turn: t.turn, Active: t.active, Stream: -1, Kind: "unknown"}
	if len(t.events) < maxTrace {
		t.events = append(t.events, e)
	}
	return e
}
func (t *timeline) finish(e *RequestEvent) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.active--
	e.EndMS = time.Since(t.start).Milliseconds()
}
func (t *timeline) markCancel() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cancelAt = time.Now()
	t.atCancel = t.active
}
func (t *timeline) markAck() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.ackAt = time.Now()
	t.atAck = t.active
}
func (t *timeline) prepareRecovery(r Result) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r.fact("active_end", t.active).fact("new_after_cancel", t.postCancel).fact("new_after_ack", t.postAck)
	t.recovering = true
	t.turn = 2
}
func (t *timeline) snapshot(r *Result) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.start.IsZero() {
		return
	}
	r.fact("peak", t.peak).fact("trace_omitted", t.total-len(t.events))
	if !t.cancelAt.IsZero() {
		r.Facts["cancel_ms"] = t.cancelAt.Sub(t.start).Milliseconds()
		r.fact("active_cancel", t.atCancel)
	}
	if !t.ackAt.IsZero() {
		r.Facts["cancel_ack_ms"] = t.ackAt.Sub(t.cancelAt).Milliseconds()
		r.fact("active_ack", t.atAck)
	}
	if t.recovering {
		r.fact("resume_hits", t.recoveryHits)
	}
	for _, e := range t.events {
		r.Trace = append(r.Trace, *e)
	}
}
func containsPrompt(content any, text string) bool {
	if s, ok := content.(string); ok {
		return strings.Contains(s, text)
	}
	parts, _ := content.([]any)
	for _, p := range parts {
		if strings.Contains(str(as(p)["text"]), text) {
			return true
		}
	}
	return false
}
func (t *timeline) classify(e *RequestEvent, q Row, id string) string {
	messages, _ := q["messages"].([]any)
	tools, _ := q["tools"].([]any)
	users := 0
	kind := "unknown"
	if len(messages) > 0 {
		kind = "other"
	}
	for _, m := range messages {
		v := as(m)
		if v["role"] != "user" {
			continue
		}
		users++
		kind = "other"
		if containsPrompt(v["content"], resumeMarker) {
			kind = "resume"
		} else if containsPrompt(v["content"], samplePrompt) {
			kind = "sample"
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	e.Messages = len(messages)
	e.Tools = len(tools)
	e.Users = users
	e.Kind = kind
	if stream, ok := q["stream"].(bool); ok {
		e.Stream = 0
		if stream {
			e.Stream = 1
		}
	}
	if billing(id) || residual(id) || splitCase(id) {
		e.Hints = instructionHints(messages)
	}
	switch id {
	case "SPLIT_AUX":
		if e.Tools == 0 {
			id = "HANG"
		}
	case "SPLIT_MAIN":
		if e.Tools > 0 {
			id = "HANG"
		}
	case "SCALE_HANG", "REAP_HANG", "TAIL_HANG":
		id = "HANG"
	case "SCALE_IDLE", "REAP_IDLE", "TAIL_IDLE":
		id = "IDLE"
	}
	if t.recovering && kind == "resume" && e.Turn >= 2 {
		t.recoveryHits++
		id = "OK"
	}
	switch id {
	case "BADKEY":
		e.HTTP = 401
	case "FORBID":
		e.HTTP = 403
	case "ERROR":
		e.HTTP = 502
	case "HANG":
		e.HTTP = 0
	case "REFUSE":
		e.HTTP = 503
	default:
		e.HTTP = 200
	}
	return id
}

// REFUSE intentionally closes the listener. Bind the very same loopback
// address again only for the follow-up prompt, never an alternative endpoint.
func (m *mockServer) restore() bool {
	listener, err := net.Listen("tcp4", strings.TrimPrefix(m.url, "http://"))
	if err != nil {
		return false
	}
	server := httptest.NewUnstartedServer(m.server.Config.Handler)
	server.Listener.Close()
	server.Listener = listener
	server.Start()
	m.server = server
	return true
}
