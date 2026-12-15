package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostGuards(t *testing.T) {
	c := conf()
	for _, id := range []string{"APP_W3", "PLUGIN_W3", "PLUGIN_INIT"} {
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
	c.AllowReal = true
	c.RealConfigDir = t.TempDir()
	c.CompanyModel = "w3/hidden"
	t.Setenv("ORA_CODEAGENT_APP_ID", "")
	t.Setenv("ORA_CODEAGENT_APP_API_KEY", "")
	if run(context.Background(), c, "APP_W3").Code != "APP_PAIR_REQUIRED" {
		t.Fatal("missing")
	}
	if run(context.Background(), c, "PLUGIN_INIT").Code != "PLUGIN_PATH" {
		t.Fatal("path")
	}
	t.Setenv("ORA_CODEAGENT_APP_ID", "sample")
	if run(context.Background(), c, "PLUGIN_W3").Code != "PARTIAL_APP_PAIR" {
		t.Fatal("partial")
	}
	h := &pluginHost{}
	if _, why := h.spawn(Row{"command": "other"}); why != "PLUGIN_COMMAND" {
		t.Fatal(why)
	}
	if _, why := h.spawn(Row{"command": "codeagent", "args": []any{"acp"}}); why != "PLUGIN_HANDSHAKE" {
		t.Fatal(why)
	}
}
func TestHostPair(t *testing.T) {
	c := conf()
	c.AllowReal = true
	c.RealConfigDir = t.TempDir()
	c.CompanyModel = "w3/hidden"
	c.TimeoutSec = 25
	t.Setenv("TEST_VERIFY", "initial")
	t.Setenv("ORA_CODEAGENT_APP_ID", "fixture-app")
	t.Setenv("ORA_CODEAGENT_APP_API_KEY", "fixture-secret")
	runCase := func(id string) {
		r := run(context.Background(), c, id)
		t.Log(r)
		data, _ := json.Marshal(r)
		if r.Status != "PASS" || r.Facts["app_args"] != 1 || strings.Contains(string(data), "fixture-") || strings.Contains(string(data), "hidden") {
			t.Fatal(id)
		}
		if pluginRun(id) && r.Facts["plugin_started"] != 1 {
			t.Fatal(id)
		}
		if id != "PLUGIN_INIT" && r.Facts["w3_verified"] != 1 {
			t.Fatal(id)
		}
	}
	runCase("APP_W3")
	if bundle := os.Getenv("TEST_ORA_BUNDLE"); bundle != "" {
		c.PluginPath = bundle
		runCase("PLUGIN_INIT")
		data, err := os.ReadFile(bundle)
		if err != nil {
			t.Fatal(err)
		}
		c.PluginPath = filepath.Join(t.TempDir(), "sample.orax")
		f, err := os.Create(c.PluginPath)
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		w, _ := z.Create("main.js")
		w.Write(data)
		z.Close()
		f.Close()
		runCase("PLUGIN_W3")
		t.Setenv("TEST_VERIFY", "initial-auth")
		r := run(context.Background(), c, "PLUGIN_W3")
		if r.Code != "MODEL_CHANGED" || r.Facts["r1_hint_auth"] != 1 {
			t.Fatal(r)
		}
	}
}
