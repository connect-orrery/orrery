package setup

import (
	"context"
	"fmt"

	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// System performs the privileged operations setup needs. It is an interface
// so tests can run setup without changing the machine.
type System interface {
	// Elevated reports whether the process runs with administrator rights.
	Elevated() bool
	// Exec runs a program and returns its combined output on failure.
	Exec(ctx context.Context, name string, args ...string) error
	// LeavePath takes dirs out of the PATH of Windows.
	LeavePath(dirs ...string) error
	// SetHidden hides a file or shows it again. The Start menu leaves hidden
	// shortcuts out.
	SetHidden(path string, on bool) error
	// RemoveTailscale takes the built-in Tailscale away.
	RemoveTailscale(ctx context.Context) error
}

// OS is the real System.
type OS struct{}

// RemoveTailscale is tailnet.Remove.
func (OS) RemoveTailscale(ctx context.Context) error { return tailnet.Remove(ctx) }

// Exec runs name with args.
func (OS) Exec(ctx context.Context, name string, args ...string) error {
	out, err := proc.Command(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, consoleText(out))
	}
	return nil
}
