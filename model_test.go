package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func selection(raw string, ids ...string) Row {
	var choices []any
	for _, id := range ids {
		choices = append(choices, Row{"value": id})
	}
	return Row{"configOptions": []any{Row{"id": "model", "currentValue": raw, "options": []any{Row{"group": "test", "options": choices}}}}}
}
func TestModelEvidence(t *testing.T) {
	const local = "config/p3-local"
	r := selection("p3-local", local)
	if current(r) != local {
		t.Errorf("unique suffix was not resolved")
	}
	r = selection("", local)
	r["models"] = Row{"currentModelId": local}
	if current(r) != local {
		t.Errorf("empty option shadowed models.currentModelId")
	}
	r = selection(local, local)
	r["models"] = Row{"currentModelId": "w3/another"}
	if current(r) == local {
		t.Errorf("conflicting current ids were accepted")
	}
	r = selection("p3-local", local, "w3/p3-local")
	if current(r) == local {
		t.Errorf("ambiguous ID was accepted")
	}
	if current(selection("p3-local")) == local {
		t.Errorf("unlisted suffix was guessed")
	}
}
func TestProbePrivacy(t *testing.T) {
	t.Setenv("TEST_MODEL", "unknown")
	r := run(context.Background(), conf(), "MOCK")
	b, _ := json.Marshal(r)
	if strings.Contains(string(b), "do-not-export") || r.Status != "FAIL" || r.Facts["requests"] != 0 || r.Facts["option_count"] != 1 {
		t.Fatal(r)
	}
}

func TestSelectionBeforeSending(t *testing.T) {
	for _, style := range []string{"bare", "other", "silent"} {
		t.Setenv("TEST_MODEL", style)
		r := run(context.Background(), conf(), "MOCK")
		if style == "silent" {
			if r.Code != "LOCAL_SELECT_UNCONFIRMED" || r.Facts["requests"] != 0 {
				t.Fatal(style, r)
			}
		} else if r.Status != "PASS" || r.Facts["requests"] != 1 {
			t.Fatal(style, r)
		}
		if style == "other" && r.Facts["select"] != 1 {
			t.Fatal(r)
		}
		b, _ := json.Marshal(r)
		if strings.Contains(string(b), "do-not-export") {
			t.Fatal("private field included")
		}
	}
}
func TestSessionScopedUpdate(t *testing.T) {
	c := client{}
	c.capture(Row{"params": Row{"sessionId": "A", "update": Row{"sessionUpdate": "config_option_update", "configOptions": selection("p3-local", localID)["configOptions"]}}})
	if c.state(Row{}, "A", nil, map[string]int64{}).id != localID {
		t.Fatal("applicable update ignored")
	}
	if c.state(Row{}, "B", nil, map[string]int64{}).id != "" {
		t.Fatal("cross-session update used")
	}
	if !c.state(selection("w3/other"), "A", nil, map[string]int64{}).conflict {
		t.Fatal("contradiction missed")
	}
}
