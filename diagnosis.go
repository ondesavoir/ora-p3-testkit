package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func diagnosis(id string) bool {
	return id == "W3_FROM_PRIVATE" || id == "W3_CURRENT" || id == "W3_SELECT" || id == "W3_REOPEN"
}

// Only fixed labels and numeric observations reach the report.
func hint(text string) string {
	s := strings.ToLower(text)
	for _, group := range [][]string{
		{"auth", "unauthorized", "sign in", "log in", "login", "not authenticated", "expired token", "authentication", "401", "登录", "认证", "凭据"},
		{"permission", "forbidden", "permission denied", "access denied", "403", "无权", "权限", "禁止访问"},
		{"quota", "quota", "rate limit", "429", "额度", "限流", "配额"},
		{"unavailable", "model not found", "unknown model", "invalid model", "unsupported model", "model unavailable", "模型不可用", "模型不存在", "不支持的模型"},
		{"network", "timeout", "timed out", "connection refused", "network error", "超时", "网络错误"},
	} {
		for _, word := range group[1:] {
			if strings.Contains(s, word) {
				return group[0]
			}
		}
	}
	return "other"
}

type modelWatch struct {
	evidence         *aliasEvidence
	conflict         bool
	sid, target, key string
	r                Result
	state            modelState
	start            time.Time
	count            int
}

func (w *modelWatch) mark(prefix string, s modelState) {
	category := "unknown"
	switch {
	case s.conflict:
		category = "conflict"
	case s.ambiguous:
		category = "ambiguous"
	case s.id == w.target:
		category = "target"
	case strings.HasPrefix(s.id, "w3/"):
		category = "other_w3"
	case strings.HasPrefix(s.id, "config/"):
		category = "private"
	case s.id != "":
		category = "other"
	}
	w.r.fact(w.key+prefix+"_"+category, 1)
}
func (w *modelWatch) record(u Row, stage string) {
	f := map[string]int64{}
	next := inspectEvidence(u, w.state.catalog, f, w.evidence)
	if next.ambiguous || next.conflict || (next.id != "" && next.id != w.target) {
		w.conflict = true
	}
	if next.id == "" && !next.ambiguous && !next.conflict && f["model_options"] == 0 && f["via_models"] == 0 {
		return
	}
	w.count++
	if w.count <= 8 {
		key := fmt.Sprintf("%s%d", stage, w.count)
		w.mark(key, next)
		w.r.fact(w.key+key+"_ms", int(time.Since(w.start).Milliseconds()))
		if f["bare"] > 0 {
			w.r.fact(w.key+key+"_bare", 1)
		}
	}
	w.r.fact(w.key+"events", w.count)
	if next.id == "" && !next.ambiguous && !next.conflict {
		w.r.fact(w.key+"unidentified", 1)
	}
	if next.id != "" || next.ambiguous || next.conflict {
		w.state = next
	}
}
func (a *client) startWatch(sid, target, key string, s modelState, r Result) *modelWatch {
	w := &modelWatch{sid: sid, target: target, key: key, state: s, r: r, start: time.Now()}
	w.evidence = newAlias(target, a.privateID, s.catalog)
	if w.evidence != nil {
		w.evidence.consider(s.id)
	}
	a.watch = w
	w.mark("before", s)
	if len(s.catalog) > 0 {
		r.fact(key+"listed", 0)
		if s.catalog[target] {
			r.fact(key+"listed", 1)
		}
	}
	return w
}
func (a *client) track(v Row, stage string) {
	p := as(v["params"])
	if a.watch == nil || p["sessionId"] != a.watch.sid {
		return
	}
	u := as(p["update"])
	if u["sessionUpdate"] == "config_option_update" || u["sessionUpdate"] == "current_mode_update" {
		a.watch.record(u, stage)
	}
}
func (a *client) rpcReason(value any) {
	if a.watch == nil {
		return
	}
	w := a.watch
	b, _ := json.Marshal(value)
	why := hint(string(b))
	switch as(value)["code"] {
	case float64(-32601):
		why = "unsupported"
	case float64(-32602):
		why = "params"
	case float64(-32603):
		why = "internal"
	}
	w.r.fact(w.key+"rpc_"+why, 1)
}
func (a *client) settle(ctx context.Context, w *modelWatch, window time.Duration) string {
	defer func() { a.watch = nil }()
	why := a.observe(ctx, window, w.sid, w.r)
	w.mark("after", w.state)
	return why
}
func (a *client) selectTarget(ctx context.Context, sid, target, key string, s modelState, r Result) (modelState, string) {
	w := a.startWatch(sid, target, key, s, r)
	changed, why := a.call(ctx, "session/set_config_option", Row{"sessionId": sid, "configId": s.selector, "value": target}, 0)
	r.fact(key+"set_ms", int(time.Since(w.start).Milliseconds()))
	if why != "" {
		a.watch = nil
		return s, "SET_" + why
	}
	reply := inspectEvidence(changed, s.catalog, nil, w.evidence)
	w.mark("reply", reply)
	if reply.conflict || reply.ambiguous {
		a.watch = nil
		return s, "SELECT_CONFLICT"
	}
	// Require explicit confirmation from a reply or a same-session update.
	confirmed := reply.id == target || w.count > 0 && w.state.id == target && w.r.Facts[key+"unidentified"] == 0
	if reply.id != "" {
		if w.count > 0 && w.state.id != "" && w.state.id != reply.id {
			r.fact(key+"disagree", 1)
		}
		w.state = reply
	}
	prior := w.count
	if err := a.settle(ctx, w, 1500*time.Millisecond); err != "" {
		return s, err
	}
	if w.evidence != nil && w.conflict && reply.id == target {
		r.fact(key+"disagree", 1)
		return s, "SELECT_CONFLICT"
	}
	if w.evidence != nil && w.evidence.matched && (w.conflict || reply.id != "" && reply.id != target) {
		r.fact(key+"short_conflict", 1)
		return s, "SELECT_CONFLICT"
	}
	if why := w.evidence.result(r, key); why != "" {
		return s, why
	}
	if w.count > prior {
		r.fact(key+"late", 1)
		confirmed = w.state.id == target && w.r.Facts[key+"unidentified"] == 0
	} else if r.Facts[key+"disagree"] == 1 {
		return s, "SELECT_CONFLICT"
	}
	if a.tools > 0 {
		return s, "UNEXPECTED_TOOL"
	}
	if !confirmed || w.state.id != target || w.state.ambiguous || w.state.conflict {
		if reply.id == "" && (w.count == 0 || w.r.Facts[key+"unidentified"] == 1) {
			return s, "SET_NO_MODEL"
		}
		return s, "SWITCH_NOT_CONFIRMED"
	}
	return w.state, ""
}
func (a *client) initial(ctx context.Context, sid string, c Config, s modelState, r Result) (modelState, string) {
	w := a.startWatch(sid, c.CompanyModel, "new_", s, r)
	if w.evidence != nil && s.id == c.CompanyModel {
		w.evidence.full = true
	}
	why := a.settle(ctx, w, time.Second)
	if reason := w.evidence.result(r, "new_"); reason != "" {
		return s, reason
	}
	if c.CompanyModel == w.state.id {
		r.fact("initial_w3", 1)
	} else {
		r.fact("initial_w3", 0)
	}
	return w.state, why
}
