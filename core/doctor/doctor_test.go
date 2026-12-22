package doctor

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

func healthy() Input {
	ready := true
	return Input{
		Tailnet:    tailnet.Status{Installed: true, BackendState: "Running", DNSName: "pc.example.ts.net.", IPs: []string{"100.64.0.1"}, HTTPS: true},
		Engine:     engine.ServerInfo{HostName: "PC", AppVersion: "1", VirtualDisplayDriverReady: &ready},
		EnginePort: engine.DefaultPort,
		Config:     engine.Config{Path: "sunshine.conf", Values: map[string]string{"origin_web_ui_allowed": "pc"}},
	}
}

func levels(checks []Check) map[string]Level {
	m := map[string]Level{}
	for _, c := range checks {
		m[c.ID] = c.Level
	}
	return m
}

func TestHealthyHostPasses(t *testing.T) {
	checks := Evaluate(healthy())
	if Failed(checks) {
		t.Fatalf("expected no failures: %+v", checks)
	}
	for _, c := range checks {
		if c.Level != OK {
			t.Fatalf("expected every check to be ok: %+v", c)
		}
	}
}

func TestAdminPageOpenToLANFails(t *testing.T) {
	in := healthy()
	in.Config.Values = map[string]string{}
	c := levels(Evaluate(in))
	if c["engine.admin-page"] != Fail {
		t.Fatalf("expected admin page check to fail, got %v", c)
	}
}

func TestHomeUseNeedsNoTailscale(t *testing.T) {
	in := healthy()
	in.Tailnet, in.Usage = tailnet.Status{}, state.UsageHome
	if checks := Evaluate(in); Failed(checks) {
		t.Fatalf("home use without Tailscale failed: %+v", checks)
	}
}

func TestMissingCertificatesWarn(t *testing.T) {
	in := healthy()
	in.Tailnet.HTTPS = false
	if c := levels(Evaluate(in)); c["tailscale.https"] != Warn || c["tailscale.connected"] != OK {
		t.Fatalf("unexpected levels: %v", c)
	}
}

func TestExpiryWarns(t *testing.T) {
	in := healthy()
	for days, want := range map[int]Level{170: "", 31: "", 29: Warn, 0: Warn} {
		when := time.Now().Add(time.Duration(days)*24*time.Hour + time.Hour)
		in.Tailnet.KeyExpiry = &when
		if got := levels(Evaluate(in))["tailscale.expiry"]; got != want {
			t.Errorf("%d days before Tailscale signs this host out: %q, want %q", days, got, want)
		}
	}
}

func TestUnattendedWarns(t *testing.T) {
	on, off := true, false
	in := healthy()
	for _, c := range []struct {
		usage state.Usage
		value *bool
		want  Level
	}{{state.UsageAnywhere, nil, ""}, {state.UsageAnywhere, &on, OK}, {state.UsageAnywhere, &off, Warn}, {state.UsageHome, &off, ""}} {
		in.Usage, in.Unattended = c.usage, c.value
		if got := levels(Evaluate(in))["tailscale.unattended"]; got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}

func TestMobileDataWarns(t *testing.T) {
	in := healthy()
	for _, c := range []struct {
		usage  state.Usage
		family string
		err    error
		want   Level
	}{
		{state.UsageAnywhere, "", nil, Warn},
		{state.UsageAnywhere, "both", nil, ""},
		{state.UsageAnywhere, "", engine.ErrNoConfig, ""},
		{state.UsageHome, "", nil, ""},
	} {
		in.Usage, in.ConfigErr = c.usage, c.err
		in.Config.Values["address_family"] = c.family
		if got := levels(Evaluate(in))["engine.mobile-data"]; got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}

func TestSleepWarns(t *testing.T) {
	in := healthy()
	in.SleepAfter = 30 * time.Minute
	if c := levels(Evaluate(in)); c["host.sleep"] != Warn {
		t.Fatalf("unexpected levels: %v", c)
	}
}

func TestTextsAreFilled(t *testing.T) {
	in := healthy()
	in.Config.Values = map[string]string{}
	in.Tailnet.HTTPS = false
	in.SleepAfter = time.Hour
	for _, c := range Evaluate(in) {
		if c.Summary == "" || strings.ContainsAny(c.Summary+c.Fix, "{}") {
			t.Errorf("%s: unfilled text %q / %q", c.ID, c.Summary, c.Fix)
		}
	}
}

// TestReportIsAnonymous fills every part of a host with something private and
// looks for it in the report, which people paste into public pages.
func TestReportIsAnonymous(t *testing.T) {
	const private = "Zoe"
	in := healthy()
	in.Usage, in.Unattended = state.UsageAnywhere, new(bool)
	in.Tailnet.HostName, in.Tailnet.DNSName, in.Tailnet.OwnerLogin, in.Tailnet.IPs = private, private+".example.ts.net.", private+"@example.com", []string{private}
	in.Tailnet.Devices = []tailnet.Device{{Name: private}}
	in.Tailnet.HTTPS = false
	in.Engine.HostName = private
	in.Config.Path, in.ConfigErr = "C:/Users/"+private, errors.New(private)
	in.EngineName, in.EngineVersion = "Vibepollo", "2.18.9"
	in.SleepAfter = 30 * time.Minute
	got := Report("1.2.3", in, Evaluate(in), []string{"tv, View only"})
	if strings.Contains(got, private) {
		t.Errorf("the report tells who the owner is:\n%s", got)
	}
	for _, want := range []string{"1.2.3", "Vibepollo 2.18.9", "Device     tv, View only", "warn tailscale.unattended: After a restart", "after 30 minutes"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing from:\n%s", want, got)
		}
	}
}

func TestLostAccessFails(t *testing.T) {
	for _, c := range []struct {
		err  error
		want Level
	}{
		{nil, OK}, {state.ErrNoEngineAccess, Fail}, {state.ErrAccessLost, Fail}, {engine.ErrCertMismatch, Fail},
		{fmt.Errorf("GET /api: %w", engine.ErrUnauthorized), Fail}, {context.DeadlineExceeded, ""},
	} {
		in := healthy()
		in.Access = &c.err
		if got := levels(Evaluate(in))["engine.access"]; got != c.want {
			t.Errorf("%v: got %q, want %q", c.err, got, c.want)
		}
	}
}

func TestMissingPieces(t *testing.T) {
	in := Input{
		EngineErr:  errors.New("connection refused"),
		EnginePort: engine.DefaultPort,
		ConfigErr:  engine.ErrNoConfig,
	}
	c := levels(Evaluate(in))
	if c["tailscale.installed"] != Fail || c["engine.reachable"] != Fail || c["engine.admin-page"] != Warn {
		t.Fatalf("unexpected levels: %v", c)
	}
}

func TestTailscaleNeedsLogin(t *testing.T) {
	in := healthy()
	in.Tailnet = tailnet.Status{Installed: true, BackendState: "NeedsLogin"}
	if levels(Evaluate(in))["tailscale.connected"] != Fail {
		t.Fatal("expected a signed-out tailnet to fail")
	}
}
