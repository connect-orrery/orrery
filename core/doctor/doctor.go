// Package doctor turns observed host state into a list of health checks.
package doctor

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// Level is the outcome of a check.
type Level string

const (
	OK   Level = "ok"
	Warn Level = "warn"
	Fail Level = "fail"
)

// Check is one health check result. Fix, when set, tells the user what to do.
type Check struct {
	ID      string `json:"id"`
	Level   Level  `json:"level"`
	Summary string `json:"summary"`
	Fix     string `json:"fix,omitempty"`
	// SummaryText and FixText are the texts before {name} placeholders are
	// filled from Args, so that a UI can translate them.
	SummaryText string            `json:"summaryText"`
	FixText     string            `json:"fixText,omitempty"`
	Args        map[string]string `json:"args,omitempty"`
}

// newCheck fills summary and fix from args, which are name and value pairs.
func newCheck(id string, level Level, summary, fix string, args ...string) Check {
	c := Check{ID: id, Level: level, SummaryText: summary, FixText: fix}
	var pairs []string
	for i := 0; i+1 < len(args); i += 2 {
		if c.Args == nil {
			c.Args = map[string]string{}
		}
		c.Args[args[i]] = args[i+1]
		pairs = append(pairs, "{"+args[i]+"}", args[i+1])
	}
	r := strings.NewReplacer(pairs...)
	c.Summary, c.Fix = r.Replace(summary), r.Replace(fix)
	return c
}

// Input is everything the checks look at. Each probe's error is kept next to
// its result so the checks can explain failures.
type Input struct {
	Tailnet    tailnet.Status
	TailnetErr error
	Engine     engine.ServerInfo
	EngineErr  error
	// EngineName and EngineVersion are those of the installed engine. A running
	// one only tells the version of the protocol it speaks.
	EngineName, EngineVersion string
	// Access is what came of signing in to the engine, or nil if nobody tried.
	// Only Examine does.
	Access     *error
	EnginePort int
	Config     engine.Config
	ConfigErr  error
	Usage      state.Usage
	// Unattended is whether Tailscale also connects while nobody is signed in
	// to this host, or nil if that is not known. Only Examine finds out.
	Unattended *bool
	// SleepAfter is when the host goes to sleep by itself; zero is never.
	SleepAfter time.Duration
	// KeepAwake says that Orrery keeps the host from doing so.
	KeepAwake bool
	// Line says that a phone has a key to get in from outside without Tailscale.
	Line bool
}

// MobileDataOff reports whether the engine listens only on IPv4, so that a phone
// on many mobile networks cannot stream.
func (in Input) MobileDataOff() bool { return in.ConfigErr == nil && !in.Config.IPv6() }

// Evaluate runs every check in a stable order.
func Evaluate(in Input) []Check {
	checks := tailnetChecks(in)
	checks = append(checks, engineChecks(in)...)
	if in.Usage == state.UsageAnywhere && in.MobileDataOff() {
		checks = append(checks, newCheck("engine.mobile-data", Warn,
			"A phone on mobile data may not be able to stream from this PC.", "Run: orrery mobile-data"))
	}
	if in.SleepAfter > 0 && !in.KeepAwake {
		checks = append(checks, newCheck("host.sleep", Warn,
			"This PC goes to sleep after {minutes} minutes without use, and then no screen can connect.",
			"Turn on “Keep this PC awake” in Orrery's settings.",
			"minutes", strconv.Itoa(int(in.SleepAfter.Minutes()))))
	}
	return checks
}

// expiryNotice is how long before Tailscale signs this host out the owner hears
// of it. After that only somebody at this host can sign it in again.
const expiryNotice = 30 * 24 * time.Hour

// Failed reports whether any check failed.
func Failed(checks []Check) bool {
	for _, c := range checks {
		if c.Level == Fail {
			return true
		}
	}
	return false
}

func tailnetChecks(in Input) []Check {
	s := in.Tailnet
	const connected = "tailscale.connected"
	switch {
	case in.Usage == state.UsageHome:
		return []Check{newCheck("usage.home", OK, "Set up for home use, which does not need Tailscale.", "")}
	case in.Line && (!s.Installed || s.BackendState == "NeedsLogin"):
		return []Check{newCheck("line", OK, "Phones with a key of their own reach this PC from outside without Tailscale.", "")}
	case !s.Installed:
		return []Check{newCheck("tailscale.installed", Fail, "Tailscale is turned off.",
			"Run: orrery tailscale")}
	case in.TailnetErr != nil:
		return []Check{newCheck(connected, Fail, "Tailscale is installed but not responding.",
			"Start the Tailscale service, then run orrery doctor again.")}
	case s.BackendState == "NeedsLogin":
		return []Check{newCheck(connected, Fail, "Tailscale needs you to sign in.", "Open Orrery on this PC and sign in there.")}
	case !s.Running():
		return []Check{newCheck(connected, Warn, "Tailscale is {state}.", "Open Orrery on this PC and turn it on there.", "state", s.BackendState)}
	}
	checks := []Check{newCheck(connected, OK, "Connected to the tailnet as {name} ({addresses}).", "",
		"name", strings.TrimSuffix(s.DNSName, "."), "addresses", strings.Join(s.IPs, ", "))}
	if !s.HTTPS {
		checks = append(checks, newCheck("tailscale.https", Warn,
			"HTTPS certificates are off in your tailnet, so your phone cannot open this panel.",
			"Turn on HTTPS Certificates at {url}", "url", tailnet.DNSSettingsURL))
	}
	if s.KeyExpiry != nil {
		if left := time.Until(*s.KeyExpiry); left < expiryNotice {
			checks = append(checks, newCheck("tailscale.expiry", Warn,
				"Tailscale will soon sign this PC out, and then it can't be reached from outside. Days left: {days}.",
				"Open the menu next to this PC at {url} and choose “Disable key expiry”.",
				"days", strconv.Itoa(max(0, int(left.Hours()/24))), "url", tailnet.MachinesURL))
		}
	}
	switch on := in.Unattended; {
	case on == nil:
	case *on:
		checks = append(checks, newCheck("tailscale.unattended", OK,
			"This PC also connects to the tailnet after a restart, before anybody signs in to Windows.", ""))
	default:
		checks = append(checks, newCheck("tailscale.unattended", Warn,
			"After a restart, this PC can't be reached from outside until somebody signs in to Windows here.",
			"Open Orrery on this PC and turn it on there."))
	}
	return checks
}

func engineChecks(in Input) []Check {
	var checks []Check
	if in.EngineErr != nil {
		checks = append(checks, newCheck("engine.reachable", Fail, "No streaming engine answered on 127.0.0.1:{port}.",
			"Restart this PC. If that does not help, run OrrerySetup again.", "port", strconv.Itoa(in.EnginePort)))
	} else {
		version := in.EngineVersion
		if version == "" {
			version = in.Engine.AppVersion
		}
		checks = append(checks, newCheck("engine.reachable", OK, "The streaming engine on {host} is running (version {version}).", "", "host", in.Engine.HostName, "version", version))
		if in.Access != nil {
			const id = "engine.access"
			switch err := *in.Access; {
			case err == nil:
				checks = append(checks, newCheck(id, OK, "Orrery can sign in to the streaming engine.", ""))
			case errors.Is(err, state.ErrNoEngineAccess) || state.AccessLost(err):
				checks = append(checks, newCheck(id, Fail, "Orrery can't sign in to the streaming engine, so it can't show or change your devices.", "Run OrrerySetup again."))
			}
		}
		if ready := in.Engine.VirtualDisplayDriverReady; ready != nil {
			c := newCheck("engine.virtual-display", OK, "The virtual display driver is ready.", "")
			if !*ready {
				c = newCheck(c.ID, Warn, "The virtual display driver is not ready.", "Restart this PC once, which a new engine needs. If that does not help, reinstall the engine with its virtual display driver.")
			}
			checks = append(checks, c)
		}
	}
	return append(checks, webUICheck(in))
}

func webUICheck(in Input) Check {
	const id = "engine.admin-page"
	switch {
	case errors.Is(in.ConfigErr, engine.ErrNoConfig):
		return newCheck(id, Warn, "The engine's settings were not found, so who can open its admin page is unknown.", "")
	case in.ConfigErr != nil:
		return newCheck(id, Warn, "The engine's settings at {path} could not be read: {error}", "", "path", in.Config.Path, "error", in.ConfigErr.Error())
	case in.Config.WebUIOrigin() == "pc":
		return newCheck(id, OK, "The engine's admin page only accepts this PC.", "")
	default:
		return newCheck(id, Fail, "The engine's admin page is open to the {origin}.",
			"Set origin_web_ui_allowed = pc in {path}, then restart the engine.",
			"origin", strings.ToUpper(in.Config.WebUIOrigin()), "path", in.Config.Path)
	}
}

// Examine runs every check on this host. It also returns what they looked at.
func Examine(ctx context.Context) (Input, []Check) {
	in := Gather(ctx)
	if in.Tailnet.Running() {
		if on, ok := tailnet.Unattended(ctx); ok {
			in.Unattended = &on
		}
	}
	if in.EngineErr == nil {
		st, _ := state.Open()
		err := st.CheckAccess(ctx)
		in.Access = &err
	}
	return in, Evaluate(in)
}

// Gather probes this host for what the checks look at. It is called every few
// seconds, so it leaves out what only Examine needs.
func Gather(ctx context.Context) Input {
	var in Input
	in.Tailnet, in.TailnetErr = tailnet.Query(ctx)
	in.Config, in.ConfigErr = engine.FindConfig()
	in.EngineName, in.EngineVersion = engine.Installed(in.Config)
	in.EnginePort = in.Config.Port()
	in.Engine, in.EngineErr = engine.Probe(ctx, in.EnginePort)
	in.SleepAfter, _ = sleepAfter()
	st, _ := state.Open() // one that cannot be read counts as empty
	in.Usage, in.KeepAwake = st.Usage, st.Settings.KeepAwake
	in.Line = slices.ContainsFunc(st.Devices, func(d state.Device) bool { return d.Line != nil })
	return in
}
