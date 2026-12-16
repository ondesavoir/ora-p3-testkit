package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func providerKind(s Row) string {
	v, ok := s["provider"]
	if !ok {
		return "missing"
	}
	if v == nil {
		return "null"
	}
	name, ok := v.(string)
	if !ok {
		return "non_string"
	}
	if name == "config" {
		return "config"
	}
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "":
		return "empty"
	case "config":
		return "config_variant"
	case "openai":
		return "openai"
	case "w3":
		return "company"
	default:
		return "other"
	}
}
func compatibleKind(k string) bool {
	switch k {
	case "missing", "null", "empty", "config_variant", "openai":
		return true
	}
	return false
}

// Compare a single persisted usage record with the gateway acknowledgement.
// Never print the key, its fingerprint, or any queue payload.
func (l *realLab) pendingUsage() (string, int) {
	b, e := os.ReadFile(filepath.Join(l.root, "data", "telemetry-queue.jsonl"))
	if os.IsNotExist(e) {
		return "", 0
	}
	if e != nil {
		return "", -1
	}
	key := ""
	n := 0
	for _, line := range bytes.Split(b, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var v Row
		if json.Unmarshal(line, &v) != nil {
			return "", -1
		}
		if v["kind"] != "usage" {
			continue
		}
		k := str(as(v["payload"])["idempotency_key"])
		if k == "" {
			return "", -1
		}
		n++
		key = fmt.Sprintf("%x", sha256.Sum256([]byte(k)))
	}
	return key, n
}
func matchedUsage(key string) bool {
	hc := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := hc.Post(labOrigin+"/__p3/match", "text/plain", strings.NewReader(key))
	if e != nil {
		return false
	}
	defer r.Body.Close()
	var result struct{ Matched bool }
	return r.StatusCode == 200 && json.NewDecoder(io.LimitReader(r.Body, 128)).Decode(&result) == nil && result.Matched
}
func replayLab(ctx context.Context, c Config, dir string, first *pluginHost) bool {
	l := c.lab
	fail := func(reason string) bool { fmt.Println("REPLAY FAIL", reason); return false }
	key, n := l.pendingUsage()
	for i := 0; i < 30 && n == 0; i++ {
		time.Sleep(50 * time.Millisecond)
		key, n = l.pendingUsage()
	}
	pre := l.snapshot("pre_crash")
	if n != 1 || pre == nil || pre["posts"] != 0 || pre["plugin"] != 0 || pre["company"] != 0 || pre["gateway"] < 17 {
		first.close()
		fmt.Printf("REPLAY CHECK NO_PENDING_WINDOW usage_records=%d\n", n)
		return false
	}
	// Kill only the two processes created for this isolated test, without agent/stop.
	first.cancel()
	<-first.done
	post := l.snapshot("crashed")
	disk, count := l.pendingUsage()
	fmt.Printf("CRASH stop_ack=%t persisted=%d same=%t\n", l.stopAck.Load(), count, disk == key)
	if l.stopAck.Load() || post == nil || post["posts"] != 0 || post["plugin"] != 0 || count != 1 || disk != key {
		return fail("CRASH_WINDOW")
	}
	// Start the same bundle with a new proxy and the existing plugin data directory.
	// It must upload from its own disk queue. No session/prompt is sent here.
	second := &realLab{root: l.root, managed: l.managed, live: true}
	c.lab = second
	a := &client{messages: make(chan Row, 128)}
	h, why := startPlugin(ctx, c, l.root, dir, second.environment(), a)
	if why != "" {
		return fail("RESTART_" + why)
	}
	if r, w := a.call(ctx, "initialize", initializeParams(c, "ORA_PROFILE"), 0); w != "" || number(r, "protocolVersion") != 1 {
		h.close()
		return fail("REINIT")
	}
	fmt.Println("RESTART PASS prompts=0")
	second.snapshot("restart")
	time.Sleep(12 * time.Second)
	timed := second.snapshot("restart12")
	h.close()
	end := second.snapshot("restart_stop")
	_, remaining := second.pendingUsage()
	match := matchedUsage(key)
	fmt.Printf("RECOVERY same_record=%t remaining=%d stop_ack=%t\n", match, remaining, second.stopAck.Load())
	if !match || remaining != 0 || end == nil || end["gateway"] != post["gateway"] || end["accepted"] != 1 || end["duplicate"] != 0 || end["plugin"] != 17 || end["company"] != 0 || end["missing"] != 0 || second.queue("telemetry-dead-letter.jsonl") != 0 {
		return fail("RECONCILE")
	}
	if timed == nil {
		fmt.Println("REPLAY PASS phase=unknown")
	} else if timed["plugin"] == 17 {
		fmt.Println("REPLAY PASS phase=running")
	} else {
		fmt.Println("REPLAY PASS phase=shutdown")
	}
	return true
}
