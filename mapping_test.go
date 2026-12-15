package main

import (
	"encoding/json"
	"testing"
)

func TestStartupAliases(t *testing.T) {
	for _, tc := range []struct{ name, short, full, candidate, want string }{
		{"exact", "alpha", "w3/alpha", "config/beta", ""},
		{"another-provider", "alpha", "w3/alpha", "config/alpha", "SHORT_AMBIGUOUS"},
		{"case-sensitive", "Alpha", "w3/alpha", "config/beta", "CONFLICT"},
		{"catalog-only", "alpha", "", "w3/alpha", "SHORT_UNCONFIRMED"},
		{"distinct", "other", "w3/alpha", "config/beta", "CONFLICT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, _ := json.Marshal(Row{"configOptions": options(tc.short), "models": Row{"currentModelId": tc.full, "availableModels": []Row{{"modelId": tc.candidate}}}})
			var raw Row
			json.Unmarshal(data, &raw)
			e := newAlias("w3/alpha", "config/beta", nil)
			s := inspectEvidence(raw, nil, nil, e)
			r := pass("test")
			got := e.result(r, "session_")
			if s.conflict {
				got = "CONFLICT"
			}
			if got != tc.want || got == "" && (s.id != "w3/alpha" || r.Facts["short_matched"] != 1) {
				t.Fatal(got, r)
			}
		})
	}
}
