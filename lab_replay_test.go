package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProviderGuard(t *testing.T) {
	l := &realLab{live: true, managed: t.TempDir()}
	ent := Row{"apiBaseUrl": "http://127.0.0.1:4312/v1", "apiKey": "12345678-abcd-4def-8abc-123456789abc", "mainModel": "private-managed"}
	cfg := Row{"provider": "config", "enterprise": ent, "model": "private-managed"}
	check := func(pin bool, want string) {
		t.Helper()
		if !writeConfig(l.managed, cfg) {
			t.Fatal("write")
		}
		if got, info := l.settings(pin); got != want || strings.Contains(info, "secret") {
			t.Fatal(got, want, info)
		}
	}
	check(true, "OK")
	delete(cfg, "provider")
	check(false, "PROVIDER_CHANGED")
	l.compat.Store(true)
	check(false, "PROVIDER_CHANGED")
	l.selected.Store(true)
	check(false, "OK")
	for _, p := range []any{nil, "", " CONFIG ", "openai"} {
		cfg["provider"] = p
		check(false, "OK")
	}
	for _, p := range []any{"w3", "secret", 4, Row{}} {
		cfg["provider"] = p
		check(false, "PROVIDER_CHANGED")
	}
	delete(cfg, "provider")
	cfg["model"] = "w3/other"
	check(false, "MODEL_CHANGED")
	cfg["model"] = labModel
	ent["apiKey"] = "secret"
	check(false, "KEY_CHANGED")
	ent["apiKey"] = "12345678-abcd-4def-8abc-123456789abc"
	ent["mainModel"] = "other"
	check(false, "MODEL_CHANGED")
	ent["mainModel"] = labModel
	ent["apiBaseUrl"] = "http://127.0.0.1:4313/v1"
	check(false, "PROXY_CHANGED")
}
func TestOnlyPersistedUsage(t *testing.T) {
	l := realLab{root: t.TempDir()}
	d := filepath.Join(l.root, "data")
	if os.Mkdir(d, 0700) != nil {
		t.Fatal("mkdir")
	}
	p := filepath.Join(d, "telemetry-queue.jsonl")
	one := `{"kind":"usage","payload":{"idempotency_key":"sample"}}` + "\n"
	event := `{"kind":"event","payload":{}}` + "\n"
	for _, tc := range []struct {
		raw string
		n   int
	}{{event, 0}, {event + one, 1}, {one + one, 2}, {one + "{", -1}} {
		if os.WriteFile(p, []byte(tc.raw), 0600) != nil {
			t.Fatal("write")
		}
		if key, n := l.pendingUsage(); n != tc.n || n == 1 && len(key) != 64 {
			t.Fatal(n)
		}
	}
}
