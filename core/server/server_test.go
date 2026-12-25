package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/words"
)

var identities = map[string]tailnet.Identity{
	"100.64.0.2:1000": {LoginName: "owner@example.com", NodeName: "phone"},
	"100.64.0.3:1000": {LoginName: "guest@example.com", NodeName: "laptop"},
	"100.64.0.4:1000": {LoginName: "owner@example.com", NodeName: "tv", Tags: []string{"tag:screen"}},
}

func testServer() *Server {
	return &Server{
		Gather: func(context.Context) doctor.Input {
			return doctor.Input{Tailnet: tailnet.Status{Installed: true, BackendState: "Running"}, EngineErr: errors.New("down")}
		},
		Examine: func(context.Context) (doctor.Input, []doctor.Check) {
			in := doctor.Input{Tailnet: tailnet.Status{Installed: true, BackendState: "Running"}, EngineErr: errors.New("down")}
			return in, doctor.Evaluate(in)
		},
		Admin: func() (*engine.Admin, error) { return nil, state.ErrNoEngineAccess },
		Whois: func(_ context.Context, addr string) (tailnet.Identity, error) {
			id, ok := identities[addr]
			if !ok {
				return tailnet.Identity{}, errors.New("unknown peer")
			}
			return id, nil
		},
		Owners:       func() []string { return []string{"owner@example.com"} },
		StatePath:    func() (string, error) { return filepath.Join(os.TempDir(), "orrery-test-missing-state.json"), nil },
		Remote:       func() RemoteStatus { return RemoteStatus{State: RemoteReady, URL: "https://host.example.ts.net:47900"} },
		UsageChanged: func() {},
		Sessions:     OpenSessions(""),
	}
}

func TestRemoteAccess(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host.example.ts.net", "host.example.ts.net:47900"})
	cases := []struct {
		name, host, remote string
		headers            map[string]string
		method             string
		want               int
	}{
		{"owner", "host.example.ts.net:47900", "100.64.0.2:1000", nil, http.MethodGet, http.StatusOK},
		{"wrong host header", "evil.example", "100.64.0.2:1000", nil, http.MethodGet, http.StatusMisdirectedRequest},
		{"non-owner", "host.example.ts.net", "100.64.0.3:1000", nil, http.MethodGet, http.StatusForbidden},
		{"tagged device", "host.example.ts.net", "100.64.0.4:1000", nil, http.MethodGet, http.StatusForbidden},
		{"unknown peer", "host.example.ts.net", "100.64.0.9:1000", nil, http.MethodGet, http.StatusForbidden},
		{"forged identity header", "host.example.ts.net", "100.64.0.3:1000", map[string]string{"Tailscale-User-Login": "owner@example.com"}, http.MethodGet, http.StatusForbidden},
		{"cross-site write", "host.example.ts.net", "100.64.0.2:1000", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.MethodPost, http.StatusForbidden},
	}
	for _, c := range cases {
		path := "/v1/status"
		if c.method == http.MethodPost {
			path = "/v1/devices/pair"
		}
		req := httptest.NewRequest(c.method, path, strings.NewReader(`{}`))
		req.Host = c.host
		req.RemoteAddr = c.remote
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d (%s)", c.name, rec.Code, c.want, rec.Body)
		}
	}
}

func TestRemotePanelPage(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host"})
	for remote, want := range map[string]int{"100.64.0.2:1000": http.StatusOK, "100.64.0.3:1000": http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host, req.RemoteAddr = "host", remote
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: got %d, want %d", remote, rec.Code, want)
		}
		if want == http.StatusOK {
			if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
				t.Errorf("panel served without its CSP header")
			}
			if strings.Contains(rec.Body.String(), "/*TOKENS*/") || !strings.Contains(rec.Body.String(), "<html") {
				t.Errorf("panel page not assembled")
			}
		}
	}
}

// A browser runs the worker only as a script and only if the page allows it.
func TestWorker(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/worker.js", nil)
	req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
	rec := httptest.NewRecorder()
	testServer().RemoteHandler([]string{"host"}).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/javascript") {
		t.Errorf("got %d, %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	for name, policy := range map[string]string{"header": panelCSP, "page": panelHTML} {
		if !strings.Contains(policy, "worker-src 'self'") {
			t.Errorf("the policy in the %s forbids the worker", name)
		}
	}
}

func TestLocalOnlyRoutes(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host"})
	for path, want := range map[string]int{"/v1/events": http.StatusNotFound, "/v1/usage": http.StatusNotFound, "/v1/engine/restart": http.StatusNotFound} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s over the tailnet: got %d, want %d", path, rec.Code, want)
		}
	}
}

func TestUsage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := state.Save(path, state.State{Locked: []string{"uuid"}}); err != nil {
		t.Fatal(err)
	}
	woken := 0
	s := testServer()
	s.StatePath = func() (string, error) { return path, nil }
	s.UsageChanged = func() { woken++ }
	for body, want := range map[string]int{`{"usage":"home"}`: http.StatusOK, `{"usage":"moon"}`: http.StatusBadRequest, `nope`: http.StatusBadRequest} {
		rec := httptest.NewRecorder()
		s.LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/usage", strings.NewReader(body)))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", body, rec.Code, want)
		}
	}
	st, err := state.Load(path)
	if err != nil || st.Usage != state.UsageHome || len(st.Locked) != 1 || woken != 1 {
		t.Fatalf("state=%+v err=%v woken=%d", st, err, woken)
	}
}

type fakeAutostart struct{ on bool }

func (f *fakeAutostart) Enabled() bool            { return f.on }
func (f *fakeAutostart) SetEnabled(on bool) error { f.on = on; return nil }

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	start := &fakeAutostart{on: true}
	s := testServer()
	s.StatePath = func() (string, error) { return path, nil }
	s.Autostart, s.Version = start, "1.2.3"
	do := func(method, body string) (int, Settings) {
		rec := httptest.NewRecorder()
		s.LocalHandler().ServeHTTP(rec, httptest.NewRequest(method, "/v1/settings", strings.NewReader(body)))
		var got Settings
		json.Unmarshal(rec.Body.Bytes(), &got)
		return rec.Code, got
	}
	if _, got := do("GET", ""); got.Language != "auto" || got.Theme != "auto" || !got.Autostart || got.Version != "1.2.3" {
		t.Fatalf("defaults: %+v", got)
	}
	if code, _ := do("POST", `{"language":"zh","theme":"dark","autostart":false}`); code != http.StatusOK || start.on {
		t.Fatalf("code %d, autostart %v", code, start.on)
	}
	if code, _ := do("POST", `{"language":"</script>","theme":"dark"}`); code != http.StatusBadRequest {
		t.Fatalf("an unknown language was accepted: %d", code)
	}
	st, _ := state.Load(path)
	page := PanelPage(st.Settings, "settings")
	if !strings.Contains(page, `"page":"settings"`) || !strings.Contains(page, `"settings":{"language":"zh","theme":"dark"}`) || strings.Contains(page, "/*S") {
		t.Fatal("the page does not carry the settings")
	}
}

// TestPanelIsTranslated finds texts of the panel that a language misses.
func TestPanelIsTranslated(t *testing.T) {
	// A text is the first argument of these functions, or one of the choices
	// in it.
	text := `"(?:[^"\\]|\\.)*"`
	calls := regexp.MustCompile(`\b(?:t|fill|button|say)\((?:[^()"]*\? )?(` + text + `)(?:\s*: (` + text + `))?`)
	var quoted []string
	for _, m := range calls.FindAllStringSubmatch(panelJS+installJS, -1) {
		quoted = append(quoted, m[1:]...)
	}
	quoted = slices.DeleteFunc(quoted, func(s string) bool { return s == "" })
	if len(quoted) < 200 {
		t.Fatalf("found only %d texts in the panel", len(quoted))
	}
	for _, q := range quoted {
		text, err := strconv.Unquote(q)
		if err != nil {
			t.Fatal(err)
		}
		for code, known := range words.All {
			if text != "" && known[text] == "" {
				t.Errorf("%s: not translated: %q", code, text)
			}
		}
	}
}

func TestRedirectIgnoresTheRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://evil.example//evil.example/x", nil)
	rec := httptest.NewRecorder()
	redirectTo(panelURL("host.example.ts.net", 443)).ServeHTTP(rec, req)
	if got := rec.Header().Get("Location"); rec.Code != http.StatusFound || got != "https://host.example.ts.net" {
		t.Fatalf("got %d to %q", rec.Code, got)
	}
}

func TestRemoteState(t *testing.T) {
	ready := tailnet.Status{Installed: true, BackendState: "Running", HTTPS: true}
	noHTTPS, signedOut := ready, ready
	noHTTPS.HTTPS, signedOut.BackendState = false, "NeedsLogin"
	cases := []struct {
		usage state.Usage
		ts    tailnet.Status
		want  RemoteState
	}{
		{state.UsageHome, ready, RemoteOff},
		{"", ready, RemoteStarting},
		{state.UsageAnywhere, ready, RemoteStarting},
		{state.UsageAnywhere, noHTTPS, RemoteNoHTTPS},
		{state.UsageAnywhere, signedOut, RemoteSignedOut},
		{state.UsageAnywhere, tailnet.Status{}, RemoteNoTailscale},
	}
	for _, c := range cases {
		if got := remoteState(c.usage, c.ts, nil); got != c.want {
			t.Errorf("usage %q, %+v: got %s, want %s", c.usage, c.ts, got, c.want)
		}
	}
}

func TestGuideHasPanelCode(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/guide", nil))
	var got struct {
		Links map[string]string
		QR    map[string][]string
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Links["panel"] != "https://host.example.ts.net:47900" {
		t.Errorf("unexpected links: %v", got.Links)
	}
	for _, k := range []string{"panel", "tailscale", "moonlight-android", "moonlight-iphone", "moonlight-apk", "moonlight-mirror", "tailscale-android", "tailscale-iphone", "tailscale-apk"} {
		if len(got.QR[k]) == 0 {
			t.Errorf("no code for %s", k)
		}
	}
}

func TestPairRejectsInvalidRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/devices/pair", strings.NewReader(`{"pin":"12","name":"TV","role":"tv"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestLocalSocketEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "o.sock")
	ln, err := ListenLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, testServer().LocalHandler()) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	if _, err := ListenLocal(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second listener: got %v, want ErrAlreadyRunning", err)
	}

	client := LocalClient(path, 5*time.Second)
	for _, body := range []string{`{"type":"session.start","env":{"SUNSHINE_CLIENT_WIDTH":"3840"}}`, `{"type":"bogus"}`} {
		resp, err := client.Post("http://orrery/v1/events", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	resp, err := client.Get("http://orrery/v1/sessions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got struct{ Sessions []Session }
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil || len(got.Sessions) != 1 || got.Sessions[0].Width != 3840 {
		t.Fatalf("sessions %+v, err %v", got.Sessions, err)
	}
}

func TestOwners(t *testing.T) {
	got := Owners(state.State{Owners: []string{"a@example.com", "b@example.com"}}, tailnet.Status{OwnerLogin: "b@example.com"})
	if !reflect.DeepEqual(got, []string{"a@example.com", "b@example.com"}) {
		t.Fatalf("got %v", got)
	}
	got = Owners(state.State{}, tailnet.Status{OwnerLogin: "c@example.com"})
	if !reflect.DeepEqual(got, []string{"c@example.com"}) {
		t.Fatalf("got %v", got)
	}
}

func TestRoleRequestValidation(t *testing.T) {
	h := testServer().LocalHandler()
	for body, want := range map[string]int{
		`{"name":"TV","role":"root"}`: http.StatusBadRequest,
		`not json`:                    http.StatusBadRequest,
		`{"name":"TV","role":"tv"}`:   http.StatusServiceUnavailable,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/devices/u/role", strings.NewReader(body)))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", body, rec.Code, want)
		}
	}
}

func TestHomeAddress(t *testing.T) {
	ip := netip.MustParseAddr
	home := network{Address: ip("192.168.1.10"), Router: ip("192.168.1.1"), Metric: 50}
	for name, nets := range map[string][]network{
		"a VPN that takes everything": {{Address: ip("10.5.0.2"), Tunnel: true, Metric: 5}, home},
		"a VPN with a router":         {{Address: ip("10.5.0.2"), Tunnel: true, Router: ip("192.168.1.1"), Metric: 5}, home},
		"virtual machines":            {{Address: ip("172.20.0.1"), Metric: 15}, home},
		"Wi-Fi next to a cable":       {{Address: ip("192.168.1.11"), Router: ip("192.168.1.1"), Metric: 60}, home},
		"a public address":            {{Address: ip("203.0.113.5"), Router: ip("192.168.1.1"), Metric: 5}, home},
	} {
		if got := homeAddress(nets); got != "192.168.1.10" {
			t.Errorf("with %s the address is %q", name, got)
		}
	}
}

func TestRouterPage(t *testing.T) {
	for router, want := range map[string]string{"192.168.7.1": "http://192.168.7.1", "203.0.113.1": "", "": ""} {
		r, _ := netip.ParseAddr(router)
		if got := (network{Router: r}).routerPage(); got != want {
			t.Errorf("%q: got %q, want %q", router, got, want)
		}
	}
}

func TestPhoneAddress(t *testing.T) {
	ts := tailnet.Status{BackendState: "Running", IPs: []string{"100.64.0.1", "fd7a:115c:a1e0::1"}}
	both := map[string]string{"address_family": "both"}
	cases := []struct {
		ts   tailnet.Status
		conf map[string]string
		want string
	}{
		{ts, both, "[fd7a:115c:a1e0::1]"},
		{ts, map[string]string{"address_family": "both", "port": "48989"}, "[fd7a:115c:a1e0::1]:48989"},
		{ts, nil, ""},
		{tailnet.Status{BackendState: "Stopped", IPs: ts.IPs}, both, ""},
		{tailnet.Status{BackendState: "Running", IPs: []string{"100.64.0.1"}}, both, ""},
	}
	for _, c := range cases {
		if got := phoneAddress(c.ts, engine.Config{Values: c.conf}); got != c.want {
			t.Errorf("%v %v: got %q, want %q", c.ts.IPs, c.conf, got, c.want)
		}
	}
}

// TestChecksAreTranslated reads the sentences in the doctor's source, which the
// panel shows translated.
func TestChecksAreTranslated(t *testing.T) {
	files, _ := filepath.Glob("../doctor/*.go")
	sentence := regexp.MustCompile(`"[A-Z](?:[^"\\]|\\.)* (?:[^"\\]|\\.)*\."`)
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range sentence.FindAllString(string(src), -1) {
			text, err := strconv.Unquote(q)
			if err != nil {
				t.Fatal(err)
			}
			n++
			for code, known := range words.All {
				if known[text] == "" {
					t.Errorf("%s: not translated: %q", code, text)
				}
			}
		}
	}
	if n < 40 {
		t.Fatalf("found only %d sentences in the doctor", n)
	}
}

// TestNews shows news once, and none before setup.
func TestNews(t *testing.T) {
	s, _ := newDeviceServer(t)
	shown := func() bool {
		st, err := s.getStatus(httptest.NewRequest(http.MethodGet, "/v1/status", nil))
		if err != nil {
			t.Fatal(err)
		}
		_, ok := st.(map[string]any)["news"]
		return ok
	}
	if shown() {
		t.Error("news before setup")
	}
	if err := s.editState(func(st *state.State) error { st.Engine = &state.Engine{}; return nil }); err != nil {
		t.Fatal(err)
	}
	if !shown() {
		t.Error("no news after an update")
	}
	ask(t, s, "POST", "/v1/news", "", http.StatusOK)
	if shown() {
		t.Error("the same news again")
	}
}

// TestPartialSettings leaves out most settings, which must keep their values.
func TestPartialSettings(t *testing.T) {
	s, _ := newDeviceServer(t)
	ask(t, s, "POST", "/v1/settings", `{"language":"de","theme":"dark","keepAwake":true}`, http.StatusOK)
	ask(t, s, "POST", "/v1/settings", `{"theme":"light"}`, http.StatusOK)
	if got := s.state().Settings; got.Language != "de" || got.Theme != "light" || !got.KeepAwake {
		t.Fatalf("%+v", got)
	}
	ask(t, s, "POST", "/v1/settings", `{"keepAwake":false}`, http.StatusOK)
	if s.state().Settings.KeepAwake {
		t.Fatal("a setting could not be turned off")
	}
}
