package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopProfile(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ORA_CODEAGENT_APP_API_KEY", "exclude-test")
	for range 2 {
		env, err := desktopProfile(root)
		if err != nil {
			t.Fatal(err)
		}
		s := strings.Join(env, "\n")
		if strings.Contains(s, "exclude-test") || !strings.Contains(s, "ORA_CODEAGENT_POLICY_URL="+labOrigin) || !strings.Contains(s, "HOME="+filepath.Join(root, "home")) {
			t.Fatal("environment")
		}
	}
	name := filepath.Join(root, "home", ".cac", "settings.json")
	if err := os.WriteFile(name, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := desktopProfile(root); err == nil {
		t.Fatal("changed profile accepted")
	}
	if b, _ := os.ReadFile(name); string(b) != "{}" {
		t.Fatal("existing settings overwritten")
	}
}
