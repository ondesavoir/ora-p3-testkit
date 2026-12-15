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

func TestDesktopProbe(t *testing.T) {
	bundle := os.Getenv("TEST_ORA_BUNDLE")
	if bundle == "" {
		t.Skip("provide a trusted development bundle")
	}
	c := conf()
	c.RealConfigDir = t.TempDir()
	c.CompanyModel = "w3/hidden"
	c.AllowReal = true
	c.PluginPath = bundle
	c.TimeoutSec = 25
	t.Setenv("ORA_CODEAGENT_APP_ID", "fixture-app")
	t.Setenv("ORA_CODEAGENT_APP_API_KEY", "fixture-secret")
	t.Setenv("CODEAGENT3_CONFIG_DIR", "should-not-inherit")
	for _, id := range []string{"ORA_DEFAULT", "ORA_PROFILE", "ORA_HELLO"} {
		t.Run(id, func(t *testing.T) {
			t.Setenv("TEST_DESKTOP", id)
			t.Setenv("TEST_VERIFY", "initial")
			c.local = &localLog{start: time.Now()}
			r := run(context.Background(), c, id)
			data, _ := json.Marshal(r)
			log := c.local.text()
			t.Log(id, r.Status, r.Code, r.Facts["plugin_started"], r.Facts["w3_verified"])
			if r.Status != "PASS" || r.Facts["w3_verified"] != 1 || r.Facts["ora_hello"] != 1 {
				t.Fatal(r)
			}
			for _, s := range []string{"synthetic stderr", "secret-sid", "w3/hidden", "reply.chunk", "configOptions", "CLI.resolved", "P3_"} {
				if !strings.Contains(log, s) || strings.Contains(string(data), s) {
					t.Fatal(s)
				}
			}
			if strings.Contains(log, "fixture-secret") || strings.Contains(log, "should-not-inherit") {
				t.Fatal("launch parameters leaked")
			}
		})
	}
}
func TestLocalApi(t *testing.T) {
	c := conf()
	c.RealConfigDir = t.TempDir()
	c.CompanyModel = "w3/hidden"
	c.AllowReal = true
	t.Setenv("TEST_VERIFY", "initial-auth")
	t.Setenv("ORA_CODEAGENT_APP_ID", "fixture-app")
	t.Setenv("ORA_CODEAGENT_APP_API_KEY", "fixture-secret")
	h := api(c, "http://localhost", "key")
	request := func(id, raw, token string) *httptest.ResponseRecorder {
		q := httptest.NewRequest("POST", "http://localhost/run/"+id, nil)
		q.Header.Set("Origin", "http://localhost")
		q.Header.Set("X-P3-Key", token)
		q.Header.Set("X-Confirm", "yes")
		q.Header.Set("X-Local-Log", raw)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		return w
	}
	if request("ORA_DEFAULT", "yes", "key").Code != 403 || request("APP_W3", "yes", "wrong").Code != 403 {
		t.Fatal("missing gate")
	}
	for _, raw := range []string{"yes", "no"} {
		w := request("APP_W3", raw, "key")
		var value Row
		json.Unmarshal(w.Body.Bytes(), &value)
		if value["Code"] != "MODEL_CHANGED" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(value["Code"])
		}
		for _, s := range []string{"请重新登录 hidden", "w3/changed", "secret-sid", "LocalLog"} {
			if strings.Contains(w.Body.String(), s) != (raw == "yes") {
				t.Fatal(raw, s)
			}
		}
		if strings.Contains(w.Body.String(), "fixture-secret") {
			t.Fatal("secret")
		}
	}
}
func TestLogBound(t *testing.T) {
	l := &localLog{start: time.Now()}
	l.add("test", strings.Repeat("x", maxLocalBytes))
	if !strings.Contains(l.text(), "limit reached") {
		t.Fatal("truncation not reported")
	}
}
