package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

//go:embed wsl/managed.mjs
var managedHarness []byte

const labHash = "866d6540975e27276ae92be427bbf32e994efb60a9ce80e09a1a23d7987c0ba0"

func managedLab(pkg string) bool {
	deno, err := exec.LookPath("deno")
	if err != nil {
		fmt.Println("DENO FAIL")
		return false
	}
	pkg, err = filepath.Abs(pkg)
	if err != nil {
		return false
	}
	root, err := os.MkdirTemp("", "ora-lab-")
	if err != nil {
		fmt.Println("TEMP FAIL")
		return false
	}
	defer os.RemoveAll(root)
	if why := stagePlugin(pkg, root); why != "" {
		fmt.Println("PACKAGE FAIL", why)
		return false
	}
	b, err := os.ReadFile(filepath.Join(root, "main.js"))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != labHash {
		fmt.Println("PACKAGE FAIL BUNDLE_MISMATCH")
		return false
	}
	if os.WriteFile(filepath.Join(root, "managed.mjs"), managedHarness, 0600) != nil {
		fmt.Println("TEMP FAIL")
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, deno, "run", "--no-config", "--no-prompt", "--cached-only", "--allow-read=.,"+deno, "--allow-write=.", "--allow-env=SystemRoot", "--allow-net=127.0.0.1", "--allow-run="+deno, "managed.mjs")
	switch mode := os.Getenv("P3_MOCK_CASE"); mode {
	case "trace", "fault", "no-replay", "refuse":
		cmd.Args = append(cmd.Args, mode)
	}
	cmd.Dir = root
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "DENO_DIR=" + filepath.Join(root, "cache"), "DENO_NO_UPDATE_CHECK=1"}
	cmd.Stdout = os.Stdout
	if cmd.Run() != nil {
		fmt.Println("HOST FAIL")
		return false
	}
	return true
}
