package main

import "strings"

// Evidence belongs to one ACP operation. Only a full current ID (not a
// catalog entry) can corroborate a matching short W3 notification.
type aliasEvidence struct {
	target, short                   string
	full, matched, collision, other bool
}

func newAlias(target, private string, prior map[string]bool) *aliasEvidence {
	if !strings.HasPrefix(target, "w3/") {
		return nil
	}
	short := strings.TrimPrefix(target, "w3/")
	if short == "" || strings.Contains(short, "/") {
		return nil
	}
	e := &aliasEvidence{target: target, short: short}
	e.consider(private)
	for id := range prior {
		e.consider(id)
	}
	return e
}
func (e *aliasEvidence) consider(id string) {
	if id != e.target && strings.HasSuffix(id, "/"+e.short) {
		e.collision = true
	}
}
func (e *aliasEvidence) normalize(raw []string, catalog map[string]bool) {
	if e == nil {
		return
	}
	for id := range catalog {
		e.consider(id)
	}
	for i, id := range raw {
		e.consider(id)
		switch id {
		case e.target:
			e.full = true
		case e.short:
			e.matched = true
			raw[i] = e.target
		default:
			if !strings.Contains(id, "/") {
				e.other = true
			}
		}
	}
}
func (e *aliasEvidence) result(r Result, key string) string {
	if e == nil {
		return ""
	}
	if e.full {
		r.fact(key+"full", 1)
	}
	if e.other {
		r.fact(key+"short_other", 1)
	}
	if !e.matched {
		return ""
	}
	r.fact(key+"short_exact", 1)
	if e.collision {
		r.fact(key+"collision", 1)
		return "SHORT_AMBIGUOUS"
	}
	if !e.full {
		return "SHORT_UNCONFIRMED"
	}
	r.fact(key+"equivalent", 1)
	r.Facts["short_matched"]++
	return ""
}
