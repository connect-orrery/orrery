package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/update"
)

// TestInstalled goes through the life of an installation with the installer that
// ORRERY_TEST_INSTALLER names. It takes the PC over, so it only runs on one that
// has neither an engine nor Orrery yet. The installer has to be older than the
// latest release, to which it updates itself. ORRERY_TEST_PART is one of the parts
// below and leaves out the others, so that several PCs can share the work.
func TestInstalled(t *testing.T) {
	installer := os.Getenv("ORRERY_TEST_INSTALLER")
	if installer == "" {
		t.Skip("ORRERY_TEST_INSTALLER names no installer")
	}
	statePath, err := state.Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := emptyPC(statePath); err != nil {
		t.Fatal(err)
	}
	go keepRunning(t.Context())
	p := &installation{installer: installer, folder: filepath.Join(os.Getenv("ProgramFiles"), "Orrery"),
		checker: checker{statePath: statePath, devices: map[string]*moonlight{}}}
	p.program = filepath.Join(p.folder, "orrery.exe")
	const use, update, remove = "use", "update", "remove"
	every := []string{use, update, remove}
	part := os.Getenv("ORRERY_TEST_PART")
	if part != "" && !slices.Contains(every, part) {
		t.Fatalf("ORRERY_TEST_PART is %q, not one of %v", part, every)
	}
	for _, step := range []struct {
		parts []string
		name  string
		do    func(context.Context) error
	}{
		{every, "the installer sets this PC up", p.install},
		{every, "devices pair", p.pairDevices},
		{[]string{use, update}, "a real Moonlight pairs", p.pairMoonlight},
		{[]string{use}, "it shows this PC, also after leaving", func(ctx context.Context) error { return p.picture(ctx, pauses()...) }},
		{[]string{use}, "every command answers", p.commands},
		{[]string{use}, "an AI sees the devices", p.assistant},
		{[]string{use}, "the window shows the devices", p.window},
		{every, "names, permissions and settings can be changed", p.change},
		{[]string{use}, "locking keeps every device out", p.lock},
		{[]string{use}, "the engine restarts", p.restart},
		{every, "phones on mobile data are let in", p.mobileData},
		{[]string{use}, "a repair brings back what is missing", p.repair},
		{[]string{update}, "Orrery updates itself to the latest release", p.updateItself},
		{[]string{update}, "the installer updates the latest release", p.updateLatest},
		{[]string{update}, "the real Moonlight still shows this PC", func(ctx context.Context) error { return p.picture(ctx, 0, 0) }},
		{[]string{update, remove}, "nothing stays behind", func(ctx context.Context) error { return p.uninstall(ctx) }},
		{[]string{remove}, "it can be installed and removed again", p.again},
	} {
		if part != "" && !slices.Contains(step.parts, part) {
			continue
		}
		start := time.Now()
		if err := step.do(t.Context()); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		t.Logf("ok   %s (%.0f s)", step.name, time.Since(start).Seconds())
	}
}

// installation is Orrery as the installer puts it on this PC.
type installation struct {
	checker
	installer, folder, program string
	moonlight                  string // the program of the real one
	// version is that of the installer.
	version string
}

func (p *installation) install(ctx context.Context) error {
	if err := p.runInstaller(ctx); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(p.folder, "VibepolloSetup.exe")); err == nil {
		return errors.New("the engine that the installer brought was not used, or left behind")
	}
	out, err := exec.CommandContext(ctx, p.program, "version").Output()
	p.version = strings.TrimSpace(strings.TrimPrefix(string(out), "orrery "))
	if err != nil {
		return err
	}
	return p.ready(ctx)
}

func (p *installation) runInstaller(ctx context.Context, args ...string) error {
	log := filepath.Join(os.TempDir(), "orrery-setup.log")
	if err := exec.CommandContext(ctx, p.installer, append(args, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/LOG="+log)...).Run(); err != nil {
		text, _ := os.ReadFile(log)
		return fmt.Errorf("the installer: %w\n%s", err, text)
	}
	return nil
}

// ready waits until the installer's version runs, and looks at what it needs.
func (p *installation) ready(ctx context.Context) error {
	if err := within(time.Minute, func() error {
		if v, err := running(ctx); err != nil || v != p.version {
			return fmt.Errorf("version %q runs, not %s (%v)", v, p.version, err)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := within(time.Minute, func() error { return p.devicesWork(ctx) }); err != nil {
		return err
	}
	return errors.Join(orrery(ctx, p.program, "doctor"), nothingLeft(ctx, p.program))
}

// running is the version of the service that runs.
func running(ctx context.Context) (string, error) {
	var settings struct{ Version string }
	err := server.Call(ctx, http.MethodGet, "/v1/settings", nil, &settings)
	return settings.Version, err
}

// pairDevices adds a device in each of the ways there are. The last word of a name
// is the device's role.
func (p *installation) pairDevices(ctx context.Context) error {
	for name, kind := range map[string]string{"客厅 tv": "tv", "my mobile": "phone"} {
		if err := p.letIn(name, func(pin string) error {
			return server.Call(ctx, http.MethodPost, "/v1/devices/pair", map[string]string{"pin": pin, "name": name, "type": kind}, nil)
		}); err != nil {
			return err
		}
	}
	if err := p.letIn("guest pc", func(pin string) error {
		return orrery(ctx, p.program, "pair", pin, "--name", "guest pc", "--role", "pc")
	}); err != nil {
		return err
	}
	return p.devicesWork(ctx)
}

func (p *installation) commands(ctx context.Context) error {
	for _, args := range [][]string{{"version"}, {"status"}, {"doctor"}, {"report"}, {"clients"}, {"device", "list"}, {"diagnose", "guest pc"}, {"addon", "list"}, {"setup", "--dry-run"}, {"uninstall", "--dry-run"}} {
		if err := orrery(ctx, p.program, args...); err != nil {
			return err
		}
		if out, err := exec.CommandContext(ctx, p.program, append(args, "--json")...).Output(); err != nil || !json.Valid(out) {
			return fmt.Errorf("orrery %s --json (%v):\n%s", strings.Join(args, " "), err, out)
		}
	}
	for _, command := range []string{"nothing", "role nobody tv", "pair 12", "device rename nobody x", "addon check nothing"} {
		if orrery(ctx, p.program, strings.Fields(command)...) == nil {
			return fmt.Errorf("orrery %s says that it worked", command)
		}
	}
	return nil
}

func (p *installation) assistant(ctx context.Context) error {
	client := exec.CommandContext(ctx, p.program, "mcp")
	client.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"orrery_overview","arguments":{}}}
`)
	out, err := client.Output()
	if err != nil || !strings.Contains(string(out), "客厅 tv") {
		return fmt.Errorf("orrery mcp answered (%v):\n%s", err, out)
	}
	return nil
}

// window opens Orrery and reads its window as a screen reader does.
func (p *installation) window(ctx context.Context) error {
	app := exec.CommandContext(ctx, filepath.Join(p.folder, "orrery-desktop.exe"))
	if err := app.Start(); err != nil {
		return err
	}
	defer app.Wait()
	defer app.Process.Kill()
	const read = `[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
$titled = New-Object Windows.Automation.PropertyCondition([Windows.Automation.AutomationElement]::NameProperty, 'Orrery')
[Windows.Automation.AutomationElement]::RootElement.FindAll('Children', $titled) |
  ForEach-Object { $_.FindAll('Descendants', [Windows.Automation.Condition]::TrueCondition) } | ForEach-Object { $_.Current.Name }`
	return within(time.Minute, func() error {
		out, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-Command", read).CombinedOutput()
		for name := range p.devices {
			if !strings.Contains(string(out), name) {
				return fmt.Errorf("%s is not in the window (%v):\n%s", name, err, out)
			}
		}
		return nil
	})
}

func (p *installation) change(ctx context.Context) error {
	if err := orrery(ctx, p.program, "device", "rename", "客厅 tv", "Wohnzimmer für uns tv"); err != nil {
		return err
	}
	p.devices["Wohnzimmer für uns tv"] = p.devices["客厅 tv"]
	delete(p.devices, "客厅 tv")
	if err := orrery(ctx, p.program, "role", "my mobile", "monitor"); err != nil {
		return err
	}
	if _, client, err := p.find(ctx, "my mobile"); err != nil || client.Perm != engine.Roles["monitor"] {
		return fmt.Errorf("the phone may do %s after the change (%v)", client.Perm, err)
	}
	if err := orrery(ctx, p.program, "role", "my mobile", "mobile"); err != nil {
		return err
	}
	// Access that is to end later has to end with Orrery.
	_, guest, err := p.find(ctx, "guest pc")
	if err != nil {
		return err
	}
	if err := server.Call(ctx, http.MethodPost, "/v1/devices/"+guest.UUID+"/until", map[string]time.Time{"until": time.Now().Add(24 * time.Hour)}, nil); err != nil {
		return err
	}
	if err := server.Call(ctx, http.MethodPost, "/v1/settings", map[string]string{"language": "de"}, nil); err != nil {
		return err
	}
	return p.kept(ctx)
}

// kept looks for what change changed.
func (p *installation) kept(ctx context.Context) error {
	st, err := state.Open()
	if err != nil {
		return err
	}
	guests := 0
	for _, d := range st.Devices {
		if d.Until != nil {
			guests++
		}
	}
	if st.Settings.Language != "de" || guests != 1 {
		return fmt.Errorf("the language is %q and %d devices are guests", st.Settings.Language, guests)
	}
	return p.devicesWork(ctx)
}

func (p *installation) lock(ctx context.Context) error {
	if err := server.Call(ctx, http.MethodPost, "/v1/lock", nil, nil); err != nil {
		return err
	}
	for name, m := range p.devices {
		if in, _ := m.apps(); in {
			return fmt.Errorf("%s is still let in", name)
		}
	}
	if p.watch(ctx) == nil {
		return errors.New("the real Moonlight still shows this PC")
	}
	if err := server.Call(ctx, http.MethodPost, "/v1/unlock", nil, nil); err != nil {
		return err
	}
	return p.devicesWork(ctx)
}

// work has the service do something that takes a while and waits for its end, which
// the part of the status called name tells.
func (p *installation) work(ctx context.Context, name, path string, body any) error {
	// It does one thing at a time.
	if err := within(time.Minute, func() error { return server.Call(ctx, http.MethodPost, path, body, nil) }); err != nil {
		return err
	}
	if err := within(3*time.Minute, func() error {
		var status map[string]json.RawMessage
		if err := server.Call(ctx, http.MethodGet, "/v1/status", nil, &status); err != nil {
			return err
		}
		var job struct {
			Working any
			Error   string
		}
		if err := json.Unmarshal(status[name], &job); status[name] != nil && err != nil {
			return err
		}
		if job.Working != nil || job.Error != "" {
			return fmt.Errorf("%s: working: %v, error: %q", name, job.Working, job.Error)
		}
		return nil
	}); err != nil {
		return err
	}
	return within(time.Minute, func() error { return p.devicesWork(ctx) })
}

func (p *installation) restart(ctx context.Context) error {
	return p.work(ctx, "restart", "/v1/engine/restart", nil)
}

func (p *installation) mobileData(ctx context.Context) error {
	if err := p.work(ctx, "mobileData", "/v1/engine/mobile-data", nil); err != nil {
		return err
	}
	config, err := engine.FindConfig()
	if err != nil || !config.IPv6() || !exists("netsh", firewallRule...) {
		return fmt.Errorf("the engine listens on IPv6: %t, with the firewall rule: %t (%v)", config.IPv6(), exists("netsh", firewallRule...), err)
	}
	return nil
}

// dropSetting takes one setting out of the engine's.
func dropSetting(name string) error {
	config, err := engine.FindConfig()
	if err != nil {
		return err
	}
	return os.WriteFile(config.Path, regexp.MustCompile(`(?m)^`+name+`\b.*$`).ReplaceAll(config.Text, nil), 0o600)
}

func (p *installation) repair(ctx context.Context) error {
	if err := dropSetting("global_prep_cmd"); err != nil {
		return err
	}
	if nothingLeft(ctx, p.program) == nil {
		return errors.New("Orrery does not miss its hook in the engine")
	}
	if err := p.work(ctx, "repair", "/v1/engine/repair", nil); err != nil {
		return err
	}
	return nothingLeft(ctx, p.program)
}

func (p *installation) updateItself(ctx context.Context) error {
	if err := p.work(ctx, "update", "/v1/update/phone", map[string]bool{"on": true}); err != nil {
		return err
	}
	if out, err := exec.CommandContext(ctx, "schtasks.exe", "/run", "/tn", updateTask).CombinedOutput(); err != nil {
		return fmt.Errorf("starting the update: %w: %s", err, out)
	}
	if err := within(5*time.Minute, func() error {
		if v, err := running(ctx); err != nil || !update.Later(v, p.version) {
			result, _ := os.ReadFile(filepath.Join(p.folder, "update", "result.txt"))
			return fmt.Errorf("version %q runs (%v), and the update says %q", v, err, result)
		}
		return nil
	}); err != nil {
		return err
	}
	return p.kept(ctx)
}

// updateLatest installs over the latest release as an update from a phone does.
func (p *installation) updateLatest(ctx context.Context) error {
	// The release may not know this setting. Then it was never changed on a PC
	// that comes from there, and the release has forgotten what it was here.
	if err := dropSetting("system_tray"); err != nil {
		return err
	}
	if err := p.runInstaller(ctx, "/unattended=1"); err != nil {
		return err
	}
	if err := p.ready(ctx); err != nil {
		return err
	}
	return p.kept(ctx)
}

const updateTask = "Orrery Update"

var (
	firewallRule = []string{"advfirewall", "firewall", "show", "rule", "name=Orrery: no internet IPv6 to the streaming engine"}
	tailnetRule  = []string{"advfirewall", "firewall", "show", "rule", "name=Orrery: streaming and Orrery through Tailscale"}
	tvRule       = []string{"advfirewall", "firewall", "show", "rule", "name=Orrery: answers from TVs at home"}
)

func exists(program string, query ...string) bool {
	return exec.Command(program, query...).Run() == nil
}

// uninstall removes Orrery, and the engine too if args say so.
func (p *installation) uninstall(ctx context.Context, args ...string) error {
	// An engine that has only just started has to shut the guest out, too.
	for _, name := range engine.ServiceNames {
		if exec.CommandContext(ctx, "net", "stop", name).Run() == nil {
			if err := exec.CommandContext(ctx, "net", "start", name).Run(); err != nil {
				return fmt.Errorf("restarting %s: %w", name, err)
			}
		}
	}
	if err := exec.CommandContext(ctx, filepath.Join(p.folder, "unins000.exe"), append(args, "/VERYSILENT")...).Run(); err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	// The uninstaller goes on for a moment after it has ended.
	if err := within(time.Minute, func() error {
		for _, path := range []string{p.folder, filepath.Dir(p.statePath), filepath.Join(home, ".orrery"), filepath.Join(os.Getenv("LocalAppData"), "Orrery"),
			filepath.Join(os.Getenv("AppData"), "Microsoft", "Windows", "Start Menu", "Programs", "Orrery.lnk")} {
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("%s is still there", path)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	switch {
	case exists("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "Orrery"):
		return errors.New("Windows still starts Orrery")
	case exists("schtasks", "/query", "/tn", updateTask):
		return errors.New("a phone could still start updates")
	case exists("netsh", firewallRule...), exists("netsh", tailnetRule...), exists("netsh", tvRule...):
		return errors.New("a firewall rule is still there")
	}
	link := filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows", "Start Menu", "Programs", "Vibepollo", "Vibepollo.lnk")
	if slices.Contains(args, removeEngine) {
		// Its files go a moment after its uninstaller has ended.
		return within(time.Minute, func() error {
			_, linkErr := os.Stat(link)
			if _, err := engine.FindConfig(); !errors.Is(err, engine.ErrNoConfig) || !errors.Is(linkErr, os.ErrNotExist) {
				return fmt.Errorf("the engine is still there: %v, %v", err, linkErr)
			}
			return nil
		})
	}
	config, err := engine.FindConfig()
	if err != nil {
		return err
	}
	if info, err := os.Stat(link); err != nil || info.Sys().(*syscall.Win32FileAttributeData).FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0 {
		return fmt.Errorf("the engine is not in the Start menu: %v", err)
	}
	if strings.Contains(strings.ToLower(string(config.Text)), "orrery") || config.IPv6() || config.Values["origin_web_ui_allowed"] != "" || !config.TrayIcon() {
		return fmt.Errorf("the engine keeps settings of Orrery:\n%s", config.Text)
	}
	guest := p.devices["guest pc"]
	return within(2*time.Minute, func() error {
		for name, m := range p.devices {
			if in, answer := m.apps(); in == (m == guest) {
				return fmt.Errorf("%s is let in: %t: %s", name, in, answer)
			}
		}
		return nil
	})
}

// removeEngine makes Orrery's uninstaller remove the engine without asking.
const removeEngine = "/engine=remove"

// again removes an installation that no other version was part of, this time with
// the engine and with the Tailscale that Orrery brings. Windows keeps one list of
// what to remove, to which each installer adds.
func (p *installation) again(ctx context.Context) error {
	delete(p.devices, "guest pc") // which is locked out now
	if err := p.install(ctx); err != nil {
		return err
	}
	if err := orrery(ctx, p.program, "tailscale", "--yes"); err != nil {
		return err
	}
	if err := within(time.Minute, func() error {
		out, err := exec.CommandContext(ctx, p.program, "status", "--json").Output()
		if err != nil || !regexp.MustCompile(`"builtIn": ?true[^}]*"backendState": ?"NeedsLogin"`).Match(out) {
			return fmt.Errorf("the built-in Tailscale does not wait for its owner to sign in: %w\n%s", err, out)
		}
		return nil
	}); err != nil {
		return err
	}
	if !exists("netsh", tailnetRule...) {
		return errors.New("no rule lets the owner's devices in through Tailscale")
	}
	if err := p.uninstall(ctx, removeEngine); err != nil {
		return err
	}
	_, err := os.Stat(filepath.Join(os.Getenv("ProgramData"), tailnet.Service))
	if !errors.Is(err, os.ErrNotExist) || exists("sc", "query", tailnet.Service) || exists("netsh", "advfirewall", "firewall", "show", "rule", "name=Tailscale-Process") {
		return fmt.Errorf("something of Tailscale is still there: %v", err)
	}
	return nil
}
