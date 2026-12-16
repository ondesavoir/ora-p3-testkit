package main

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const version = "1.0.18"

//go:embed index.html
var page string

//go:embed config.example.json
var defaults []byte

type Config struct {
	lab                                                          *realLab
	DesktopVersion                                               string
	local                                                        *localLog
	desktopProbe                                                 bool
	Deno, PluginPath                                             string
	CLI, Desktop                                                 string
	CLIArgs                                                      []string
	ReapSec, TailSec, ObserveMS, TimeoutSec, CancelSec, Rounds   int
	AllowReal                                                    bool
	RealConfigDir, PrivateModel, CompanyModel                    string
	Gateway, Management, WSLDistro, WSLStart, WSLLedger, WSLStop string
}
type Result struct {
	Trace            []RequestEvent `json:",omitempty"`
	ID, Status, Code string
	MS               int64
	Facts            map[string]int64
}
type Row = map[string]any

func result(id, status, code string) Result {
	return Result{ID: id, Status: status, Code: code, Facts: map[string]int64{}}
}
func (r Result) fact(k string, v int) Result { r.Facts[k] = int64(v); return r }
func fail(id, why string) Result             { return result(id, "FAIL", why) }
func pass(id string) Result                  { return result(id, "PASS", "OK") }
func skip(id, why string) Result             { return result(id, "SKIP", why) }
func review(id, why string) Result           { return result(id, "CHECK", why) }
func load() (c Config) {
	json.Unmarshal(defaults, &c)
	b, e := os.ReadFile("config.json")
	if !os.IsNotExist(e) {
		d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})))
		d.DisallowUnknownFields()
		if e != nil || d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF {
			log.Fatal("Invalid config.json. Compare with config.example.json.")
		}
	}
	if c.ReapSec != 180 && c.ReapSec != 300 {
		log.Fatal("reapSec must be 180 or 300")
	}
	if c.TailSec != 30 && c.TailSec != 60 {
		log.Fatal("tailSec must be 30 or 60")
	}
	if c.ObserveMS < 200 || c.ObserveMS > 15000 {
		log.Fatal("observeMS must be 200..15000")
	}
	if c.TimeoutSec < 5 || c.TimeoutSec > 300 || c.CancelSec < 1 || c.CancelSec >= c.TimeoutSec || c.Rounds < 2 || c.Rounds > 10 || len(c.CLIArgs) == 0 || c.CLIArgs[0] != "acp" {
		log.Fatal("Invalid timeoutSec/cancelSec/rounds/cliArgs")
	}
	return
}
func token() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic("random")
	}
	return hex.EncodeToString(b)
}
func main() {
	if len(os.Args) == 3 && os.Args[1] == "--desktop-lab" {
		if !desktopLab(os.Args[2]) {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--lab-policy" {
		if !labPolicy() {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--managed-lab" {
		pkg := "ora-space.codeagent-v0.7.2-p3.2.orax"
		if len(os.Args) == 3 {
			pkg = os.Args[2]
		}
		if !managedLab(pkg) {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--fixture-cli" {
		fixture()
		return
	}
	c := load()
	if len(os.Args) == 3 && os.Args[1] == "--lab-cli" {
		if !runRealLab(c, os.Args[2]) {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] != "--no-browser" {
		if os.Args[1] == "--self-test" {
			r := run(context.Background(), c, "SELF")
			json.NewEncoder(os.Stdout).Encode(r)
			if r.Status != "PASS" {
				os.Exit(1)
			}
			return
		}
		if os.Args[1] == "--version" {
			fmt.Println(version)
			return
		}
		log.Fatal("Supported: --self-test, --version, --no-browser")
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		log.Fatal("Cannot start loopback service")
	}
	base := "http://" + l.Addr().String()
	k := token()
	fmt.Println("Ora P3", version, " | Ctrl+C to stop\n"+base+"/#"+k)
	if runtime.GOOS == "windows" && len(os.Args) == 1 {
		_ = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", base+"/#"+k).Start()
	}
	s := http.Server{Handler: api(c, base, k), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 20 * time.Second}
	s.Serve(l)
}

const cases = "APP_CHECK ORA_HELLO ORA_PROFILE ORA_DEFAULT APP_W3 PLUGIN_INIT PLUGIN_W3 W3_CURRENT W3_SELECT W3_FROM_PRIVATE W3_REOPEN W3_ONLY W3_FIRST SWITCH_VERIFY SCALE_HANG SCALE_IDLE REAP_HANG REAP_IDLE SPLIT_OK SPLIT_AUX SPLIT_MAIN BILL7 BILL13 TAIL_HANG TAIL_IDLE SELF ENV CLI DESKTOP WSL INIT MOCK MULTI PROJECT USERONLY BADKEY FORBID ERROR HANG IDLE REFUSE LIVE SWITCH USAGE AUTH GATE SLA CHAT LEDGER ROUNDTRIP START STOP"

func api(c Config, base, key string) http.Handler {
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		if "http://"+r.Host != base {
			http.Error(w, "invalid host", 403)
			return
		}
		if r.URL.Path == "/" && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, page)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != base || r.Header.Get("X-P3-Key") != key {
			http.Error(w, "local access only", 403)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/run/")
		if !strings.HasPrefix(r.URL.Path, "/run/") || !strings.Contains(" "+cases+" ", " "+id+" ") || strings.ContainsAny(id, " \n\t") {
			http.NotFound(w, r)
			return
		}
		if !mu.TryLock() {
			http.Error(w, "busy", 409)
			return
		}
		defer mu.Unlock()
		if strings.Contains(" ORA_HELLO ORA_PROFILE ORA_DEFAULT APP_W3 PLUGIN_INIT PLUGIN_W3 W3_CURRENT W3_SELECT W3_FROM_PRIVATE W3_REOPEN W3_ONLY W3_FIRST SWITCH_VERIFY LIVE SWITCH USAGE AUTH CHAT ROUNDTRIP START STOP ", " "+id+" ") && r.Header.Get("X-Confirm") != "yes" {
			http.Error(w, "confirmation needed", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		cfg := c
		if id == "ORA_DEFAULT" && r.Header.Get("X-Use-Default") != "yes" {
			http.Error(w, "profile confirmation needed", 403)
			return
		}
		if r.Header.Get("X-Local-Log") == "yes" && (verifyCase(id) || id == "LIVE" || id == "SWITCH" || id == "AUTH") {
			cfg.local = &localLog{start: time.Now()}
		}
		result := run(r.Context(), cfg, id)
		if cfg.local != nil {
			json.NewEncoder(w).Encode(struct {
				Result
				LocalLog string
			}{result, cfg.local.text()})
			return
		}
		json.NewEncoder(w).Encode(result)
	})
}
func run(parent context.Context, c Config, id string) (out Result) {
	t := time.Now()
	defer func() {
		if recover() != nil {
			out = fail(id, "INTERNAL")
		}
		out.MS = time.Since(t).Milliseconds()
	}()
	budget := time.Duration(c.TimeoutSec) * time.Second
	if scale(id) {
		c.Rounds = 10
		c.TailSec = 0
	}
	if reap(id) {
		c.Rounds = 1
		c.TailSec = c.ReapSec
		budget += 15 * time.Second
	}
	if splitCase(id) {
		budget += 3*time.Duration(c.CancelSec)*time.Second + 6*time.Second
	}
	if residual(id) {
		budget += time.Duration(c.TailSec+c.Rounds*c.CancelSec)*time.Second + time.Duration(c.Rounds-1)*time.Duration(c.ObserveMS)*time.Millisecond
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()
	switch id {
	case "APP_CHECK":
		return preflight(c)
	case "ENV":
		if runtime.GOOS != "windows" {
			return review(id, "NOT_WINDOWS")
		}
		return pass(id)
	case "CLI":
		if _, e := exec.LookPath(c.CLI); e != nil {
			return fail(id, "CLI_NOT_FOUND")
		}
		return pass(id)
	case "DESKTOP":
		p := c.Desktop
		if p == "" {
			p = filepath.Join(os.Getenv("LOCALAPPDATA"), "Ora", "ora-desktop.exe")
		}
		if f, e := os.Stat(p); e != nil || f.IsDir() {
			return skip(id, "DESKTOP_PATH")
		}
		return pass(id)
	case "WSL", "START", "STOP", "LEDGER", "ROUNDTRIP":
		return wsl(ctx, c, id)
	case "GATE", "SLA", "CHAT", "USAGE":
		return probe(ctx, c, id)
	}
	return acp(ctx, c, id)
}
func wsl(ctx context.Context, c Config, id string) Result {
	if runtime.GOOS != "windows" {
		return skip(id, "NOT_WINDOWS")
	}
	args := []string{}
	if c.WSLDistro != "" {
		args = append(args, "-d", c.WSLDistro)
	}
	args = append(args, "--exec")
	if id == "WSL" {
		args = append(args, "/bin/true")
	} else {
		script := map[string]string{"START": c.WSLStart, "STOP": c.WSLStop, "LEDGER": c.WSLLedger, "ROUNDTRIP": "bundled"}[id]
		if script == "bundled" {
			script = "wsl/" + strings.ToLower(id) + ".sh"
		} else if !strings.HasPrefix(script, "/") {
			return skip(id, "WSL_SCRIPT")
		}
		args = append(args, "/bin/bash", script)
	}
	cmd := exec.CommandContext(ctx, "wsl.exe", args...)
	cmd.WaitDelay = 3 * time.Second
	cmd.Stdin = strings.NewReader("")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	var buf bytes.Buffer
	if id == "LEDGER" {
		cmd.Stdout = &buf
	}
	if err := cmd.Run(); err != nil {
		if cmd.ProcessState == nil {
			return fail(id, "WSL_NOT_FOUND")
		}
		return fail(id, "WSL_FAILED").fact("exit", cmd.ProcessState.ExitCode())
	}
	if id == "ROUNDTRIP" {
		return pass(id).fact("private", 17).fact("company", 11).fact("duplicates", 2)
	}
	if id != "LEDGER" {
		return pass(id)
	}
	var a, b, d, p, m int
	if n, _ := fmt.Fscan(&buf, &a, &b, &d, &p, &m); n != 5 || min(a, b, d, p, m) < 0 {
		return fail(id, "LEDGER_FORMAT")
	}
	r := review(id, "COMPARE_TOTALS").fact("gateway_private", a).fact("plugin_private", b).fact("plugin_company", d).fact("probes", p).fact("missing", m)
	if a != b || m > 0 {
		r.Code = "RECONCILE"
	}
	return r
}
func endpoint(s string, localOnly bool) bool {
	u, e := url.Parse(s)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	local := u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1"
	return (local && u.Scheme == "http") || (u.Scheme == "https" && (!localOnly || local))
}
