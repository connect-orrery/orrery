//go:build !windows

// Package proc starts other programs without showing console windows.
package proc

import (
	"context"
	"os/exec"
)

// Command is exec.CommandContext: only Windows opens console windows.
func Command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, bin, args...)
}

// RunOutside is for Windows hosts.
func RunOutside() (code int, ok bool) { return 0, false }
