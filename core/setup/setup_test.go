package setup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/update"
)

// fakeMachine stands in for the host: commands change its fields instead of
// the real system.
type fakeMachine struct {
	t                  *testing.T
	dir                string
	elevated           bool
	tailscaleInstalled bool
	noTailscale        bool
	password           string
	calls              []string
	gamestreamPort     int
	answered           atomic.Bool // the engine has started
	hangs              atomic.Bool // the engine does not answer until it is started again
	autostart          bool
	adminCert          []byte
	firewallRule       bool
	lineRule           bool
	tailnetRule        bool
	tvRule             bool
	noFirewall         bool
	ownTailscale       bool
	hidden             bool // the engine's entry in the Start menu
	// installs counts the engine installations. The engine's settings appear
	// only after the host was looked at slow more times.
	installs, slow int
	// busy counts the installations that Windows refuses before that.
	busy int
	// other is the engine that is there instead of Vibepollo. Its uninstaller
	// runs before the installation, which may then fail with broken.
	other  string
	broken error
	path   string
}

func (m *fakeMachine) SetHidden(path string, on bool) error {
	if path != m.engineLink() {
		m.t.Errorf("SetHidden(%q)", path)
	}
	m.hidden = on
	return nil
}

func (m *fakeMachine) RemoveTailscale(context.Context) error {
	m.tailscaleInstalled = false
	return nil
}

func (m *fakeMachine) engineLink() string { return filepath.Join(m.dir, "Vibepollo.lnk") }

func (m *fakeMachine) LeavePath(dirs ...string) error {
	m.path = withoutDirs(m.path, dirs...)
	return nil
}

// exitCode is how a program ended.
type exitCode int

func (c exitCode) Error() string { return fmt.Sprintf("exit status %d", int(c)) }
func (c exitCode) ExitCode() int { return int(c) }

func (m *fakeMachine) Elevated() bool { return m.elevated }

func (m *fakeMachine) Exec(_ context.Context, name string, args ...string) error {
	m.calls = append(m.calls, filepath.Base(name)+" "+strings.Join(args, " "))
	switch {
	case name == tailnet.BuiltIn() && m.noTailscale:
		return errors.New("tailscaled.exe: executable file not found")
	case name == tailnet.BuiltIn():
		m.tailscaleInstalled = true
	case strings.HasPrefix(filepath.Base(name), "engine-") && m.busy > 0:
		m.busy--
		return fmt.Errorf("installer: %w", exitCode(1618))
	case strings.HasPrefix(filepath.Base(name), "engine-"):
		if m.other != "" && strings.Contains(m.path, m.other) {
			m.t.Error("the uninstaller of the other engine was left to change the PATH")
		}
		m.other = ""
		if m.broken != nil {
			return m.broken
		}
		m.installs++
		return fmt.Errorf("installer: %w", exitCode(3010))
	case name == "net" && args[0] == "stop":
		m.hangs.Store(false)
	case name == "netsh" && m.noFirewall:
		return errors.New("netsh: exit status 1")
	case name == "netsh" && args[4] == "name="+tailnetRule:
		m.tailnetRule = false
	case name == "netsh" && args[4] == "name="+tailscaleRule:
	case name == "powershell" && strings.Contains(args[3], tailnetRule):
		if m.noFirewall {
			return errors.New("powershell: exit status 1")
		}
		m.tailnetRule = true
	case name == "netsh" && args[4] == "name="+lineRule:
		m.lineRule = args[2] == "add"
	case name == "netsh" && args[4] == "name="+tvRule:
		m.tvRule = args[2] == "add"
	case name == "netsh":
		if args[2] == "add" {
			conf, _ := os.ReadFile(filepath.Join(m.dir, "Vibepollo", "config", "sunshine.conf"))
			if strings.Contains(string(conf), "address_family") {
				m.t.Error("the engine listened on IPv6 before the firewall rule was there")
			}
		}
		m.firewallRule = args[2] == "add"
	case name == "powershell":
		os.WriteFile(filepath.Join(m.dir, "Orrery.lnk"), []byte("lnk"), 0o600)
	case name == "reg" && args[0] == "add":
		m.autostart = true
	case name == "reg" && args[0] == "delete":
		m.autostart = false
	case filepath.Base(name) == "sunshine.exe" && len(args) == 3 && args[0] == "--creds":
		if !m.answered.Load() {
			m.t.Error("the login was saved before the engine had started")
		}
		m.password = args[2]
	}
	return nil
}

func (m *fakeMachine) installEngine() {
	cred := filepath.Join(m.dir, "Vibepollo", "config", "credentials")
	if err := os.MkdirAll(cred, 0o700); err != nil {
		m.t.Fatal(err)
	}
	conf := fmt.Sprintf("port = %d\nlocale = en\n", m.gamestreamPort)
	os.WriteFile(filepath.Join(m.dir, "Vibepollo", "config", "sunshine.conf"), []byte(conf), 0o600)
	os.WriteFile(filepath.Join(cred, "cacert.pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: m.adminCert}), 0o600)
}

func (m *fakeMachine) observe(adminPort int) func(context.Context) (Host, error) {
	return func(context.Context) (Host, error) {
		if m.installs > 0 {
			if m.slow--; m.slow == 0 {
				m.installEngine()
			}
		}
		h := Host{
			Tailnet:       tailnet.Status{Installed: m.tailscaleInstalled, BuiltIn: m.tailscaleInstalled && !m.ownTailscale},
			AdminPort:     adminPort,
			Exe:           `C:\Program Files\Orrery\orrery.exe`,
			StatePath:     filepath.Join(m.dir, "state.json"),
			DesktopExe:    `C:\Program Files\Orrery\orrery-desktop.exe`,
			Autostart:     m.autostart,
			StartMenuLink: filepath.Join(m.dir, "Orrery.lnk"),
			FirewallRule:  m.firewallRule,
			LineRule:      m.lineRule,
			TailnetRule:   m.tailnetRule,
			TVRule:        m.tvRule,
		}
		if m.installs > 0 {
			h.Service = "VibepolloService"
			h.EngineLink, h.EngineLinkHidden = m.engineLink(), m.hidden
		}
		path := filepath.Join(m.dir, "Vibepollo", "config", "sunshine.conf")
		if data, err := os.ReadFile(path); err == nil {
			h.Config = engine.Config{Path: path, Text: data, Values: engine.ParseConfig(string(data))}
		}
		var err error
		h.State, err = state.Load(h.StatePath)
		return h, err
	}
}

func portOf(t *testing.T, srv *httptest.Server) int {
	_, p, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, err := strconv.Atoi(p)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func TestUsageDecidesTailscale(t *testing.T) {
	ids := func(h Host, usage state.Usage) string {
		var out []string
		for _, s := range SetupPlan(h, &Run{Usage: usage}) {
			out = append(out, s.ID)
		}
		return strings.Join(out, " ")
	}
	saved := Host{State: state.State{Usage: state.UsageAnywhere}}
	cases := []struct {
		name  string
		host  Host
		usage state.Usage
		want  bool
	}{
		{"fresh host defaults to home", Host{}, "", false},
		{"Tailscale already there", Host{Tailnet: tailnet.Status{Installed: true}}, "", true},
		{"saved choice", saved, "", true},
		{"this run overrides the saved choice", saved, state.UsageHome, false},
		{"anywhere", Host{}, state.UsageAnywhere, true},
	}
	for _, c := range cases {
		if got := ids(c.host, c.usage); strings.Contains(got, "tailscale") != c.want {
			t.Errorf("%s: steps %s", c.name, got)
		}
	}
}

func TestSetupAndUninstall(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("setup stores secrets with the Windows Data Protection API")
	}
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, slow: 3, busy: 2}
	defer func(d time.Duration) { patience = d }(patience)

	var starting atomic.Bool // the engine does not answer devices the next time
	gamestream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m.hangs.Load() || starting.CompareAndSwap(true, false) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		m.answered.Store(true)
		fmt.Fprint(w, `<root status_code="200"><hostname>PC</hostname><state>SUNSHINE_SERVER_FREE</state></root>`)
	}))
	t.Cleanup(gamestream.Close)
	m.gamestreamPort = portOf(t, gamestream)

	var blocked, lifted []string
	admin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/clients/list" {
			if starting.Load() {
				fmt.Fprint(w, `{"named_certs":[]}`)
				return
			}
			fmt.Fprint(w, `{"named_certs":[{"uuid":"tv","enabled":true,"config_overrides":{"max_bitrate":"10000"}},{"uuid":"guest"}]}`)
			return
		}
		if r.URL.Path == "/api/clients/update" && r.Header.Get("Authorization") == "Bearer scoped-token" {
			var change struct {
				UUID    string
				Enabled bool
				Own     map[string]string `json:"config_overrides"`
			}
			json.NewDecoder(r.Body).Decode(&change)
			if change.Own != nil && len(change.Own) == 0 {
				lifted = append(lifted, change.UUID)
			}
			if !change.Enabled {
				blocked = append(blocked, change.UUID)
			}
			fmt.Fprint(w, `{"status":true}`)
			return
		}
		if !m.answered.Load() {
			t.Error("setup signed in before the engine had started")
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != AdminUser || pass != m.password || r.URL.Path != "/api/token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"token": "scoped-token"})
	}))
	t.Cleanup(admin.Close)
	m.adminCert = admin.Certificate().Raw

	serveInstaller(t)
	ctx := context.Background()
	observe := m.observe(portOf(t, admin))
	manual, err := Execute(ctx, &Run{Sys: m, Usage: state.UsageAnywhere}, observe, SetupPlan, Options{})
	if err != nil {
		t.Fatalf("setup: %v (calls %q)", err, m.calls)
	}
	if len(manual) != 2 || manual[0].ID != "tailscale.signin" || manual[1].ID != "windows.restart" {
		t.Fatalf("expected the Tailscale sign-in and a restart left, got %+v", manual)
	}
	if m.installs != 1 {
		t.Fatalf("the engine was installed %d times", m.installs)
	}

	h, _ := observe(ctx)
	conf, _ := os.ReadFile(h.Config.Path)
	if h.Config.WebUIOrigin() != "pc" || h.Config.TrayIcon() || h.Config.Screen() != engine.ScreenExtend || h.Config.Values["dd_configuration_option"] != "ensure_active" || !m.hidden || !h.Config.IPv6() || !m.firewallRule || !hasHook(conf, h.Exe) {
		t.Fatalf("config after setup:\n%s", conf)
	}
	if _, err := os.Stat(h.Config.Path + ".orrery-backup"); err != nil {
		t.Fatal("setup did not back up the original config")
	}
	if !m.autostart {
		t.Fatal("setup did not register the desktop app to start at sign-in")
	}
	if !fileExists(filepath.Join(m.dir, "Orrery.lnk")) {
		t.Fatal("setup did not add the Start menu shortcut")
	}
	if h.State.News != update.Latest.Version {
		t.Fatal("a new owner would be told what is new")
	}
	// Orrery's login no longer opens an engine that was installed anew. Setup
	// makes another one and keeps the rest.
	if err := h.save(func(st *state.State) { st.Devices = []state.Device{{ID: "1", Name: "TV"}} }); err != nil {
		t.Fatal(err)
	}
	old := m.password
	lost := func(ctx context.Context) (Host, error) {
		h, err := observe(ctx)
		h.AccessLost = m.password == old
		return h, err
	}
	if _, err := Execute(ctx, &Run{Sys: m}, lost, SetupPlan, Options{AdminSteps: true}); err != nil {
		t.Fatalf("repair: %v", err)
	}
	if h, _ = observe(ctx); m.password == old || h.State.Engine == nil || len(h.State.Engine.Token) == 0 || len(h.State.Devices) != 1 {
		t.Fatalf("after the repair: %+v", h.State)
	}
	// The same when only the token has to be renewed, the engine is another one
	// that still starts, and somebody has changed the login meanwhile.
	m.password = "changed"
	m.answered.Store(false)
	if err := h.save(func(st *state.State) { st.Engine.ScopesVersion = 0 }); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, &Run{Sys: m}, observe, SetupPlan, Options{}); err != nil || m.password == "changed" {
		t.Fatalf("after the login was changed: %v", err)
	}
	h, _ = observe(ctx)

	sumCert := sha256.Sum256(m.adminCert)
	if h.State.Engine == nil || h.State.Engine.CertSHA256 != hex.EncodeToString(sumCert[:]) || len(h.State.Engine.Token) == 0 {
		t.Fatalf("engine access not saved: %+v", h.State.Engine)
	}
	if _, err := h.State.EngineAdmin(); err != nil {
		t.Fatalf("saved access does not open: %v", err)
	}
	if strings.Contains(string(mustRead(t, h.StatePath)), m.password) {
		t.Fatal("state file contains the admin password in plain text")
	}

	// An update leaves starting at sign-in as the owner set it.
	m.autostart = false
	again, err := Execute(ctx, &Run{Sys: m}, observe, SetupPlan, Options{Confirm: func(s Step) bool {
		t.Errorf("a second setup run wanted to apply %s", s.ID)
		return false
	}})
	if err != nil || len(again) != 1 {
		t.Fatalf("second run: manual=%+v err=%v", again, err)
	}

	m.autostart = true
	h, _ = observe(ctx)
	sunday := time.Now().Add(24 * time.Hour)
	h.State.Devices = []state.Device{{ID: "tv", Name: "TV", Limit: &state.Limit{Fit: engine.Fit{Kbps: 10000}}}, {ID: "guest", Name: "Guest", Until: &sunday}, {ID: "removed", Name: "Removed", Until: &sunday}}
	if err := state.Save(h.StatePath, h.State); err != nil {
		t.Fatal(err)
	}
	// The engine hangs, and takes a moment once it was started again.
	patience = time.Second
	m.hangs.Store(true)
	starting.Store(true)
	if _, err := Execute(ctx, &Run{Sys: m}, observe, UninstallPlan, Options{}); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if !slices.Equal(blocked, []string{"guest"}) {
		t.Fatalf("uninstall blocked %q, although only the guest's access was to end", blocked)
	}
	if !slices.Equal(lifted, []string{"tv"}) {
		t.Fatalf("uninstall lifted the limits of %q, want only the TV's", lifted)
	}
	h, _ = observe(ctx)
	conf, _ = os.ReadFile(h.Config.Path)
	if strings.Contains(string(conf), "orrery") || strings.Contains(string(conf), "origin_web_ui_allowed") || strings.Contains(string(conf), "system_tray") || strings.Contains(string(conf), "virtual_display") || strings.Contains(string(conf), "dd_configuration_option") || m.hidden || strings.Contains(string(conf), "address_family") {
		t.Fatalf("config after uninstall:\n%s", conf)
	}
	if m.firewallRule {
		t.Fatal("uninstall left the firewall rule")
	}
	if fileExists(h.Config.Path + backupSuffix) {
		t.Fatal("uninstall left the copy of the engine's settings")
	}
	if _, err := os.Stat(h.StatePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("uninstall left the state file")
	}
	if m.autostart {
		t.Fatal("uninstall left the desktop app starting at sign-in")
	}
	if fileExists(filepath.Join(m.dir, "Orrery.lnk")) {
		t.Fatal("uninstall left the Start menu shortcut")
	}
}

// serveInstaller lets setup download an installer that does nothing.
func serveInstaller(t *testing.T) {
	installer := []byte("fake installer")
	files := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(installer) }))
	sum := sha256.Sum256(installer)
	release, client := EngineRelease, downloadClient
	t.Cleanup(func() {
		files.Close()
		EngineRelease, downloadClient = release, client
	})
	EngineRelease = Release{Version: "test", URL: files.URL + "/setup.exe", SHA256: hex.EncodeToString(sum[:])}
	downloadClient = files.Client()
}

// TestEngineFromOrrerySetup installs the engine without a network, and does not
// trust a file that is not the engine.
func TestEngineFromOrrerySetup(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the engine's installer only runs on Windows")
	}
	serveInstaller(t)
	file := filepath.Join(t.TempDir(), "engine-brought.exe")
	defer func(was func() string) { brought = was }(brought)
	brought = func() string { return file }
	for content, want := range map[string]error{"fake installer": update.ErrRestart, "something else": update.ErrOffline} {
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		offline := EngineRelease
		offline.URL = "https://127.0.0.1:1/setup.exe"
		m := &fakeMachine{t: t, dir: t.TempDir()}
		if err := installEngine(t.Context(), m, offline, "", func() bool { return false }); err != want {
			t.Errorf("%s: got %v, want %v", content, err, want)
		}
		if used := fileExists(file); used != (want == update.ErrOffline) {
			t.Errorf("%s: the file is there: %t", content, used)
		}
	}
}

// TestReplaceEngine puts Vibepollo into the folder of an engine that Orrery
// cannot work with, which is where the paired devices are.
func TestReplaceEngine(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the engine's installer only runs on Windows")
	}
	serveInstaller(t)
	dir := filepath.Join(t.TempDir(), "Sunshine")
	conf := engine.Config{Path: filepath.Join(dir, "config", "sunshine.conf")}
	m := &fakeMachine{t: t, elevated: true, other: dir, path: `C:\Windows\;` + dir + ";" + filepath.Join(dir, "tools") + `;C:\Tools\`}
	statePath := filepath.Join(t.TempDir(), "state.json")
	observe := func(context.Context) (Host, error) {
		st, err := state.Load(statePath)
		h := Host{StatePath: statePath, State: st}
		switch {
		case m.other != "":
			h.Config, h.Replace, h.Service = conf, "Sunshine", "SunshineService"
		case m.installs > 0:
			h.Config, h.Service = conf, "ApolloService"
		default:
			h.Leftover = conf
		}
		return h, err
	}
	run := func(agreed bool) error {
		_, err := Execute(context.Background(), &Run{Sys: m, ReplaceEngine: agreed}, observe, func(h Host, r *Run) []Step {
			return slices.DeleteFunc(SetupPlan(h, r), func(s Step) bool { return s.ID != "engine.other" && s.ID != "engine.install" })
		}, Options{})
		return err
	}
	if err := run(false); err == nil || !strings.Contains(err.Error(), "--replace-engine") || len(m.calls) > 0 {
		t.Fatalf("without the owner's consent: %v, calls %q", err, m.calls)
	}
	// The installation fails after the other engine is gone.
	m.broken = fmt.Errorf("installer: %w", exitCode(1603))
	if err := run(true); err == nil {
		t.Fatal("a failed installation was not reported")
	}
	if m.path != `C:\Windows\;C:\Tools\` {
		t.Fatalf("PATH is %q", m.path)
	}
	m.broken = nil
	if err := run(false); err != nil {
		t.Fatal(err)
	}
	installs := slices.DeleteFunc(m.calls, func(c string) bool { return !strings.HasPrefix(c, "engine-") })
	if len(installs) != 2 || !strings.HasSuffix(installs[0], " INSTALL_ROOT="+dir) || !strings.HasSuffix(installs[1], " INSTALL_ROOT="+dir) {
		t.Fatalf("installations: %q", installs)
	}
	// What an engine left that the owner uninstalled long ago does not count.
	m.installs, m.calls = 0, nil
	if err := run(false); err != nil {
		t.Fatal(err)
	}
	if calls := strings.Join(m.calls, "\n"); strings.Contains(calls, "INSTALL_ROOT") {
		t.Fatalf("calls: %s", calls)
	}
}

func TestWithoutDirs(t *testing.T) {
	const dir, tools = `C:\Program Files\Sunshine`, `C:\Program Files\Sunshine\tools`
	for path, want := range map[string]string{
		`%SystemRoot%\system32;C:\Windows\OpenSSH\;C:\Program Files\Sunshine;C:\Program Files\Sunshine\tools`: `%SystemRoot%\system32;C:\Windows\OpenSSH\`,
		`c:\program files\sunshine\;"C:\Program Files\Sunshine\tools";C:\Go\bin;`:                             `C:\Go\bin;`,
		`C:\Program Files\Sunshine Tools;C:\Go\bin`:                                                           `C:\Program Files\Sunshine Tools;C:\Go\bin`,
	} {
		if got := withoutDirs(path, dir, tools); got != want {
			t.Errorf("%q became %q", path, got)
		}
	}
}

// A phone can restart the engine even if setting it up fails, so what allows that
// comes first.
func TestPhoneJobsComeBeforeTheEngine(t *testing.T) {
	steps := SetupPlan(Host{Unattended: true, State: state.State{Usage: state.UsageHome}}, &Run{})
	if next := nextStep(steps); next == nil || next.ID != "update.jobs" {
		t.Fatalf("setup starts with %+v", next)
	}
	steps = SetupPlan(Host{Unattended: true, UnattendedComplete: true, State: state.State{Usage: state.UsageHome}}, &Run{})
	if next := nextStep(steps); next == nil || next.ID != "engine.install" {
		t.Fatalf("setup goes on with %+v", next)
	}
}

// TestMobileDataPlan turns a host set up for use at home into one that phones on
// mobile data can reach.
func TestMobileDataPlan(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true}
	gamestream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<root status_code="200"><hostname>PC</hostname><state>SUNSHINE_SERVER_FREE</state></root>`)
	}))
	t.Cleanup(gamestream.Close)
	m.gamestreamPort = portOf(t, gamestream)
	if steps := MobileDataPlan(Host{}, &Run{}); len(steps) != 0 {
		t.Fatalf("there are steps without an engine: %+v", steps)
	}
	m.installEngine()
	observe := func(ctx context.Context) (Host, error) {
		h, err := m.observe(0)(ctx)
		h.Service = "VibepolloService"
		return h, err
	}
	if _, err := Execute(context.Background(), &Run{Sys: m}, observe, MobileDataPlan, Options{}); err != nil {
		t.Fatalf("%v (calls %q)", err, m.calls)
	}
	h, _ := observe(context.Background())
	if !h.Config.IPv6() || !m.firewallRule || !strings.Contains(strings.Join(m.calls, "\n"), "net start VibepolloService") {
		t.Fatalf("IPv6 %v, firewall rule %v, calls %q", h.Config.IPv6(), m.firewallRule, m.calls)
	}
	if fileExists(h.StatePath) {
		t.Fatal("it wrote Orrery's state")
	}
}

// TestUninstallWithoutEngine removes everything of Orrery's from a PC whose
// engine was uninstalled first, which leaves its settings behind.
func TestUninstallWithoutEngine(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, firewallRule: true, lineRule: true, tailnetRule: true, tvRule: true, autostart: true}
	m.installEngine()
	// The engine is gone, and its settings are still there.
	found := m.observe(0)
	observe := func(ctx context.Context) (Host, error) {
		h, err := found(ctx)
		h.Config, h.Leftover = engine.Config{}, h.Config
		return h, err
	}
	ctx := context.Background()
	h, _ := found(ctx)
	conf := confSet(confSet(mustRead(t, h.Config.Path), "address_family", "both"), "origin_web_ui_allowed", "pc")
	conf, err := setHook(confSet(conf, "system_tray", "disabled"), h.Exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := new(Run).writeConfig(h, conf); err != nil {
		t.Fatal(err)
	}
	lan, on := "lan", "enabled"
	if err := state.Save(h.StatePath, state.State{PreviousWebUIOrigin: &lan, PreviousTray: &on}); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, &Run{Sys: m}, observe, UninstallPlan, Options{}); err != nil {
		t.Fatalf("%v (calls %q)", err, m.calls)
	}
	conf = mustRead(t, h.Config.Path)
	if strings.Contains(string(conf), "orrery") || strings.Contains(string(conf), "address_family") || !strings.Contains(string(conf), "origin_web_ui_allowed = lan") || !strings.Contains(string(conf), "system_tray = enabled") {
		t.Errorf("config after uninstall:\n%s", conf)
	}
	if m.firewallRule || m.lineRule || m.tailnetRule || m.tvRule || m.autostart || fileExists(h.StatePath) || fileExists(h.Config.Path+backupSuffix) {
		t.Errorf("left: firewall rules %v %v %v %v, autostart %v, state %v, backup %v", m.firewallRule, m.lineRule, m.tailnetRule, m.tvRule, m.autostart, fileExists(h.StatePath), fileExists(h.Config.Path+backupSuffix))
	}
}

// TestLinePlan opens Windows' firewall for one program, and only on request.
func TestLinePlan(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true}
	h, err := m.observe(0)(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := Execute(t.Context(), &Run{Sys: m}, m.observe(0), LinePlan, Options{}); err != nil {
			t.Fatal(err)
		}
	}
	program := filepath.Join(filepath.Dir(h.Exe), "orrery-direct.exe")
	if want := []string{"netsh advfirewall firewall add rule name=" + lineRule + " dir=in action=allow protocol=UDP program=" + program}; !slices.Equal(m.calls, want) {
		t.Errorf("got %q", m.calls)
	}
}

// TestTailnetRule changes the rules of the built-in Tailscale and of no other.
func TestTailnetRule(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, gamestreamPort: 50000}
	m.installEngine()
	run := func() {
		t.Helper()
		if _, err := Execute(t.Context(), &Run{Sys: m}, m.observe(0), TailscalePlan, Options{}); err != nil {
			t.Fatal(err)
		}
	}
	run()
	run()
	want := []string{
		"tailscaled.exe install-system-daemon", "net start Tailscale",
		"powershell -NoProfile -NonInteractive -Command " + tailnetScript(50000),
		"netsh advfirewall firewall delete rule name=" + tailscaleRule,
	}
	if !slices.Equal(m.calls, want) {
		t.Errorf("got %q", m.calls)
	}
	for _, open := range []string{"TCP -LocalPort 49995,50000,50021,80,443,47900 ", "UDP -LocalPort 50009,50010,50011 "} {
		if !strings.Contains(want[2], open) {
			t.Errorf("%q does not open %s", want[2], open)
		}
	}
	// The built-in Tailscale looks for the rule by its name.
	patch, err := os.ReadFile("../../installer/tailscale/own-rules.patch")
	if err != nil || !strings.Contains(string(patch), "\"name="+tailnetRule+"\"") {
		t.Errorf("Tailscale does not look for %q: %v", tailnetRule, err)
	}
	// The owner puts a Tailscale of their own in its place.
	m.ownTailscale = true
	run()
	if m.tailnetRule {
		t.Error("the rule stays next to a Tailscale that the owner installed")
	}
	m.calls = nil
	run()
	if len(m.calls) != 0 {
		t.Errorf("an owner's Tailscale is changed: %q", m.calls)
	}
}

// TestNoFirewall sets everything else up on a PC whose firewall is turned off.
func TestNoFirewall(t *testing.T) {
	for _, own := range []bool{false, true} {
		m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, noFirewall: true, tailscaleInstalled: true, ownTailscale: own, tailnetRule: own}
		left, err := Execute(t.Context(), &Run{Sys: m}, m.observe(0), TailscalePlan, Options{})
		if err != nil || len(left) != 1 || left[0].ID != "tailnet.ports" {
			t.Errorf("own %t: left %+v, %v", own, left, err)
		}
		if slices.Contains(m.calls, "netsh advfirewall firewall delete rule name="+tailscaleRule) {
			t.Errorf("own %t: no rule lets the owner's devices in", own)
		}
	}
}

// TestOwnScreens leaves alone what the owner set for the screens.
func TestOwnScreens(t *testing.T) {
	for key, value := range map[string]string{"virtual_display_layout": "exclusive", "virtual_display_mode": "disabled", "dd_configuration_option": "ensure_primary"} {
		m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true}
		m.installEngine()
		h, err := m.observe(0)(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := new(Run).writeConfig(h, confSet(h.Config.Text, key, value)); err != nil {
			t.Fatal(err)
		}
		if h, err = m.observe(0)(t.Context()); err != nil {
			t.Fatal(err)
		}
		for name, plan := range map[string]Planner{"setup": SetupPlan, "uninstall": UninstallPlan} {
			for _, s := range plan(h, &Run{Sys: m}) {
				if (s.ID == "engine.screens" || s.ID == "engine.config") && !s.Done {
					t.Errorf("%s = %s: %s would change it: %s", key, value, name, s.ID)
				}
			}
		}
	}
}

// TestScreensChangedLater keeps what the owner made of setup's screen settings.
func TestScreensChangedLater(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true}
	m.installEngine()
	h, err := m.observe(0)(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	h.State.ScreensStayOn = true
	h.Config.Values = map[string]string{"virtual_display_layout": "exclusive", "dd_configuration_option": "ensure_active"}
	h.Config.Text = []byte("virtual_display_layout = exclusive\ndd_configuration_option = ensure_active\n")
	for _, s := range UninstallPlan(h, &Run{Sys: m}) {
		if s.ID == "engine.config" {
			if err := s.apply(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
	if h, err = m.observe(0)(t.Context()); err != nil {
		t.Fatal(err)
	}
	if h.Config.Values["virtual_display_layout"] != "exclusive" || h.Config.Values["dd_configuration_option"] != "" {
		t.Fatalf("after the uninstall: %v", h.Config.Values)
	}
}

// TestTVRule lets answers in on one port, only from the home network and only for
// Orrery. Setup goes on if Windows' firewall does not take the rule.
func TestTVRule(t *testing.T) {
	for _, noFirewall := range []bool{false, true} {
		m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, noFirewall: noFirewall}
		plan := func(h Host, r *Run) []Step { return []Step{tvStep(h, r)} }
		for range 2 {
			left, err := Execute(t.Context(), &Run{Sys: m}, m.observe(0), plan, Options{})
			if err != nil || len(left) == 1 != noFirewall {
				t.Fatalf("no firewall %t: left %+v, %v", noFirewall, left, err)
			}
		}
		want := "netsh advfirewall firewall add rule name=" + tvRule + ` dir=in action=allow protocol=UDP localport=5353 remoteip=localsubnet program=C:\Program Files\Orrery\orrery.exe`
		if m.calls[0] != want || !noFirewall && len(m.calls) != 1 {
			t.Errorf("no firewall %t: got %q", noFirewall, m.calls)
		}
	}
}

// TestUninstallBeforeTheEngine leaves an engine alone that is uninstalled next.
func TestUninstallBeforeTheEngine(t *testing.T) {
	for _, goes := range []bool{false, true} {
		m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, installs: 1}
		m.installEngine()
		observe := m.observe(0)
		h, _ := observe(t.Context())
		if err := new(Run).writeConfig(h, confSet(h.Config.Text, "system_tray", "disabled")); err != nil {
			t.Fatal(err)
		}
		none := ""
		if err := state.Save(h.StatePath, state.State{PreviousTray: &none}); err != nil {
			t.Fatal(err)
		}
		if _, err := Execute(t.Context(), &Run{Sys: m, EngineGoes: goes}, observe, UninstallPlan, Options{}); err != nil {
			t.Fatal(err)
		}
		if conf := mustRead(t, h.Config.Path); strings.Contains(string(conf), "system_tray") {
			t.Errorf("config after uninstall:\n%s", conf)
		}
		if restarted := slices.Contains(m.calls, "net start VibepolloService"); restarted == goes {
			t.Errorf("engine goes: %t, calls: %q", goes, m.calls)
		}
	}
}

func TestSetupNeedsElevation(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), tailscaleInstalled: true}
	_, err := Execute(context.Background(), &Run{Sys: m}, m.observe(0), SetupPlan, Options{})
	if !errors.Is(err, ErrNotElevated) {
		t.Fatalf("got %v, want ErrNotElevated", err)
	}
	if len(m.calls) != 0 {
		t.Fatalf("ran commands without elevation: %q", m.calls)
	}
}

// TestUninstallTailscale takes only the Tailscale that Orrery brought.
func TestUninstallTailscale(t *testing.T) {
	for _, builtIn := range []bool{true, false} {
		m := &fakeMachine{t: t, tailscaleInstalled: true}
		r := &Run{Sys: m}
		for _, s := range UninstallPlan(Host{Tailnet: tailnet.Status{Installed: true, BuiltIn: builtIn}}, r) {
			if s.ID == "tailscale.remove" && !s.Done {
				if err := s.apply(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
		}
		if m.tailscaleInstalled == builtIn {
			t.Errorf("built in: %t, still there: %t", builtIn, m.tailscaleInstalled)
		}
	}
}

func TestSetupGoesOnWithoutTailscale(t *testing.T) {
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, noTailscale: true}
	var begun []string
	var manual []string
	run := &Run{Sys: m, Usage: state.UsageAnywhere}
	plan := func(h Host, r *Run) []Step {
		manual = nil
		for _, s := range tailscaleSteps(h, r) {
			if s.Manual && !s.Done {
				manual = append(manual, s.ID)
			}
		}
		return tailscaleSteps(h, r)
	}
	opts := Options{Started: func(s Step) { begun = append(begun, s.ID) }}
	if _, err := Execute(context.Background(), run, m.observe(0), plan, opts); err != nil || len(begun) != 1 || len(manual) != 2 {
		t.Fatalf("began %q, left %q, err %v", begun, manual, err)
	}
	// An update does not try.
	begun = nil
	if _, err := Execute(context.Background(), &Run{Sys: m}, m.observe(0), plan, opts); err != nil || len(begun) != 0 {
		t.Fatalf("an update began %q, err %v", begun, err)
	}
}

func TestEngineThatNeverStarts(t *testing.T) {
	defer func(d time.Duration) { settingsWait = d }(settingsWait)
	settingsWait = 0
	m := &fakeMachine{t: t, dir: t.TempDir(), elevated: true, installs: 1}
	_, err := Execute(context.Background(), &Run{Sys: m}, m.observe(0), SetupPlan, Options{})
	if err == nil || !strings.Contains(err.Error(), "Restart this PC") || m.installs != 1 {
		t.Fatalf("got %v after %d installations", err, m.installs)
	}
}

func TestDownloadRejectsChecksumMismatch(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("tampered")) }))
	t.Cleanup(srv.Close)
	defer func(c *http.Client) { downloadClient = c }(downloadClient)
	downloadClient = srv.Client()
	dir := t.TempDir()
	_, err := download(context.Background(), Release{URL: srv.URL, SHA256: strings.Repeat("0", 64)}, dir)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("got %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("a rejected download was left on disk")
	}
	if _, err := download(context.Background(), Release{URL: "http://example.com/x.exe"}, dir); err == nil {
		t.Fatal("expected plain HTTP to be refused")
	}
}

// TestDownloadOffline makes sure that every trouble with the network has the text
// that the setup window can translate.
func TestDownloadOffline(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("only the start"))
	}))
	defer func(c *http.Client) { downloadClient = c }(downloadClient)
	downloadClient = srv.Client()
	dir := t.TempDir()
	for _, what := range []string{"a connection that breaks off", "no connection"} {
		if _, err := download(context.Background(), Release{URL: srv.URL}, dir); err != update.ErrOffline {
			t.Errorf("%s: got %v", what, err)
		}
		srv.Close()
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Error("a broken download was left on disk")
	}
}

func mustRead(t *testing.T, path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestInTempDir(t *testing.T) {
	if !inTempDir(filepath.Join(os.TempDir(), "x", "orrery.exe")) {
		t.Error("a file under the temp dir was not detected")
	}
	if inTempDir(filepath.Join(filepath.Dir(os.TempDir()), "elsewhere", "orrery.exe")) {
		t.Error("a file outside the temp dir was flagged")
	}
}

func TestShortcutTakesEveryName(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows has shortcuts")
	}
	link := filepath.Join(t.TempDir(), "王小明 O’Neil's ünï", "Orrery.lnk")
	if err := os.Mkdir(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	create := func(target string) error {
		return OS{}.Exec(t.Context(), "powershell", "-NoProfile", "-NonInteractive", "-Command", shortcutScript(link, target))
	}
	if err := create(os.Args[0]); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(link); err != nil || !strings.Contains(strings.ReplaceAll(string(data), "\x00", ""), filepath.Base(os.Args[0])) {
		t.Fatalf("the shortcut does not start the program (%v): %q", err, data)
	}
	if create(`C:\not\a?path`) == nil || fileExists(link) {
		t.Error("a shortcut to nowhere is left behind")
	}
}
