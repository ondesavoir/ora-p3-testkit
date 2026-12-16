package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabDiagnosticCodes(t *testing.T) {
	l := realLab{managed: t.TempDir()}
	const proxy = "http://127.0.0.1:4321/v1"
	for i, x := range []struct{ key, url, provider, want string }{
		{"12345678-abcd-4def-8abc-123456789abc", proxy, "config", "OK"},
		{"sample-secret", proxy, "config", "KEY_CHANGED"},
		{"12345678-abcd-4def-8abc-123456789abc", proxy, "other", "PROVIDER_CHANGED"},
		{"12345678-abcd-4def-8abc-123456789abc", proxy + "/", "config", "PROXY_CHANGED"},
		{"12345678-abcd-4def-8abc-123456789abc", "https://example.invalid", "config", "PROXY_INVALID"},
	} {
		if !writeConfig(l.managed, Row{"enterprise": Row{"apiKey": x.key, "apiBaseUrl": x.url}, "provider": x.provider}) {
			t.Fatal("write")
		}
		code, info := l.settings(i == 0)
		if code != x.want || strings.Contains(info, x.key) || strings.Contains(info, x.url) || l.proxy != proxy {
			t.Fatal(i, code)
		}
	}
	if os.WriteFile(filepath.Join(l.managed, "settings.json"), []byte("{"), 0600) != nil {
		t.Fatal("malformed fixture")
	}
	if code, _ := l.settings(false); code != "JSON" {
		t.Fatal(code)
	}
	for _, x := range []struct {
		v, p         int
		total, delta string
	}{{-1, 17, "NA", "NA"}, {17, -1, "17", "NA"}, {34, 17, "34", "17"}, {0, 17, "0", "NA"}} {
		if a, b := labUsage(x.v, x.p); a != x.total || b != x.delta {
			t.Fatal(a, b)
		}
	}
}
