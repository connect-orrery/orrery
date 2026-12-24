package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/state"
)

// fakeLine makes this program stand for orrery-direct. It writes down what it is
// told in the file that the variable names.
const fakeLine = "ORRERY_TEST_LINE"

func init() {
	file := os.Getenv(fakeLine)
	if file == "" {
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "qr" {
		text, _ := io.ReadAll(os.Stdin)
		fmt.Println(base64.StdEncoding.EncodeToString(text))
		os.Exit(0)
	}
	for in := json.NewDecoder(os.Stdin); ; {
		var c line.Config
		if in.Decode(&c) != nil {
			os.WriteFile(file, []byte("closed"), 0o600)
			os.Exit(0)
		}
		data, _ := json.Marshal(c)
		os.WriteFile(file, data, 0o600)
		now := line.Status{Error: line.NoWay}
		if c.V6.IsValid() {
			now = line.Status{Outside: netip.AddrPortFrom(c.V6, c.Port), Seen: map[string]time.Time{c.Peers[0].PublicKey: time.Unix(1, 0)}}
		}
		json.NewEncoder(os.Stdout).Encode(now)
	}
}

// lineServer has a line whose program says what it was told.
func lineServer(t *testing.T) (s *Server, v6 *netip.Addr, told func(want func(line.Config, bool) bool)) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows protects the keys")
	}
	s, _ = newDeviceServer(t)
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK) // Orrery learns of them
	file := t.TempDir() + "/told"
	t.Setenv(fakeLine, file)
	v6 = new(netip.Addr)
	*v6 = netip.MustParseAddr("2001:db9::5")
	s.Software = &Software{}
	s.Line = &Line{Runner: &line.Runner{Path: os.Args[0]}, EnginePort: func() int { return engine.DefaultPort }}
	s.Networks = func() []network {
		return []network{{Address: netip.MustParseAddr("192.168.7.5"), V6: *v6, Router: netip.MustParseAddr("192.168.7.1")}}
	}
	t.Cleanup(func() {
		s.Line.Runner.Set(nil)
		for data := []byte(nil); string(data) != "closed"; time.Sleep(10 * time.Millisecond) {
			data, _ = os.ReadFile(file) // the file must not be in use when it is deleted
			if data == nil {
				return
			}
		}
	})
	return s, v6, func(want func(line.Config, bool) bool) {
		t.Helper()
		var data []byte
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			data, _ = os.ReadFile(file)
			var c line.Config
			if json.Unmarshal(data, &c); want(c, string(data) == "closed") {
				return
			}
		}
		t.Fatalf("the program was told %s", data)
	}
}

func closed(_ line.Config, closed bool) bool { return closed }

func lets(keys ...string) func(line.Config, bool) bool {
	return func(c line.Config, _ bool) bool {
		if len(c.Peers) != len(keys) {
			return false
		}
		for i, p := range c.Peers {
			if p.PublicKey != keys[i] {
				return false
			}
		}
		return true
	}
}

// scan asks for a device's code and returns what is in it, by name.
func scan(t *testing.T, s *Server, id string) map[string]string {
	t.Helper()
	rec := httptest.NewRecorder()
	s.LocalHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/devices/"+id+"/line", nil))
	var answer struct{ QR []string }
	if json.Unmarshal(rec.Body.Bytes(), &answer); rec.Code != http.StatusOK || len(answer.QR) != 1 {
		t.Fatalf("got %d: %s", rec.Code, rec.Body)
	}
	text, _ := base64.StdEncoding.DecodeString(answer.QR[0])
	code := map[string]string{}
	for _, l := range strings.Split(string(text), "\n") {
		if name, value, ok := strings.Cut(l, " = "); ok {
			code[name] = value
		}
	}
	return code
}

func publicKey(t *testing.T, private string) string {
	t.Helper()
	public, err := line.PublicKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return public
}

func TestLine(t *testing.T) {
	s, v6, told := lineServer(t)
	if s.setLine(); s.Line.Runner.Status() != nil {
		t.Fatal("the line is open before anybody wants it")
	}
	phone := scan(t, s, "u-phone")
	key := publicKey(t, phone["PrivateKey"])
	told(func(c line.Config, _ bool) bool {
		return lets(key)(c, false) && c.Peers[0].PresharedKey == phone["PresharedKey"] && phone["Address"] == c.Peers[0].Address.String()+"/32" &&
			publicKey(t, c.PrivateKey) == phone["PublicKey"] && phone["AllowedIPs"] == c.Address.String()+"/32" && phone["Endpoint"] == fmt.Sprintf("[2001:db9::5]:%d", c.Port) &&
			fmt.Sprint(c.Engine, c.TCP, c.UDP) == "192.168.7.5 [47984 47989 48010] [47998 47999 48000]"
	})

	// Whoever reads the state file or the panel's data does not get a key.
	path, _ := s.StatePath()
	saved, _ := os.ReadFile(path)
	rec := httptest.NewRecorder()
	s.LocalHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/v1/devices", nil))
	for _, secret := range []string{phone["PrivateKey"], phone["PresharedKey"]} {
		if strings.Contains(string(saved), secret) || strings.Contains(rec.Body.String(), secret) {
			t.Error("a secret key was saved or shown")
		}
	}
	if strings.Contains(rec.Body.String(), "sharedKey") {
		t.Errorf("the panel gets %s", rec.Body)
	}
	if d := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)[1]; d.Line == nil || d.Line.Seen == nil || d.Line.Changed {
		t.Errorf("the device shows %+v", d.Line)
	}

	second := scan(t, s, "u-tv")
	if second["Address"] == phone["Address"] || second["PublicKey"] != phone["PublicKey"] {
		t.Errorf("the second device got %v", second)
	}
	tv := publicKey(t, second["PrivateKey"])
	told(lets(tv, key))

	// The owner lets the phone open the page, which nobody else may.
	s.Line.Page = "line.sock"
	ask(t, s, "POST", "/v1/devices/u-phone/page", `{"on":true}`, http.StatusOK)
	opens := func(c line.Config, _ bool) bool {
		return c.Page == "line.sock" && len(c.Pages) == 1 && c.Pages[0].String()+"/32" == phone["Address"]
	}
	told(opens)

	// A new code makes the old one worthless.
	again := publicKey(t, scan(t, s, "u-phone")["PrivateKey"])
	told(func(c line.Config, _ bool) bool { return lets(tv, again)(c, false) && opens(c, false) })

	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	told(closed)
	ask(t, s, "POST", "/v1/devices/u-phone/line", "", http.StatusConflict)
	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	told(lets(tv, again))

	ask(t, s, "POST", "/v1/devices/u-tv/remove", "", http.StatusOK)
	told(lets(again))

	// This home has another address, which the phone does not know.
	*v6 = netip.MustParseAddr("2001:db9::6")
	s.setLine()
	s.Line.Runner.Wait(t.Context())
	if d := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)[0]; d.Line == nil || !d.Line.Changed {
		t.Errorf("the device shows %+v", d.Line)
	}

	past := time.Now().Add(-time.Hour)
	s.editDevice("u-phone", func(_ *state.State, d *state.Device) error { d.Until = &past; return nil })
	s.setLine()
	told(closed)
	ask(t, s, "POST", "/v1/devices/u-phone/line", "", http.StatusConflict)
	s.editDevice("u-phone", func(_ *state.State, d *state.Device) error { d.Until = nil; return nil })
	s.setLine()
	told(lets(again))
	ask(t, s, "POST", "/v1/devices/u-phone/line/remove", "", http.StatusOK)
	told(closed)
}

// TestLineRoute has a phone stream from outside, and later from home.
func TestLineRoute(t *testing.T) {
	s, _, told := lineServer(t)
	told(lets(publicKey(t, scan(t, s, "u-phone")["PrivateKey"])))
	seen := time.Unix(1, 0) // when the phone last connected from outside
	for wait, away := range map[time.Duration]bool{time.Minute: true, time.Hour: false} {
		s.Sessions = OpenSessions(t.TempDir() + "/sessions.json")
		for _, client := range []string{"u-tv", "u-phone"} {
			s.Sessions.Record(Event{Time: seen, Type: "session.start", Env: map[string]string{"APOLLO_CLIENT_UUID": client}})
		}
		s.noteLine(seen.Add(wait))
		if tv, _ := s.Sessions.of("u-tv"); tv.Route != nil {
			t.Error("the TV has no key")
		}
		if phone, _ := s.Sessions.of("u-phone"); (phone.Route != nil && !phone.Route.Near) != away {
			t.Errorf("%s later the phone's route is %+v", wait, phone.Route)
		}
	}
}

// TestLineWithoutWay is about a home that nobody can reach from outside.
func TestLineWithoutWay(t *testing.T) {
	s, v6, told := lineServer(t)
	*v6 = netip.Addr{}
	rec := httptest.NewRecorder()
	s.LocalHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/devices/u-phone/line", nil))
	if !strings.Contains(rec.Body.String(), errLineNoWay.Error()) {
		t.Errorf("the owner hears %s", rec.Body)
	}
	told(closed)
	if d := findDevice(new(s.state()), "u-phone"); d.Line != nil {
		t.Errorf("the phone keeps %+v", d.Line)
	}
}

// TestLineLosesItsWay is about a home that has no IPv6 any more.
func TestLineLosesItsWay(t *testing.T) {
	s, v6, _ := lineServer(t)
	detour := func() *Detour {
		return ask(t, s, "GET", "/v1/devices", "", http.StatusOK)[1].Detour
	}
	scan(t, s, "u-phone")
	if d := detour(); d != nil {
		t.Errorf("a phone that gets in needs help with %+v", d)
	}
	*v6 = netip.Addr{}
	s.setLine()
	for end := time.Now().Add(5 * time.Second); detour() == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("nobody noticed")
		}
	}
	if d := detour(); d.Why != detourHome {
		t.Errorf("got %+v", d)
	}
}
