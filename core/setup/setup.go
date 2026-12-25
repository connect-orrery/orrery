// Package setup brings a Windows host to the state Orrery expects (the engine
// installed, locked down and reachable by Orrery, plus Tailscale when the owner
// also streams away from home) and can undo its changes.
package setup

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/secret"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/update"
)

// runKey and runValue start the desktop app when the user signs in.
const (
	runKey   = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	runValue = "Orrery"
)

// Autostart controls whether the desktop app at App starts when the user signs
// in. It then only shows its icon.
type Autostart struct {
	Sys System
	App string
}

// Enabled reports whether it starts at sign-in.
func (a Autostart) Enabled() bool {
	return a.Sys.Exec(context.Background(), "reg", "query", runKey, "/v", runValue) == nil
}

// SetEnabled turns starting at sign-in on or off.
func (a Autostart) SetEnabled(on bool) error {
	if on {
		return a.Sys.Exec(context.Background(), "reg", "add", runKey, "/v", runValue, "/t", "REG_SZ", "/d", `"`+a.App+`" background`, "/f")
	}
	return a.Sys.Exec(context.Background(), "reg", "delete", runKey, "/v", runValue, "/f")
}

// firewallRule keeps the internet's IPv6 addresses, 2000::/3, out of the engine
// once it listens on IPv6. A home router may let them through, unlike IPv4.
const (
	firewallRule = "Orrery: no internet IPv6 to the streaming engine"
	internetIPv6 = "2000::/3"
)

// lineRule lets the program for phones without Tailscale take packets from
// outside. Nothing else is let in by it.
const lineRule = "Orrery: phones with a key, without Tailscale"

// tailnetRule lets devices on the tailnet reach streaming and Orrery's page. While
// it is there, the built-in Tailscale does not add tailscaleRule, which lets them
// reach every program on this PC (installer/tailscale/own-rules.patch).
const (
	tailnetRule   = "Orrery: streaming and Orrery through Tailscale"
	tailscaleRule = "Tailscale-In"
)

// tvRule lets the TVs at home answer Orrery's search, which listens on the port of
// multicast DNS. Without a rule, Windows asks about Orrery at the first search. It
// blocks the whole program until somebody at the PC answers, also for phones that
// open Orrery's page through Tailscale.
const tvRule = "Orrery: answers from TVs at home"

// screenConf makes a device one more screen, and the main one. The engine only
// checks that layout, unless it is told to prepare the screen.
var screenConf = [][2]string{{"virtual_display_layout", "extended_primary"}, {"dd_configuration_option", "ensure_active"}}

// AdminUser is the engine admin account setup creates for Orrery.
const AdminUser = "orrery"

var (
	// ErrNotElevated means a pending step needs administrator rights.
	ErrNotElevated = errors.New("setup needs administrator rights: run it from an administrator terminal")
	// ErrCancelled means the user declined a step.
	ErrCancelled = errors.New("setup cancelled")
)

// Host is what setup observed about this machine.
type Host struct {
	Tailnet tailnet.Status
	Config  engine.Config
	// Leftover is the config that an engine left when it was uninstalled.
	Leftover engine.Config
	// Replace names the engine if Vibepollo has to take its place.
	Replace   string
	AdminPort int
	Service   string
	Exe       string
	StatePath string
	State     state.State
	// DesktopExe is orrery-desktop.exe beside Exe, or empty when it is not
	// installed; Autostart reports whether it starts at sign-in.
	DesktopExe string
	Autostart  bool
	// StartMenuLink is where the Start menu shortcut to the desktop app goes.
	StartMenuLink string
	// EngineLink is the engine's own Start menu shortcut, or empty when it has
	// none, and EngineLinkHidden whether the Start menu leaves it out.
	EngineLink       string
	EngineLinkHidden bool
	// FirewallRule reports whether firewallRule exists.
	FirewallRule bool
	// LineRule does the same for lineRule, TailnetRule for tailnetRule and TVRule
	// for tvRule.
	LineRule, TailnetRule, TVRule bool
	// Unattended reports whether the owner's phone may start jobs that need
	// administrator rights, and UnattendedComplete whether each has its task.
	Unattended, UnattendedComplete bool
	// AccessLost reports that the engine no longer takes what State holds for it.
	AccessLost bool
}

func (h Host) engineInstalled() bool { return h.Config.Path != "" }

// Observe inspects the machine.
func Observe(ctx context.Context, sys System) (Host, error) {
	var h Host
	h.Tailnet, _ = tailnet.Query(ctx)
	cfg, err := engine.FindConfig()
	switch {
	case errors.Is(err, engine.ErrNoConfig):
		h.Leftover, _ = engine.FindLeftover()
	case err != nil:
		return h, err
	default:
		h.Config, h.Replace = cfg, ToReplace(cfg)
	}
	h.AdminPort = h.Config.Port() + 1
	h.Service = engineService(ctx, sys)
	if link := engineLink(); fileExists(link) {
		h.EngineLink, h.EngineLinkHidden = link, isHidden(link)
	}
	h.FirewallRule, h.LineRule = hasRule(ctx, sys, firewallRule), hasRule(ctx, sys, lineRule)
	h.TailnetRule, h.TVRule = hasRule(ctx, sys, tailnetRule), hasRule(ctx, sys, tvRule)
	h.Unattended = update.UnattendedAllowed()
	h.UnattendedComplete = h.Unattended && update.UnattendedComplete()
	if h.Exe, err = os.Executable(); err != nil {
		return h, err
	}
	if desktop := filepath.Join(filepath.Dir(h.Exe), "orrery-desktop.exe"); fileExists(desktop) {
		h.DesktopExe = desktop
		h.Autostart = Autostart{sys, desktop}.Enabled()
		if dir, err := os.UserConfigDir(); err == nil {
			h.StartMenuLink = filepath.Join(dir, "Microsoft", "Windows", "Start Menu", "Programs", "Orrery.lnk")
		}
	}
	if h.StatePath, err = state.Path(); err != nil {
		return h, err
	}
	if h.State, err = state.Load(h.StatePath); err != nil {
		return h, err
	}
	h.AccessLost = h.State.Engine != nil && len(h.State.Engine.Token) > 0 && state.AccessLost(h.State.CheckAccess(ctx))
	return h, nil
}

// save changes what is saved. Orrery may run and save something else meanwhile.
func (h Host) save(change func(*state.State)) error {
	st, err := state.Load(h.StatePath)
	if err != nil {
		return err
	}
	change(&st)
	return state.Save(h.StatePath, st)
}

// engineService is the name of the installed engine's service, or empty.
func engineService(ctx context.Context, sys System) string {
	for _, name := range engine.ServiceNames {
		if sys.Exec(ctx, "sc.exe", "query", name) == nil {
			return name
		}
	}
	return ""
}

// Step is one change setup or uninstall can make.
type Step struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Done     bool   `json:"done"`
	Manual   bool   `json:"manual,omitempty"`
	Detail   string `json:"detail,omitempty"`
	elevated bool
	apply    func(context.Context) error
}

// Planner lists the steps for the observed host.
type Planner func(Host, *Run) []Step

// Run carries what one setup or uninstall run has done so far.
type Run struct {
	Sys System
	// Usage is the owner's choice for this run; empty keeps the saved one.
	Usage state.Usage
	// ReplaceEngine means the owner agrees that Vibepollo takes the place of
	// another engine.
	ReplaceEngine  bool
	restartPending bool
	retriedRestart bool
	// newAccount means the engine did not take the saved login after a restart
	// either, so it gets another one.
	newAccount bool
	// noTailscale means Tailscale could not be installed.
	noTailscale bool
	// tailnetRuleFailed means that Windows' firewall did not take tailnetRule, and
	// tvRuleFailed the same for tvRule.
	tailnetRuleFailed, tvRuleFailed bool
	// tailscaleRemoved means that this run took the built-in one away.
	tailscaleRemoved bool
	// windowsRestart means the engine's drivers need Windows to restart.
	windowsRestart bool
	// guestsBlocked means uninstall has blocked the guests.
	guestsBlocked bool
	// EngineGoes means the engine is uninstalled right after this. It is not
	// restarted, or its icon would come back for that moment.
	EngineGoes bool
	observe    func(context.Context) (Host, error)
}

// Options controls Execute.
type Options struct {
	// Confirm is asked before each step; returning false cancels.
	Confirm func(Step) bool
	// Started is told each step that begins.
	Started func(Step)
	// AdminSteps skips the steps that do not need administrator rights. They
	// may start programs or write to places that belong to the user.
	AdminSteps bool
}

// Execute applies the planner's pending steps one at a time, observing the
// host again after each so every step sees the machine as it now is. Manual
// steps are left for the user and returned.
func Execute(ctx context.Context, r *Run, observe func(context.Context) (Host, error), plan Planner, opts Options) ([]Step, error) {
	r.observe = observe
	// Each step takes one round, and some need a second one.
	for range 30 {
		h, err := observe(ctx)
		if err != nil {
			return nil, err
		}
		steps := plan(h, r)
		if opts.AdminSteps {
			steps = slices.DeleteFunc(steps, func(s Step) bool { return !s.elevated })
		}
		next := nextStep(steps)
		if next == nil {
			return manualSteps(steps), nil
		}
		if next.elevated && !r.Sys.Elevated() {
			return nil, ErrNotElevated
		}
		if opts.Confirm != nil && !opts.Confirm(*next) {
			return nil, ErrCancelled
		}
		if opts.Started != nil {
			opts.Started(*next)
		}
		if err := next.apply(ctx); err != nil {
			return nil, fmt.Errorf("%s: %w", next.Title, err)
		}
	}
	return nil, errors.New("setup did not finish after repeated steps")
}

func nextStep(steps []Step) *Step {
	for i := range steps {
		if !steps[i].Done && !steps[i].Manual {
			return &steps[i]
		}
	}
	return nil
}

func manualSteps(steps []Step) []Step {
	var out []Step
	for _, s := range steps {
		if s.Manual && !s.Done {
			out = append(out, s)
		}
	}
	return out
}

// usage is the choice setup works towards: this run's, else the saved one,
// else the one that installs nothing extra.
func (r *Run) usage(h Host) state.Usage {
	switch {
	case r.Usage != "":
		return r.Usage
	case h.State.Usage != "":
		return h.State.Usage
	case h.Tailnet.Installed:
		return state.UsageAnywhere
	default:
		return state.UsageHome
	}
}

// tailscaleSteps lists what streaming and managing the host away from home
// needs.
func tailscaleSteps(h Host, r *Run) []Step {
	steps := []Step{{
		// Streaming at home works without it, so it never holds up the rest,
		// and only a run in which the owner asks for it installs it.
		ID: "tailscale.install", Title: "Turn on the Tailscale that comes with Orrery",
		Done: h.Tailnet.Installed, Manual: r.Usage == "" || r.noTailscale, elevated: true,
		Detail: "It has no app of its own on this PC. To have the app, install Tailscale from https://tailscale.com/download instead.",
		apply: func(ctx context.Context) error {
			r.noTailscale = r.Sys.Exec(ctx, tailnet.BuiltIn(), "install-system-daemon") != nil ||
				r.Sys.Exec(ctx, "net", "start", tailnet.Service) != nil
			return nil
		},
	}, {
		ID: "tailscale.signin", Title: "Sign in to Tailscale",
		Done: h.Tailnet.Running(), Manual: true,
		Detail: "Open Orrery, choose Add a device and then a device that is somewhere else.",
	}}
	if h.Tailnet.Running() {
		steps = append(steps, Step{
			ID: "tailscale.https", Title: "Turn on HTTPS certificates in Tailscale",
			Done: h.Tailnet.HTTPS, Manual: true,
			Detail: "Open " + tailnet.DNSSettingsURL + " and choose Enable HTTPS. This host's name then appears in public certificate logs.",
		})
	}
	return steps
}

// SetupPlan lists the steps that make this host ready for Orrery.
func SetupPlan(h Host, r *Run) []Step {
	if h.Replace != "" && !r.ReplaceEngine {
		return []Step{{
			ID: "engine.other", Title: "Check the streaming engine", elevated: true,
			apply: func(context.Context) error {
				return fmt.Errorf("this PC has %s, which Orrery cannot work with. Run OrrerySetup, or orrery setup with --replace-engine, to put %s in its place. Its settings and paired devices stay", h.Replace, EngineName)
			},
		}}
	}
	usage := r.usage(h)
	title := "Set up for streaming at home"
	if usage == state.UsageAnywhere {
		title = "Set up for streaming at home and away"
	}
	steps := []Step{{
		ID: "usage", Title: title,
		Done: h.State.Usage == usage,
		apply: func(context.Context) error {
			return h.save(func(st *state.State) { st.Usage = usage })
		},
	}}
	steps = append(steps, Step{
		// Whoever lets a phone update Orrery trusts what a new version does.
		// This comes before the engine, which a phone may then restart even if
		// setting it up fails.
		ID: "update.jobs", Title: "Let the owner's phone start what this version can do",
		Done: !h.Unattended || h.UnattendedComplete, elevated: true,
		apply: func(ctx context.Context) error { return update.SetUnattended(ctx, true) },
	})
	if usage == state.UsageAnywhere {
		steps = append(steps, tailscaleSteps(h, r)...)
	}
	steps = append(steps, Step{
		ID: "engine.install", Title: engineInstallTitle(h),
		Done:     h.Replace == "" && (h.engineInstalled() || h.Service != ""),
		Detail:   engineInstallDetail(h),
		elevated: true,
		apply: func(ctx context.Context) error {
			// A setup that was interrupted may have left this very installer
			// running.
			already := func() bool { return engineService(ctx, r.Sys) != "" }
			dir := ""
			switch {
			case h.Replace != "":
				already = func() bool {
					now, err := r.observe(ctx)
					return err == nil && now.engineInstalled() && now.Replace == ""
				}
				// In the same folder Vibepollo finds the settings, the paired
				// devices and the certificate that they know this PC by.
				dir = h.Config.Dir()
				if err := h.save(func(st *state.State) { st.ReplacingEngine = true }); err != nil {
					return err
				}
				// The uninstaller of Sunshine can damage the PATH of Windows when
				// it takes these out itself.
				if err := r.Sys.LeavePath(dir, filepath.Join(dir, "tools")); err != nil {
					return err
				}
			case h.State.ReplacingEngine && h.Leftover.Path != "":
				dir = h.Leftover.Dir()
			}
			err := installEngine(ctx, r.Sys, EngineRelease, dir, already)
			if errors.Is(err, update.ErrRestart) {
				r.windowsRestart = true
				err = nil
			}
			if err != nil {
				return err
			}
			return h.save(func(st *state.State) { st.ReplacingEngine = false })
		},
	}, Step{
		// A new engine writes its settings when it first starts.
		ID: "engine.ready", Title: "Wait for the streaming engine",
		Done: h.engineInstalled(), elevated: true,
		apply: func(ctx context.Context) error {
			r.Sys.Exec(ctx, "net", "start", h.Service) // fails when it already runs
			return waitFor(ctx, settingsWait, func() (bool, error) {
				now, err := r.observe(ctx)
				return now.engineInstalled(), err
			})
		},
	})
	if !h.engineInstalled() {
		return steps
	}
	steps = append(steps, Step{
		ID: "windows.restart", Title: "Restart this PC",
		Done: !r.windowsRestart, Manual: true,
		Detail: "The streaming engine's virtual display works after a restart.",
	})
	steps = append(steps, Step{
		ID: "engine.admin-page", Title: "Limit the engine admin page to this PC",
		Done: h.Config.WebUIOrigin() == "pc", elevated: true,
		apply: func(context.Context) error {
			if h.State.PreviousWebUIOrigin == nil {
				prev := h.Config.Values["origin_web_ui_allowed"]
				if err := h.save(func(st *state.State) { st.PreviousWebUIOrigin = &prev }); err != nil {
					return err
				}
			}
			return r.writeConfig(h, confSet(h.Config.Text, "origin_web_ui_allowed", "pc"))
		},
	}, Step{
		ID: "engine.tray", Title: "Hide the engine's own icon beside the clock",
		Done:     !h.Config.TrayIcon(),
		Detail:   "Its menu and messages open the engine's admin page, which only Orrery can sign in to.",
		elevated: true,
		apply: func(context.Context) error {
			if h.State.PreviousTray == nil {
				prev := h.Config.Values["system_tray"]
				if err := h.save(func(st *state.State) { st.PreviousTray = &prev }); err != nil {
					return err
				}
			}
			return r.writeConfig(h, confSet(h.Config.Text, "system_tray", "disabled"))
		},
	}, Step{
		ID: "engine.screens", Title: "Leave this PC's screens on while a device is connected",
		Done:     h.Config.Values["virtual_display_mode"] != "" || slices.ContainsFunc(screenConf, func(kv [2]string) bool { return h.Config.Values[kv[0]] != "" }), // the owner's own choice stays
		Detail:   "A device then becomes one more screen, and the main one. Each device can be set to something else.",
		elevated: true,
		apply: func(context.Context) error {
			if err := h.save(func(st *state.State) { st.ScreensStayOn = true }); err != nil {
				return err
			}
			conf := h.Config.Text
			for _, kv := range screenConf {
				conf = confSet(conf, kv[0], kv[1])
			}
			return r.writeConfig(h, conf)
		},
	}, Step{
		ID: "engine.menu", Title: "Leave the engine out of the Start menu",
		Done:     h.EngineLink == "" || h.EngineLinkHidden,
		Detail:   "Its entry opens the same page. The engine runs by itself, and Orrery restarts it.",
		elevated: true,
		apply:    func(context.Context) error { return r.Sys.SetHidden(h.EngineLink, true) },
	})
	if usage == state.UsageAnywhere {
		steps = append(steps, mobileDataStep(h, r))
	}
	steps = append(steps, tailnetStep(h, r), tvStep(h, r), Step{
		ID: "engine.hook", Title: "Report streaming sessions to Orrery",
		Done:     hasHook(h.Config.Text, h.Exe),
		Detail:   fmt.Sprintf("Adds %s hook to the engine's global_prep_cmd; other entries are kept.", h.Exe),
		elevated: true,
		apply: func(context.Context) error {
			if inTempDir(h.Exe) {
				return fmt.Errorf("orrery is running from a temporary folder (%s); move it to a permanent folder and run setup again", h.Exe)
			}
			updated, err := setHook(h.Config.Text, h.Exe)
			if err != nil {
				return fmt.Errorf("reading global_prep_cmd: %w", err)
			}
			return r.writeConfig(h, updated)
		},
	}, Step{
		ID: "engine.account", Title: "Create the engine admin account for Orrery",
		Done:     h.State.Engine != nil && len(h.State.Engine.AdminPassword) > 0 && !h.AccessLost,
		Detail:   "Replaces the engine's current admin login with a random password that only Orrery keeps.",
		elevated: true,
		apply: func(ctx context.Context) error {
			password := rand.Text()
			sealed, err := secret.Protect([]byte(password))
			if err != nil {
				return err
			}
			// The engine makes its identity when it first starts. A login saved before
			// that would leave it without one, and no device could pair.
			if err := r.startEngine(ctx, h); err != nil {
				return err
			}
			if err := r.Sys.Exec(ctx, h.Config.Program(), "--creds", AdminUser, password); err != nil {
				return err
			}
			r.restartPending = true
			return h.save(func(st *state.State) {
				if st.Engine == nil {
					st.News = update.Latest.Version // nothing is new to a new owner
				}
				st.Engine = &state.Engine{Port: h.AdminPort, AdminUser: AdminUser, AdminPassword: sealed}
			})
		},
	}, restartStep(h, r), Step{
		ID: "engine.token", Title: "Pin the engine certificate and create Orrery's API token",
		Done:     h.State.Engine != nil && len(h.State.Engine.Token) > 0 && h.State.Engine.CertSHA256 != "" && h.State.Engine.ScopesVersion == engine.ScopesVersion,
		elevated: true,
		apply: func(ctx context.Context) error {
			if h.State.Engine == nil {
				return errors.New("the engine admin account has not been created")
			}
			// It may be a new engine, and the account from an earlier setup.
			if err := r.startEngine(ctx, h); err != nil {
				return err
			}
			fp, err := certFingerprint(h.Config.Dir())
			if err != nil {
				return err
			}
			password, err := secret.Unprotect(h.State.Engine.AdminPassword)
			if err != nil {
				return err
			}
			admin := engine.NewAdmin(h.AdminPort, fp, engine.BasicAuth(h.State.Engine.AdminUser, string(password)))
			token, err := admin.CreateToken(ctx, engine.OrreryScopes)
			if errors.Is(err, engine.ErrUnauthorized) && !r.retriedRestart {
				// The new admin account takes effect only after a restart.
				r.retriedRestart, r.restartPending = true, true
				return nil
			}
			if errors.Is(err, engine.ErrUnauthorized) && !r.newAccount {
				r.newAccount = true
				return h.save(func(st *state.State) { st.Engine = nil })
			}
			if err != nil {
				return err
			}
			sealed, err := secret.Protect([]byte(token))
			if err != nil {
				return err
			}
			access := *h.State.Engine
			access.CertSHA256, access.Token, access.ScopesVersion = hex.EncodeToString(fp[:]), sealed, engine.ScopesVersion
			return h.save(func(st *state.State) { st.Engine = &access })
		},
	})
	if h.DesktopExe != "" {
		steps = append(steps, Step{
			ID: "desktop.autostart", Title: "Start the Orrery desktop app when you sign in",
			// An update keeps the owner's choice. The shortcut comes last, so it
			// tells an update from a first setup.
			Done: h.Autostart || h.StartMenuLink != "" && fileExists(h.StartMenuLink),
			apply: func(context.Context) error {
				return Autostart{r.Sys, h.DesktopExe}.SetEnabled(true)
			},
		})
	}
	if h.DesktopExe != "" && h.StartMenuLink != "" {
		steps = append(steps, Step{
			ID: "desktop.shortcut", Title: "Add Orrery to the Start menu",
			Done: fileExists(h.StartMenuLink),
			apply: func(ctx context.Context) error {
				return r.Sys.Exec(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", shortcutScript(h.StartMenuLink, h.DesktopExe))
			},
		})
	}
	return steps
}

// mobileDataStep lets phones on mobile data reach the engine.
func mobileDataStep(h Host, r *Run) Step {
	return Step{
		ID: "engine.ipv6", Title: "Let phones on mobile data reach the engine",
		Done:     h.Config.IPv6(),
		Detail:   "Moonlight on an iPhone needs Tailscale's IPv6 address on many mobile networks. A firewall rule first blocks the internet's IPv6 addresses, then the engine listens on IPv6.",
		elevated: true,
		apply: func(ctx context.Context) error {
			// A rule left by a run that failed would be there twice.
			r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+firewallRule)
			if err := r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "add", "rule", "name="+firewallRule,
				"dir=in", "action=block", "profile=any", "program="+h.Config.Program(), "remoteip="+internetIPv6); err != nil {
				return err
			}
			return r.writeConfig(h, confSet(h.Config.Text, "address_family", "both"))
		},
	}
}

// tailnetStep replaces the rule of the built-in Tailscale, which lets its devices
// reach everything, with tailnetRule. Whatever else the owner lets through Windows'
// firewall stays open to them. A Tailscale that the owner installed keeps its own
// rule.
func tailnetStep(h Host, r *Run) Step {
	step := Step{
		ID: "tailnet.ports", Title: "Let devices away from home reach streaming and Orrery",
		Done:     !h.Tailnet.Installed || h.TailnetRule == h.Tailnet.BuiltIn,
		Manual:   r.tailnetRuleFailed, // everything works without it
		Detail:   "Adds a firewall rule for Tailscale. These devices reach another program on this PC only if you let it through Windows' firewall.",
		elevated: true,
		apply: func(ctx context.Context) error {
			remove := func(rule string) error {
				return r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+rule)
			}
			if !h.Tailnet.BuiltIn {
				r.tailnetRuleFailed = remove(tailnetRule) != nil
				return nil
			}
			if err := r.Sys.Exec(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", tailnetScript(h.Config.Port())); err != nil {
				remove(tailnetRule) // it may have come half way
				r.tailnetRuleFailed = true
				return nil
			}
			remove(tailscaleRule) // it is only there if somebody is signed in
			return nil
		},
	}
	if r.tailnetRuleFailed {
		step.Detail = "Windows' firewall did not take the change. Streaming works as before."
	} else if !h.Tailnet.BuiltIn {
		step.Title, step.Detail = "Remove the firewall rule for devices away from home", "The Tailscale on this PC is now one that you installed yourself. It has a rule of its own."
	}
	return step
}

// tvStep adds tvRule. Nothing listens on that port except during a search.
func tvStep(h Host, r *Run) Step {
	return Step{
		ID: "tv.search", Title: "Let TVs at home answer when Orrery looks for them",
		Done:     h.TVRule,
		Manual:   r.tvRuleFailed, // everything else works without it
		Detail:   "Adds a firewall rule for UDP port 5353, for Orrery and the home network only.",
		elevated: true,
		apply: func(ctx context.Context) error {
			r.tvRuleFailed = r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "add", "rule", "name="+tvRule,
				"dir=in", "action=allow", "protocol=UDP", "localport=5353", "remoteip=localsubnet", "program="+h.Exe) != nil
			return nil
		},
	}
}

// tailnetScript makes tailnetRule for an engine whose own port is port. It also
// lets devices ping this PC. The rule is for Tailscale's network adapter and not
// for its addresses, because internet providers and other VPNs use the same range.
// The adapter appears a moment after Tailscale has started. Without it, the rule
// would be for every network. netsh knows no rules for one adapter.
func tailnetScript(port int) string {
	tcp, udp := line.EnginePorts(port)
	list := func(ports []uint16) string {
		return strings.Trim(strings.ReplaceAll(fmt.Sprint(ports), " ", ","), "[]")
	}
	for _, p := range append([]int{tailnet.RedirectPort}, tailnet.PanelPorts...) {
		tcp = append(tcp, uint16(p))
	}
	script := "$ErrorActionPreference = 'Stop'; for ($i = 0; $i -lt 10; $i++) { $card = Get-NetAdapter | Where-Object InterfaceGuid -eq '" + tailnet.AdapterGUID + "'; if ($card) { break }; Start-Sleep 1 }; if (!$card) { throw 'no adapter' }"
	for _, open := range []string{"TCP -LocalPort " + list(tcp), "UDP -LocalPort " + list(udp), "ICMPv4 -IcmpType 8", "ICMPv6 -IcmpType 128"} {
		script += fmt.Sprintf("; New-NetFirewallRule -DisplayName '%s' -Direction Inbound -Action Allow -InterfaceAlias $card.Name -Protocol %s | Out-Null", tailnetRule, open)
	}
	return script
}

// restartStep makes the engine read its settings again.
func restartStep(h Host, r *Run) Step {
	return Step{
		ID: "engine.restart", Title: "Restart the engine service if its settings changed",
		Done: !r.restartPending, elevated: true,
		apply: func(ctx context.Context) error {
			if h.Service == "" {
				return errors.New("no engine service found")
			}
			r.restartPending = false
			return restartEngine(ctx, r.Sys, h.Service, h.Config.Port())
		},
	}
}

// MobileDataPlan lists only the steps that let phones on mobile data reach the
// engine, for a host that was set up for use at home. They leave Orrery's own
// state alone, because an administrator other than the owner may run them.
func MobileDataPlan(h Host, r *Run) []Step {
	if !h.engineInstalled() {
		return nil
	}
	return []Step{mobileDataStep(h, r), restartStep(h, r)}
}

// TailscalePlan lists only the steps that turn the built-in Tailscale on. They
// leave Orrery's own state alone, like MobileDataPlan.
func TailscalePlan(h Host, r *Run) []Step {
	r.Usage = state.UsageAnywhere
	return []Step{tailscaleSteps(h, r)[0], tailnetStep(h, r)}
}

// LinePlan lists only the step that lets phones without Tailscale through
// Windows' firewall. It leaves Orrery's own state alone, like MobileDataPlan.
func LinePlan(h Host, r *Run) []Step {
	return []Step{{
		ID: "line.firewall", Title: "Let phones with a key through Windows' firewall",
		Done: h.LineRule, elevated: true,
		apply: func(ctx context.Context) error {
			// The rule is for this program, and only as long as it listens.
			return r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "add", "rule", "name="+lineRule,
				"dir=in", "action=allow", "protocol=UDP", "program="+filepath.Join(filepath.Dir(h.Exe), line.Program))
		},
	}}
}

// AllowLine carries out LinePlan with administrator rights, unless that was done
// before. Windows asks the owner for permission first.
func AllowLine(ctx context.Context) error {
	if hasRule(ctx, OS{}, lineRule) {
		return nil
	}
	return runAsAdmin(ctx, "line --yes", errLine)
}

func hasRule(ctx context.Context, sys System, name string) bool {
	return sys.Exec(ctx, "netsh", "advfirewall", "firewall", "show", "rule", "name="+name) == nil
}

// InstallTailscale carries out TailscalePlan with administrator rights. Windows
// asks the owner for permission first.
func InstallTailscale(ctx context.Context) error {
	return runAsAdmin(ctx, "tailscale --yes", errTailscale)
}

var (
	errTailscale  = errors.New("Tailscale could not be installed. Download it from tailscale.com instead")
	errMobileData = errors.New("the streaming engine could not be changed. Restart this PC, then try again")
	errLine       = errors.New("Windows' firewall could not be changed. Restart this PC, then try again")
	errRepair     = errors.New("the repair did not work. Run OrrerySetup again")
)

// Repair carries out SetupPlan again, for an engine that was installed anew or
// that no longer takes Orrery's login. Windows asks the owner for permission
// first.
func Repair(ctx context.Context) error {
	owner, err := user.Current()
	if err != nil {
		return err
	}
	// Somebody else's administrator account has its own state, which must not
	// get the access.
	return runAsAdmin(ctx, "setup --yes --admin-steps --owner "+owner.Uid, errRepair)
}

// AllowMobileData carries out MobileDataPlan with administrator rights. Windows
// asks the owner for permission first.
func AllowMobileData(ctx context.Context) error {
	return runAsAdmin(ctx, "mobile-data --yes", errMobileData)
}

// runAsAdmin runs Orrery with administrator rights and args. It returns failed if
// that did not work, except for what the owner can do something about.
func runAsAdmin(ctx context.Context, args string, failed error) error {
	err := update.RunInstalled(ctx, args)
	if err == nil || errors.Is(err, update.ErrRefused) || errors.Is(err, update.ErrNotInstalled) {
		return err
	}
	return failed
}

// UninstallPlan lists the steps that undo setup's changes. The engine and a
// Tailscale that the owner installed stay.
func UninstallPlan(h Host, r *Run) []Step {
	passing := slices.DeleteFunc(slices.Clone(h.State.Devices), func(d state.Device) bool { return d.Until == nil && d.Limit == nil })
	steps := []Step{{
		// This comes first, while the engine runs. Nobody ends this later.
		ID: "guests.block", Title: "Take back what was only for a while",
		Done: len(passing) == 0 || r.guestsBlocked,
		apply: func(ctx context.Context) error {
			r.guestsBlocked = true
			admin, err := h.State.EngineAdmin()
			if err != nil || !h.engineInstalled() {
				return nil
			}
			if h.Service != "" {
				r.Sys.Exec(ctx, "net", "start", h.Service) // fails when it already runs
			}
			// The engine may still be starting. Until it answers devices, it says
			// that it has none.
			block := func() (bool, error) {
				if _, err := engine.Probe(ctx, h.Config.Port()); err != nil {
					return false, nil
				}
				clients, err := admin.Clients(ctx)
				for _, c := range clients {
					i := slices.IndexFunc(passing, func(d state.Device) bool { return d.ID == c.UUID })
					if i < 0 {
						continue
					}
					if limit := passing[i].Limit; limit != nil {
						admin.SetFit(ctx, c.UUID, limit.Fit, engine.Fit{})
					}
					if passing[i].Until != nil {
						err = errors.Join(err, admin.SetEnabled(ctx, c.UUID, false))
						admin.Disconnect(ctx, c.UUID)
					}
				}
				return err == nil || errors.Is(err, engine.ErrUnauthorized) || errors.Is(err, engine.ErrCertMismatch), nil
			}
			if waitFor(ctx, patience, block) != nil && h.Service != "" {
				// One that hangs answers after another start. The rest has to go
				// even if it never does.
				r.Sys.Exec(ctx, "net", "stop", h.Service)
				r.Sys.Exec(ctx, "net", "start", h.Service)
				waitFor(ctx, patience, block)
			}
			return nil
		},
	}}
	if !h.engineInstalled() {
		// An engine that comes back would look for Orrery.
		h.Config = h.Leftover
	}
	if h.Config.Path != "" {
		conf := h.Config.Text
		hooked := hasHook(conf, "")
		origin, tray, screens := h.State.PreviousWebUIOrigin, h.State.PreviousTray, h.State.ScreensStayOn
		// Setup turned IPv6 on only if its firewall rule is there.
		ipv6 := h.FirewallRule && h.Config.IPv6()
		steps = append(steps, Step{
			ID: "engine.config", Title: "Remove Orrery's hook and restore the engine's settings",
			Done: !hooked && origin == nil && tray == nil && !screens && !ipv6, elevated: true,
			apply: func(context.Context) error {
				if hooked {
					var err error
					if conf, err = setHook(conf, ""); err != nil {
						return err
					}
				}
				if origin != nil {
					conf = confSet(conf, "origin_web_ui_allowed", *origin)
				}
				if tray != nil {
					conf = confSet(conf, "system_tray", *tray)
				}
				if screens {
					for _, kv := range screenConf {
						if h.Config.Values[kv[0]] == kv[1] { // or the owner has changed it since
							conf = confSet(conf, kv[0], "")
						}
					}
				}
				if origin != nil || tray != nil || screens {
					if err := h.save(func(st *state.State) {
						st.PreviousWebUIOrigin, st.PreviousTray, st.ScreensStayOn = nil, nil, false
					}); err != nil {
						return err
					}
				}
				if ipv6 {
					conf = confSet(conf, "address_family", "")
				}
				return r.writeConfig(h, conf)
			},
		}, Step{
			ID: "engine.restart", Title: "Restart the engine service if its settings changed",
			Done: !r.restartPending || r.EngineGoes, elevated: true,
			apply: func(ctx context.Context) error {
				r.restartPending = false
				// The rest has to go even if the engine is gone or does not start.
				if h.Service != "" {
					r.Sys.Exec(ctx, "net", "stop", h.Service)
					r.Sys.Exec(ctx, "net", "start", h.Service)
				}
				return nil
			},
		}, Step{
			ID: "engine.backup", Title: "Delete the copy of the engine's earlier settings",
			Done: !fileExists(h.Config.Path + backupSuffix), elevated: true,
			apply: func(context.Context) error { return os.Remove(h.Config.Path + backupSuffix) },
		})
	}
	steps = append(steps, Step{
		ID: "engine.menu", Title: "Show the engine in the Start menu again",
		Done: !h.EngineLinkHidden, elevated: true,
		apply: func(context.Context) error { return r.Sys.SetHidden(h.EngineLink, false) },
	})
	// The rule goes last, after the engine has stopped listening on IPv6.
	steps = append(steps, Step{
		ID: "engine.firewall", Title: "Remove Orrery's firewall rule",
		Done: !h.FirewallRule, elevated: true,
		apply: func(ctx context.Context) error {
			return r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+firewallRule)
		},
	})
	steps = append(steps, Step{
		ID: "line.firewall", Title: "Take back the firewall's permission for phones without Tailscale",
		Done: !h.LineRule, elevated: true,
		apply: func(ctx context.Context) error {
			return r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+lineRule)
		},
	}, Step{
		ID: "tv.search", Title: "Remove the firewall rule for the search for TVs",
		Done: !h.TVRule, elevated: true,
		apply: func(ctx context.Context) error {
			return r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+tvRule)
		},
	})
	steps = append(steps, Step{
		ID: "update.unattended", Title: "Stop updates from a phone",
		Done: !h.Unattended, elevated: true,
		apply: func(ctx context.Context) error { return update.SetUnattended(ctx, false) },
	})
	steps = append(steps, Step{
		ID: "tailscale.remove", Title: "Sign out of the built-in Tailscale and remove it",
		Done: !h.Tailnet.BuiltIn || r.tailscaleRemoved, elevated: true,
		apply: func(ctx context.Context) error {
			// The rest has to go even if this does not work.
			r.tailscaleRemoved = true
			r.Sys.RemoveTailscale(ctx)
			return nil
		},
	}, Step{
		ID: "tailnet.ports", Title: "Remove the firewall rule for devices away from home",
		Done: !h.TailnetRule, elevated: true,
		apply: func(ctx context.Context) error {
			return r.Sys.Exec(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+tailnetRule)
		},
	})
	if h.StartMenuLink != "" && fileExists(h.StartMenuLink) {
		link := h.StartMenuLink
		steps = append(steps, Step{
			ID: "desktop.shortcut", Title: "Remove Orrery from the Start menu",
			apply: func(context.Context) error { return os.Remove(link) },
		})
	}
	if h.Autostart {
		steps = append(steps, Step{
			ID: "desktop.autostart", Title: "Stop starting the desktop app at sign-in",
			apply: func(context.Context) error { return Autostart{r.Sys, h.DesktopExe}.SetEnabled(false) },
		})
	}
	_, statErr := os.Stat(h.StatePath)
	steps = append(steps, Step{
		ID: "state.remove", Title: "Delete Orrery's saved engine access",
		Done:   errors.Is(statErr, os.ErrNotExist),
		Detail: "The engine keeps the admin password that only Orrery knew. To set your own, run \"sunshine.exe --creds NAME PASSWORD\" in the engine's folder as an administrator, then restart the engine.",
		apply: func(context.Context) error {
			key := filepath.Join(filepath.Dir(h.StatePath), state.TVKeyFile)
			if err := os.Remove(key); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return os.Remove(h.StatePath)
		},
	})
	return steps
}

// inTempDir reports whether path is inside the temporary directory, where the
// engine would later fail to find it.
func inTempDir(path string) bool {
	rel, err := filepath.Rel(os.TempDir(), path)
	return err == nil && !strings.HasPrefix(rel, "..")
}

func engineInstallTitle(h Host) string {
	if h.Replace != "" {
		return fmt.Sprintf("Replace %s with Vibepollo %s", h.Replace, EngineRelease.Version)
	}
	if h.engineInstalled() {
		return "Streaming engine is installed"
	}
	return "Install Vibepollo " + EngineRelease.Version
}

func engineInstallDetail(h Host) string {
	detail := fmt.Sprintf("Takes the file that came with OrrerySetup or downloads %s, and checks its SHA-256 before running it silently.", EngineRelease.URL)
	if h.Replace != "" {
		detail += fmt.Sprintf(" It uninstalls %s, whose settings and paired devices stay.", h.Replace)
	}
	return detail
}

// withoutDirs returns a PATH without dirs.
func withoutDirs(path string, dirs ...string) string {
	return strings.Join(slices.DeleteFunc(strings.Split(path, ";"), func(entry string) bool {
		entry = strings.TrimRight(strings.Trim(strings.TrimSpace(entry), `"`), `\/`)
		return slices.ContainsFunc(dirs, func(dir string) bool { return strings.EqualFold(entry, dir) })
	}), ";")
}

// quotes are the characters that end a single-quoted text in PowerShell.
var quotes = regexp.MustCompile("['\u2018-\u201b]")

// shortcutScript creates a Windows shortcut at link that starts target. The
// shell's own object takes every name, but only opens files that exist, while
// WScript.Shell fails on characters that Windows' language does not have.
func shortcutScript(link, target string) string {
	q := func(s string) string { return "'" + quotes.ReplaceAllString(s, "$0$0") + "'" }
	return "$ErrorActionPreference = 'Stop'; $f = New-Item -Force -ItemType File " + q(link) + `
try {
  $s = (New-Object -ComObject Shell.Application).NameSpace($f.DirectoryName).ParseName($f.Name).GetLink
  $s.Path = ` + q(target) + `; $s.Description = 'Orrery'; $s.Save()
} catch { $f.Delete(); throw }`
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// backupSuffix ends the name of the copy that writeConfig keeps.
const backupSuffix = ".orrery-backup"

// writeConfig replaces the engine's settings, which it then has to read again. The
// first time it keeps a copy of the original.
func (r *Run) writeConfig(h Host, data []byte) error {
	r.restartPending = true
	if backup := h.Config.Path + backupSuffix; !fileExists(backup) {
		if err := os.WriteFile(backup, h.Config.Text, 0o600); err != nil {
			return err
		}
	}
	return state.WriteFile(h.Config.Path, data)
}

// certFingerprint hashes the engine's certificate, which only administrators
// can read.
func certFingerprint(installDir string) ([32]byte, error) {
	data, err := os.ReadFile(filepath.Join(installDir, "config", "credentials", "cacert.pem"))
	if err != nil {
		return [32]byte{}, err
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		return [32]byte{}, errors.New("engine certificate is not a PEM certificate")
	}
	return sha256.Sum256(block.Bytes), nil
}

var errNotStarted = errors.New("the streaming engine is installed but has not started. Restart this PC, then run OrrerySetup again")

// settingsWait is how long a new engine has to write its settings.
var settingsWait = 90 * time.Second

// busyWait is how long setup waits for another installation to finish.
const busyWait = 10 * time.Minute

// startEngine starts the engine if it does not run, and waits until it answers.
func (r *Run) startEngine(ctx context.Context, h Host) error {
	if h.Service != "" {
		r.Sys.Exec(ctx, "net", "start", h.Service) // fails when it already runs
	}
	return waitForEngine(ctx, h.Config.Port())
}

func waitForEngine(ctx context.Context, port int) error {
	return waitFor(ctx, patience, func() (bool, error) {
		_, err := engine.Probe(ctx, port)
		return err == nil, nil
	})
}

// restartEngine starts the engine's service again, or starts it if it does not run,
// and waits until the engine answers.
func restartEngine(ctx context.Context, sys System, service string, port int) error {
	sys.Exec(ctx, "net", "stop", service) // fails when it does not run
	if sys.Exec(ctx, "net", "start", service) != nil {
		return errNotStarted
	}
	return waitForEngine(ctx, port)
}

// patience is how long the engine may take to start. A slow PC takes a while to try
// out its graphics card.
var patience = 90 * time.Second

// waitFor asks once a second whether the engine is ready, but not longer than
// limit.
func waitFor(ctx context.Context, limit time.Duration, ready func() (bool, error)) error {
	deadline := time.Now().Add(limit)
	for {
		if ok, err := ready(); ok || err != nil {
			return err
		}
		if time.Now().After(deadline) {
			return errNotStarted
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
