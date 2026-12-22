package tailnet

import (
	"context"
	"fmt"
	"strings"

	"github.com/connect-orrery/orrery/core/proc"
)

// On Windows, Tailscale connects only while somebody is signed in to Windows,
// unless it runs unattended. A PC that restarts by itself for an update is
// otherwise out of reach from outside until somebody comes home.

// Unattended reports whether Tailscale also connects while nobody is signed in.
// ok is false if it does not say, as older versions and other systems do not.
func Unattended(ctx context.Context) (on, ok bool) {
	bin, found := cliPath()
	if !found {
		return false, false
	}
	out, err := proc.Command(ctx, bin, "get", "unattended").Output()
	if err != nil {
		return false, false
	}
	return parseUnattended(string(out))
}

func parseUnattended(out string) (on, ok bool) {
	switch strings.TrimSpace(out) {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	return false, false
}

// SetUnattended makes Tailscale connect while nobody is signed in, too. It needs
// no administrator rights.
func SetUnattended(ctx context.Context) error {
	bin, ok := cliPath()
	if !ok {
		return ErrNotInstalled
	}
	if out, err := proc.Command(ctx, bin, "set", "--unattended").CombinedOutput(); err != nil {
		return fmt.Errorf("tailscale set: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
