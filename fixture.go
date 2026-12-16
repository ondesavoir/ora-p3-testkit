package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type mockServer struct {
	projectPlain, projectTools, projectKey, projectDiscovery atomic.Int64
	trace                                                    timeline
	url                                                      string
	calls                                                    atomic.Int64
	server                                                   *httptest.Server
	done                                                     chan struct{}
}

func newMock(id string) *mockServer {
	m := &mockServer{done: make(chan struct{})}
	m.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			if id == "PROJECT" {
				m.projectDiscovery.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"object":"list","data":[{"id":"p3-local","object":"model","owned_by":"local"}]}`)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		event := m.trace.arrive()
		defer m.trace.finish(event)
		m.calls.Add(1)
		var request Row
		json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&request)
		if id == "PROJECT" {
			tools, _ := request["tools"].([]any)
			if len(tools) > 0 {
				m.projectTools.Add(1)
			} else {
				m.projectPlain.Add(1)
			}
			if r.Header.Get("Authorization") == "Bearer project-fixture" || r.Header.Get("X-Api-Key") == "project-fixture" {
				m.projectKey.Add(1)
			}
		}
		mode := m.trace.classify(event, request, id)
		answer := "OK"
		if splitCase(id) && event.Tools == 0 {
			answer = titleProbe
		}
		stream := request["stream"] == true
		request = nil
		switch mode {
		case "REFUSE":
			w.WriteHeader(503)
			return
		case "BADKEY":
			w.WriteHeader(401)
			return
		case "FORBID":
			w.WriteHeader(403)
			return
		case "ERROR":
			w.WriteHeader(502)
			return
		case "HANG":
			select {
			case <-r.Context().Done():
			case <-m.done:
			}
			return
		}
		total, output := 17, 5
		if (billing(id) || splitCase(id)) && event.Tools == 0 {
			total, output = 7, 2
			if id == "BILL13" {
				total, output = 13, 4
			}
		}
		if !stream && mode != "IDLE" {
			w.Header().Set("Content-Type", "application/json")
			if _, err := fmt.Fprintf(w, `{"id":"p3","object":"chat.completion","model":"p3-local","choices":[{"index":0,"message":{"role":"assistant","content":"%s"},"finish_reason":"stop"}],"usage":{"prompt_tokens":%d,"completion_tokens":%d,"total_tokens":%d}}`, answer, total-output, output, total); err == nil && (billing(id) || splitCase(id)) {
				m.trace.sent(event, total)
			}
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, `data: {"id":"p3","object":"chat.completion.chunk","model":"p3-local","choices":[{"index":0,"delta":{"role":"assistant","content":"%s"},"finish_reason":null}]}`+"\n\n", answer)
		w.(http.Flusher).Flush()
		if mode == "IDLE" {
			select {
			case <-r.Context().Done():
			case <-m.done:
			}
			return
		}
		if _, err := fmt.Fprintf(w, `data: {"id":"p3","object":"chat.completion.chunk","model":"p3-local","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":%d,"completion_tokens":%d,"total_tokens":%d}}`+"\n\ndata: [DONE]\n\n", total-output, output, total); err == nil && (billing(id) || splitCase(id)) {
			m.trace.sent(event, total)
		}
	}))
	m.url = m.server.URL
	if id == "REFUSE" {
		m.server.Close()
	}
	return m
}
func (m *mockServer) close() { close(m.done); m.server.CloseClientConnections(); m.server.Close() }

// Local deterministic CLI used only for the tool's own preflight.
func fixture() {
	var cfg Row
	b, _ := os.ReadFile(filepath.Join(os.Getenv("CODEAGENT3_CONFIG_DIR"), "settings.json"))
	json.Unmarshal(b, &cfg)
	base := str(as(cfg["enterprise"])["apiBaseUrl"])
	if !strings.HasPrefix(base, "http://127.0.0.1:") {
		return
	}
	d := json.NewDecoder(os.Stdin)
	w := json.NewEncoder(os.Stdout)
	turn := 0
	for {
		var req Row
		if d.Decode(&req) != nil {
			return
		}
		r := Row{}
		switch req["method"] {
		case "initialize":
			r["protocolVersion"] = 1
		case "session/new":
			r = Row{"sessionId": "fixture", "configOptions": options("config/p3-local")}
		case "session/prompt":
			cl := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			resp, e := cl.Post(base+"/chat/completions", "application/json", strings.NewReader(`{"stream":true}`))
			if e != nil {
				return
			}
			data, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if !strings.Contains(string(data), "[DONE]") {
				return
			}
			turn++
			w.Encode(Row{"jsonrpc": "2.0", "method": "session/update", "params": Row{"sessionId": "fixture", "update": Row{"sessionUpdate": "agent_message_chunk", "content": Row{"type": "text", "text": "OK"}}}})
			r = Row{"stopReason": "end_turn", "usage": Row{"inputTokens": 12 * turn, "outputTokens": 5 * turn, "totalTokens": 17 * turn}}
		default:
			return
		}
		w.Encode(Row{"jsonrpc": "2.0", "id": req["id"], "result": r})
	}
}
