package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type client struct {
	cancelSent         time.Time
	logLocal           *localLog
	permissionRequests int
	privateID          string
	startEvidence      *aliasEvidence
	watch              *modelWatch
	probe              *replyProbe
	probeSID           string
	titleHits          int
	trace              *timeline
	update             Row
	updateSID          string
	in                 io.Writer
	messages           chan Row
	seq                int
	tools              int
	chunks             int
}

func as(v any) Row     { r, _ := v.(Row); return r }
func str(v any) string { s, _ := v.(string); return s }
func (c *client) read(out io.Reader) {
	defer close(c.messages)
	scan := bufio.NewScanner(out)
	scan.Buffer(make([]byte, 65536), 4<<20)
	for scan.Scan() {
		var v Row
		if json.Unmarshal(scan.Bytes(), &v) == nil && v != nil {
			select {
			case c.messages <- v:
			case <-time.After(2 * time.Second):
				return
			}
		}
	}
}
func (c *client) call(ctx context.Context, method string, p Row, after time.Duration) (Row, string) {
	c.update = nil
	c.updateSID = ""
	c.seq++
	id := c.seq
	enc := json.NewEncoder(c.in)
	c.logLocal.add("ACP.out", Row{"id": id, "method": method, "params": p})
	if enc.Encode(Row{"jsonrpc": "2.0", "id": id, "method": method, "params": p}) != nil {
		return nil, "PIPE"
	}
	var timer <-chan time.Time
	if after > 0 {
		timer = time.After(after)
	}
	cancelled := false
	for {
		select {
		case <-ctx.Done():
			return nil, "TIMEOUT"
		case <-timer:
			timer = nil
			cancelled = true
			c.cancelSent = time.Now()
			if c.trace != nil {
				c.trace.markCancel()
			}
			if enc.Encode(Row{"jsonrpc": "2.0", "method": "session/cancel", "params": Row{"sessionId": p["sessionId"]}}) != nil {
				return nil, "CANCEL_PIPE"
			}
		case v, ok := <-c.messages:
			if !ok {
				return nil, "CLI_EXIT"
			}
			c.logLocal.received(v)
			if v["method"] != nil {
				if v["method"] == "session/update" {
					c.capture(v)
					c.track(v, "during")
					if c.probe != nil {
						c.probe.capture(as(v["params"]))
					}
					switch as(as(v["params"])["update"])["sessionUpdate"] {
					case "tool_call":
						c.tools++
					case "agent_message_chunk":
						c.chunks++
					}
				}
				if v["id"] != nil {
					reply := Row{"jsonrpc": "2.0", "id": v["id"], "error": Row{"code": -32601, "message": "unsupported by test host"}}
					if v["method"] == "session/request_permission" {
						c.permissionRequests++
						delete(reply, "error")
						reply["result"] = Row{"outcome": Row{"outcome": "cancelled"}}
					}
					enc.Encode(reply)
				}
				continue
			}
			if fmt.Sprint(v["id"]) != fmt.Sprint(id) {
				continue
			}
			if v["error"] != nil {
				c.rpcReason(v["error"])
				return nil, "RPC_ERROR"
			}
			r := as(v["result"])
			if r == nil {
				return nil, "BAD_RESULT"
			}
			if cancelled && r["stopReason"] == "cancelled" && c.trace != nil {
				c.trace.markAck()
			}
			if after > 0 && !cancelled {
				return r, "EARLY_REPLY"
			}
			return r, ""
		}
	}
}
func options(m string) []Row {
	return []Row{{"id": "model", "category": "model", "name": "Model", "type": "select", "currentValue": m, "options": []Row{{"name": "Test", "value": m}}}}
}
func number(r Row, names ...string) int {
	for _, k := range names {
		if v, ok := r[k].(float64); ok && v >= 0 && v <= 1e12 && float64(int(v)) == v {
			return int(v)
		}
	}
	return -1
}
func usage(r Result, u Row, i int) int {
	sum := 0
	found := false
	for _, keys := range [][]string{{"input", "inputTokens", "input_tokens"}, {"output", "outputTokens", "output_tokens"}, {"read", "cachedReadTokens", "cached_read_tokens", "cacheReadInputTokens"}, {"write", "cachedWriteTokens", "cached_write_tokens", "cacheCreationInputTokens"}, {"reason", "reasoningTokens", "reasoning_tokens", "thoughtTokens"}} {
		v := number(u, keys[1:]...)
		if v >= 0 {
			found = true
			r.fact(fmt.Sprintf("%s%d", keys[0], i), v)
			if keys[0] != "reason" {
				sum += v
			}
		}
	}
	total := number(u, "totalTokens", "total_tokens", "total")
	if total < 0 && found {
		total = sum
	}
	if total >= 0 {
		r.fact(fmt.Sprintf("t%d", i), total)
	}
	return total
}

var safeArg = regexp.MustCompile("^[A-Za-z0-9_./:=+@,-]+$")

func launch(ctx context.Context, c Config, id, dir string) (*exec.Cmd, string) {
	if id == "SELF" {
		exe, _ := os.Executable()
		return exec.CommandContext(ctx, exe, "--fixture-cli"), ""
	}
	if id == "APP_W3" {
		app, key := appPair()
		if app == "" || key == "" {
			return nil, "APP_PAIR_REQUIRED"
		}
		path, e := cliPath(c)
		if e != nil {
			return nil, "CLI_NOT_FOUND"
		}
		c.local.add("CLI.resolved", path)
		return commandWithArgs(ctx, path, []string{"acp", "--appId", app, "--apiKey", key})
	}
	path, e := exec.LookPath(c.CLI)
	if e != nil {
		return nil, "CLI_NOT_FOUND"
	}
	path, _ = filepath.Abs(path)
	args := append([]string{}, c.CLIArgs...)
	if id == "USERONLY" {
		args = append(args, "--setting-sources", "user")
	}
	for _, pair := range [][2]string{{"--appId", "ORA_CODEAGENT_APP_ID"}, {"--apiKey", "ORA_CODEAGENT_APP_API_KEY"}} {
		if v := os.Getenv(pair[1]); v != "" {
			args = append(args, pair[0], v)
		}
	}
	c.local.add("CLI.resolved", path)
	return commandWithArgs(ctx, path, args)
}
func commandWithArgs(ctx context.Context, path string, args []string) (*exec.Cmd, string) {
	if runtime.GOOS == "windows" && (strings.EqualFold(filepath.Ext(path), ".bat") || strings.EqualFold(filepath.Ext(path), ".cmd")) {
		if strings.ContainsAny(path, "%!&|^<>\r\n") {
			return nil, "WRAPPER_PATH"
		}
		for _, arg := range args {
			if !safeArg.MatchString(arg) {
				return nil, "WRAPPER_ARGS"
			}
		}
		return batchCommand(ctx, path, args), ""
	}
	return exec.CommandContext(ctx, path, args...), ""
}
func acp(ctx context.Context, c Config, id string) (out Result) {
	real := verifyCase(id) || id == "LIVE" || id == "SWITCH" || id == "AUTH"
	useDefault := id == "ORA_DEFAULT"
	c.desktopProbe = desktopProbe(id)
	if real && (!c.AllowReal || (!useDefault && (c.RealConfigDir == "" || !filepath.IsAbs(c.RealConfigDir)))) {
		return skip(id, "REAL_DISABLED")
	}
	if real && !useDefault {
		if st, e := os.Stat(c.RealConfigDir); e != nil || !st.IsDir() {
			return skip(id, "PROFILE_MISSING")
		}
	}
	if real && !handshakeRun(id) && id != "AUTH" && id != "W3_ONLY" && (!diagnosis(id) || id == "W3_FROM_PRIVATE") && (!strings.HasPrefix(c.PrivateModel, "config/") || c.PrivateModel == "config/") {
		return skip(id, "MODEL_REQUIRED")
	}
	if id != "PLUGIN_INIT" && (verifyCase(id) || id == "SWITCH") && (!strings.HasPrefix(c.CompanyModel, "w3/") || c.CompanyModel == "w3/") {
		return skip(id, "MODEL_REQUIRED")
	}
	root, e := os.MkdirTemp("", "ora-p3-")
	if e != nil {
		return fail(id, "TEMP")
	}
	defer os.RemoveAll(root)
	dir := filepath.Join(root, "empty")
	cfg := filepath.Join(root, "config")
	os.Mkdir(dir, 0700)
	os.Mkdir(cfg, 0700)
	mock := newMock(id)
	defer mock.close()

	if real {
		cfg = c.RealConfigDir
	} else {
		s := Row{"provider": "config", "model": "p3-local", "enterprise": Row{"mainModel": "p3-local", "apiBaseUrl": mock.url + "/v1", "apiKey": "local-fixture"}}
		if !writeConfig(cfg, s) {
			return fail(id, "CONFIG_WRITE")
		}
		if id == "PROJECT" || id == "USERONLY" {
			folder := filepath.Join(dir, ".cac")
			os.Mkdir(folder, 0700)
			if !writeConfig(folder, Row{"provider": "config", "model": "p3-project"}) {
				return fail(id, "CONFIG_WRITE")
			}
		}
	}
	if handshakeRun(id) {
		app, key := appPair()
		if (app == "") != (key == "") {
			return skip(id, "PARTIAL_APP_PAIR")
		}
		if id == "APP_W3" && app == "" {
			return skip(id, "APP_PAIR_REQUIRED")
		}
	}
	baseEnv := []string{}
	for _, pair := range os.Environ() {
		k, _, _ := strings.Cut(pair, "=")
		if strings.EqualFold(k, "CODEAGENT3_CONFIG_DIR") || strings.EqualFold(k, "CODEAGENT3_ACP_SUBAGENT_CHANNEL") {
			continue
		}
		if !strings.HasPrefix(strings.ToUpper(k), "P3_") && !strings.HasPrefix(strings.ToUpper(k), "ORA_CODEAGENT_APP_") {
			baseEnv = append(baseEnv, pair)
		}
	}
	env := append(baseEnv, "CODEAGENT3_ACP_SUBAGENT_CHANNEL=true")
	if !useDefault {
		env = append(env, "CODEAGENT3_CONFIG_DIR="+cfg)
	}
	spawnDir := dir
	if id == "ORA_PROFILE" || useDefault {
		home, err := os.UserHomeDir()
		if err != nil || !isDir(home) {
			return fail(id, "HOME_UNAVAILABLE")
		}
		spawnDir = home
	}
	if c.local != nil {
		profile := cfg
		if useDefault {
			profile = "CLI default"
		}
		c.local.add("case", Row{"id": id, "plugin": c.PluginPath, "cli": c.CLI, "companyModel": c.CompanyModel, "privateModel": c.PrivateModel, "profile": profile, "spawnDir": spawnDir, "sessionDir": dir, "subagent": true})
	}
	if !real {
		env = append(env, "HOME="+root, "USERPROFILE="+root)
	}
	a := client{logLocal: c.local, trace: &mock.trace, messages: make(chan Row, 128)}
	var cmd *exec.Cmd
	var in io.WriteCloser
	waited := false
	if handshakeRun(id) {
		defer func() { out.fact("permission_requests", a.permissionRequests) }()
	}
	if pluginRun(id) {
		host, reason := startPlugin(ctx, c, root, spawnDir, env, &a)
		if reason != "" {
			return fail(id, reason)
		}
		defer host.close()
	} else {
		var why string
		cmd, why = launch(ctx, c, id, dir)
		if why != "" {
			return fail(id, why)
		}
		cmd.Dir = dir
		cmd.Env = env
		c.local.process("CLI", cmd)
		cmd.Cancel = func() error { stopProcess(cmd); return nil }
		in, e = cmd.StdinPipe()
		if e != nil {
			return fail(id, "PIPE")
		}
		stdout, e := cmd.StdoutPipe()
		if e != nil {
			return fail(id, "PIPE")
		}
		if cmd.Start() != nil {
			return fail(id, "SPAWN")
		}
		a.in = in
		defer func() {
			if !waited {
				in.Close()
				stopProcess(cmd)
				cmd.Wait()
			}
		}()
		go a.read(stdout)
	}
	if !real {
		defer func() { mock.trace.snapshot(&out) }()
	}
	start := time.Now()
	init, err := a.call(ctx, "initialize", initializeParams(c, id), 0)
	if err != "" {
		return fail(id, "INIT_"+err)
	}
	if number(init, "protocolVersion") != 1 {
		return fail(id, "PROTOCOL")
	}
	r := pass(id).fact("init_ms", int(time.Since(start).Milliseconds()))
	if c.desktopProbe {
		r.fact("ora_hello", 1)
		if spawnDir != dir {
			r.fact("home_cwd", 1)
		}
		if useDefault {
			r.fact("default_profile", 1)
		}
	}
	if handshakeRun(id) {
		r.fact("app_args", 1).fact("channel", 1)
		if pluginRun(id) {
			r.fact("plugin_started", 1)
		}
		app, _ := appPair()
		if app != "" {
			r.fact("env_pair", 1)
		} else {
			r.fact("env_pair", 0)
		}
	}
	if id == "INIT" {
		return r
	}
	start = time.Now()
	session, err := a.call(ctx, "session/new", Row{"cwd": dir, "mcpServers": []string{}}, 0)
	if err != "" {
		return fail(id, "SESSION_"+err)
	}
	sid := str(session["sessionId"])
	if sid == "" {
		return fail(id, "NO_SESSION")
	}
	r.fact("new_ms", int(time.Since(start).Milliseconds())).fact("requests", 0)
	if verifyCase(id) {
		a.privateID = c.PrivateModel
		a.startEvidence = newAlias(c.CompanyModel, c.PrivateModel, nil)
	}
	state := a.state(session, sid, nil, r.Facts)
	if why := a.startEvidence.result(r, "session_"); why != "" {
		if why == "SHORT_AMBIGUOUS" {
			return outcome(r, "CHECK", why)
		}
		state.id = ""
		r.fact("session_short_only", 1)
	}
	a.startEvidence = nil
	model := state.id
	if id == "PLUGIN_INIT" {
		delete(r.Facts, "requests")
		return outcome(r, "PASS", "PLUGIN_SESSION")
	}
	if id == "AUTH" {
		return review(id, "SESSION_ONLY")
	}
	if id == "PROJECT" || id == "USERONLY" {
		if model == "config/p3-project" {
			r.Status = "CHECK"
			r.Code = "PROJECT_OVERRIDE"
			return r
		}
		if model != "config/p3-local" {
			r.Status = "CHECK"
			r.Code = "UNCONFIRMED_MODEL"
			return r
		}
		return r
	}
	if !real {
		state, r = a.local(ctx, sid, state, r)
		if r.Status == "FAIL" {
			return r
		}
		model = state.id
	}
	if verifyCase(id) {
		delete(r.Facts, "requests")
		state, why := a.initial(ctx, sid, c, state, r)
		if why != "" {
			return outcome(r, "FAIL", why)
		}
		if diagnosis(id) {
			if id == "W3_SELECT" || id == "W3_FROM_PRIVATE" {
				if state.conflict || state.ambiguous {
					return outcome(r, "CHECK", "MODEL_CONFLICT")
				}
				if id == "W3_FROM_PRIVATE" {
					if state.id != c.PrivateModel {
						state, why = a.selectTarget(ctx, sid, c.PrivateModel, "private_", state, r)
						if why != "" {
							return outcome(r, "CHECK", "PRIVATE_"+why)
						}
					}
					r.fact("private_confirmed", 1)
				}
				_, why = a.selectTarget(ctx, sid, c.CompanyModel, "set_", state, r)
				if why != "" {
					return outcome(r, "CHECK", why)
				}
				return outcome(r, "PASS", "SELECTION_CONFIRMED")
			}
			if id == "W3_REOPEN" {
				if state.id == c.CompanyModel {
					return outcome(r, "PASS", "STARTED_ON_W3")
				}
				return outcome(r, "CHECK", "STARTED_ELSEWHERE")
			}
			if state.id != c.CompanyModel {
				return outcome(r, "CHECK", "CURRENT_NOT_TARGET")
			}
		}
		return a.verify(ctx, c, sid, state, r)
	}
	if splitCase(id) {
		return a.split(ctx, mock, sid, r, c)
	}
	if reap(id) {
		r = a.tail(ctx, mock, sid, r, c)
		if r.Code != "WATCH_DONE" {
			return r
		}
		caps := as(as(init["agentCapabilities"])["sessionCapabilities"])
		return a.collect(ctx, sid, r, caps["close"] != nil && caps["close"] != false, in, cmd, &waited)
	}
	if billing(id) {
		return a.bill(ctx, mock, sid, r, c)
	}
	if residual(id) {
		return a.tail(ctx, mock, sid, r, c)
	}
	n := 1
	if id == "MULTI" || id == "LIVE" || id == "SELF" {
		n = c.Rounds
	}
	if id == "SWITCH" {
		n = 3
	}
	last := -1
	reset := false
	missing := false
	for i := 1; i <= n; i++ {
		if real {
			desired := c.PrivateModel
			if id == "SWITCH" && i == 2 {
				desired = c.CompanyModel
			}
			if model != desired {
				changed, err := a.call(ctx, "session/set_config_option", Row{"sessionId": sid, "configId": state.selector, "value": desired}, 0)
				state = a.state(changed, sid, state.catalog, map[string]int64{})
				if err != "" || state.id != desired {
					return fail(id, "SWITCH_NOT_CONFIRMED").fact("step", i)
				}
				model = desired
				r.Facts["switches"]++
			}
		}
		delay := time.Duration(0)
		if strings.Contains(" BADKEY FORBID ERROR HANG IDLE REFUSE ", " "+id+" ") {
			delay = time.Duration(c.CancelSec) * time.Second
		}
		mock.trace.beginTurn(i)
		t := time.Now()
		v, err := a.call(ctx, "session/prompt", Row{"sessionId": sid, "prompt": []Row{{"type": "text", "text": samplePrompt}}}, delay)
		r.fact("turn_ms"+fmt.Sprint(i), int(time.Since(t).Milliseconds())).fact("requests", int(mock.calls.Load())).fact("tools", a.tools).fact("chunks", a.chunks)
		if a.tools > 0 {
			r.Status = "FAIL"
			r.Code = "UNEXPECTED_TOOL"
			return r
		}
		if delay > 0 {
			return a.fault(ctx, mock, sid, r, v, err, time.Duration(c.ObserveMS)*time.Millisecond)
		}
		if err != "" {
			r.Status = "FAIL"
			r.Code = "PROMPT_" + err
			return r
		}
		if v["stopReason"] != "end_turn" {
			r.Status = "CHECK"
			r.Code = "UNEXPECTED_STOP"
			return r
		}
		if !real && mock.calls.Load() < int64(i) {
			r.Status = "FAIL"
			r.Code = "NO_LOCAL_REQUEST"
			return r
		}
		total := usage(r, as(v["usage"]), i)
		if total < 0 {
			missing = true
		}
		if last >= 0 && total >= 0 && total < last {
			reset = true
		}
		last = total
	}
	if a.chunks == 0 {
		r.Status = "FAIL"
		r.Code = "NO_OUTPUT"
		return r
	}
	if missing {
		r.Status = "CHECK"
		r.Code = "USAGE_MISSING"
	} else if reset {
		r.Status = "CHECK"
		r.Code = "COUNTER_DECREASE"
	} else if id == "MULTI" || id == "SELF" {
		if last == 17*n {
			r.Code = "CUMULATIVE_SAMPLE"
		} else if last == 17 {
			r.Code = "PER_TURN_SAMPLE"
		} else {
			r.Status = "CHECK"
			r.Code = "COMPARE_USAGE"
		}
	} else if real {
		r.Status = "CHECK"
		r.Code = "COMPARE_USAGE"
	}
	return r
}
func writeConfig(dir string, s Row) bool {
	b, _ := json.Marshal(s)
	return os.WriteFile(filepath.Join(dir, "settings.json"), b, 0600) == nil
}
