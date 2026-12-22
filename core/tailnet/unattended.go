package tailnet

import (
	"context"
	"strings"
)

// On Windows, Tailscale connects only while somebody is signed in to Windows,
// unless it runs unattended. A PC that restarts by itself for an update is
// otherwise out of reach from outside until somebody comes home.

// Unattended reports whether Tailscale also connects while nobody is signed in.
// ok is false if it does not say, as older versions and other systems do not.
func Unattended(ctx context.Context) (on, ok bool) {
	out, _ := run(ctx, "get", "unattended")
	return parseUnattended(string(out))
}

func parseUnattended(out string) (on, ok bool) {
	out = strings.TrimSpace(out)
	return out == "true", out == "true" || out == "false"
}

// SetUnattended makes Tailscale connect while nobody is signed in, too. It needs
// no administrator rights.
func SetUnattended(ctx context.Context) error {
	_, err := run(ctx, "set", "--unattended")
	return err
}
