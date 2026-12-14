package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func probe(ctx context.Context, c Config, id string) Result {
	base := strings.TrimRight(c.Gateway, "/")
	if id == "SLA" {
		base = strings.TrimRight(c.Management, "/")
	}
	if !endpoint(base, id == "SLA") {
		return skip(id, "URL_REQUIRED")
	}
	cl := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(path string) ([]byte, int) {
		q, e := http.NewRequestWithContext(ctx, "GET", base+path, nil)
		if e != nil {
			return nil, 0
		}
		if id != "SLA" && c.AllowReal && strings.HasPrefix(base, "https://") && os.Getenv("P3_INGRESS_TOKEN") != "" {
			q.Header.Set("Authorization", "Bearer "+os.Getenv("P3_INGRESS_TOKEN"))
		}
		res, e := cl.Do(q)
		if e != nil {
			return nil, 0
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
		return b, res.StatusCode
	}
	if id == "GATE" {
		b, s := get("/v1/routing-policy")
		var p Row
		if s != 200 || json.Unmarshal(b, &p) != nil {
			return fail(id, "POLICY").fact("http", s)
		}
		_, ok := p["allowLocalFallback"].(bool)
		if !ok || str(p["policyVersion"]) == "" || str(p["privateModelId"]) == "" || str(p["fallbackModelId"]) == "" || !endpoint(str(p["privateUpstreamUrl"]), false) {
			return fail(id, "BAD_POLICY")
		}
		r := pass(id)
		if p["allowLocalFallback"] == true {
			r.fact("local_allowed", 1)
		} else {
			r.fact("local_allowed", 0)
		}
		if p["target"] == "company" {
			r.Code = "COMPANY"
		} else if p["target"] == "private" {
			r.Code = "PRIVATE"
		} else {
			return fail(id, "BAD_TARGET")
		}
		return r
	}
	if id == "SLA" {
		_, s := get("/healthz")
		if s != 200 {
			return fail(id, "HEALTH").fact("http", s)
		}
		b, s := get("/metrics")
		if s != 200 {
			return fail(id, "METRICS").fact("http", s)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if !strings.HasPrefix(line, "dept_llm_routing_mode{") || !strings.HasSuffix(strings.TrimSpace(line), " 1") {
				continue
			}
			for _, state := range []string{"HEALTHY", "DEGRADED", "HALF_OPEN"} {
				if strings.Contains(line, "state=\""+state+"\"") {
					return result(id, "PASS", state)
				}
			}
		}
		return review(id, "MODE_UNKNOWN")
	}
	if !c.AllowReal || os.Getenv("P3_MODEL_KEY") == "" || !strings.HasPrefix(c.PrivateModel, "config/") {
		return skip(id, "REAL_DISABLED")
	}
	if base == "http://127.0.0.1:25430" {
		return skip(id, "USE_ROUNDTRIP")
	}
	model := strings.TrimPrefix(c.PrivateModel, "config/")
	payload, _ := json.Marshal(Row{"model": model, "messages": []Row{{"role": "user", "content": "Reply only OK."}}, "stream": true, "stream_options": Row{"include_usage": true}})
	req, e := http.NewRequestWithContext(ctx, "POST", base+"/v1/chat/completions", bytes.NewReader(payload))
	if e != nil {
		return fail(id, "URL_REQUIRED")
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("P3_MODEL_KEY"))
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	resp, e := cl.Do(req)
	if e != nil {
		return fail(id, "REQUEST")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fail(id, "UPSTREAM").fact("http", resp.StatusCode)
	}
	scan := bufio.NewScanner(io.LimitReader(resp.Body, 8<<20))
	scan.Buffer(make([]byte, 8192), 1<<20)
	r := pass(id)
	done, output := false, false
	var u Row
	for scan.Scan() {
		line := scan.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		raw := strings.TrimSpace(line[5:])
		if raw == "[DONE]" {
			done = true
			break
		}
		var v Row
		if json.Unmarshal([]byte(raw), &v) != nil {
			return fail(id, "BAD_SSE")
		}
		if v["error"] != nil {
			return fail(id, "STREAM_ERROR")
		}
		if as(v["usage"]) != nil {
			u = as(v["usage"])
		}
		if arr, ok := v["choices"].([]any); ok && len(arr) > 0 {
			delta := as(as(arr[0])["delta"])
			if !output && (str(delta["content"]) != "" || str(delta["reasoning_content"]) != "") {
				output = true
				r.fact("ttft_ms", int(time.Since(start).Milliseconds()))
			}
		}
	}
	if !done || !output {
		return fail(id, "INCOMPLETE_STREAM")
	}
	if id == "CHAT" {
		return r
	}
	r.Status = "CHECK"
	r.Code = "COMPARE_USAGE"
	for k, v := range map[string]int{"prompt": number(u, "prompt_tokens"), "completion": number(u, "completion_tokens"), "reasoning": number(as(u["completion_tokens_details"]), "reasoning_tokens"), "cached": number(as(u["prompt_tokens_details"]), "cached_tokens"), "cached_read": number(u, "cached_read_tokens"), "total": number(u, "total_tokens")} {
		if v >= 0 {
			r.fact(k, v)
		}
	}
	if number(u, "prompt_tokens") < 0 || number(u, "completion_tokens") < 0 {
		r.Code = "USAGE_MISSING"
	}
	return r
}
