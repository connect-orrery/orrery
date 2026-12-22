package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/state"
)

// TestMain lets the test binary stand in for an add-on, which records each
// request it gets in a file.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "fake-addon" {
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		f, _ := os.OpenFile(os.Args[2], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		f.WriteString(line)
		f.Close()
		fmt.Println(`{"type":"result","data":{"did":true}}`)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type addonFixture struct {
	t      *testing.T
	server *Server
	calls  string
	audit  string
	// at says which device answers at an address.
	at map[string]string
}

func newAddonFixture(t *testing.T) *addonFixture {
	t.Helper()
	dir := t.TempDir()
	f := &addonFixture{t: t, server: testServer(), calls: filepath.Join(dir, "calls"), audit: filepath.Join(dir, "audit.jsonl"), at: map[string]string{"192.168.1.2": "tv-den"}}
	m, err := addonhost.ParseManifest([]byte(`{"id":"tv/test","api":1,"name":"n","description":"d","targets":["tv"],"needs":["adb"],"commands":{
		"read":{"title":"Read"},
		"change":{"title":"Change","writes":true,"args":{"items":{"type":"strings","description":"d","required":true}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	exe, _ := os.Executable()
	statePath := filepath.Join(dir, "state.json")
	f.server.StatePath = func() (string, error) { return statePath, nil }
	f.server.Addons = &Addons{
		Installed: []addonhost.Addon{{Manifest: m, Exec: []string{exe, "fake-addon", f.calls}}},
		Host:      addonhost.Host{DataDir: filepath.Join(dir, "data")},
		AuditPath: f.audit,
		CheckAddress: func(_, a string) (string, error) {
			if a == "bad" {
				return "", fmt.Errorf("bad address")
			}
			return a, nil
		},
		CheckDevice: func(_ context.Context, _, address string, progress func(string)) (string, error) {
			progress("asking")
			if f.at[address] == "" {
				return "", errors.New("no answer")
			}
			return f.at[address], nil
		},
	}
	// A run that goes on after its test would write into the folder while that
	// is removed.
	t.Cleanup(func() {
		a := f.server.Addons
		for going := true; going; time.Sleep(10 * time.Millisecond) {
			a.mu.Lock()
			going = a.count(RunRunning) > 0
			a.mu.Unlock()
		}
		a.running.Lock()
		a.running.Unlock()
	})
	f.save(state.Device{ID: "u-den", Name: "Den", Kind: "tv", Address: "192.168.1.2"})
	f.do("POST", "/v1/addons/install", `{"addon":"tv/test","device":"den"}`, http.StatusOK)
	return f
}

// save replaces the saved devices.
func (f *addonFixture) save(devices ...state.Device) {
	f.t.Helper()
	if err := f.server.editState(func(st *state.State) error { st.Devices = devices; return nil }); err != nil {
		f.t.Fatal(err)
	}
}

func (f *addonFixture) do(method, path, body string, want int) Run {
	f.t.Helper()
	rec := httptest.NewRecorder()
	f.server.LocalHandler().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if rec.Code != want {
		f.t.Fatalf("%s %s %s: got %d, want %d: %s", method, path, body, rec.Code, want, rec.Body)
	}
	var run Run
	json.Unmarshal(rec.Body.Bytes(), &run)
	return run
}

func (f *addonFixture) called() string {
	data, _ := os.ReadFile(f.calls)
	return string(data)
}

const changeRequest = `{"addon":"tv/test","command":"change","args":{"items":["a"]},"reason":"why"}`

func TestReadsRunAtOnce(t *testing.T) {
	f := newAddonFixture(t)
	run := f.do("POST", "/v1/addons/runs", `{"addon":"tv/test","command":"read"}`, http.StatusAccepted)
	run = f.do("GET", "/v1/addons/runs/"+run.ID+"?wait=20", "", http.StatusOK)
	if run.State != RunDone || string(run.Result) != `{"did":true}` {
		t.Fatalf("run: %+v", run)
	}
}

func TestChangesNeedApproval(t *testing.T) {
	f := newAddonFixture(t)
	run := f.do("POST", "/v1/addons/runs", changeRequest, http.StatusAccepted)
	if run.State != RunWaiting {
		t.Fatalf("state %s, want waiting", run.State)
	}
	time.Sleep(300 * time.Millisecond)
	if got := f.called(); got != "" {
		t.Fatalf("the add-on ran without approval: %s", got)
	}
	f.do("POST", "/v1/addons/runs/"+run.ID+"/approve", "", http.StatusOK)
	run = f.do("GET", "/v1/addons/runs/"+run.ID+"?wait=20", "", http.StatusOK)
	if run.State != RunDone || !strings.Contains(f.called(), `"args":{"items":["a"]}`) {
		t.Fatalf("run %+v, calls %s", run, f.called())
	}
	f.do("POST", "/v1/addons/runs/"+run.ID+"/approve", "", http.StatusConflict)

	audit, _ := os.ReadFile(f.audit)
	for _, event := range []string{"requested", "approved", "done"} {
		if !strings.Contains(string(audit), `"event":"`+event+`"`) {
			t.Errorf("the audit does not record %q:\n%s", event, audit)
		}
	}
}

func TestChangesThatMustNotRun(t *testing.T) {
	for name, stop := range map[string]func(*addonFixture, string){
		"denied": func(f *addonFixture, id string) {
			f.do("POST", "/v1/addons/runs/"+id+"/deny", "", http.StatusOK)
		},
		"expired": func(f *addonFixture, _ string) {
			f.server.Addons.runs[0].Created = time.Now().Add(-approvalWindow - time.Minute)
		},
		"uninstalled": func(f *addonFixture, _ string) {
			f.do("POST", "/v1/addons/uninstall", `{"addon":"tv/test","device":"Den"}`, http.StatusOK)
		},
		"device removed": func(f *addonFixture, _ string) {
			f.save()
		},
		"not auditable": func(f *addonFixture, _ string) {
			f.server.Addons.AuditPath = filepath.Join(f.calls+".dir\x00", "audit")
		},
	} {
		f := newAddonFixture(t)
		run := f.do("POST", "/v1/addons/runs", changeRequest, http.StatusAccepted)
		stop(f, run.ID)
		f.do("POST", "/v1/addons/runs/"+run.ID+"/approve", "", http.StatusConflict)
		time.Sleep(200 * time.Millisecond)
		if f.called() != "" {
			t.Errorf("%s: the add-on ran", name)
		}
	}
}

func TestRunRequestsThatAreRefused(t *testing.T) {
	f := newAddonFixture(t)
	for _, body := range []string{
		`{"addon":"tv/other","command":"read"}`,
		`{"addon":"tv/test","command":"erase"}`,
		`{"addon":"tv/test","command":"read","device":"Attic"}`,
		`{"addon":"tv/test","command":"change","args":{"items":["a"]}}`,
		`{"addon":"tv/test","command":"change","reason":"why"}`,
		`{"addon":"tv/test","command":"change","reason":"why","args":{"items":["a"],"shell":"x"}}`,
	} {
		f.do("POST", "/v1/addons/runs", body, http.StatusBadRequest)
	}
	for range maxWaiting {
		f.do("POST", "/v1/addons/runs", changeRequest, http.StatusAccepted)
	}
	f.do("POST", "/v1/addons/runs", changeRequest, http.StatusBadRequest)
}

func TestAddonsAreInstalledPerDevice(t *testing.T) {
	f := newAddonFixture(t)
	f.save(f.server.state().Devices[0], state.Device{ID: "u-attic", Name: "Attic", Kind: "tv", Address: "192.168.1.9"},
		state.Device{ID: "u-radio", Name: "Radio", Kind: "radio", Address: "192.168.1.10"})
	f.do("POST", "/v1/addons/runs", `{"addon":"tv/test","command":"read","device":"u-attic"}`, http.StatusBadRequest)
	if run := f.do("POST", "/v1/addons/runs", `{"addon":"tv/test","command":"read"}`, http.StatusAccepted); run.Device != "Den" {
		t.Fatalf("ran on %q", run.Device)
	}
	f.do("POST", "/v1/addons/install", `{"addon":"tv/test","device":"Attic"}`, http.StatusOK)
	f.do("POST", "/v1/addons/runs", `{"addon":"tv/test","command":"read"}`, http.StatusBadRequest)
	f.server.Addons.Installed[0].Manifest.Uses = []string{"tv/helper"}
	f.do("POST", "/v1/addons/install", `{"addon":"tv/test","device":"Attic"}`, http.StatusOK)
	if st := f.server.state(); !slices.Equal(st.Devices[1].Addons, []string{"tv/test", "tv/helper"}) {
		t.Fatalf("installed for Attic: %v", st.Devices[1].Addons)
	}
	f.do("POST", "/v1/addons/install", `{"addon":"tv/test","device":"Radio"}`, http.StatusBadRequest)
	f.do("POST", "/v1/addons/install", `{"addon":"tv/other","device":"Den"}`, http.StatusBadRequest)
}

func TestConnectDevice(t *testing.T) {
	f := newAddonFixture(t)
	connect := func(id, body string, want int) Run {
		run := f.do("POST", "/v1/devices/"+id+"/connect", body, want)
		if want != http.StatusAccepted {
			return run
		}
		return f.do("GET", "/v1/addons/runs/"+run.ID+"?wait=5", "", http.StatusOK)
	}
	if run := connect("u-den", "{}", http.StatusAccepted); run.State != RunDone {
		t.Fatalf("saved address: %+v", run)
	}
	f.save(f.server.state().Devices[0], state.Device{ID: "u-attic", Name: "Attic"})
	connect("u-attic", "{}", http.StatusBadRequest)
	connect("u-attic", `{"address":"bad"}`, http.StatusBadRequest)
	if run := connect("u-attic", `{"address":"192.168.1.2"}`, http.StatusAccepted); run.Error != errTaken.Error() {
		t.Fatalf("the same TV twice: %+v", run)
	}
	connect("u-none", "{}", http.StatusBadRequest)
	if run := connect("u-attic", `{"address":"192.168.1.9"}`, http.StatusAccepted); run.State != RunFailed || run.Error != "no answer" {
		t.Fatalf("unreachable device: %+v", run)
	}
	if d := f.server.state().Devices[1]; d.Address != "" {
		t.Fatalf("saved an address that does not work: %+v", d)
	}

	// A new router swaps the addresses of two TVs.
	f.at["192.168.1.9"] = "tv-attic"
	connect("u-attic", `{"address":"192.168.1.9"}`, http.StatusAccepted)
	f.at["192.168.1.2"], f.at["192.168.1.9"] = "tv-attic", "tv-den"
	if run := connect("u-den", "{}", http.StatusAccepted); run.Error != errOtherTV.Error() {
		t.Fatalf("another TV at the address: %+v", run)
	}
	run := f.do("POST", "/v1/addons/runs", changeRequest, http.StatusAccepted)
	f.do("POST", "/v1/addons/runs/"+run.ID+"/approve", "", http.StatusOK)
	if run = f.do("GET", "/v1/addons/runs/"+run.ID+"?wait=20", "", http.StatusOK); run.Error != errOtherTV.Error() || f.called() != "" {
		t.Fatalf("changed another TV: %+v, calls %q", run, f.called())
	}
	for id, address := range map[string]string{"u-den": "192.168.1.9", "u-attic": "192.168.1.2"} {
		if run := connect(id, `{"address":"`+address+`"}`, http.StatusAccepted); run.State != RunDone {
			t.Fatalf("%s at its new address: %+v", id, run)
		}
	}
	for _, d := range f.server.state().Devices {
		if d.Address == "" || d.Kind != "android-tv" || d.Identity != strings.Replace(d.ID, "u-", "tv-", 1) {
			t.Errorf("after the swap: %+v", d)
		}
	}
}

func TestDeviceNamesAreHarmless(t *testing.T) {
	for _, name := range []string{"", "a\" ; reboot", "a\nb", "$(x)", "a`b", "-x", strings.Repeat("a", 65)} {
		if _, err := checkName(name); err == nil {
			t.Errorf("%q was accepted", name)
		}
	}
	for in, want := range map[string]string{
		"Télé du salon": "Télé du salon", "Mom's TV (2)": "Mom's TV (2)", `"; rm -rf / #`: "rm -rf", "$$$": "TV", strings.Repeat("电", 40): strings.Repeat("电", 21),
	} {
		got := suggestName(in)
		if got != want || !deviceName.MatchString(got) {
			t.Errorf("%q became %q, want %q", in, got, want)
		}
	}
}
