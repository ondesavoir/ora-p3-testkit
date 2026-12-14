//go:build !windows

package main

import (
	"context"
	"os/exec"
)

func batchCommand(ctx context.Context, path string, args []string) *exec.Cmd {
	return exec.CommandContext(ctx, path, args...)
}
func stopProcess(cmd *exec.Cmd) { cmd.Process.Kill() }
