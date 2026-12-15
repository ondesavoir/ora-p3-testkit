package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestW3Aliases(t *testing.T) {
	for _, tc := range []struct {
		id, mode, code string
		verified       int64
	}{
		{"W3_ONLY", "alias", "REPLY_VERIFIED", 3},
		{"SWITCH_VERIFY", "alias-flat", "TOTAL_UNCHANGED", 3},
		{"W3_FIRST", "alias", "REPLY_VERIFIED", 3},
		{"W3_ONLY", "alias-wrong", "SELECT_CONFLICT", 0},
		{"W3_ONLY", "alias-only", "SHORT_UNCONFIRMED", 0},
		{"W3_ONLY", "alias-other", "SELECT_CONFLICT", 0},
		{"W3_ONLY", "alias-drift", "MODEL_CHANGED", 0},
		{"W3_ONLY", "alias-collision", "SHORT_AMBIGUOUS", 0},
	} {
		t.Run(tc.mode+tc.id, func(t *testing.T) {
			t.Setenv("TEST_VERIFY", tc.mode)
			c := conf()
			c.TimeoutSec = 25
			c.PrivateModel = "config/private"
			c.CompanyModel = "w3/hidden"
			if tc.mode == "alias-collision" {
				c.PrivateModel = "config/hidden"
			}
			c.AllowReal = true
			c.RealConfigDir = t.TempDir()
			r := run(context.Background(), c, tc.id)
			b, _ := json.Marshal(r)
			if r.Code != tc.code || r.Facts["verified"] != tc.verified || strings.Contains(string(b), "hidden") || strings.Contains(string(b), "secret-sid") {
				t.Fatal(r)
			}
			if tc.mode == "alias-flat" && (r.Facts["w3_unchanged"] != 1 || r.Facts["r2_input_delta"] != 0 || r.Facts["r2_output_delta"] != 0 || r.Facts["r2_match"] != 1) {
				t.Fatal(r)
			}
			if tc.verified > 0 && r.Facts["short_matched"] < 1 {
				t.Fatal(r)
			}
			if tc.verified == 0 && tc.mode != "alias-drift" && r.Facts["r1_selected"] != 0 {
				t.Fatal(r)
			}
		})
	}
}
