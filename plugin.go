package main

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func pluginRun(id string) bool    { return desktopProbe(id) || id == "PLUGIN_INIT" || id == "PLUGIN_W3" }
func handshakeRun(id string) bool { return pluginRun(id) || id == "APP_W3" }
func appPair() (string, string) {
	return strings.TrimSpace(os.Getenv("ORA_CODEAGENT_APP_ID")), strings.TrimSpace(os.Getenv("ORA_CODEAGENT_APP_API_KEY"))
}
func cliPath(c Config) (string, error) {
	if c.CLI == "codeagent" {
		if pinned := strings.TrimSpace(os.Getenv("ORA_CODEAGENT_BIN")); pinned != "" {
			return exec.LookPath(pinned)
		}
		for _, n := range []string{"codeagent.bat", "codeagent.exe", "codeagent.cmd"} {
			if path, e := exec.LookPath(n); e == nil {
				return path, nil
			}
		}
	}
	return exec.LookPath(c.CLI)
}
func preflight(c Config) Result {
	r := pass("APP_CHECK").fact("deno", 0).fact("plugin_file", 0).fact("cli", 0)
	id, key := appPair()
	for k, ok := range map[string]bool{"app_id": id != "", "app_key": key != "", "profile": isDir(c.RealConfigDir), "w3": strings.HasPrefix(c.CompanyModel, "w3/") && len(c.CompanyModel) > 3, "real": c.AllowReal} {
		r.fact(k, 0)
		if ok {
			r.fact(k, 1)
		}
	}
	if path, e := cliPath(c); e == nil {
		r.fact("cli", 1)
		if ext := strings.ToLower(filepath.Ext(path)); ext == ".cmd" || ext == ".bat" {
			r.fact("wrapper", 1)
		}
	} else {
		return outcome(r, "FAIL", "CLI_NOT_FOUND")
	}
	if _, e := exec.LookPath(c.Deno); e == nil {
		r.fact("deno", 1)
	}
	if info, e := os.Stat(c.PluginPath); e == nil && filepath.IsAbs(c.PluginPath) && (!info.IsDir() || isFile(filepath.Join(c.PluginPath, "main.js"))) {
		r.fact("plugin_file", 1)
	}
	if (id == "") != (key == "") {
		return outcome(r, "CHECK", "PARTIAL_APP_PAIR")
	}
	if r.Facts["real"] == 0 || r.Facts["profile"] == 0 || r.Facts["w3"] == 0 {
		return outcome(r, "CHECK", "PROFILE_REQUIRED")
	}
	if r.Facts["plugin_file"] == 0 || r.Facts["deno"] == 0 {
		return outcome(r, "CHECK", "PLUGIN_SETUP")
	}
	if id == "" {
		return outcome(r, "CHECK", "NO_ENV_PAIR")
	}
	return r
}
func isFile(path string) bool { s, e := os.Stat(path); return e == nil && s.Mode().IsRegular() }
func isDir(path string) bool {
	s, e := os.Stat(path)
	return e == nil && s.IsDir() && filepath.IsAbs(path)
}

// Only the single bundled entrypoint is staged. Never unpack arbitrary paths.
func stagePlugin(path, dir string) string {
	if !filepath.IsAbs(path) {
		return "PLUGIN_PATH"
	}
	if isDir(path) {
		path = filepath.Join(path, "main.js")
	}
	var src io.ReadCloser
	if strings.EqualFold(filepath.Ext(path), ".orax") {
		z, e := zip.OpenReader(path)
		if e != nil {
			return "PLUGIN_ARCHIVE"
		}
		defer z.Close()
		for _, f := range z.File {
			if f.Name == "main.js" {
				if src != nil {
					src.Close()
					return "PLUGIN_ARCHIVE"
				}
				src, e = f.Open()
				if e != nil {
					return "PLUGIN_ARCHIVE"
				}
			}
		}
	} else if strings.EqualFold(filepath.Ext(path), ".js") && isFile(path) {
		srcFile, e := os.Open(path)
		if e != nil {
			return "PLUGIN_PATH"
		}
		src = srcFile
	}
	if src == nil {
		return "PLUGIN_ENTRY"
	}
	defer src.Close()
	data, e := io.ReadAll(io.LimitReader(src, 16<<20+1))
	if e != nil || len(data) == 0 || len(data) > 16<<20 {
		return "PLUGIN_ENTRY"
	}
	if os.WriteFile(filepath.Join(dir, "main.js"), data, 0600) != nil {
		return "TEMP"
	}
	return ""
}

const childPrefix = "ora/childprocess/"

type pluginHost struct {
	ctx     context.Context
	cancel  context.CancelFunc
	config  Config
	cwd     string
	env     []string
	mu      sync.Mutex
	wire    io.WriteCloser
	pipe    io.WriteCloser
	child   *exec.Cmd
	ready   chan string
	done    chan struct{}
	stopped chan struct{}
}

func (h *pluginHost) send(m Row) error {
	m["jsonrpc"] = "2.0"
	b, e := json.Marshal(m)
	if e != nil || len(b) >= 1<<24 {
		return errors.New("frame")
	}
	x := make([]byte, 5+len(b))
	binary.BigEndian.PutUint32(x, uint32(len(b)+1))
	x[4] = 1
	copy(x[5:], b)
	h.mu.Lock()
	defer h.mu.Unlock()
	_, e = h.wire.Write(x)
	return e
}
func (h *pluginHost) Write(data []byte) (int, error) {
	var v Row
	if json.Unmarshal(data, &v) != nil {
		return 0, errors.New("invalid ACP")
	}
	if e := h.send(Row{"method": "agent/acp", "params": v}); e != nil {
		return 0, e
	}
	return len(data), nil
}
func readPluginFrame(from io.Reader) Row {
	var header [5]byte
	if _, e := io.ReadFull(from, header[:]); e != nil || header[4] != 1 {
		return nil
	}
	n := binary.BigEndian.Uint32(header[:])
	if n < 2 || n > 1<<24 {
		return nil
	}
	b := make([]byte, n-1)
	if _, e := io.ReadFull(from, b); e != nil {
		return nil
	}
	var v Row
	if json.Unmarshal(b, &v) != nil {
		return nil
	}
	return v
}
func (h *pluginHost) spawn(p Row) (Row, string) {
	if h.child != nil {
		return nil, "EXTRA_CLI"
	}
	switch strings.ToLower(str(p["command"])) {
	case "codeagent", "codeagent.bat", "codeagent.exe", "codeagent.cmd":
	default:
		return nil, "PLUGIN_COMMAND"
	}
	args, _ := p["args"].([]any)
	if len(args) != 5 || args[0] != "acp" || args[1] != "--appId" || args[3] != "--apiKey" || str(args[2]) == "" || str(args[4]) == "" {
		return nil, "PLUGIN_HANDSHAKE"
	}
	if as(p["env"])["CODEAGENT3_ACP_SUBAGENT_CHANNEL"] != "true" || (h.config.lab == nil && as(p["env"])["CODEAGENT3_CONFIG_DIR"] != nil) {
		return nil, "PLUGIN_ENV"
	}
	if lab := h.config.lab; lab != nil && !lab.guard(as(p["env"])) {
		return nil, "CONFIG_GUARD"
	}
	path, e := cliPath(h.config)
	if e != nil {
		return nil, "CLI_NOT_FOUND"
	}
	h.config.local.add("CLI.resolved", path)
	cmd, why := commandWithArgs(h.ctx, path, []string{"acp", "--appId", str(args[2]), "--apiKey", str(args[4])})
	if why != "" {
		return nil, why
	}
	cmd.Dir = h.cwd
	cmd.Env = h.env
	h.config.local.process("CLI", cmd)
	cmd.Cancel = func() error { stopProcess(cmd); return nil }
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, "PIPE"
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return nil, "PIPE"
	}
	if cmd.Start() != nil {
		return nil, "CLI_SPAWN"
	}
	h.child = cmd
	h.pipe = in
	go func() {
		if lab := h.config.lab; lab != nil {
			lab.relay(h, out)
			return
		}
		buf := make([]byte, 32768)
		for {
			n, e := out.Read(buf)
			if n > 0 {
				if h.send(Row{"method": childPrefix + "stdout", "params": Row{"processId": "1", "bytesBase64": base64.StdEncoding.EncodeToString(buf[:n])}}) != nil {
					return
				}
			}
			if e != nil {
				break
			}
		}
		h.send(Row{"method": childPrefix + "exit", "params": Row{"processId": "1", "code": nil, "signal": nil}})
	}()
	return Row{"processId": "1", "pid": cmd.Process.Pid}, ""
}
func (h *pluginHost) dispatch(method string, p Row) (Row, string) {
	if method == childPrefix+"spawn" {
		return h.spawn(p)
	}
	if h.child == nil || p["processId"] != "1" {
		return nil, "PLUGIN_PROCESS"
	}
	switch method {
	case childPrefix + "write":
		b, e := base64.StdEncoding.DecodeString(str(p["bytesBase64"]))
		if e != nil {
			return nil, "PLUGIN_FRAME"
		}
		if lab := h.config.lab; lab != nil && !lab.permit(b) {
			return nil, "ROUTE_BLOCKED"
		}
		if _, e = h.pipe.Write(b); e != nil {
			return nil, "CLI_PIPE"
		}
	case childPrefix + "close_stdin":
		h.pipe.Close()
	case childPrefix + "kill":
		stopProcess(h.child)
	default:
		return nil, "PLUGIN_METHOD"
	}
	return Row{}, ""
}
func (h *pluginHost) serve(from io.Reader, messages chan Row) string {
	registered, started := false, false
	for {
		v := readPluginFrame(from)
		if v == nil {
			return "PLUGIN_EOF"
		}
		method := str(v["method"])
		p := as(v["params"])
		switch {
		case method == "ora/register" && !registered:
			registered = true
			version := "0.8.0"
			if h.config.desktopProbe {
				version = h.config.hostVersion()
			}
			h.config.local.add("agent/start", Row{"hostVersion": version, "cwd": h.cwd})
			if h.send(Row{"id": 1, "method": "agent/start", "params": Row{"cwd": h.cwd, "hostVersion": version}}) != nil {
				return "PLUGIN_START"
			}
		case registered && strings.HasPrefix(method, childPrefix):
			result, why := h.dispatch(method, p)
			if why != "" {
				return why
			}
			if h.send(Row{"id": v["id"], "result": result}) != nil {
				return "PLUGIN_PIPE"
			}
		case registered && method == "" && v["id"] == float64(1) && !started:
			if h.child == nil || v["error"] != nil {
				return "PLUGIN_START"
			}
			started = true
			h.ready <- ""
		case method == "agent/acp" && started:
			select {
			case messages <- p:
			case <-h.ctx.Done():
				return "STOPPED"
			}
		case started && method == "" && v["id"] == float64(2):
			if lab := h.config.lab; lab != nil {
				lab.stopAck.Store(v["error"] == nil)
			}
			select {
			case <-h.stopped:
				return "PLUGIN_DUPLICATE_STOP"
			default:
				close(h.stopped)
			}
		case method != "" && v["id"] != nil:
			return "PLUGIN_METHOD"
		}
	}
}
func (h *pluginHost) close() {
	select {
	case <-h.done:
		return
	default:
	}
	go func() { h.send(Row{"id": 2, "method": "agent/stop", "params": Row{}}) }()
	select {
	case <-h.stopped:
		go h.send(Row{"method": "ora/shutdown"})
	case <-h.done:
		return
	case <-time.After(1500 * time.Millisecond):
	}
	select {
	case <-h.done:
		return
	case <-time.After(300 * time.Millisecond):
		h.cancel()
	}
	<-h.done
}
func startPlugin(ctx context.Context, c Config, root, cwd string, env []string, a *client) (*pluginHost, string) {
	if why := stagePlugin(c.PluginPath, root); why != "" {
		return nil, why
	}
	deno, e := exec.LookPath(c.Deno)
	if e != nil {
		return nil, "DENO_MISSING"
	}
	sub, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(sub, deno, "run", "--no-config", "--no-lock", "--cached-only", "--no-prompt", "--allow-env=ORA_CODEAGENT_APP_ID,ORA_CODEAGENT_APP_API_KEY,ORA_CODEAGENT_POLICY_URL,ORA_CODEAGENT_BIN", "main.js")
	cmd.Dir = root
	c.local.process("Deno", cmd)
	cmd.Env = []string{"DENO_NO_UPDATE_CHECK=1", "DENO_NO_PROMPT=1", "DENO_DIR=" + filepath.Join(root, "deno")}
	for _, k := range []string{"SystemRoot", "TEMP", "TMP", "WINDIR", "ORA_CODEAGENT_APP_ID", "ORA_CODEAGENT_APP_API_KEY"} {
		if s := os.Getenv(k); s != "" {
			cmd.Env = append(cmd.Env, k+"="+s)
		}
	}
	if c.lab != nil && !c.lab.configure(cmd) {
		cancel()
		return nil, "LAB_BUNDLE"
	}
	in, e := cmd.StdinPipe()
	if e != nil {
		cancel()
		return nil, "PIPE"
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		cancel()
		return nil, "PIPE"
	}
	if cmd.Start() != nil {
		cancel()
		return nil, "DENO_START"
	}
	h := &pluginHost{ctx: sub, cancel: cancel, config: c, cwd: cwd, env: env, wire: in, ready: make(chan string, 1), done: make(chan struct{}), stopped: make(chan struct{})}
	a.in = h
	go func() {
		defer close(h.done)
		why := h.serve(out, a.messages)
		select {
		case h.ready <- why:
		default:
		}
		close(a.messages)
		cancel()
		if h.child != nil {
			h.pipe.Close()
			h.child.Wait()
		}
		in.Close()
		cmd.Wait()
	}()
	select {
	case why := <-h.ready:
		if why != "" {
			cancel()
			<-h.done
			return nil, why
		}
		return h, ""
	case <-ctx.Done():
		cancel()
		<-h.done
		return nil, "PLUGIN_TIMEOUT"
	}
}
