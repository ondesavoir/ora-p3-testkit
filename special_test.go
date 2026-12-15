package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func simulatedPair(style string) {
	b, _ := os.ReadFile(filepath.Join(os.Getenv("CODEAGENT3_CONFIG_DIR"), "settings.json"))
	var config Row
	json.Unmarshal(b, &config)
	url := str(as(config["enterprise"])["apiBaseUrl"]) + "/chat/completions"
	d := json.NewDecoder(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	var cancels []context.CancelFunc
	var pending any
	var background []context.CancelFunc
	cumulative, turn := 0, 0
	request := func(ctx context.Context, main bool, prompt string) int {
		payload := Row{"stream": main, "messages": []Row{{"role": "system", "content": "generate a title secret-mock"}, {"role": "user", "content": prompt}}}
		if main {
			payload["tools"] = []Row{{"name": "secret-mock"}}
		}
		data, _ := json.Marshal(payload)
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0
		}
		defer res.Body.Close()
		scan := bufio.NewScanner(res.Body)
		for scan.Scan() {
			var v Row
			json.Unmarshal([]byte(strings.TrimPrefix(scan.Text(), "data: ")), &v)
			if choices, ok := v["choices"].([]any); ok && len(choices) > 0 && str(as(as(choices[0])["message"])["content"]) == titleProbe && style == "title" {
				out.Encode(Row{"jsonrpc": "2.0", "method": "session/update", "params": Row{"sessionId": "test", "update": Row{"sessionUpdate": "session_info_update", "title": titleProbe}}})
			}
			if u := as(v["usage"]); u != nil {
				return number(u, "total_tokens")
			}
		}
		return 0
	}
	for {
		var q Row
		if d.Decode(&q) != nil {
			return
		}
		id := q["id"]
		r := Row{}
		switch q["method"] {
		case "initialize":
			r["protocolVersion"] = 1
			if style == "tail-close" {
				r["agentCapabilities"] = Row{"sessionCapabilities": Row{"close": Row{}}}
			}
		case "session/close":
			for _, cancel := range background {
				cancel()
			}
		case "session/new":
			r = Row{"sessionId": "test", "configOptions": options(localID)}
		case "session/prompt":
			if as(q["params"])["sessionId"] != "test" {
				return
			}
			prompt := str(as(as(q["params"])["prompt"].([]any)[0])["text"])
			turn++
			if strings.HasPrefix(style, "tail") && prompt != resumePrompt {
				pending = id
				for _, main := range []bool{false, true} {
					ctx, cancel := context.WithCancel(context.Background())
					if main || style == "tail-clean" {
						cancels = append(cancels, cancel)
					} else if style == "tail-late" {
						time.AfterFunc(4*time.Second, cancel)
					} else {
						background = append(background, cancel)
						defer cancel()
					}
					go request(ctx, main, prompt)
				}
				continue
			}
			if style == "aux-only" {
				go request(context.Background(), false, prompt)
			} else if turn == 1 && style != "no-aux" {
				aux := request(context.Background(), false, prompt)
				if style == "all" {
					cumulative += aux
				}
			}
			cumulative += request(context.Background(), true, prompt)
			out.Encode(Row{"jsonrpc": "2.0", "method": "session/update", "params": Row{"sessionId": "test", "update": Row{"sessionUpdate": "agent_message_chunk"}}})
			r = Row{"stopReason": "end_turn", "usage": Row{"totalTokens": cumulative}}
		case "session/cancel":
			for _, cancel := range cancels {
				cancel()
			}
			cancels = nil
			id = pending
			r = Row{"stopReason": "cancelled"}
		default:
			continue
		}
		out.Encode(Row{"jsonrpc": "2.0", "id": id, "result": r})
	}
}
func TestLongWindow(t *testing.T) {
	if os.Getenv("P3_LONG_TEST") != "yes" {
		t.Skip("set P3_LONG_TEST=yes to include 60s soak")
	}
	style := "tail-stuck"
	if os.Getenv("P3_LONG_TEST") == "yes" && os.Getenv("P3_DELAYED") == "yes" {
		style = "tail-late"
	}
	t.Setenv("TEST_PAIR", style)
	c := conf()
	c.TailSec = 60
	c.Rounds = 3
	if style == "tail-late" {
		c.TailSec = 30
		r := run(context.Background(), c, "TAIL_IDLE")
		t.Log(r)
		if r.Facts["r1_aux"] != 1 || r.Facts["at10_open"] != 0 || r.Facts["at30_open"] != 0 || r.Facts["resume_ok"] != 1 || r.Facts["watch_ms"] < 29990 {
			t.Fatal(r)
		}
		return
	}
	r := run(context.Background(), c, "TAIL_HANG")
	t.Log(r)
	if r.Code != "CROSS_ROUND_RESIDUAL" || r.Facts["at60_aux"] != 3 || r.Facts["resume_ok"] != 1 || r.Facts["watch_ms"] < 59990 {
		t.Fatal(r)
	}
}
func TestDifferentialUsage(t *testing.T) {
	for _, test := range []struct {
		id, style, code string
		gap             int64
	}{
		{"BILL7", "main", "MAIN_ONLY_CUMULATIVE", 7}, {"BILL13", "main", "MAIN_ONLY_CUMULATIVE", 13},
		{"BILL13", "all", "ALL_CUMULATIVE", 0}, {"BILL7", "no-aux", "INSUFFICIENT_EVIDENCE", 0}} {
		t.Setenv("TEST_PAIR", test.style)
		c := conf()
		r := run(context.Background(), c, test.id)
		b, _ := json.Marshal(r)
		if r.Code != test.code || r.Facts["gap"] != test.gap || len(r.Trace) == 0 || !r.Trace[0].Hints[0] || strings.Contains(string(b), "secret-mock") {
			t.Fatal(r)
		}
	}
}
func TestRepeatedCancellation(t *testing.T) {
	for _, test := range []struct{ id, style, code string }{{"TAIL_HANG", "tail-clean", "CANCEL_AND_RESUME"}, {"TAIL_IDLE", "tail-stuck", "CROSS_ROUND_RESIDUAL"}} {
		t.Setenv("TEST_PAIR", test.style)
		c := conf()
		c.Rounds = 2
		c.TailSec = 0
		r := run(context.Background(), c, test.id)
		if r.Code != test.code || r.Facts["resume_ok"] != 1 {
			t.Fatal(r)
		}
	}
}
