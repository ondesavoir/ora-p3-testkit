package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabIsolation(t *testing.T) {
	root := t.TempDir()
	l := realLab{root: root, managed: filepath.Join(root, "managed")}
	if os.Mkdir(l.managed, 0700) != nil {
		t.Fatal("mkdir")
	}
	t.Setenv("ORA_CODEAGENT_APP_API_KEY", "do-not-copy")
	t.Setenv("CODEAGENT3_CONFIG_DIR", "do-not-copy")
	env := strings.Join(l.environment(), "\n")
	if strings.Contains(env, "do-not-copy") || !strings.Contains(env, "CODEAGENT3_CONFIG_DIR="+l.managed) {
		t.Fatal("profile")
	}
	set := func(url string) {
		if !writeConfig(l.managed, Row{"provider": "config", "enterprise": Row{"apiKey": "12345678-abcd-4def-8abc-123456789abc", "apiBaseUrl": url}}) {
			t.Fatal("write")
		}
	}
	set("http://127.0.0.1:4321/v1")
	if l.guard(Row{"CODEAGENT3_CONFIG_DIR": root}) || !l.guard(Row{"CODEAGENT3_CONFIG_DIR": l.managed}) {
		t.Fatal("directory guard")
	}
	permit := func(m string, p Row) bool { b, _ := json.Marshal(Row{"method": m, "params": p}); return l.permit(b) }
	if permit("session/prompt", nil) || permit("session/set_model", Row{"modelId": "w3/example"}) || permit("session/set_config_option", Row{"configId": "model", "value": "config/p3-project"}) {
		t.Fatal("wrong model")
	}
	l.observe(Row{"result": Row{"models": Row{"currentModelId": labModel}}})
	if !permit("session/prompt", nil) {
		t.Fatal("valid model")
	}
	l.observe(Row{"result": Row{"models": Row{"currentModelId": "w3/example"}, "configOptions": []any{Row{"id": "model", "currentValue": labModel}}}})
	if permit("session/prompt", nil) {
		t.Fatal("conflict")
	}
	l.observe(Row{"method": "session/update", "params": Row{"update": Row{"configOptions": []any{Row{"id": "model", "currentValue": "config/p3-project"}}}}})
	if !l.project.Load() || permit("session/prompt", nil) {
		t.Fatal("override")
	}
	l.selected.Store(true)
	set("http://127.0.0.1:4322/v1")
	if permit("session/prompt", nil) {
		t.Fatal("proxy drift")
	}
	set("https://example.invalid/v1")
	l.proxy = ""
	if permit("session/prompt", nil) {
		t.Fatal("remote")
	}
}
func TestLabDisabled(t *testing.T) {
	if runRealLab(Config{}, "real") || runRealLab(Config{AllowReal: true}, "unknown") {
		t.Fatal("opt in")
	}
}
