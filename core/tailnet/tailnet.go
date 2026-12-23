// Package tailnet reports the state of the local Tailscale node.
//
// It reads state through the tailscale CLI's JSON output rather than linking
// Tailscale's client libraries.
package tailnet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Pages the owner visits to finish setting up Tailscale.
const (
	DownloadURL    = "https://tailscale.com/download"
	DNSSettingsURL = "https://login.tailscale.com/admin/dns"
	// MachinesURL is where they share this host with someone else.
	MachinesURL = "https://login.tailscale.com/admin/machines"
)

// Status is the subset of the local node's state that Orrery uses.
type Status struct {
	Installed bool `json:"installed"`
	// BuiltIn means that it is the Tailscale that OrrerySetup brought.
	BuiltIn bool   `json:"builtIn,omitempty"`
	Version string `json:"version,omitempty"`
	// Latest is a newer version of Tailscale, or empty. The one that OrrerySetup
	// brought gets its updates with Orrery.
	Latest       string   `json:"latest,omitempty"`
	BackendState string   `json:"backendState,omitempty"`
	HostName     string   `json:"hostName,omitempty"`
	DNSName      string   `json:"dnsName,omitempty"`
	IPs          []string `json:"ips,omitempty"`
	// OwnerLogin is the user this node is signed in as. It is empty for
	// tagged nodes, which have no user.
	OwnerLogin string `json:"ownerLogin,omitempty"`
	Peers      int    `json:"peers"`
	// HTTPS reports whether the tailnet can issue this node a certificate.
	HTTPS bool `json:"https"`
	// KeyExpiry is when Tailscale signs this node out, or nil for never.
	KeyExpiry *time.Time `json:"keyExpiry,omitempty"`
	// Devices are the owner's other devices on the tailnet.
	Devices []Device `json:"devices,omitempty"`
}

// Device is another tailnet device signed in as this node's owner.
type Device struct {
	Name   string `json:"name"`
	OS     string `json:"os"`
	Online bool   `json:"online"`
}

// Running reports whether the node is logged in and connected.
func (s Status) Running() bool { return s.BackendState == "Running" }

// Query runs `tailscale status --json`. A machine without Tailscale yields a
// Status with Installed set to false and no error.
func Query(ctx context.Context) (Status, error) {
	out, err := run(ctx, "status", "--json")
	if errors.Is(err, ErrNotInstalled) {
		return Status{}, nil
	}
	s := Status{Installed: true}
	if err == nil || len(out) > 0 {
		s, err = parseStatus(out)
	}
	if bin, _ := cliPath(); bin == BuiltIn() {
		s.BuiltIn, s.Latest = true, ""
	}
	return s, err
}

func parseStatus(data []byte) (Status, error) {
	var raw struct {
		BackendState string
		Self         *struct {
			HostName     string
			DNSName      string
			TailscaleIPs []string
			UserID       int64
			Tags         []string
			KeyExpiry    *time.Time
		}
		Peer map[string]struct {
			DNSName string
			OS      string
			Online  bool
			UserID  int64
			Tags    []string
		}
		User          map[string]struct{ LoginName string }
		CertDomains   []string
		Version       string
		ClientVersion struct{ LatestVersion string }
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Status{Installed: true}, fmt.Errorf("tailscale status: %w", err)
	}
	s := Status{Installed: true, BackendState: raw.BackendState, Latest: raw.ClientVersion.LatestVersion, Peers: len(raw.Peer), HTTPS: len(raw.CertDomains) > 0}
	s.Version, _, _ = strings.Cut(raw.Version, "-")
	if raw.Self != nil {
		s.HostName = raw.Self.HostName
		s.DNSName = raw.Self.DNSName
		s.IPs = raw.Self.TailscaleIPs
		s.KeyExpiry = raw.Self.KeyExpiry
		if len(raw.Self.Tags) == 0 {
			s.OwnerLogin = raw.User[strconv.FormatInt(raw.Self.UserID, 10)].LoginName
			for _, p := range raw.Peer {
				if p.UserID == raw.Self.UserID && len(p.Tags) == 0 {
					// iPhones report "localhost" as their host name, so use the
					// name they have on the tailnet.
					name, _, _ := strings.Cut(p.DNSName, ".")
					s.Devices = append(s.Devices, Device{Name: name, OS: p.OS, Online: p.Online})
				}
			}
			slices.SortFunc(s.Devices, func(a, b Device) int { return strings.Compare(a.Name, b.Name) })
		}
	}
	return s, nil
}

// Program is the Tailscale that only an administrator can change, and so the
// only one that may run with administrator rights.
func Program() string { return filepath.Join(os.Getenv("ProgramFiles"), "Tailscale", "tailscale.exe") }

// cliPath finds the tailscale command. One that somebody put on the PATH comes
// last, because setup runs it with administrator rights.
func cliPath() (string, bool) {
	usual := ""
	switch runtime.GOOS {
	case "windows":
		usual = Program()
	case "darwin":
		usual = "/Applications/Tailscale.app/Contents/MacOS/Tailscale"
	}
	if _, err := os.Stat(usual); err == nil {
		return usual, true
	}
	if builtInRuns(serviceCommand()) {
		return BuiltIn(), true
	}
	p, err := exec.LookPath("tailscale")
	return p, err == nil
}

// run runs a tailscale command and returns what it prints.
func run(ctx context.Context, args ...string) ([]byte, error) {
	bin, ok := cliPath()
	if !ok {
		return nil, ErrNotInstalled
	}
	out, err := command(ctx, bin, args...).Output()
	if exit := new(exec.ExitError); errors.As(err, &exit) {
		err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(exit.Stderr))
	}
	if err != nil {
		err = fmt.Errorf("tailscale %s: %w", args[0], err)
	}
	return out, err
}
