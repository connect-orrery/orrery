package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
)

type lockEngine struct {
	mu           sync.Mutex
	enabled      map[string]bool
	names        map[string]string
	disconnected []string
}

func (e *lockEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var in map[string]any
	json.NewDecoder(r.Body).Decode(&in)
	switch r.URL.Path {
	case "/api/clients/list":
		var list []map[string]any
		for _, uuid := range []string{"tv", "pc", "old"} {
			list = append(list, map[string]any{"uuid": uuid, "name": e.names[uuid], "enabled": e.enabled[uuid]})
		}
		json.NewEncoder(w).Encode(map[string]any{"named_certs": list})
	case "/api/clients/update":
		e.enabled[in["uuid"].(string)] = in["enabled"].(bool)
		json.NewEncoder(w).Encode(map[string]bool{"status": true})
	case "/api/clients/disconnect":
		e.disconnected = append(e.disconnected, in["uuid"].(string))
		json.NewEncoder(w).Encode(map[string]bool{"status": true})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// A phone may lose its connection right after it asked for the lock.
func TestLockGoesOnWithoutThePhone(t *testing.T) {
	s, _ := newDeviceServer(t)
	gone, leave := context.WithCancel(t.Context())
	leave()
	req := httptest.NewRequestWithContext(gone, "POST", "/v1/lock", nil)
	req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
	rec := httptest.NewRecorder()
	s.RemoteHandler([]string{"host"}).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || len(s.state().Locked) != 2 {
		t.Errorf("got %d, and these are locked: %q", rec.Code, s.state().Locked)
	}
}

// Whoever is at the PC has the last word: a phone cannot undo a lock made there,
// and Orrery's page is closed to it until then.
func TestLockedAtPC(t *testing.T) {
	s, _ := newDeviceServer(t)
	phone := func(method, path string) (int, string) {
		req := httptest.NewRequest(method, path, nil)
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		s.RemoteHandler([]string{"host"}).ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK)

	if code, body := phone("POST", "/v1/lock"); code != http.StatusOK {
		t.Fatalf("locking from the phone: %d %s", code, body)
	}
	if code, body := phone("POST", "/v1/unlock"); code != http.StatusOK || s.state().Locked != nil {
		t.Fatalf("a phone cannot undo its own lock: %d %s", code, body)
	}

	phone("POST", "/v1/lock")
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK) // takes the phone's lock over
	for _, call := range [][2]string{{"POST", "/v1/unlock"}, {"POST", "/v1/lock"}, {"GET", "/v1/devices"}, {"GET", "/v1/settings"}, {"GET", "/v1/doctor"}, {"POST", "/v1/devices/u-tv/remove"}, {"GET", "/v1/control"}} {
		if code, _ := phone(call[0], call[1]); code != http.StatusLocked {
			t.Errorf("%s from the phone: %d", call, code)
		}
	}
	if code, body := phone("GET", "/v1/status"); code != http.StatusOK || strings.TrimSpace(body) != `{"locked":true,"lockedAtPC":true}` {
		t.Errorf("the phone learns more than that the PC is locked: %d %s", code, body)
	}
	if code, _ := phone("GET", "/"); code != http.StatusOK {
		t.Errorf("the page does not open to say that the PC is locked: %d", code)
	}
	// A phone's request that was let through just before the lock.
	admin, _ := s.Admin()
	path, _ := s.StatePath()
	if _, err := unlockFromPhone(t.Context(), admin, path); err == nil || s.state().Locked == nil {
		t.Errorf("a late request unlocked the PC: %v", err)
	}

	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	if code, body := phone("GET", "/v1/devices"); code != http.StatusOK || s.state().LockedAtPC {
		t.Errorf("after unlocking at the PC: %d %s", code, body)
	}
}

// Only the owner ends a lock, even when no locked device is left.
func TestLockStays(t *testing.T) {
	locked := func(s *Server) bool {
		rec := httptest.NewRecorder()
		s.LocalHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/v1/status", nil))
		var status struct{ Locked bool }
		json.Unmarshal(rec.Body.Bytes(), &status)
		return status.Locked
	}
	for name, then := range map[string]func(s *Server, e *fakeEngine){
		"nothing": func(*Server, *fakeEngine) {},
		"the last device is removed": func(s *Server, _ *fakeEngine) {
			ask(t, s, "POST", "/v1/devices/u-tv/remove", "", http.StatusOK)
			ask(t, s, "POST", "/v1/devices/u-phone/remove", "", http.StatusOK)
		},
		"the time of the last guest is up": func(s *Server, _ *fakeEngine) {
			past := time.Now().Add(-time.Minute)
			s.editState(func(st *state.State) error {
				for i := range st.Devices {
					st.Devices[i].Until = &past
				}
				return nil
			})
			s.endGuests(t.Context(), time.Now())
		},
	} {
		s, e := newDeviceServer(t)
		ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
		ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
		then(s, e)
		if !locked(s) {
			t.Errorf("%s: the PC is no longer locked", name)
		}
		ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
		if locked(s) {
			t.Errorf("%s: the PC cannot be unlocked", name)
		}
	}
	s, e := newDeviceServer(t)
	for _, c := range e.clients {
		c["enabled"] = false
	}
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	if !locked(s) {
		t.Error("a PC whose devices are all blocked cannot be locked")
	}
}

func TestLockAndUnlock(t *testing.T) {
	e := &lockEngine{
		enabled: map[string]bool{"tv": true, "pc": true, "old": false},
		names:   map[string]string{"tv": "TV", "pc": "PC", "old": "Old phone"},
	}
	srv := httptest.NewTLSServer(e)
	t.Cleanup(srv.Close)
	_, p, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(p)
	admin := engine.NewAdmin(port, sha256.Sum256(srv.Certificate().Raw), engine.BearerAuth("t"))
	path := filepath.Join(t.TempDir(), "state.json")
	ctx := context.Background()

	res, err := Lock(ctx, admin, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Clients) != 2 || e.enabled["tv"] || e.enabled["pc"] || len(e.disconnected) != 2 {
		t.Fatalf("after lock: res=%+v enabled=%v disconnected=%v", res, e.enabled, e.disconnected)
	}
	if st, _ := state.Load(path); len(st.Locked) != 2 {
		t.Fatalf("locked clients not saved: %v", st.Locked)
	}

	if _, err := Unlock(ctx, admin, path); err != nil {
		t.Fatal(err)
	}
	if !e.enabled["tv"] || !e.enabled["pc"] || e.enabled["old"] {
		t.Fatalf("unlock must restore only what lock blocked: %v", e.enabled)
	}
	if st, _ := state.Load(path); len(st.Locked) != 0 {
		t.Fatalf("locked list not cleared: %v", st.Locked)
	}
}
