package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var labHandle = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")
var labURL = regexp.MustCompile("^http://127[.]0[.]0[.]1:[0-9]+/v1/?$")

func labClass(id string) string {
	switch id {
	case "":
		return "none"
	case labModel:
		return "managed_full"
	case "private-managed":
		return "managed_short"
	case labAlias:
		return "alias"
	case "p3-local", "config/p3-local":
		return "gateway"
	}
	switch {
	case strings.Contains(id, "p3-project"):
		return "project"
	case strings.HasPrefix(id, "w3/"):
		return "company"
	case strings.HasPrefix(id, "config/"):
		return "other_config"
	}
	return "other"
}

// Only pin the plugin's own loopback URL at spawn. Never repin while inspecting changes.
func (l *realLab) settings(pin bool) (string, string) {
	b, e := os.ReadFile(filepath.Join(l.managed, "settings.json"))
	if e != nil {
		return "READ", ""
	}
	var s Row
	if json.Unmarshal(b, &s) != nil || s == nil {
		return "JSON", ""
	}
	ent := as(s["enterprise"])
	url := str(ent["apiBaseUrl"])
	if pin && l.proxy == "" && labURL.MatchString(url) {
		l.proxy = url
		l.initial = sha256.Sum256(b)
	}
	value := str(ent["apiKey"])
	if pin && l.handle == "" && labHandle.MatchString(value) {
		l.handle = value
	}
	key := l.handle != "" && value == l.handle && !bytes.Contains(b, []byte("fixture-only"))
	provider := s["provider"] == "config"
	kind := providerKind(s)
	compatible := key && url == l.proxy && labURL.MatchString(url) && !pin && ((l.compat.Load() && compatibleKind(kind)) || (l.missingOnly.Load() && kind == "missing")) && l.selected.Load() && privateID(str(s["model"])) && privateID(str(ent["mainModel"]))
	state := fmt.Sprintf("changed=%t proxy_same=%t handle_same=%t provider=%t model=%s main=%s", sha256.Sum256(b) != l.initial, url == l.proxy, key, provider, labClass(str(s["model"])), labClass(str(ent["mainModel"])))
	state += fmt.Sprintf(" provider_kind=%s compatible=%t", kind, !provider && compatible)
	switch {
	case !labURL.MatchString(url):
		return "PROXY_INVALID", state
	case url != l.proxy:
		return "PROXY_CHANGED", state
	case !key:
		return "KEY_CHANGED", state
	case !pin && l.live && (!privateID(str(s["model"])) || !privateID(str(ent["mainModel"]))):
		return "MODEL_CHANGED", state
	case !provider && !compatible:
		return "PROVIDER_CHANGED", state
	}
	return "OK", state
}
func (l *realLab) route(stage string) {
	code, state := l.settings(false)
	fmt.Printf("CONFIG %s turn=%d private=%t guard=%s %s\n", stage, l.turn.Load(), l.selected.Load(), code, state)
}
func (l *realLab) deny(reason string) bool {
	l.blocked.Store(true)
	fmt.Printf("BLOCK turn=%d reason=%s\n", l.turn.Load(), reason)
	l.route("blocked")
	return false
}
func (l *realLab) queue(name string) int {
	b, e := os.ReadFile(filepath.Join(l.root, "data", name))
	if os.IsNotExist(e) {
		return 0
	}
	if e != nil {
		return -1
	}
	return len(bytes.FieldsFunc(b, func(r rune) bool { return r == '\n' }))
}
func (l *realLab) snapshot(phase string) map[string]int {
	q, d := l.queue("telemetry-queue.jsonl"), l.queue("telemetry-dead-letter.jsonl")
	hc := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := hc.Get(labOrigin + "/__p3/summary")
	if e == nil {
		defer res.Body.Close()
		var stats map[string]int
		if res.StatusCode == 200 && json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&stats) == nil && len(stats) == 9 {
			fmt.Printf("SAMPLE %s queue=%d dead=%d gateway=%d plugin=%d company=%d missing=%d posts=%d http=%d success=%d accepted=%d duplicate=%d\n", phase, q, d, stats["gateway"], stats["plugin"], stats["company"], stats["missing"], stats["posts"], stats["http"], stats["success"], stats["accepted"], stats["duplicate"])
			return stats
		}
	}
	fmt.Printf("SAMPLE %s CHECK UNAVAILABLE queue=%d dead=%d\n", phase, q, d)
	return nil
}
func labUsage(total, prev int) (string, string) {
	if total < 0 {
		return "NA", "NA"
	}
	if prev < 0 || total < prev {
		return fmt.Sprint(total), "NA"
	}
	return fmt.Sprint(total), fmt.Sprint(total - prev)
}
