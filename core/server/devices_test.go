package server

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// fakeEngine is an engine with paired clients and one device waiting to pair
// with the PIN 1234.
type fakeEngine struct {
	mu      sync.Mutex
	clients []map[string]any
	// pairing is a device that finishes pairing at the time ready.
	pairing map[string]any
	ready   time.Time
	// app is what a device that left has paused.
	app string
	// stream is the device that streams the app, and load what is known of it.
	stream string
	load   map[string]any
	// settings are those for all devices, and share is the share of repair data
	// that the engine sends with.
	settings map[string]any
	share    any
	// refuse makes every change to a client fail.
	refuse bool
	// starting means that it has not read its devices yet.
	starting bool
}

func (e *fakeEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var in map[string]any
	json.NewDecoder(r.Body).Decode(&in)
	if e.pairing != nil && time.Now().After(e.ready) {
		e.clients, e.pairing = append(e.clients, e.pairing), nil
	}
	i := slices.IndexFunc(e.clients, func(c map[string]any) bool { return c["uuid"] == in["uuid"] })
	ok := i >= 0
	switch r.URL.Path {
	case "/serverinfo":
		if e.starting {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		io.WriteString(w, `<root status_code="200"/>`)
		return
	case "/api/clients/list":
		list := e.clients
		if e.starting {
			list = nil
		}
		json.NewEncoder(w).Encode(map[string]any{"named_certs": list})
		return
	case "/api/pin":
		if ok = in["pin"] == "1234"; ok {
			e.pairing = map[string]any{"uuid": "new", "name": in["name"], "enabled": true, "perm": 0x3000000}
			e.ready = time.Now().Add(400 * time.Millisecond)
		}
	case "/api/session/status":
		json.NewEncoder(w).Encode(map[string]any{"appName": e.app, "paused": e.app != "" && e.stream == ""})
		return
	case "/api/history/sessions/active":
		list := []map[string]any{}
		if e.stream != "" {
			x := map[string]any{"device_name": e.stream}
			maps.Copy(x, e.load)
			list = append(list, x)
		}
		json.NewEncoder(w).Encode(map[string]any{"sessions": list})
		return
	case fmt.Sprint("/api/history/sessions/", e.load["uuid"]):
		json.NewEncoder(w).Encode(e.load)
		return
	case "/api/config":
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(e.settings)
			return
		}
		if e.settings == nil {
			e.settings = map[string]any{}
		}
		_, risky := in["fec_percentage"]
		maps.Copy(e.settings, in)
		maps.DeleteFunc(e.settings, func(_ string, v any) bool { return v == nil })
		if !risky {
			e.share = e.settings["fec_percentage"]
		}
		json.NewEncoder(w).Encode(map[string]bool{"status": true, "appliedNow": !risky})
		return
	case "/api/clients/disconnect":
		if ok && e.clients[i]["name"] == e.stream && !e.refuse {
			e.stream = ""
		}
	case "/api/apps/close":
		e.app, ok = "", true
	case "/api/clients/update":
		if ok = ok && !e.refuse; ok {
			e.clients[i] = in
		}
	case "/api/clients/unpair":
		if ok {
			e.clients = slices.Delete(e.clients, i, i+1)
		}
	}
	json.NewEncoder(w).Encode(map[string]bool{"status": ok})
}

// serveEngine serves the engine's admin API and, one port below, what devices ask.
// It returns the server of the admin API and its port.
func serveEngine(t *testing.T, e http.Handler) (*httptest.Server, int) {
	t.Helper()
	for range 100 {
		devices := httptest.NewServer(e)
		port := devices.Listener.Addr().(*net.TCPAddr).Port + 1
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			devices.Close()
			continue
		}
		admin := httptest.NewUnstartedServer(e)
		admin.Listener.Close()
		admin.Listener = l
		admin.StartTLS()
		t.Cleanup(devices.Close)
		t.Cleanup(admin.Close)
		return admin, port
	}
	t.Fatal("no two free ports next to each other")
	return nil, 0
}

func newDeviceServer(t *testing.T) (*Server, *fakeEngine) {
	t.Helper()
	e := &fakeEngine{clients: []map[string]any{
		{"uuid": "u-tv", "name": "Den", "enabled": true, "perm": engine.Roles["tv"], "hdr_profile": "keep me"},
		{"uuid": "u-phone", "name": "Phone", "enabled": true, "perm": engine.Roles["mobile"]},
	}}
	srv, port := serveEngine(t, e)
	s := testServer()
	s.Admin = func() (*engine.Admin, error) {
		return engine.NewAdmin(port, sha256.Sum256(srv.Certificate().Raw), engine.BearerAuth("t")), nil
	}
	path := filepath.Join(t.TempDir(), "state.json")
	s.StatePath = func() (string, error) { return path, nil }
	return s, e
}

func ask(t *testing.T, s *Server, method, path, body string, want int) []Device {
	t.Helper()
	rec := httptest.NewRecorder()
	s.LocalHandler().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if rec.Code != want {
		t.Fatalf("%s %s %s: got %d, want %d: %s", method, path, body, rec.Code, want, rec.Body)
	}
	var out struct{ Devices []Device }
	json.Unmarshal(rec.Body.Bytes(), &out)
	return out.Devices
}

// TestDeviceType is about devices that were paired before Orrery came.
func TestDeviceType(t *testing.T) {
	s, e := newDeviceServer(t)
	names := map[string]string{"Den": "tv", "Phone": "phone", "Mum's iPhone": "phone", "iPad": "phone", "MacBook": "pc", "Galaxy Book": "pc", "Gaming PC": "pc", "Shield": "tv", "Wohnzimmer": "tv"}
	for name := range names {
		if name != "Den" && name != "Phone" {
			e.clients = append(e.clients, map[string]any{"uuid": "u-" + name, "name": name, "enabled": true, "perm": 0x71f1f7f})
		}
	}
	for _, d := range ask(t, s, "GET", "/v1/devices", "", http.StatusOK) {
		if d.Type != names[d.Name] {
			t.Errorf("%s is taken for a %s, want %s", d.Name, d.Type, names[d.Name])
		}
	}
	ask(t, s, "POST", "/v1/devices/u-Shield/type", `{"type":"fridge"}`, http.StatusBadRequest)
	ask(t, s, "POST", "/v1/devices/u-gone/type", `{"type":"pc"}`, http.StatusNotFound)
	ask(t, s, "POST", "/v1/devices/u-Wohnzimmer/type", `{"type":"phone"}`, http.StatusOK)
	names["Wohnzimmer"] = "phone"
	for _, d := range ask(t, s, "GET", "/v1/devices", "", http.StatusOK) {
		if d.Type != names[d.Name] {
			t.Errorf("after the change %s is a %s, want %s", d.Name, d.Type, names[d.Name])
		}
	}
}

func TestDevicesJoinWhatIsKnown(t *testing.T) {
	s, _ := newDeviceServer(t)
	path, _ := s.StatePath()
	// An add-on device saved before it was linked, and one that is gone.
	state.Save(path, state.State{Devices: []state.Device{
		{Name: "den", Kind: "android-tv", Address: "192.168.1.2:5555", Addons: []string{"a/b"}},
		{ID: "u-gone", Name: "Gone"},
	}})
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 2 {
		t.Fatalf("devices: %+v", got)
	}
	tv, phone := got[0], got[1]
	if tv.ID != "u-tv" || tv.Name != "Den" || tv.Type != "tv" || tv.Role != "tv" || tv.Address == "" || len(tv.Addons) != 1 {
		t.Errorf("tv: %+v", tv)
	}
	if phone.Type != "phone" || phone.Role != "mobile" || !phone.Enabled {
		t.Errorf("phone: %+v", phone)
	}
}

// TestStartingEngine has the engine list no devices, as it does until it has read
// them. What is saved about them stays, however long that takes.
func TestStartingEngine(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	until := time.Now().Add(time.Hour)
	s.editState(func(st *state.State) error {
		st.Devices[0].Kind, st.Devices[0].Address = "android-tv", "192.168.1.2:5555"
		st.Devices[1].Until = &until
		return nil
	})
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)

	e.starting = true
	for _, call := range [][3]string{{"GET", "/v1/devices"}, {"POST", "/v1/lock"}, {"POST", "/v1/unlock"}, {"POST", "/v1/devices/u-tv/role", `{"role":"tv"}`}} {
		rec := httptest.NewRecorder()
		s.LocalHandler().ServeHTTP(rec, httptest.NewRequest(call[0], call[1], strings.NewReader(call[2])))
		if rec.Code == http.StatusOK || !strings.Contains(rec.Body.String(), errEngineStarting.Error()) {
			t.Errorf("%q while the engine starts: %d %s", call, rec.Code, rec.Body)
		}
	}

	e.starting = false
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 2 || got[0].Address == "" || got[0].Enabled || got[1].Until == nil {
		t.Fatalf("devices after the engine started: %+v", got)
	}
	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	if got = ask(t, s, "GET", "/v1/devices", "", http.StatusOK); !got[0].Enabled || !got[1].Enabled {
		t.Fatalf("still locked: %+v", got)
	}

	// An engine that is ready and lists none has none.
	e.clients = nil
	if got = ask(t, s, "GET", "/v1/devices", "", http.StatusOK); len(got) != 0 {
		t.Fatalf("devices that are gone: %+v", got)
	}
}

func TestPairAPhone(t *testing.T) {
	s, e := newDeviceServer(t)
	for _, body := range []string{
		`{"pin":"1234","name":"Tablet","type":"fridge"}`,
		`{"pin":"12","name":"Tablet","type":"phone"}`,
		`{"pin":"1234","name":"a\"; x","type":"phone"}`,
		`{"pin":"1234","name":"Tablet","type":"phone","role":"admin"}`,
	} {
		ask(t, s, "POST", "/v1/devices/pair", body, http.StatusBadRequest)
	}
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"9999","name":"Tablet","type":"phone"}`, http.StatusConflict)
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusOK)
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 3 || got[2].Type != "phone" || got[2].Role != "mobile" {
		t.Fatalf("devices: %+v, engine %v", got, e.clients)
	}
}

// TestPairFromThePhone adds a TV in another home. Its owner is there too, with
// only a phone.
func TestPairFromThePhone(t *testing.T) {
	s, _ := newDeviceServer(t)
	h := s.RemoteHandler([]string{"host"})
	pair := func(from string) int {
		req := httptest.NewRequest("POST", "/v1/devices/pair", strings.NewReader(`{"pin":"1234","name":"Far TV","type":"tv"}`))
		req.Host, req.RemoteAddr = "host", from
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := pair("100.64.0.3:1000"); code != http.StatusForbidden {
		t.Fatalf("a guest got %d", code)
	}
	if code := pair("100.64.0.2:1000"); code != http.StatusOK {
		t.Fatalf("the owner got %d", code)
	}
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 3 || got[2].Type != "tv" || got[2].Role != "tv" {
		t.Fatalf("devices: %+v", got)
	}
}

// TestPairWhileThePanelRefreshes has the panel list devices while one is
// pairing, which shows it before its type is known.
func TestPairWhileThePanelRefreshes(t *testing.T) {
	s, _ := newDeviceServer(t)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
				s.loadDevices(t.Context())
			}
		}
	}()
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusOK)
	close(stop)
	<-done
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 3 || got[2].Type != "phone" || got[2].Role != "mobile" {
		t.Fatalf("devices: %+v", got)
	}
}

func TestNothingPairsWhileLocked(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusConflict)
	if len(e.clients) != 2 {
		t.Fatalf("paired while locked: %v", e.clients)
	}
}

func TestAnotherPCOnlySeesThePicture(t *testing.T) {
	s, _ := newDeviceServer(t)
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Laptop","type":"pc"}`, http.StatusOK)
	if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[2].Role != "monitor" {
		t.Fatalf("a new PC got the role %q without being asked for", got[2].Role)
	}
}

func TestRenameAndRole(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "POST", "/v1/devices/u-tv/name", `{"name":"phone"}`, http.StatusConflict)
	ask(t, s, "POST", "/v1/devices/u-tv/name", `{"name":"$(x)"}`, http.StatusBadRequest)
	ask(t, s, "POST", "/v1/devices/u-none/name", `{"name":"Attic"}`, http.StatusNotFound)
	ask(t, s, "POST", "/v1/devices/u-tv/name", `{"name":"Télé du salon"}`, http.StatusOK)
	ask(t, s, "POST", "/v1/devices/u-tv/role", `{"role":"monitor"}`, http.StatusOK)
	ask(t, s, "POST", "/v1/devices/u-tv/role", `{"role":"admin"}`, http.StatusBadRequest)
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)[0]
	if got.Name != "Télé du salon" || got.Role != "monitor" || got.Type != "tv" {
		t.Fatalf("tv: %+v", got)
	}
	if e.clients[0]["hdr_profile"] != "keep me" {
		t.Fatalf("the change reset another setting: %v", e.clients[0])
	}
}

func TestRemoveDevice(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "POST", "/v1/devices/u-tv/remove", "", http.StatusOK)
	if len(e.clients) != 1 || e.clients[0]["uuid"] != "u-phone" {
		t.Fatalf("still paired: %v", e.clients)
	}
	ask(t, s, "POST", "/v1/devices/u-tv/remove", "", http.StatusNotFound)
}

// TestDisconnectDevice ends one stream. The desktop goes with it, and any other
// app stays open.
func TestDisconnectDevice(t *testing.T) {
	for app, left := range map[string]string{engine.DesktopApp: "", "Steam": "Steam"} {
		s, e := newDeviceServer(t)
		e.app, e.stream = app, "Den"
		s.Sessions.follow([]engine.Stream{{Device: "Den"}}, func(string) string { return "u-tv" }, time.Now())
		ask(t, s, "POST", "/v1/devices/u-phone/disconnect", "", http.StatusOK)
		if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Active == nil || e.stream == "" || e.app != app {
			t.Fatalf("%s: stopping the phone stopped the TV: %+v", app, got[0])
		}
		ask(t, s, "POST", "/v1/devices/u-tv/disconnect", "", http.StatusOK)
		if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Active != nil || !got[0].Enabled || e.stream != "" || e.app != left {
			t.Fatalf("%s: after stopping the TV: %+v, app %q", app, got[0], e.app)
		}
	}
	s, e := newDeviceServer(t)
	e.stream, e.refuse = "Den", true
	ask(t, s, "POST", "/v1/devices/u-tv/disconnect", "", http.StatusConflict)
}

func TestSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	s := OpenSessions(path)
	at := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	event := func(kind, client string, minutes int) {
		e := Event{Time: at.Add(time.Duration(minutes) * time.Minute), Type: kind, Env: map[string]string{
			"APOLLO_CLIENT_UUID": client, "APOLLO_CLIENT_NAME": "Den", "SUNSHINE_CLIENT_WIDTH": "3840", "SUNSHINE_CLIENT_HEIGHT": "2160", "SUNSHINE_CLIENT_FPS": "119.88"}}
		if err := s.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	event("session.start", "tv", 0)
	event("session.end", "tv", 30)
	event("session.start", "tv", 60)
	event("session.start", "phone", 61)
	s = OpenSessions(path) // a restart keeps the history

	active, last := s.of("tv")
	if active == nil || active.FPS != 120 || active.Height != 2160 || last == nil || last.End.Sub(last.Start) != 30*time.Minute {
		t.Fatalf("active %+v, last %+v", active, last)
	}
	clientOf := func(string) string { return "" }
	s.follow(nil, clientOf, at.Add(61*time.Minute+10*time.Second))
	if active, _ := s.of("phone"); active == nil {
		t.Fatal("a session that is just starting was ended")
	}
	if active, _ := s.of("tv"); active != nil {
		t.Fatal("a session was left open while the engine streams nothing")
	}
	s.follow(nil, clientOf, at.Add(70*time.Minute))
	if s.streaming() {
		t.Fatal("a session was left open while the engine is idle")
	}
	if got := s.recent(2); len(got) != 2 || got[0].Client != "phone" {
		t.Fatalf("recent: %+v", got)
	}
}

// TestPairCanStartOver leaves nothing behind when pairing fails half way.
func TestPairCanStartOver(t *testing.T) {
	s, e := newDeviceServer(t)
	e.refuse = true
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusConflict)
	if len(e.clients) != 2 {
		t.Fatalf("a device without its permissions stayed paired: %v", e.clients)
	}
	e.refuse = false
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusOK)
}

// TestLockEndsThePausedDesktop gives the PC its screens back on lock, but
// leaves an app with possibly unsaved work open.
func TestLockEndsThePausedDesktop(t *testing.T) {
	for app, want := range map[string]string{"Desktop": "", "Some game": "Some game"} {
		s, e := newDeviceServer(t)
		e.app = app
		admin, err := s.Admin()
		if err != nil {
			t.Fatal(err)
		}
		path, _ := s.StatePath()
		if res, err := Lock(t.Context(), admin, path); err != nil || len(res.Problems) > 0 {
			t.Fatalf("lock: %+v %v", res, err)
		}
		if e.app != want {
			t.Errorf("locking with %s open left %q", app, e.app)
		}
	}
}

func TestScreen(t *testing.T) {
	s, e := newDeviceServer(t)
	if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Screen != nil {
		t.Fatalf("offered a choice the engine does not have: %v", *got[0].Screen)
	}
	e.clients[0]["virtual_display_mode"], e.clients[0]["virtual_display_layout"] = "", ""
	if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Screen == nil || *got[0].Screen != "" {
		t.Fatalf("a device without its own setting: %+v", got[0])
	}
	for _, want := range []engine.Screen{engine.ScreenBeside, engine.ScreenOnly} {
		ask(t, s, "POST", "/v1/devices/u-tv/role", `{"role":"monitor"}`, http.StatusOK)
		if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); *got[0].Screen != want {
			t.Fatalf("a device that may only look now: %s, not %s", *got[0].Screen, want)
		}
		ask(t, s, "POST", "/v1/devices/u-tv/screen", `{"screen":"only"}`, http.StatusOK)
	}
	for _, want := range []engine.Screen{engine.ScreenMirror, engine.ScreenOnly, engine.ScreenBeside, engine.ScreenExtend} {
		ask(t, s, "POST", "/v1/devices/u-tv/screen", `{"screen":"`+string(want)+`"}`, http.StatusOK)
		if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Screen == nil || *got[0].Screen != want {
			t.Fatalf("set %s, got %+v", want, got[0])
		}
	}
	if e.clients[0]["hdr_profile"] != "keep me" || e.clients[0]["virtual_display_layout"] != "extended_primary" {
		t.Fatalf("client after the change: %v", e.clients[0])
	}
	ask(t, s, "POST", "/v1/devices/u-tv/screen", `{"screen":"upside-down"}`, http.StatusConflict)
}

func TestPickStream(t *testing.T) {
	finished := []engine.Stream{{UUID: "short", Device: "Den", Seconds: 4}, {UUID: "other", Device: "Phone", Seconds: 90}, {UUID: "long", Device: "Old name", Seconds: 90}}
	named := func(names ...string) func(engine.Stream) bool {
		return func(s engine.Stream) bool { return slices.Contains(names, s.Device) }
	}
	names := named("Old name", "Den")
	if s, live, ok := pickStream(nil, finished, names); !ok || live || s.UUID != "long" {
		t.Errorf("finished: %+v", s)
	}
	if s, live, ok := pickStream([]engine.Stream{{UUID: "now", Device: "Den"}}, finished, names); !ok || !live || s.UUID != "now" {
		t.Errorf("running: %+v", s)
	}
	if s, _, ok := pickStream(nil, finished[:1], names); !ok || s.UUID != "short" {
		t.Errorf("only a short one: %+v", s)
	}
	if _, _, ok := pickStream(nil, finished, named("New")); ok {
		t.Error("found a stream of another device")
	}
}

// TestDiagnosisOfAnotherDevice looks at a phone whose name a new one took over,
// while the new one streams.
func TestDiagnosisOfAnotherDevice(t *testing.T) {
	s, e := newDeviceServer(t)
	e.clients[0]["name"], e.stream = "Old phone", "Phone"
	for i, client := range []string{"u-tv", "u-phone"} {
		s.Sessions.Record(Event{Time: time.Now().Add(time.Duration(i-2) * time.Hour), Type: "session.start", Env: map[string]string{"APOLLO_CLIENT_UUID": client, "APOLLO_CLIENT_NAME": "Phone"}})
		if i == 0 {
			s.Sessions.leave(client, time.Now().Add(-90*time.Minute))
		}
	}
	for client, streams := range map[string]bool{"u-tv": false, "u-phone": true} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/v1/devices/"+client+"/diagnosis", nil)
		r.SetPathValue("id", client)
		answer(s.getDiagnosis)(w, r)
		var d StreamDiagnosis
		if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", client, w.Code, w.Body)
		}
		if (d.Session != nil) != streams {
			t.Errorf("%s: found %+v, want a stream: %v", client, d.Session, streams)
		}
	}
}

// TestClientAt tells two devices apart that had the same name one after the
// other.
func TestClientAt(t *testing.T) {
	s := OpenSessions(filepath.Join(t.TempDir(), "sessions.json"))
	at := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	for i, client := range []string{"old", "new"} {
		env := map[string]string{"APOLLO_CLIENT_UUID": client, "APOLLO_CLIENT_NAME": "Phone"}
		s.Record(Event{Time: at.Add(time.Duration(i) * time.Hour), Type: "session.start", Env: env})
		s.Record(Event{Time: at.Add(time.Duration(i)*time.Hour + 10*time.Minute), Type: "session.end", Env: env})
	}
	for after, want := range map[time.Duration]string{2 * time.Second: "old", time.Hour + 2*time.Second: "new", 30 * time.Minute: ""} {
		if got := s.clientAt("Phone", at.Add(after)); got != want {
			t.Errorf("%v after the start it was %q, want %q", after, got, want)
		}
	}
}

// TestDetour has a phone and a TV stream from away, one after the other.
func TestDetour(t *testing.T) {
	s, _ := newDeviceServer(t)
	s.Sessions = OpenSessions(filepath.Join(t.TempDir(), "sessions.json"))
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK) // Orrery learns of them
	at := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	v6 := netip.MustParseAddr("2001:db8::5")
	home := network{Address: netip.MustParseAddr("192.168.7.5"), Router: netip.MustParseAddr("192.168.7.1")}
	s.Networks = func() []network { return []network{home} }
	event := func(kind, client string) {
		s.Sessions.Record(Event{Time: at, Type: "session." + kind, Env: map[string]string{"APOLLO_CLIENT_UUID": client}})
	}
	look := func(after time.Duration, r tailnet.Route) {
		s.Sessions.noteRoute(at.Add(after), s.home().V6.IsValid(), func() (tailnet.Route, bool) { return r, true })
	}
	want := func(when, client string, want *Detour) {
		t.Helper()
		for _, d := range ask(t, s, "GET", "/v1/devices", "", http.StatusOK) {
			if d.ID == client && !reflect.DeepEqual(d.Detour, want) {
				t.Errorf("%s: got %+v, want %+v", when, d.Detour, want)
			}
		}
	}
	relay := tailnet.Route{Relay: true, V6: new(true)}

	event("start", "u-phone")
	look(5*time.Second, relay)
	want("a start over a server", "u-phone", nil)
	look(10*time.Second, tailnet.Route{})
	look(2*time.Minute, relay)
	want("a direct connection soon after", "u-phone", nil)
	event("end", "u-phone")

	at = at.Add(time.Hour)
	event("start", "u-phone")
	look(5*time.Second, relay)
	event("start", "u-tv")
	look(3*time.Minute, relay)
	want("two streams", "u-phone", nil)
	event("end", "u-tv")
	look(4*time.Minute, relay)
	want("a detour that lasts", "u-phone", &Detour{Why: detourHome, V6: new(true)})
	want("another device", "u-tv", nil)
	event("end", "u-phone")

	event("start", "u-phone")
	event("end", "u-phone")
	want("a stream at home", "u-phone", &Detour{Why: detourHome, V6: new(true)})
	home.V6 = v6
	want("IPv6 at home", "u-phone", nil)

	event("start", "u-phone")
	look(90*time.Second, relay)
	event("end", "u-phone")
	want("a detour in spite of that", "u-phone", &Detour{Why: detourThere, V6: new(true)})
	event("start", "u-phone")
	look(time.Second, tailnet.Route{})
	want("a direct connection", "u-phone", nil)

	ask(t, s, "POST", "/v1/devices/u-phone/help", `{"detour":"home","hidden":true}`, http.StatusOK)
	if d := findDevice(new(s.state()), "u-phone"); d.Help == nil || *d.Help != (state.Help{Detour: detourHome, Hidden: true}) {
		t.Errorf("saved %+v", d.Help)
	}
	ask(t, s, "POST", "/v1/devices/u-phone/help", `{"detour":"else"}`, http.StatusBadRequest)
	ask(t, s, "POST", "/v1/devices/u-none/help", `{"detour":"home"}`, http.StatusNotFound)
}

func TestSessionRoute(t *testing.T) {
	s := OpenSessions(filepath.Join(t.TempDir(), "sessions.json"))
	at := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	env := map[string]string{"APOLLO_CLIENT_UUID": "phone"}
	s.Record(Event{Time: at, Type: "session.start", Env: env})
	asked := 0
	find := func(ok bool) func() (tailnet.Route, bool) {
		return func() (tailnet.Route, bool) { asked++; return tailnet.Route{Device: "phone."}, ok }
	}
	s.noteRoute(at.Add(10*time.Second), false, find(false))
	s.noteRoute(at.Add(20*time.Second), false, find(true))
	s.noteRoute(at.Add(30*time.Second), false, find(true))
	if asked != 2 {
		t.Errorf("looked %d times, want until the route was known", asked)
	}
	s.Record(Event{Time: at.Add(10 * time.Minute), Type: "session.end", Env: env})
	if s.routeAt("phone", at.Add(2*time.Second)) == nil {
		t.Error("the route was not kept")
	}
	if s.routeAt("phone", at.Add(time.Hour)) != nil || s.routeAt("tv", at) != nil {
		t.Error("took the route of another stream")
	}
}

// TestFollow has a device leave and come back, which the engine sends no event
// for.
func TestFollow(t *testing.T) {
	s := OpenSessions(filepath.Join(t.TempDir(), "sessions.json"))
	at := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	after := func(d time.Duration) time.Time { return at.Add(d) }
	clientOf := func(name string) string { return map[string]string{"Phone": "phone"}[name] }
	on := []engine.Stream{{Device: "Phone", Height: 1080, FPS: 60}}
	s.Record(Event{Time: at, Type: "session.start", Env: map[string]string{"APOLLO_CLIENT_UUID": "phone", "APOLLO_CLIENT_NAME": "Phone"}})

	s.follow(on, clientOf, after(10*time.Minute))
	if active, _ := s.of("phone"); active == nil || !s.streaming() {
		t.Fatal("ended a session that goes on")
	}
	s.follow(nil, clientOf, after(11*time.Minute))
	if s.streaming() {
		t.Fatal("the device left")
	}
	s.follow(on, clientOf, after(11*time.Minute+20*time.Second))
	if active, _ := s.of("phone"); active == nil || !active.Start.Equal(at) || len(s.list) != 1 {
		t.Fatalf("a short break started a new session: %+v", s.list)
	}
	s.follow(nil, clientOf, after(20*time.Minute))
	s.follow(on, clientOf, after(40*time.Minute))
	if active, last := s.of("phone"); active == nil || active.Height != 1080 || last == nil || len(s.list) != 2 {
		t.Fatalf("coming back later: %+v", s.list)
	}
	s.follow([]engine.Stream{{Device: "Stranger"}}, clientOf, after(50*time.Minute))
	if len(s.list) != 2 {
		t.Fatal("kept a session of an unknown device")
	}
}
