package tailnet

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/connect-orrery/orrery/core/proc"
)

// OrrerySetup brings a Tailscale for PCs that have none. It is built from
// Tailscale's own source code, without the app: a service of Windows does the
// work, and the same program is also the command. A Tailscale that the owner
// installed always comes first.

// Service is the name of Tailscale's service, whoever installed it.
const Service = "Tailscale"

// AdapterGUID is that of Tailscale's network adapter, the same on every PC.
const AdapterGUID = "{37217669-42DA-4657-A55B-0D995D328250}"

// BuiltIn is the program of the Tailscale that OrrerySetup brings.
func BuiltIn() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "tailscale", "tailscaled.exe")
}

// builtInRuns reports whether the service with the given command is that of
// BuiltIn.
func builtInRuns(service string) bool {
	return service != "" && strings.EqualFold(strings.Trim(service, `"`), BuiltIn())
}

// command prepares a tailscale command.
func command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := proc.Command(ctx, bin, args...)
	if bin == BuiltIn() {
		cmd.Env = append(os.Environ(), "TS_BE_CLI=1")
	}
	return cmd
}
