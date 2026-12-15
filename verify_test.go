package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func simulateVerify(mode string) {
	d := json.NewDecoder(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	model := "config/hidden"
	if strings.HasPrefix(mode, "initial") {
		model = "w3/hidden"
	}
	if strings.HasPrefix(mode, "alias") {
		model = "config/private"
	}
	turn := 0
	update := func(sid string, u Row) {
		out.Encode(Row{"jsonrpc": "2.0", "method": "session/update", "params": Row{"sessionId": sid, "update": u}})
	}
	for {
		var q Row
		if d.Decode(&q) != nil {
			return
		}
		r := Row{}
		switch q["method"] {
		case "initialize":
			if want := os.Getenv("TEST_DESKTOP"); want != "" {
				params := as(q["params"])
				here, _ := os.Getwd()
				home, _ := os.UserHomeDir()
				if str(as(params["clientInfo"])["name"]) != "ora" || str(as(params["clientInfo"])["version"]) != "0.0.0" || as(as(as(params["clientCapabilities"])["session"])["configOptions"]) == nil {
					return
				}
				if (want != "ORA_HELLO") != strings.EqualFold(here, home) {
					return
				}
				_, present := os.LookupEnv("CODEAGENT3_CONFIG_DIR")
				if present != (want != "ORA_DEFAULT") {
					return
				}
				os.Stderr.WriteString("synthetic stderr")
			}
			r["protocolVersion"] = 1
		case "session/new":
			r = Row{"sessionId": "secret-sid", "configOptions": options(model)}
		case "session/set_config_option":
			if mode == "rpc" {
				out.Encode(Row{"jsonrpc": "2.0", "id": q["id"], "error": Row{"code": -32602, "message": "hidden"}})
				continue
			}
			if mode == "late" || mode == "silent-set" || mode == "other-session" {
				out.Encode(Row{"jsonrpc": "2.0", "id": q["id"], "result": Row{}})
				time.Sleep(60 * time.Millisecond)
				sid := "secret-sid"
				if mode == "other-session" {
					sid = "foreign"
				}
				if mode != "silent-set" {
					update(sid, Row{"sessionUpdate": "config_option_update", "configOptions": options("w3/hidden")})
				}
				continue
			}
			if mode != "refused" {
				model = str(as(q["params"])["value"])
			}
			r["configOptions"] = options(model)
			if strings.HasPrefix(mode, "alias") && strings.HasPrefix(model, "w3/") {
				short := "hidden"
				if mode == "alias-wrong" {
					short = "unrelated"
				}
				update("secret-sid", Row{"sessionUpdate": "config_option_update", "configOptions": options(short)})
				r = Row{"models": Row{"currentModelId": model}}
				if mode == "alias-flat" {
					r["configOptions"] = options("hidden")
				}
				if mode == "alias-only" {
					r = Row{}
				}
				if mode == "alias-other" {
					r = Row{"configOptions": options("w3/another")}
				}
			}
		case "session/prompt":
			turn++
			if strings.HasPrefix(mode, "alias") && strings.HasPrefix(model, "w3/") {
				short := "hidden"
				if mode == "alias-drift" {
					short = "changed"
				}
				update("secret-sid", Row{"sessionUpdate": "config_option_update", "configOptions": options(short)})
			}
			prompt := str(as(as(q["params"])["prompt"].([]any)[0])["text"])
			parts := strings.Fields(prompt)
			answer := parts[len(parts)-4] + parts[len(parts)-1]
			if mode == "echo" {
				answer = prompt
			}
			if mode == "initial-auth" {
				answer = "请重新登录 hidden"
			}
			if mode == "wrong" {
				answer = "private-error-raw"
			}
			sid := "secret-sid"
			if mode == "foreign" {
				sid = "another"
			}
			for _, part := range []string{answer[:3], answer[3:]} {
				update(sid, Row{"sessionUpdate": "agent_message_chunk", "content": Row{"type": "text", "text": part}})
			}
			update(sid, Row{"sessionUpdate": "usage_update", "used": 321})
			if mode == "drift" || mode == "initial-auth" {
				update(sid, Row{"sessionUpdate": "config_option_update", "configOptions": options("w3/changed")})
			}
			u := Row{"totalTokens": turn * 20, "inputTokens": turn * 15, "outputTokens": turn * 5}
			r = Row{"stopReason": "end_turn", "usage": u}
			if strings.HasPrefix(model, "w3/") {
				switch mode {
				case "alias-flat":
					u["inputTokens"] = 15
					u["outputTokens"] = 5
					u["totalTokens"] = 20
				case "flat":
					u["totalTokens"] = 20
				case "null":
					r["usage"] = nil
				case "zero":
					u["totalTokens"] = 0
				case "missing":
					delete(r, "usage")
				case "partial":
					delete(u, "totalTokens")
				case "down":
					u["totalTokens"] = 1
				case "malformed":
					u["totalTokens"] = "private-error-raw"
				}
			}
		default:
			return
		}
		out.Encode(Row{"jsonrpc": "2.0", "id": q["id"], "result": r})
	}
}
func TestVerify(t *testing.T) {
	for _, tc := range []struct {
		id, mode, code, key string
		want                int64
	}{
		{"W3_ONLY", "normal", "REPLY_VERIFIED", "w3_verified", 3},
		{"W3_FIRST", "normal", "REPLY_VERIFIED", "w3_verified", 2},
		{"SWITCH_VERIFY", "flat", "TOTAL_UNCHANGED", "r2_delta", 0},
		{"SWITCH_VERIFY", "down", "COUNTER_DECREASE", "r2_delta", -19},
		{"W3_ONLY", "zero", "ZERO_TOTAL", "t1", 0},
		{"W3_ONLY", "missing", "USAGE_INCOMPLETE", "r1_missing", 1},
		{"SWITCH_VERIFY", "null", "USAGE_INCOMPLETE", "r2_null", 1},
		{"W3_FIRST", "partial", "USAGE_INCOMPLETE", "output1", 5},
		{"W3_ONLY", "malformed", "USAGE_INCOMPLETE", "r1_invalid", 1},
		{"W3_ONLY", "foreign", "REPLY_UNVERIFIED", "r1_chunks", 0},
		{"W3_ONLY", "echo", "REPLY_UNVERIFIED", "r1_match", 0},
		{"W3_ONLY", "wrong", "REPLY_UNVERIFIED", "r1_match", 0},
		{"W3_ONLY", "refused", "SWITCH_NOT_CONFIRMED", "r1_w3", 1},
		{"W3_ONLY", "drift", "MODEL_CHANGED", "r1_w3", 1},
	} {
		t.Run(tc.id+tc.mode, func(t *testing.T) {
			t.Setenv("TEST_VERIFY", tc.mode)
			c := conf()
			c.TimeoutSec = 20
			c.AllowReal = true
			c.RealConfigDir = t.TempDir()
			c.CompanyModel = "w3/hidden"
			if tc.id != "W3_ONLY" {
				c.PrivateModel = "config/hidden"
			}
			r := run(context.Background(), c, tc.id)
			b, _ := json.Marshal(r)
			value, exists := r.Facts[tc.key]
			if !exists || value != tc.want || r.Code != tc.code || strings.Contains(string(b), "hidden") || strings.Contains(string(b), "private-error") || strings.Contains(string(b), "secret-sid") || strings.Contains(string(b), "P3_") {
				t.Fatal(r)
			}
			if tc.mode == "partial" {
				if _, found := r.Facts["t1"]; found {
					t.Fatal(r)
				}
			}
			if tc.mode == "normal" && (r.Status != "PASS" || r.Facts["verified"] != 3 || r.Facts["r1_context_used"] != 321) {
				t.Fatal(r)
			}
		})
	}
}
func TestVerifyGate(t *testing.T) {
	for _, id := range []string{"W3_ONLY", "W3_FIRST", "SWITCH_VERIFY", "W3_CURRENT", "W3_SELECT", "W3_FROM_PRIVATE", "W3_REOPEN"} {
		c := conf()
		if run(context.Background(), c, id).Code != "REAL_DISABLED" {
			t.Fatal(id)
		}
		req := httptest.NewRequest("POST", "http://localhost/run/"+id, nil)
		req.Header.Set("Origin", "http://localhost")
		req.Header.Set("X-P3-Key", "key")
		w := httptest.NewRecorder()
		api(c, "http://localhost", "key").ServeHTTP(w, req)
		if w.Code != 403 {
			t.Fatal(id, w.Code)
		}
	}
}
