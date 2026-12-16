package main

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectVariants(t *testing.T) {
	for _, x := range []struct {
		id              string
		model, url, key bool
	}{
		{"project-model", true, false, false}, {"project-url", false, true, false}, {"project-key", false, false, true}, {"project-all", true, true, true},
	} {
		want := Row{}
		ent := Row{}
		if x.model {
			ent["mainModel"] = "p3-project"
			want["model"] = "p3-project"
		}
		if x.url {
			ent["apiBaseUrl"] = "http://127.0.0.1:42/v1"
		}
		if x.key {
			ent["apiKey"] = "project-fixture"
		}
		want["enterprise"] = ent
		if !reflect.DeepEqual(want, projectConfig(x.id, "http://127.0.0.1:42")) {
			t.Fatal(x.id)
		}
	}
	if projectConfig("project-other", "") != nil {
		t.Fatal("unexpected mode")
	}
}
func TestMissingProviderOnly(t *testing.T) {
	l := &realLab{live: true, managed: t.TempDir()}
	ent := Row{"apiBaseUrl": "http://127.0.0.1:1234/v1", "mainModel": "private-managed", "apiKey": "12345678-abcd-4def-8abc-123456789abc"}
	s := Row{"provider": "config", "enterprise": ent, "model": "private-managed"}
	check := func(pin bool, want string) {
		t.Helper()
		if !writeConfig(l.managed, s) {
			t.Fatal("write")
		}
		if code, _ := l.settings(pin); code != want {
			t.Fatal(code, want)
		}
	}
	check(true, "OK")
	delete(s, "provider")
	l.selected.Store(true)
	check(false, "PROVIDER_CHANGED")
	l.missingOnly.Store(true)
	check(false, "OK")
	for _, k := range []any{nil, "", "openai", "w3"} {
		s["provider"] = k
		check(false, "PROVIDER_CHANGED")
	}
	delete(s, "provider")
	ent["apiKey"] = "project-fixture"
	check(false, "KEY_CHANGED")
	ent["apiKey"] = "12345678-abcd-4def-8abc-123456789abc"
	ent["mainModel"] = "p3-project"
	check(false, "MODEL_CHANGED")
	ent["mainModel"] = labModel
	ent["apiBaseUrl"] = "http://127.0.0.1:1235/v1"
	check(false, "PROXY_CHANGED")
	if os.Remove(filepath.Join(l.managed, "settings.json")) != nil {
		t.Fatal("cleanup")
	}
}
func TestProjectCounters(t *testing.T) {
	s := newMock("PROJECT")
	defer s.close()
	for _, body := range []string{`{"tools":[]}`, `{"tools":[{}]}`} {
		req, _ := http.NewRequest("POST", s.url+"/v1/chat/completions", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer project-fixture")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
	}
	if s.projectPlain.Load() != 1 || s.projectTools.Load() != 1 || s.projectKey.Load() != 2 || s.calls.Load() != 2 {
		t.Fatal("counters")
	}
}
