package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "--fixture-cli" {
		fixture()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "acp" {
		testCLI()
		return
	}
	os.Exit(m.Run())
}
func testCLI() {
	if mode := os.Getenv("TEST_VERIFY"); mode != "" {
		if len(os.Args) > 2 && (len(os.Args) != 6 || os.Args[2] != "--appId" || os.Args[3] != "fixture-app" || os.Args[4] != "--apiKey" || os.Args[5] != "fixture-secret" || os.Getenv("CODEAGENT3_ACP_SUBAGENT_CHANNEL") != "true" || os.Getenv("ORA_CODEAGENT_APP_API_KEY") != "") {
			return
		}
		simulateVerify(mode)
		return
	}
	if style := os.Getenv("TEST_PAIR"); style != "" {
		simulatedPair(style)
		return
	}
	d := json.NewDecoder(os.Stdin)
	w := json.NewEncoder(os.Stdout)
	var v Row
	b, _ := os.ReadFile(filepath.Join(os.Getenv("CODEAGENT3_CONFIG_DIR"), "settings.json"))
	json.Unmarshal(b, &v)
	base := str(as(v["enterprise"])["apiBaseUrl"])
	model := "config/p3-local"
	if os.Getenv("TEST_MODEL") == "unknown" {
		model = "w3/do-not-export"
	}
	style := os.Getenv("TEST_MODEL")
	if style == "other" || style == "silent" {
		model = "w3/do-not-export"
	}
	var pending any
	var abort context.CancelFunc
	resumed := false
	for {
		var q Row
		if d.Decode(&q) != nil {
			return
		}
		r := Row{}
		id := q["id"]
		switch q["method"] {
		case "initialize":
			r["protocolVersion"] = 1
		case "session/new":
			r = Row{"sessionId": "do-not-export", "configOptions": options(model)}
			if style == "other" || style == "silent" || style == "bare" {
				r = selection(model, "config/p3-local", "w3/do-not-export")
				r["sessionId"] = "do-not-export"
				if style == "bare" {
					r = selection("p3-local", "config/p3-local", "w3/do-not-export")
					r["sessionId"] = "do-not-export"
				}
			}
		case "session/set_config_option":
			model = str(as(q["params"])["value"])
			if style != "silent" {
				r["configOptions"] = options(model)
			}
		case "session/prompt":
			if style == "bare" || style == "other" {
				resp, err := http.Post(base+"/chat/completions", "application/json", strings.NewReader("{}"))
				if err != nil {
					return
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			if os.Getenv("TEST_AUTH") != "" {
				resp, e := http.Post(base+"/chat/completions", "application/json", strings.NewReader(`{"stream":true,"messages":[{"role":"user","content":"do-not-export"}]}`))
				if e != nil {
					return
				}
				resp.Body.Close()
				if resp.StatusCode == 403 {
					w.Encode(Row{"jsonrpc": "2.0", "id": id, "error": Row{"code": -32603, "message": "do-not-export"}})
					continue
				}
				r = Row{"stopReason": "end_turn", "usage": Row{"totalTokens": 0}}
				break
			}
			if resumed {
				resp, err := http.Post(base+"/chat/completions", "application/json", strings.NewReader(`{"stream":true,"messages":[{"role":"user","content":"P3_RECOVERY_CHECK"}]}`))
				if err != nil {
					return
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			if os.Getenv("TEST_CANCEL") == "1" && !resumed {
				pending = id
				ctx, cancel := context.WithCancel(context.Background())
				abort = cancel
				go func() {
					request, _ := http.NewRequestWithContext(ctx, "POST", base+"/chat/completions", strings.NewReader(`{"stream":true}`))
					resp, _ := http.DefaultClient.Do(request)
					if resp != nil {
						io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
					}
				}()
				continue
			}
			w.Encode(Row{"jsonrpc": "2.0", "method": "session/update", "params": Row{"update": Row{"sessionUpdate": "agent_message_chunk", "content": Row{"text": "do-not-export"}}}})
			r = Row{"stopReason": "end_turn", "usage": Row{"totalTokens": 17}}
		case "session/cancel":
			if abort != nil && os.Getenv("TEST_RESIDUAL") == "" {
				abort()
			}
			resumed = true
			id = pending
			r = Row{"stopReason": "cancelled"}
		}
		w.Encode(Row{"jsonrpc": "2.0", "id": id, "result": r})
	}
}
func conf() Config {
	var c Config
	json.Unmarshal(defaults, &c)
	c.CLI, _ = os.Executable()
	c.CancelSec = 1
	c.ObserveMS = 250
	c.TimeoutSec = 8
	return c
}
func TestSelf(t *testing.T) {
	r := run(context.Background(), conf(), "SELF")
	if r.Status != "PASS" || r.Facts["t3"] != 51 {
		t.Fatal(r)
	}
}
func TestBatchCLI(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip()
	}
	c := conf()
	p := filepath.Join(t.TempDir(), "fake cli.cmd")
	if err := os.WriteFile(p, []byte("@echo off\r\n\""+c.CLI+"\" %*\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c.CLI = p
	r := run(context.Background(), c, "INIT")
	if r.Status != "PASS" {
		t.Fatal(r)
	}
}
func TestCancel(t *testing.T) {
	t.Setenv("TEST_CANCEL", "1")
	for _, id := range []string{"HANG", "IDLE", "BADKEY", "FORBID", "ERROR", "REFUSE"} {
		r := run(context.Background(), conf(), id)
		if id == "REFUSE" && r.Code == "REFUSAL_UNOBSERVED" && r.Facts["resume_ok"] == 1 {
			continue
		}
		if r.Status != "PASS" || r.Facts["requests"] < 1 || r.Facts["resume_ok"] != 1 {
			t.Fatal(r)
		}
	}
}
func TestSwitchAndPrivacy(t *testing.T) {
	c := conf()
	c.RealConfigDir = t.TempDir()
	c.PrivateModel = "config/do-not-export"
	c.CompanyModel = "w3/do-not-export"
	c.AllowReal = true
	r := run(context.Background(), c, "SWITCH")
	b, _ := json.Marshal(r)
	if r.Facts["switches"] != 3 || r.Status != "CHECK" || strings.Contains(string(b), "do-not-export") {
		t.Fatal(r)
	}
}
func TestDefaultIsolation(t *testing.T) {
	for _, id := range []string{"AUTH", "LIVE", "SWITCH", "CHAT", "USAGE"} {
		if r := run(context.Background(), conf(), id); r.Status != "SKIP" {
			t.Fatal(r)
		}
	}
	for _, u := range []string{"http://example.com", "https://foo@host", "https://host/?secret=a", "file:///test"} {
		if endpoint(u, false) {
			t.Fatal(u)
		}
	}
}
func TestAPI(t *testing.T) {
	const origin = "http://127.0.0.1:23456"
	h := api(conf(), origin, "k")
	for _, v := range []struct {
		key, from, id string
		code          int
	}{{"", "", "ENV", 403}, {"k", "https://external.invalid", "CLI", 403}, {"k", origin, "CHAT", 403}, {"k", origin, "UNEXPECTED", 404}, {"k", origin, "ENV", 200}} {
		q := httptest.NewRequest("POST", origin+"/run/"+v.id, nil)
		q.Header.Set("X-P3-Key", v.key)
		q.Header.Set("Origin", v.from)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != v.code {
			t.Fatal(v.id, w.Code)
		}
	}
}
func TestProbe(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/routing-policy":
			fmt.Fprint(w, `{"policyVersion":"1","target":"private","privateUpstreamUrl":"http://127.0.0.1","privateModelId":"a","fallbackModelId":"b","allowLocalFallback":false}`)
		case "/metrics":
			fmt.Fprintln(w, `dept_llm_routing_mode{state="HEALTHY",target="private"} 1`)
		case "/v1/chat/completions":
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"do-not-export\"}}],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":5,\"completion_tokens_details\":{\"reasoning_tokens\":3}}}\n\ndata: [DONE]\n\n")
		}
	}))
	defer s.Close()
	c := conf()
	c.Gateway = s.URL
	c.Management = s.URL
	c.AllowReal = true
	c.PrivateModel = "config/mock"
	t.Setenv("P3_MODEL_KEY", "fixture")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for _, id := range []string{"GATE", "SLA", "CHAT", "USAGE"} {
		r := run(ctx, c, id)
		if id == "USAGE" {
			if r.Facts["reasoning"] != 3 || r.Facts["prompt"] != 12 {
				t.Fatal(r)
			}
		} else if r.Status != "PASS" {
			t.Fatal(r)
		}
	}
}
