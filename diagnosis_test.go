package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestDiagnosis(t *testing.T) {
	for _, tc := range []struct{ id, mode, code, key string }{
		{"W3_CURRENT", "initial", "REPLY_VERIFIED", "r1_match"},
		{"W3_CURRENT", "initial-auth", "MODEL_CHANGED", "r1_hint_auth"},
		{"W3_CURRENT", "normal", "CURRENT_NOT_TARGET", "new_before_private"},
		{"W3_FROM_PRIVATE", "initial", "SELECTION_CONFIRMED", "private_confirmed"},
		{"W3_SELECT", "late", "SELECTION_CONFIRMED", "set_late"},
		{"W3_SELECT", "silent-set", "SET_NO_MODEL", "set_reply_unknown"},
		{"W3_SELECT", "other-session", "SET_NO_MODEL", "set_reply_unknown"},
		{"W3_SELECT", "rpc", "SET_RPC_ERROR", "set_rpc_params"},
		{"W3_REOPEN", "initial", "STARTED_ON_W3", "initial_w3"},
		{"W3_REOPEN", "normal", "STARTED_ELSEWHERE", "new_after_private"},
	} {
		t.Run(tc.id+tc.mode, func(t *testing.T) {
			t.Setenv("TEST_VERIFY", tc.mode)
			c := conf()
			c.AllowReal = true
			c.RealConfigDir = t.TempDir()
			c.CompanyModel = "w3/hidden"
			c.PrivateModel = "config/hidden"
			r := run(context.Background(), c, tc.id)
			data, _ := json.Marshal(r)
			if r.Code != tc.code || r.Facts[tc.key] != 1 || strings.Contains(string(data), "hidden") || strings.Contains(string(data), "secret-sid") || strings.Contains(string(data), "重新登录") {
				t.Fatal(r)
			}
			if tc.id != "W3_CURRENT" && r.Facts["verified"] > 0 {
				t.Fatal(r)
			}
		})
	}
}
func TestReplyHints(t *testing.T) {
	for s, k := range map[string]string{"请登录": "auth", "Access denied": "permission", "额度不足": "quota", "unknown model": "unavailable", "network error": "network", "hello": "other"} {
		if hint(s) != k {
			t.Fatal(k)
		}
	}
}
