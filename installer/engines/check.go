package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/state"
)

// check sets up this PC with program, an orrery.exe, pairs devices, updates the
// engine to r and tries everything that Orrery needs from it. It takes the PC
// over, so it only runs on one that has neither an engine nor Orrery yet.
func check(ctx context.Context, program string, r setup.Release) error {
	statePath, err := state.Path()
	if err != nil {
		return err
	}
	if err := emptyPC(statePath); err != nil {
		return err
	}
	if err := checkPermissions(ctx, r.Version); err != nil {
		return err
	}
	step("the permissions mean the same")

	go keepRunning(ctx)
	if err := orrery(ctx, program, "setup", "--yes", "--for", "home"); err != nil {
		return err
	}
	step("Orrery set this PC up")
	c := &checker{statePath: statePath, devices: map[string]*moonlight{}}
	for role := range engine.Roles {
		if err := c.pair(ctx, "old "+role, role); err != nil {
			return err
		}
	}
	if err := c.devicesWork(ctx); err != nil {
		return fmt.Errorf("before the update: %w", err)
	}
	step("devices pair with the version Orrery installs")

	if err := setup.UpdateEngine(ctx, r); err != nil {
		return fmt.Errorf("updating the engine: %w", err)
	}
	if err := within(3*time.Minute, func() error { return c.updated(ctx, r.Version) }); err != nil {
		return err
	}
	step("the engine is " + r.Version)
	for _, look := range []struct {
		name string
		do   func(context.Context) error
	}{
		{"devices and their permissions are still there", c.devicesWork},
		{"new devices pair with every role", c.newDevices},
		{"permissions, names and screens can be changed", c.changes},
		{"locking keeps every device out", c.lock},
		{"a removed device stays out", c.remove},
		{"sessions can be read", c.sessions},
		{"other PCs cannot open the engine's settings", c.settingsClosed},
		{"Orrery finds no problem", func(ctx context.Context) error { return orrery(ctx, program, "doctor") }},
		{"the setup has nothing left to do", func(ctx context.Context) error { return nothingLeft(ctx, program) }},
	} {
		if err := look.do(ctx); err != nil {
			return fmt.Errorf("%s: %w", look.name, err)
		}
		step(look.name)
	}
	return nil
}

func emptyPC(statePath string) error {
	if _, err := engine.FindConfig(); !errors.Is(err, engine.ErrNoConfig) {
		return errors.New("this PC has a streaming engine. Run this on an empty one")
	}
	if _, err := os.Stat(statePath); err == nil {
		return errors.New("this PC has Orrery. Run this on an empty one")
	}
	return nil
}

func step(what string) { fmt.Println("ok  ", what) }

func orrery(ctx context.Context, program string, args ...string) error {
	out, err := exec.CommandContext(ctx, program, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("orrery %s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}

// within tries do until it works or time is up.
func within(limit time.Duration, do func() error) error {
	for end := time.Now().Add(limit); ; time.Sleep(time.Second) {
		err := do()
		if err == nil || time.Now().After(end) {
			return err
		}
	}
}

var serviceProcess = regexp.MustCompile(`RUNNING[\s\S]*PID\s*:\s*(\d+)`)

// keepRunning runs the engine while its service is on. The service starts it on
// the screen of whoever is signed in, and a test machine may have no one.
func keepRunning(ctx context.Context) {
	// The service can restart so fast that only its process tells.
	service := func() string {
		for _, name := range engine.ServiceNames {
			out, _ := exec.CommandContext(ctx, "sc.exe", "queryex", name).Output()
			if m := serviceProcess.FindSubmatch(out); m != nil {
				return string(m[1])
			}
		}
		return ""
	}
	var own *exec.Cmd
	var ended chan struct{} // closed when own has ended
	var was string
	var since time.Time // when the service began
	for ; ctx.Err() == nil; time.Sleep(time.Second) {
		id := service()
		if id != was && own != nil {
			own.Process.Kill()
			<-ended
		}
		if id != was {
			was, since = id, time.Now()
		}
		if own != nil {
			select {
			case <-ended:
				own = nil
			default:
				continue
			}
		}
		if id == "" || time.Since(since) < 5*time.Second {
			continue
		}
		out, _ := exec.CommandContext(ctx, "tasklist.exe", "/fi", "imagename eq sunshine.exe", "/nh").Output()
		config, err := engine.FindConfig()
		if strings.Contains(string(out), "sunshine.exe") || err != nil {
			continue
		}
		c := exec.Command(config.Program())
		c.Dir = config.Dir()
		if c.Start() == nil {
			own, ended = c, make(chan struct{})
			go func(ended chan struct{}) { c.Wait(); close(ended) }(ended)
		}
	}
}

type checker struct {
	statePath string
	devices   map[string]*moonlight // by name
}

// find returns what the engine says about a device.
func (c *checker) find(ctx context.Context, name string) (*engine.Admin, engine.Client, error) {
	a, err := state.OpenAdmin()
	if err != nil {
		return nil, engine.Client{}, err
	}
	clients, err := a.Clients(ctx)
	if err != nil {
		return nil, engine.Client{}, err
	}
	i := slices.IndexFunc(clients, func(c engine.Client) bool { return c.Name == name })
	if i < 0 {
		return nil, engine.Client{}, fmt.Errorf("the engine does not know the device %q", name)
	}
	return a, clients[i], nil
}

func (c *checker) pair(ctx context.Context, name, role string) error {
	a, err := state.OpenAdmin()
	if err != nil {
		return err
	}
	return c.letIn(name, func(pin string) error {
		_, err := engine.Pair(ctx, a, engine.PairRequest{PIN: pin, Name: name, Role: role})
		return err
	})
}

// letIn has a new device ask to be paired, and calls enter with its PIN.
func (c *checker) letIn(name string, enter func(pin string) error) error {
	m, err := newMoonlight()
	if err != nil {
		return err
	}
	const pin = "4271"
	paired := make(chan error, 1)
	go func() { paired <- m.pair(pin) }()
	// The device has to ask before its PIN can be entered.
	if err := within(30*time.Second, func() error { return enter(pin) }); err != nil {
		return fmt.Errorf("pairing %s: %w", name, err)
	}
	if err := <-paired; err != nil {
		return fmt.Errorf("pairing %s: %w", name, err)
	}
	c.devices[name] = m
	return nil
}

// devicesWork looks at every device from both sides.
func (c *checker) devicesWork(ctx context.Context) error {
	for name, m := range c.devices {
		role := name[strings.LastIndex(name, " ")+1:]
		_, client, err := c.find(ctx, name)
		if err != nil {
			return err
		}
		if !client.Enabled || client.Perm != engine.Roles[role] {
			return fmt.Errorf("%s may do %s (enabled: %t), not %s", name, client.Perm, client.Enabled, engine.Roles[role])
		}
		if ok, answer := m.apps(); !ok {
			return fmt.Errorf("%s gets no list of apps: %s", name, answer)
		}
	}
	return nil
}

func (c *checker) newDevices(ctx context.Context) error {
	for role := range engine.Roles {
		if err := c.pair(ctx, "new "+role, role); err != nil {
			return err
		}
	}
	return c.devicesWork(ctx)
}

func (c *checker) updated(ctx context.Context, version string) error {
	config, err := engine.FindConfig()
	if err != nil {
		return err
	}
	if _, got := engine.Installed(config); got != version {
		return fmt.Errorf("the engine is %s after the update to %s", got, version)
	}
	if _, err := engine.Probe(ctx, config.Port()); err != nil {
		return err
	}
	a, err := state.OpenAdmin()
	if err != nil {
		return err
	}
	_, err = a.Clients(ctx)
	return err
}

func (c *checker) changes(ctx context.Context) error {
	const name = "new mobile"
	a, before, err := c.find(ctx, name)
	if err != nil {
		return err
	}
	for _, s := range []engine.Screen{engine.ScreenOnly, engine.ScreenExtend, engine.ScreenBeside, engine.ScreenMirror} {
		if err := a.SetScreen(ctx, before.UUID, s); err != nil {
			return err
		}
		_, now, err := c.find(ctx, name)
		if err != nil {
			return err
		}
		if got, ok := now.Screen(); !ok || got != s {
			return fmt.Errorf("the screen is %q after it was set to %q", got, s)
		}
		if now.Perm != before.Perm || !now.Enabled {
			return errors.New("changing the screen changed what the device may do")
		}
	}
	if err := a.SetPerm(ctx, before.UUID, engine.Roles["monitor"]); err != nil {
		return err
	}
	if err := a.SetName(ctx, before.UUID, "new monitor too"); err != nil {
		return err
	}
	_, now, err := c.find(ctx, "new monitor too")
	if err != nil {
		return err
	}
	if s, _ := now.Screen(); now.Perm != engine.Roles["monitor"] || s != engine.ScreenMirror {
		return fmt.Errorf("the device may do %s on the screen %q after the changes", now.Perm, s)
	}
	if err := a.SetPerm(ctx, before.UUID, before.Perm); err != nil {
		return err
	}
	return a.SetName(ctx, before.UUID, name)
}

func (c *checker) lock(ctx context.Context) error {
	a, err := state.OpenAdmin()
	if err != nil {
		return err
	}
	for _, change := range []struct {
		do func(context.Context, *engine.Admin, string) (server.LockResult, error)
		in bool
	}{{server.Lock, false}, {server.Unlock, true}} {
		res, err := change.do(ctx, a, c.statePath)
		if err != nil {
			return err
		}
		if len(res.Problems) > 0 || len(res.Clients) != len(c.devices) {
			return fmt.Errorf("%d of %d devices were changed: %v", len(res.Clients), len(c.devices), res.Problems)
		}
		for name, m := range c.devices {
			if in, answer := m.apps(); in != change.in {
				return fmt.Errorf("%s is let in: %t: %s", name, in, answer)
			}
		}
	}
	return c.devicesWork(ctx)
}

func (c *checker) remove(ctx context.Context) error {
	const name = "old pc"
	a, client, err := c.find(ctx, name)
	if err != nil {
		return err
	}
	if err := a.Unpair(ctx, client.UUID); err != nil {
		return err
	}
	if in, _ := c.devices[name].apps(); in {
		return errors.New("the device is still let in")
	}
	delete(c.devices, name)
	return c.devicesWork(ctx)
}

func (c *checker) sessions(ctx context.Context) error {
	a, client, err := c.find(ctx, "new tv")
	if err != nil {
		return err
	}
	_, running := a.Running(ctx)
	_, active := a.ActiveStreams(ctx)
	_, finished := a.FinishedStreams(ctx)
	_, _, link := a.Link(ctx)
	return errors.Join(running, active, finished, link, a.Disconnect(ctx, client.UUID))
}

// settingsClosed signs in to the engine's settings and reads them through this
// PC's own network address, which the engine takes for another PC. It serves the
// empty page to everyone, so only these say who can use it.
func (c *checker) settingsClosed(ctx context.Context) error {
	conn, err := net.Dial("udp4", "192.0.2.1:9") // sends nothing
	if err != nil {
		return err
	}
	defer conn.Close()
	st, err := state.Open()
	if err != nil {
		return err
	}
	address := net.JoinHostPort(conn.LocalAddr().(*net.UDPAddr).IP.String(), fmt.Sprint(st.Engine.Port))
	client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	for path, method := range map[string]string{"/api/auth/login": http.MethodPost, "/api/password": http.MethodPost, "/api/config": http.MethodGet, "/api/clients/list": http.MethodGet} {
		req, err := http.NewRequestWithContext(ctx, method, "https://"+address+path, strings.NewReader("{}"))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			return fmt.Errorf("%s answered another PC with HTTP %d", path, res.StatusCode)
		}
	}
	return nil
}

func nothingLeft(ctx context.Context, program string) error {
	out, err := exec.CommandContext(ctx, program, "setup", "--dry-run", "--for", "home").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, out)
	}
	if strings.Contains(string(out), "[todo]") {
		return fmt.Errorf("the update undid some of it:\n%s", out)
	}
	return nil
}
