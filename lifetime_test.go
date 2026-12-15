package main

import (
	"context"
	"os"
	"testing"
)

func TestLifetime(t *testing.T) {
	for _, tc := range []struct {
		id, style, code, key string
		n                    int64
	}{
		{"SCALE_IDLE", "tail-stuck", "CROSS_ROUND_RESIDUAL", "r10_aux", 10},
		{"SCALE_HANG", "tail-clean", "CANCEL_AND_RESUME", "resume_ok", 1},
		{"REAP_HANG", "tail-stuck", "CLEARED_AFTER_EXIT", "pre_exit_open", 1},
		{"REAP_IDLE", "tail-close", "CLEARED_AFTER_CLOSE", "closed_open", 0},
		{"REAP_IDLE", "tail-clean", "CLEARED_IN_WINDOW", "natural_open", 0},
		{"SPLIT_OK", "title", "TITLE_MATCH", "title_hits", 1},
		{"SPLIT_AUX", "aux-only", "PENDING_HTTP", "r3_aux", 3},
		{"SPLIT_MAIN", "tail-stuck", "TITLE_UNCONFIRMED", "r3_cancelled", 1},
	} {
		tc := tc
		t.Run(tc.id+tc.style, func(t *testing.T) {
			t.Setenv("TEST_PAIR", tc.style)
			c := conf()
			c.ReapSec = 0
			r := run(context.Background(), c, tc.id)
			v, ok := r.Facts[tc.key]
			if !ok || v != tc.n || r.Code != tc.code || r.Facts["trace_omitted"] != 0 {
				t.Fatal(r)
			}
		})
	}
}
func TestLongReap(t *testing.T) {
	if os.Getenv("P3_REAP_TEST") != "yes" {
		t.Skip("optional real-time test")
	}
	t.Setenv("TEST_PAIR", "tail-stuck")
	c := conf()
	c.ReapSec = 180
	r := run(context.Background(), c, "REAP_HANG")
	if r.Code != "CLEARED_AFTER_EXIT" || r.Facts["at180_aux"] != 1 || r.Facts["watch_ms"] < 179990 || r.Facts["post_exit_open"] != 0 {
		t.Fatal(r)
	}
}
