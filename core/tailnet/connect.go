package tailnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/proc"
)

// signInHost is where Tailscale lets people sign in.
const signInHost = "login.tailscale.com"

// signInWait is how long the owner may take to sign in.
const signInWait = 15 * time.Minute

// Connect turns Tailscale on. If nobody is signed in, it returns the address
// where the owner does that, and Tailscale connects by itself afterwards. From
// then on it also connects while nobody is signed in to Windows.
func Connect(ctx context.Context) (signIn string, err error) {
	bin, ok := cliPath()
	if !ok {
		return "", ErrNotInstalled
	}
	signIn, err = up(ctx, bin, "up", "--json", "--unattended")
	if err != nil {
		if args := everySetting(err.Error()); args != nil {
			return up(ctx, bin, args...)
		}
	}
	return signIn, err
}

// everySetting returns the arguments that Tailscale asks for, or nil. "tailscale
// up" refuses to run unless it names every setting that somebody has changed, and
// then says which command would.
func everySetting(problem string) []string {
	_, command, ok := strings.Cut(problem, "\ttailscale up ")
	if !ok || strings.ContainsAny(command, "\"'\\") {
		return nil
	}
	return append([]string{"up"}, strings.Fields(command)...)
}

// up runs Tailscale with args, until it is connected or names an address to sign
// in at.
func up(ctx context.Context, bin string, args ...string) (signIn string, err error) {
	// The command goes on until the owner has signed in.
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), signInWait)
	cmd := proc.Command(ctx, bin, args...)
	var problem strings.Builder
	cmd.Stderr = &problem
	out, err := cmd.StdoutPipe()
	if err != nil {
		stop()
		return "", err
	}
	if err := cmd.Start(); err != nil {
		stop()
		return "", err
	}
	answer := make(chan string, 1)
	ended := make(chan error, 1)
	go func() {
		defer stop()
		readSignIn(out, answer)
		ended <- cmd.Wait()
	}()
	select {
	case signIn = <-answer:
		return signIn, checkSignIn(signIn)
	case err := <-ended:
		if err != nil {
			if text := strings.TrimSpace(problem.String()); text != "" {
				err = errors.New(text)
			}
			return "", fmt.Errorf("tailscale up: %w", err)
		}
		return "", nil
	}
}

// readSignIn reads what "tailscale up --json" prints until it ends, and answers
// with the first address to sign in at.
func readSignIn(r io.Reader, answer chan<- string) {
	found := false
	for dec := json.NewDecoder(r); ; {
		var line struct{ AuthURL string }
		if dec.Decode(&line) != nil {
			io.Copy(io.Discard, r)
			return
		}
		if line.AuthURL != "" && !found {
			found = true
			answer <- line.AuthURL
		}
	}
}

// checkSignIn makes sure that a browser is only sent to Tailscale.
func checkSignIn(address string) error {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host != signInHost {
		return fmt.Errorf("%q is not a page of Tailscale", address)
	}
	return nil
}

// WingetInstall are the arguments that make winget install Tailscale.
var WingetInstall = []string{"install", "--id", "Tailscale.Tailscale", "-e", "--silent",
	"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity"}

// Install installs Tailscale. Windows asks the owner for permission.
func Install(ctx context.Context) error { return proc.Command(ctx, "winget", WingetInstall...).Run() }
