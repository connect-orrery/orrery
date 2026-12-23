package server

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/update"
)

func TestSoftware(t *testing.T) {
	for _, c := range []struct{ name, version, next, tested string }{
		{"Vibepollo", "2.18.8", "2.18.9", "2.18.9"},
		{"Vibepollo", "2.18.9", "", "2.18.9"},
		{"Vibepollo", "2.24.34", "", "2.18.9"},
		{"Sunshine", "1.0.0", "", ""},
		{"", "", "", ""},
	} {
		if got := softwareIn(doctor.Input{EngineName: c.name, EngineVersion: c.version}, setup.Release{Version: "2.18.9"})[softwareEngine]; got.Next != c.next || got.Tested != c.tested {
			t.Errorf("%s %s: %+v", c.name, c.version, got)
		}
	}

	defer func(r setup.Release) { setup.EngineRelease = r }(setup.EngineRelease)
	setup.EngineRelease.Version = "2.18.9"
	var mu sync.Mutex
	var installed setup.Release
	in := doctor.Input{EngineName: "Vibepollo", EngineVersion: "2.18.8"}
	in.Tailnet.Version, in.Tailnet.Latest = "1.0.0", "1.0.1"
	s, _ := newDeviceServer(t)
	s.Gather = func(context.Context) doctor.Input { mu.Lock(); defer mu.Unlock(); return in }
	s.Software = &Software{Update: map[string]func(context.Context, setup.Release) error{
		softwareEngine: func(_ context.Context, r setup.Release) error { installed = r; return update.ErrRestart },
		softwareTailscale: func(context.Context, setup.Release) error {
			// It goes on after its command has ended.
			time.AfterFunc(100*time.Millisecond, func() { mu.Lock(); defer mu.Unlock(); in.Tailnet.Version, in.Tailnet.Latest = "1.0.1", "" })
			return nil
		},
	}}
	local, phone := s.LocalHandler(), s.RemoteHandler([]string{"host"})
	post := func(h http.Handler, id string) int {
		req := httptest.NewRequest("POST", "/v1/software/"+id+"/update", nil)
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	settle := func(id string) (p SoftwareStatus) {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			rec := httptest.NewRecorder()
			local.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/software", nil))
			var all map[string]SoftwareStatus
			json.Unmarshal(rec.Body.Bytes(), &all)
			if p = all[id]; !p.Working {
				break
			}
		}
		return p
	}

	if code := post(phone, softwareTailscale); code < 400 {
		t.Errorf("a phone could update: %d", code)
	}
	if code := post(local, "other"); code != http.StatusConflict {
		t.Errorf("an unknown program: %d", code)
	}
	s.Sessions.list = []Session{{Client: "u-tv"}}
	if code := post(local, softwareTailscale); code != http.StatusConflict {
		t.Errorf("during a stream: %d", code)
	}
	s.Sessions.list = nil
	if code := post(local, softwareTailscale); code != http.StatusAccepted {
		t.Fatalf("tailscale: %d", code)
	}
	if code := post(local, softwareEngine); code != http.StatusConflict {
		t.Errorf("two at once: %d", code)
	}
	if p := settle(softwareTailscale); p.Working || p.Error != "" || p.Version != "1.0.1" || p.Next != "" {
		t.Errorf("tailscale: %+v", p)
	}
	if code := post(local, softwareTailscale); code != http.StatusConflict {
		t.Errorf("updating again: %d", code)
	}
	post(local, softwareEngine)
	if p := settle(softwareEngine); !p.Restart || p.Error != "" {
		t.Errorf("engine: %+v", p)
	}
	s.Software.Update[softwareEngine] = func(_ context.Context, r setup.Release) error { installed = r; return errors.New("broken") }
	post(local, softwareEngine)
	if p := settle(softwareEngine); p.Error != "broken" || p.Restart || installed.Version != "2.18.9" {
		t.Errorf("a failure: %+v after installing %s", p, installed.Version)
	}

	// Versions that were tested later come from the signed list.
	public, private, _ := ed25519.GenerateKey(nil)
	entry := func(version string) *setup.TestedEngine {
		return &setup.TestedEngine{Version: version, File: "VibepolloSetup.exe", SHA256: strings.Repeat("ab", 32), Orrery: "1.0.0"}
	}
	list, err := setup.EngineList{Stable: entry("2.19.0"), Early: entry("2.20.0")}.Sign(private)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(list) }))
	defer srv.Close()
	s.Version = "1.0.0"
	s.Software.Engines = &setup.EngineSource{URL: srv.URL, Key: public, Client: srv.Client()}
	s.Software.look(t.Context())
	for _, want := range []string{"2.19.0", "2.20.0"} {
		if p := settle(softwareEngine); p.Next != want || !p.Choice {
			t.Errorf("offers %+v, want %s", p, want)
		}
		post(local, softwareEngine)
		settle(softwareEngine)
		if installed.Version != want || installed.SHA256 != strings.Repeat("ab", 32) {
			t.Errorf("installed %+v, want %s", installed, want)
		}
		ask(t, s, "POST", "/v1/settings", `{"language":"auto","theme":"auto","earlyEngine":true}`, http.StatusOK)
	}
	// A list that cannot be trusted changes nothing.
	list = append(list, ' ')
	s.Software.look(t.Context())
	if p := settle(softwareEngine); p.Next != "2.20.0" {
		t.Errorf("after a forged list: %+v", p)
	}
}

func TestTailscaleFromThePanel(t *testing.T) {
	var mu sync.Mutex
	var in doctor.Input
	s, _ := newDeviceServer(t)
	s.Gather = func(context.Context) doctor.Input { mu.Lock(); defer mu.Unlock(); return in }
	address, opened := "", ""
	install := update.ErrRefused
	s.Software = &Software{
		InstallTailscale: func(context.Context) error {
			if install == nil {
				mu.Lock()
				defer mu.Unlock()
				in.Tailnet.Installed = true
			}
			return install
		},
		Connect: func(context.Context) (string, error) { return address, nil },
		Open:    func(a string) error { opened = a; return nil },
	}
	post := func(h http.Handler, path string) (int, string) {
		req := httptest.NewRequest("POST", path, nil)
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	local := s.LocalHandler()
	wait := func() SoftwareStatus {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if p := s.software(t.Context())[softwareTailscale]; !p.Working {
				return p
			}
		}
		t.Fatal("it never ended")
		return SoftwareStatus{}
	}
	for _, path := range []string{"/v1/tailscale/install", "/v1/tailscale/connect"} {
		if code, _ := post(s.RemoteHandler([]string{"host"}), path); code < 400 {
			t.Errorf("a phone could do %s: %d", path, code)
		}
	}
	post(local, "/v1/tailscale/install")
	if p := wait(); p.Error != update.ErrRefused.Error() {
		t.Errorf("without permission: %+v", p)
	}
	install = nil
	post(local, "/v1/tailscale/install")
	if p := wait(); p.Error != "" {
		t.Errorf("installed: %+v", p)
	}
	if code, _ := post(local, "/v1/tailscale/install"); code != http.StatusConflict {
		t.Errorf("installing twice: %d", code)
	}
	if code, body := post(local, "/v1/tailscale/connect"); code != http.StatusOK || opened != "" {
		t.Errorf("already signed in: %d %s, opened %q", code, body, opened)
	}
	address = "https://login.tailscale.com/a/1"
	if code, _ := post(local, "/v1/tailscale/connect"); code != http.StatusOK || opened != address {
		t.Errorf("signing in: %d, opened %q", code, opened)
	}
}

// An engine that refuses Orrery's login says so in a way that the panel can
// translate, and only someone at the PC can repair it.
func TestRepair(t *testing.T) {
	s, _ := newDeviceServer(t)
	repaired := make(chan bool, 1)
	s.Software = &Software{Repair: func(context.Context) error { repaired <- true; return nil }}
	refuses := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	t.Cleanup(refuses.Close)
	s.Admin = func() (*engine.Admin, error) {
		_, port, _ := net.SplitHostPort(refuses.Listener.Addr().String())
		n, _ := strconv.Atoi(port)
		return engine.NewAdmin(n, sha256.Sum256(refuses.Certificate().Raw), engine.BearerAuth("old")), nil
	}
	rec := httptest.NewRecorder()
	s.LocalHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/v1/devices", nil))
	if !strings.Contains(rec.Body.String(), state.ErrAccessLost.Error()) {
		t.Errorf("devices: HTTP %d, %s", rec.Code, rec.Body)
	}
	for _, c := range []struct {
		h    http.Handler
		want int
	}{{s.RemoteHandler([]string{"host"}), http.StatusNotFound}, {s.LocalHandler(), http.StatusAccepted}} {
		req := httptest.NewRequest("POST", "/v1/engine/repair", nil)
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		c.h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("repair: HTTP %d, want %d", rec.Code, c.want)
		}
	}
	<-repaired
}

func TestMobileData(t *testing.T) {
	var mu sync.Mutex
	in := doctor.Input{}
	var result error
	s, _ := newDeviceServer(t)
	s.Gather = func(context.Context) doctor.Input { mu.Lock(); defer mu.Unlock(); return in }
	s.Software = &Software{AllowMobileData: func(context.Context) error {
		if result == nil {
			mu.Lock()
			defer mu.Unlock()
			in.Config.Values = map[string]string{"address_family": "both"}
		}
		return result
	}}
	status := func() *SoftwareStatus {
		rec := httptest.NewRecorder()
		s.LocalHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/v1/status", nil))
		var out struct{ MobileData *SoftwareStatus }
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out.MobileData
	}
	allow := func(h http.Handler) int {
		req := httptest.NewRequest("POST", "/v1/engine/mobile-data", nil)
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if m := status(); m == nil || !m.Working {
				break
			}
		}
		return rec.Code
	}
	if code := allow(s.RemoteHandler([]string{"host"})); code < 400 || status() == nil {
		t.Fatalf("a phone changed the engine: HTTP %d", code)
	}
	result = update.ErrRefused
	if code := allow(s.LocalHandler()); code != http.StatusAccepted || status() == nil || status().Error != update.ErrRefused.Error() {
		t.Fatalf("refused: HTTP %d, %+v", code, status())
	}
	result = nil
	if code := allow(s.LocalHandler()); code != http.StatusAccepted || status() != nil {
		t.Fatalf("allowed: HTTP %d, %+v", code, status())
	}
}
