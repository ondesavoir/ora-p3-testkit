package main

import (
	"context"
	"strings"
	"time"
)

const localID = "config/p3-local"
const projectID = "config/p3-project"

type modelState struct {
	id, selector        string
	catalog             map[string]bool
	conflict, ambiguous bool
}

func current(r Row) string { return inspect(r, nil, nil).id }

func inspect(r Row, prior map[string]bool, facts map[string]int64) modelState {
	return inspectEvidence(r, prior, facts, nil)
}
func inspectEvidence(r Row, prior map[string]bool, facts map[string]int64, evidence *aliasEvidence) modelState {
	s := modelState{selector: "model", catalog: map[string]bool{}}
	if facts == nil {
		facts = map[string]int64{}
	}
	put := func(x string) {
		if x != "" {
			s.catalog[x] = true
		}
	}
	var walk func(any, int)
	walk = func(v any, depth int) {
		if depth > 6 {
			return
		}
		items, _ := v.([]any)
		for _, entry := range items {
			e := as(entry)
			put(str(e["value"]))
			walk(e["options"], depth+1)
		}
	}
	opts, _ := r["configOptions"].([]any)
	facts["option_count"] = int64(len(opts))
	var raw []string
	for _, o := range opts {
		v := as(o)
		if v["id"] != "model" && v["category"] != "model" {
			continue
		}
		facts["model_options"]++
		if name := str(v["id"]); name != "" {
			s.selector = name
		}
		walk(v["options"], 0)
		if x := str(v["currentValue"]); x != "" {
			raw = append(raw, x)
			facts["via_option"] = 1
		}
	}
	m := as(r["models"])
	available, _ := m["availableModels"].([]any)
	for _, a := range available {
		put(str(as(a)["modelId"]))
	}
	if x := str(m["currentModelId"]); x != "" {
		raw = append(raw, x)
		facts["via_models"] = 1
	}
	if len(s.catalog) == 0 && len(prior) > 0 {
		s.catalog = prior
	}
	facts["catalog"] = int64(len(s.catalog))
	if s.catalog[localID] {
		facts["local_listed"] = 1
	}
	if evidence != nil {
		for _, id := range raw {
			if !strings.Contains(id, "/") {
				facts["bare"] = 1
			}
		}
		evidence.normalize(raw, s.catalog)
	}
	for _, x := range raw {
		if !strings.Contains(x, "/") {
			facts["bare"] = 1
			if !s.catalog[x] {
				match := ""
				for k := range s.catalog {
					if strings.HasSuffix(k, "/"+x) {
						if match != "" {
							s.ambiguous = true
							break
						}
						match = k
					}
				}
				if match != "" && !s.ambiguous {
					x = match
					facts["resolved"] = 1
				}
			}
		}
		if s.id != "" && s.id != x {
			s.conflict = true
		}
		s.id = x
	}
	if s.conflict || s.ambiguous {
		s.id = ""
	}
	switch {
	case s.conflict:
		facts["conflict"] = 1
	case s.ambiguous:
		facts["ambiguous"] = 1
	case s.id == "":
		facts["missing"] = 1
	case s.id == localID:
		facts["local"] = 1
	case s.id == projectID:
		facts["project"] = 1
	case strings.HasPrefix(s.id, "config/"):
		facts["other_config"] = 1
	case strings.HasPrefix(s.id, "w3/"):
		facts["company"] = 1
	default:
		facts["other"] = 1
	}
	return s
}

// Keep replies and updates separate. Never export selector names, current IDs or catalog entries.
func (c *client) capture(v Row) {
	p := as(v["params"])
	u := as(p["update"])
	if c.probeSID != "" && p["sessionId"] == c.probeSID && u["sessionUpdate"] == "session_info_update" && str(u["title"]) == titleProbe {
		c.titleHits++
	}
	if u["sessionUpdate"] == "config_option_update" && str(p["sessionId"]) != "" {
		c.update = u
		c.updateSID = str(p["sessionId"])
	}
}
func (c *client) state(reply Row, sid string, prior map[string]bool, facts map[string]int64) modelState {
	s := inspectEvidence(reply, prior, facts, c.startEvidence)
	if c.updateSID != sid || c.update == nil {
		return s
	}
	f := map[string]int64{}
	u := inspectEvidence(c.update, s.catalog, f, c.startEvidence)
	facts["update"] = 1
	if u.conflict || u.ambiguous || (u.id != "" && s.id != "" && u.id != s.id) {
		s.conflict = true
		s.id = ""
		facts["conflict"] = 1
	} else if u.id != "" && s.id == "" && !s.conflict && !s.ambiguous {
		s = u
		for k, v := range f {
			facts["update_"+k] = v
		}
	}
	return s
}
func (c *client) local(ctx context.Context, sid string, s modelState, r Result) (modelState, Result) {
	reject := func(reason string) (modelState, Result) { s.id = ""; r.Code = reason; r.Status = "FAIL"; return s, r }
	if s.conflict {
		return reject("MODEL_CONFLICT")
	}
	if s.ambiguous {
		return reject("MODEL_AMBIGUOUS")
	}
	if s.id == localID {
		return s, r
	}
	if len(s.catalog) > 0 && !s.catalog[localID] {
		return reject("LOCAL_NOT_LISTED")
	}
	if s.id != "" && s.id != "p3-local" && !s.catalog[localID] {
		return reject("LOCAL_UNVERIFIED")
	}
	r.fact("select", 1)
	t := time.Now()
	reply, err := c.call(ctx, "session/set_config_option", Row{"sessionId": sid, "configId": s.selector, "value": localID}, 0)
	r.fact("select_ms", int(time.Since(t).Milliseconds()))
	if err != "" {
		return reject("LOCAL_SELECT_" + err)
	}
	f := map[string]int64{}
	s = c.state(reply, sid, s.catalog, f)
	for k, v := range f {
		r.Facts["after_"+k] = v
	}
	if s.id != localID {
		return reject("LOCAL_SELECT_UNCONFIRMED")
	}
	return s, r
}
