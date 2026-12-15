package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func desktopProbe(id string) bool {
	return id == "ORA_HELLO" || id == "ORA_PROFILE" || id == "ORA_DEFAULT"
}
func (c Config) hostVersion() string {
	if c.DesktopVersion != "" {
		return c.DesktopVersion
	}
	return "0.0.0"
}
func initializeParams(c Config, id string) Row {
	p := Row{"protocolVersion": 1, "clientCapabilities": Row{}}
	if desktopProbe(id) {
		p["clientCapabilities"] = Row{"session": Row{"configOptions": Row{}}}
		p["clientInfo"] = Row{"name": "ora", "version": c.hostVersion()}
	}
	return p
}

// A single authenticated /run response owns this log. Never serialize it as
// part of Result or persist it in configuration, files or browser storage.
const maxLocalBytes = 4 << 20

type localLog struct {
	mu    sync.Mutex
	start time.Time
	lines strings.Builder
	cut   bool
}

func (l *localLog) add(kind string, data any) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cut {
		return
	}
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	if l.lines.Len()+len(b)+len(kind)+40 > maxLocalBytes {
		l.cut = true
		l.lines.WriteString("[log limit reached]\n")
		return
	}
	fmt.Fprintf(&l.lines, "%dms %s %s\n", time.Since(l.start).Milliseconds(), kind, b)
}
func (l *localLog) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lines.String()
}

type logStream struct {
	log  *localLog
	name string
}

func (w logStream) Write(b []byte) (int, error) { w.log.add(w.name, string(b)); return len(b), nil }
func (l *localLog) process(kind string, cmd *exec.Cmd) {
	if l == nil {
		return
	}
	// Never include argv, plugin spawn frames or the inherited environment.
	l.add(kind, Row{"executable": cmd.Path, "cwd": cmd.Dir})
	cmd.Stderr = logStream{l, kind + ".stderr"}
	cmd.WaitDelay = 2 * time.Second
}
func (l *localLog) received(msg Row) {
	if l == nil {
		return
	}
	l.add("ACP.in", msg)
	if msg["method"] == "session/update" {
		u := as(as(msg["params"])["update"])
		if u["sessionUpdate"] == "agent_message_chunk" {
			if text, ok := as(u["content"])["text"].(string); ok {
				l.add("reply.chunk", text)
			}
		}
		l.model(u)
	}
	l.model(as(msg["result"]))
}
func (l *localLog) model(v Row) {
	if l == nil {
		return
	}
	if m := as(v["models"]); m != nil {
		l.add("models", m)
	}
	opts, _ := v["configOptions"].([]any)
	for _, o := range opts {
		option := as(o)
		if option["id"] == "model" || option["category"] == "model" {
			l.add("modelOption", option)
		}
	}
}
