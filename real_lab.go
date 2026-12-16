package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const labOrigin = "http://127.0.0.1:25430"
const labModel = "config/private-managed"
const labAlias = "dept/managed-auto"

type realLab struct {
	cancelsSent                atomic.Int32
	handle                     string
	missingOnly                atomic.Bool
	live                       bool
	compat                     atomic.Bool
	initial                    [32]byte
	turn                       atomic.Int32
	stopAck                    atomic.Bool
	root, managed, proxy       string
	selected, project, blocked atomic.Bool
}

func (l *realLab) configure(cmd *exec.Cmd) bool {
	b, e := os.ReadFile(filepath.Join(l.root, "main.js"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != labHash {
		return false
	}
	cmd.Args = []string{cmd.Path, "run", "--no-config", "--no-lock", "--no-prompt", "--cached-only", "--allow-env", "--allow-read=.", "--allow-write=.", "--allow-net=127.0.0.1", "main.js"}
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "DENO_NO_UPDATE_CHECK=1", "DENO_DIR=" + filepath.Join(l.root, "deno"), "HOME=" + l.root, "USERPROFILE=" + l.root, "ORA_PLUGIN_DATA_DIR=" + filepath.Join(l.root, "data"), "ORA_CODEAGENT_POLICY_URL=" + labOrigin}
	return true
}
func (l *realLab) environment() []string {
	env := []string{"CODEAGENT3_CONFIG_DIR=" + l.managed, "CODEAGENT3_ACP_SUBAGENT_CHANNEL=true", "NO_PROXY=localhost,127.0.0.1,::1", "HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "ALL_PROXY=http://127.0.0.1:1"}
	for _, k := range []string{"SystemRoot", "WINDIR", "ComSpec", "PATHEXT", "PATH", "PROCESSOR_ARCHITECTURE", "OS", "NUMBER_OF_PROCESSORS"} {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "TEMP", "TMP", "XDG_CONFIG_HOME", "XDG_CACHE_HOME"} {
		env = append(env, k+"="+l.root)
	}
	return env
}
func (l *realLab) guard(env Row) bool {
	if filepath.Clean(str(env["CODEAGENT3_CONFIG_DIR"])) != l.managed {
		return false
	}
	code, _ := l.settings(true)
	return code == "OK"
}
func privateID(s string) bool { return s == labModel || s == "private-managed" }
func (l *realLab) observe(v Row) {
	r := as(v["result"])
	if v["method"] == "session/update" {
		r = as(as(v["params"])["update"])
	}
	seen, valid := false, true
	check := func(src, id string) {
		if id != "" {
			fmt.Printf("MODEL turn=%d source=%s value=%s\n", l.turn.Load(), src, labClass(id))
			seen = true
			valid = valid && privateID(id)
			if strings.Contains(id, "p3-project") {
				l.project.Store(true)
			}
		}
	}
	check("models", str(as(r["models"])["currentModelId"]))
	options, _ := r["configOptions"].([]any)
	for _, o := range options {
		m := as(o)
		if m["id"] == "model" || m["category"] == "model" {
			check("option", str(m["currentValue"]))
		}
	}
	if seen {
		l.selected.Store(valid)
	}
}
func (l *realLab) permit(b []byte) bool {
	var q Row
	if json.Unmarshal(b, &q) != nil {
		return l.deny("FRAME_JSON")
	}
	p := as(q["params"])
	switch q["method"] {
	case "session/cancel":
		l.cancelsSent.Add(1)
	case "session/set_model":
		id := str(p["modelId"])
		if !privateID(id) {
			return l.deny("SET_MODEL_" + labClass(id))
		}
	case "session/set_config_option":
		if p["configId"] == "model" || p["optionId"] == "model" {
			id := str(p["value"])
			if !privateID(id) {
				return l.deny("SET_OPTION_" + labClass(id))
			}
		}
	case "session/prompt":
		if !l.selected.Load() {
			return l.deny("MODEL_NOT_CONFIRMED")
		}
		if code, _ := l.settings(false); code != "OK" {
			return l.deny(code)
		}
	}
	return true
}
func (l *realLab) relay(h *pluginHost, out io.Reader) {
	defer h.send(Row{"method": childPrefix + "exit", "params": Row{"processId": "1", "code": nil, "signal": nil}})
	scanner := bufio.NewScanner(out)
	scanner.Buffer(make([]byte, 65536), 4<<20)
	for scanner.Scan() {
		var v Row
		if json.Unmarshal(scanner.Bytes(), &v) != nil {
			continue
		}
		l.observe(v)
		if h.send(Row{"method": childPrefix + "stdout", "params": Row{"processId": "1", "bytesBase64": base64.StdEncoding.EncodeToString(append(scanner.Bytes(), '\n'))}}) != nil {
			return
		}
	}
}
func policyAttempt(ctx context.Context, hc *http.Client, origin string) (string, bool) {
	req, err := http.NewRequestWithContext(ctx, "GET", origin+"/v1/routing-policy", nil)
	if err != nil {
		return "URL", false
	}
	res, err := hc.Do(req)
	if err != nil {
		switch {
		case errors.Is(err, os.ErrPermission):
			return "ACCESS_DENIED", false
		case errors.Is(err, syscall.ECONNREFUSED):
			return "REFUSED", true
		case errors.Is(err, syscall.ECONNRESET):
			return "RESET", true
		case os.IsTimeout(err):
			return "TIMEOUT", true
		case errors.Is(err, io.EOF):
			return "EOF", true
		}
		return "TRANSPORT", true
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Sprintf("HTTP_%d", res.StatusCode), res.StatusCode == 502 || res.StatusCode == 503 || res.StatusCode == 504
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 16385))
	if err != nil {
		return "READ", true
	}
	var p Row
	if len(b) > 16384 || json.Unmarshal(b, &p) != nil || p == nil {
		return "JSON", false
	}
	for _, f := range []struct {
		key, code string
		want      any
	}{
		{"target", "TARGET", "private"}, {"privateUpstreamUrl", "ORIGIN", origin}, {"privateModelId", "PRIVATE_ID", "p3-local"}, {"fallbackModelId", "FALLBACK_ID", "p3-company"}, {"allowLocalFallback", "FALLBACK_FLAG", false}} {
		v, ok := p[f.key]
		if !ok {
			return "MISSING_" + f.code, false
		}
		if v != f.want {
			return "MISMATCH_" + f.code, false
		}
	}
	return "OK", false
}
func waitPolicy(origin string, limit, interval time.Duration) bool {
	hc := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	start := time.Now()
	for i := 1; ; i++ {
		code, retry := policyAttempt(ctx, &hc, origin)
		if code == "OK" {
			fmt.Printf("WIN_POLICY PASS attempts=%d ms=%d\n", i, time.Since(start).Milliseconds())
			return true
		}
		if !retry || time.Until(start.Add(limit)) <= interval {
			fmt.Printf("WIN_POLICY FAIL %s attempts=%d ms=%d\n", code, i, time.Since(start).Milliseconds())
			return false
		}
		if i == 1 {
			fmt.Println("WIN_POLICY RETRY", code)
		}
		time.Sleep(interval)
	}
}
func labPolicy() bool { return waitPolicy(labOrigin, 15*time.Second, 500*time.Millisecond) }
func runRealLab(c Config, mode string) bool {
	failAt := func(s string) bool { fmt.Println("CLI FAIL", s); return false }
	if mode != "fault-cli" && mode != "strict" && mode != "replay" && mode != "route" && mode != "real-one" && mode != "usage" && mode != "real" && projectConfig(mode, "") == nil && mode != "cancel3" && mode != "cancel" {
		return failAt("MODE")
	}
	if !c.AllowReal {
		return failAt("REAL_DISABLED")
	}
	if !labPolicy() {
		return failAt("POLICY")
	}
	root, e := os.MkdirTemp("", "p3-managed-")
	if e != nil {
		return failAt("TEMP")
	}
	defer os.RemoveAll(root)
	l := &realLab{live: true, root: root, managed: filepath.Join(root, "data", "managed-cac")}
	c.lab = l
	c.desktopProbe = true
	pkg := "ora-space.codeagent-v0.7.2-p3.2.orax"
	if !isFile(pkg) {
		pkg = c.PluginPath
	}
	c.PluginPath, e = filepath.Abs(pkg)
	if e != nil {
		return failAt("PACKAGE")
	}
	dir := filepath.Join(root, "workspace")
	cac := filepath.Join(root, ".cac")
	if os.Mkdir(cac, 0700) != nil || os.Mkdir(dir, 0700) != nil || !writeConfig(cac, Row{"enterprise": Row{"apiKey": "fixture-only"}}) {
		return failAt("CONFIG")
	}
	project := newMock("PROJECT")
	defer project.close()
	proj := projectConfig(mode, project.url)
	if proj != nil {
		d := filepath.Join(dir, ".cac")
		if os.Mkdir(d, 0700) != nil || !writeConfig(d, proj) {
			return failAt("PROJECT")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	a := &client{messages: make(chan Row, 128)}
	h, why := startPlugin(ctx, c, root, dir, l.environment(), a)
	if why != "" {
		return failAt(why)
	}
	crashed := false
	defer func() {
		if crashed {
			return
		}
		select {
		case <-h.done:
			fmt.Println("HOST already_closed=1")
		default:
			if l.blocked.Load() {
				l.snapshot("on_block")
			} else {
				l.snapshot("before_stop")
			}
		}
		h.close()
		if proj != nil && project.calls.Load() > 0 {
			fmt.Printf("PROJECT_ENDPOINT FAIL tools=%d plain=%d project_key=%d\n", project.projectTools.Load(), project.projectPlain.Load(), project.projectKey.Load())
		}
		fmt.Printf("HOST stop_ack=%t\n", l.stopAck.Load())
		l.snapshot("after_stop")
		fmt.Printf("TRACE project_seen=%t project_hits=%d blocked=%t tools=%d permissions=%d\n", l.project.Load(), project.calls.Load(), l.blocked.Load(), a.tools, a.permissionRequests)
	}()
	if r, w := a.call(ctx, "initialize", initializeParams(c, "ORA_PROFILE"), 0); w != "" || number(r, "protocolVersion") != 1 {
		return failAt("INIT_" + w)
	}
	fmt.Println("INIT PASS isolated=1")
	r, w := a.call(ctx, "session/new", Row{"cwd": dir, "mcpServers": []string{}}, 0)
	if w != "" {
		return failAt("NEW_" + w)
	}
	sid := str(r["sessionId"])
	alias := str(as(r["models"])["currentModelId"])
	if alias == "" {
		opts, _ := r["configOptions"].([]any)
		for _, x := range opts {
			if as(x)["id"] == "model" {
				alias = str(as(x)["currentValue"])
			}
		}
	}
	if sid == "" || alias != labAlias {
		return failAt("ALIAS")
	}
	fmt.Printf("SESSION PASS alias=1 private=%t\n", l.selected.Load())
	for _, test := range []struct {
		name string
		p    Row
	}{{"session/set_model", Row{"sessionId": sid, "modelId": "w3/p3-company"}}, {"session/set_config_option", Row{"sessionId": sid, "configId": "model", "value": "w3/p3-company"}}} {
		if _, code := a.call(ctx, test.name, test.p, 0); code != "RPC_ERROR" {
			return failAt("LOCK_" + code)
		}
	}
	fmt.Println("LOCK PASS rejected=2")
	if proj != nil {
		l.missingOnly.Store(true)
	}
	l.route("session")
	n := 3
	if mode == "replay" || proj != nil || mode == "usage" || mode == "real-one" {
		n = 1
	}
	if mode == "fault-cli" || mode == "route" {
		n = 2
	}
	cancels := map[string]int{"cancel": 1, "cancel3": 3}[mode]
	if cancels > 0 {
		n = cancels + 1
	}
	var lastAck time.Time
	prev := 0
	gateway := 0
	for i := 1; i <= n; i++ {
		l.turn.Store(int32(i))
		l.route("before")
		if i > 1 || proj != nil {
			if code, _ := l.settings(false); code != "OK" {
				l.deny(code)
				return failAt("ROUTE_BLOCKED")
			}
		}
		a.probe = &replyProbe{sid: sid}
		after := time.Duration(0)
		prompt := "Reply only OK"
		if i <= cancels {
			prompt = fmt.Sprintf("P3-CANCEL-%d Reply only OK", i)
			after = 2500 * time.Millisecond
		}
		if cancels > 0 && i == n {
			prompt = "P3-RESUME Reply only OK"
		}
		start := time.Now()
		if !lastAck.IsZero() {
			fmt.Printf("RESEND turn=%d gap_ms=%d\n", i, start.Sub(lastAck).Milliseconds())
		}
		reply, code := a.call(ctx, "session/prompt", Row{"sessionId": sid, "prompt": []Row{{"type": "text", "text": prompt}}}, after)
		if after > 0 {
			lastAck = time.Now()
		}
		t := number(as(reply["usage"]), "totalTokens", "total_tokens", "total")
		totalText, deltaText := labUsage(t, prev)
		fmt.Printf("TURN%d ms=%d chunks=%d acp=%s delta=%s\n", i, time.Since(start).Milliseconds(), a.probe.chunks, totalText, deltaText)
		l.route("after")
		if code != "" {
			if l.blocked.Load() {
				return failAt("ROUTE_BLOCKED")
			}
			return failAt("PROMPT_" + code)
		}
		if cancels > 0 && strings.Contains(a.probe.text, "P3-STALE") {
			return failAt("STALE_REPLY")
		}
		if mode == "fault-cli" && i == 1 {
			fmt.Printf("FAULT_CLI cancels=%d cancelled=%t private=%t\n", l.cancelsSent.Load(), reply["stopReason"] == "cancelled", l.selected.Load())
			if l.cancelsSent.Load() != 1 || reply["stopReason"] != "cancelled" || !l.selected.Load() {
				return failAt("FAULT_CANCEL")
			}
			if t >= 0 {
				prev = t
			}
			l.missingOnly.Store(true)
			lastAck = time.Now()
			continue
		}
		if after > 0 {
			if reply["stopReason"] != "cancelled" {
				return failAt("CANCEL")
			}
			if t >= 0 {
				prev = t
			}
			l.missingOnly.Store(true)
			fmt.Printf("CANCEL PASS round=%d ack_ms=%d\n", i, lastAck.Sub(a.cancelSent).Milliseconds())
			continue
		}
		if reply["stopReason"] != "end_turn" || a.probe.overflow || strings.TrimSpace(a.probe.text) != "OK" || !l.selected.Load() || project.calls.Load() != 0 || a.tools != 0 || a.permissionRequests != 0 {
			return failAt("REPLY_OR_ROUTE")
		}
		if deltaText != "17" {
			fmt.Println("ACP CHECK DELTA")
		}
		prev = t
		if mode == "replay" {
			if t != 17 {
				return failAt("REPLAY_USAGE")
			}
			crashed = true
			return replayLab(ctx, c, dir, h)
		}
		if mode == "fault-cli" || mode == "real" || mode == "route" || cancels > 0 || proj != nil {
			var stats map[string]int
			for j := 0; j < 6; j++ {
				stats = l.snapshot(fmt.Sprintf("turn%d_received", i))
				if stats != nil && stats["gateway"] >= gateway+17 {
					break
				}
				time.Sleep(200 * time.Millisecond)
			}
			if stats == nil || stats["gateway"] < gateway+17 || stats["company"] != 0 {
				return failAt("GATEWAY_UNCONFIRMED")
			}
			if cancels > 0 {
				fmt.Printf("RESUME gateway_session=%d acp_delta=%s\n", stats["gateway"], deltaText)
			} else {
				fmt.Printf("ROUTE turn=%d gateway_delta=%d acp_delta=%s\n", i, stats["gateway"]-gateway, deltaText)
			}
			gateway = stats["gateway"]
			if deltaText == "17" {
				l.compat.Store(true)
			} else {
				l.compat.Store(false)
			}
		}
		if i == 1 && (mode == "usage" || mode == "route") {
			l.snapshot("turn1")
			time.Sleep(2 * time.Second)
			l.route("wait2")
			l.snapshot("wait2")
			time.Sleep(10 * time.Second)
			l.route("wait12")
			l.snapshot("wait12")
		}
	}
	if cancels > 0 {
		if !tailObservation(ctx, a, lastAck, cancels) {
			return failAt("LATE_UPDATE_OR_TAIL")
		}
	} else if mode != "real-one" && mode != "usage" {
		time.Sleep(2 * time.Second)
	}
	if proj != nil && !projectEvidence(project) {
		return failAt("PROJECT_EVIDENCE")
	}
	if project.calls.Load() > 0 || l.blocked.Load() {
		return failAt("ROUTE")
	}
	if l.project.Load() {
		fmt.Println("PROJECT CHECK OVERRIDE_OBSERVED")
	}
	if cancels > 0 {
		fmt.Println("RESUME PASS")
	}
	fmt.Println("REPLY PASS")
	return true
}
