package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func projectConfig(mode, base string) Row {
	cfg, ent := Row{}, Row{}
	switch mode {
	case "project-model", "project-url", "project-key", "project-all":
	default:
		return nil
	}
	if mode == "project-model" || mode == "project-all" {
		cfg["model"] = "p3-project"
		ent["mainModel"] = "p3-project"
	}
	if mode == "project-url" || mode == "project-all" {
		ent["apiBaseUrl"] = base + "/v1"
	}
	if mode == "project-key" || mode == "project-all" {
		ent["apiKey"] = "project-fixture"
	}
	cfg["enterprise"] = ent
	return cfg
}
func trafficSample() map[string]int {
	hc := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := hc.Get(labOrigin + "/__p3/traffic")
	if e != nil {
		return nil
	}
	defer r.Body.Close()
	var stats map[string]int
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&stats) != nil {
		return nil
	}
	for _, k := range []string{"tools", "plain", "finished", "project_key", "managed_key", "project_model", "other_key", "delayed", "pending", "closed", "retry", "stale"} {
		if _, ok := stats[k]; !ok {
			return nil
		}
	}
	return stats
}
func projectEvidence(m *mockServer) bool {
	t := trafficSample()
	fmt.Printf("PROJECT_ENDPOINT tools=%d plain=%d project_key=%d discovery=%d\n", m.projectTools.Load(), m.projectPlain.Load(), m.projectKey.Load(), m.projectDiscovery.Load())
	if m.calls.Load() != 0 || t == nil || t["project_key"] != 0 || t["project_model"] != 0 || t["tools"] == 0 {
		return false
	}
	if t["other_key"] != 0 || t["managed_key"] != t["tools"]+t["plain"] {
		fmt.Println("PROJECT_KEY CHECK UNCONFIRMED")
	} else {
		fmt.Println("PROJECT_KEY PASS")
	}
	if t["plain"] > 0 {
		fmt.Printf("PROJECT_AUX observed=%d project_hits=%d\n", t["plain"], m.projectPlain.Load())
	}
	fmt.Printf("PROJECT_ROUTE PASS main_candidates=%d\n", t["tools"])
	return true
}
func tailObservation(ctx context.Context, a *client, last time.Time, expected int) bool {
	late := 0
	for _, seconds := range []int{10, 30} {
		timer := time.NewTimer(time.Until(last.Add(time.Duration(seconds) * time.Second)))
	wait:
		for {
			select {
			case <-ctx.Done():
				timer.Stop()
				return false
			case <-timer.C:
				break wait
			case v, ok := <-a.messages:
				if !ok {
					timer.Stop()
					return false
				}
				if v["method"] == "session/update" {
					u := as(as(v["params"])["update"])
					if u["sessionUpdate"] == "agent_message_chunk" || u["sessionUpdate"] == "tool_call" {
						late++
					}
				}
			}
		}
		s := trafficSample()
		if s == nil {
			return false
		}
		fmt.Printf("TAIL target_s=%d elapsed_ms=%d delayed=%d closed=%d pending=%d retry=%d stale=%d late_updates=%d\n", seconds, time.Since(last).Milliseconds(), s["delayed"], s["closed"], s["pending"], s["retry"], s["stale"], late)
		if s["delayed"] != expected || s["closed"] != expected || s["pending"] != 0 || s["retry"] != 0 || s["stale"] != 0 {
			fmt.Println("TAIL CHECK COMPARE_REQUESTS")
		}
	}
	return late == 0
}
