package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/state"
)

// browser is one on a phone in the line, which keeps its cookie.
type browser struct {
	from   string
	host   string
	cookie *http.Cookie
}

func (b *browser) ask(s *Server, method, path, body string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host, req.RemoteAddr = "10.77.0.1", b.from+":0"
	if b.host != "" {
		req.Host = b.host
	}
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	rec := httptest.NewRecorder()
	s.LineHandler().ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		b.cookie = c
	}
	return rec.Code, rec.Body.String()
}

// number is what the browser shows while nobody confirmed it.
func (b *browser) number(t *testing.T, s *Server) string {
	t.Helper()
	code, body := b.ask(s, "GET", "/v1/status", "")
	var status map[string]any
	json.Unmarshal([]byte(body), &status)
	number, _ := status["confirm"].(string)
	if code != http.StatusOK || len(number) != 4 || len(status) != 1 {
		t.Fatalf("an unconfirmed browser gets %d %s", code, body)
	}
	return number
}

func (b *browser) opens(s *Server) bool {
	code, body := b.ask(s, "GET", "/v1/devices", "")
	return code == http.StatusOK && strings.Contains(body, "u-phone")
}

// pageServer has a phone with a key at 10.77.0.2 and a TV with one at 10.77.0.3.
func pageServer(t *testing.T) *Server {
	s, _ := newDeviceServer(t)
	s.Software, s.Line = &Software{}, &Line{Runner: &line.Runner{}, Page: "line.sock"}
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	for id, at := range map[string]string{"u-phone": "10.77.0.2", "u-tv": "10.77.0.3"} {
		if err := s.editDevice(id, func(_ *state.State, d *state.Device) error {
			d.Line = &state.LineKey{PublicKey: id, Address: netip.MustParseAddr(at)}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestLinePage(t *testing.T) {
	const page, confirm = "/v1/devices/u-phone/page", "/v1/devices/u-phone/page/confirm"
	s := pageServer(t)
	phone, tv := &browser{from: "10.77.0.2"}, &browser{from: "10.77.0.3"}
	nothing := func(when string, b *browser) {
		t.Helper()
		for _, call := range [][2]string{{"GET", "/"}, {"GET", "/v1/status"}, {"GET", "/v1/devices"}, {"POST", "/v1/unlock"}} {
			if code, _ := b.ask(s, call[0], call[1], ""); code != http.StatusForbidden {
				t.Errorf("%s: %s gets %d", when, call, code)
			}
		}
	}
	nothing("before the owner allowed it", phone)

	ask(t, s, "POST", page, `{"on":true}`, http.StatusOK)
	nothing("a phone that the owner did not choose", tv)
	nothing("an address that nobody has", &browser{from: "10.77.0.9"})
	if code, _ := (&browser{from: "10.77.0.2", host: "evil.example"}).ask(s, "GET", "/", ""); code != http.StatusMisdirectedRequest {
		t.Errorf("another host name gets %d", code)
	}

	// The key alone shows nothing but a number.
	number := phone.number(t, s)
	if again := phone.number(t, s); again != number {
		t.Errorf("the number changed from %s to %s while the owner looks", number, again)
	}
	for _, call := range [][2]string{{"GET", "/v1/devices"}, {"GET", "/v1/settings"}, {"POST", "/v1/lock"}, {"POST", page}, {"GET", "/v1/control"}} {
		if code, _ := phone.ask(s, call[0], call[1], ""); code != http.StatusUnauthorized {
			t.Errorf("%s before it was confirmed gets %d", call, code)
		}
	}
	if d := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)[1]; d.Line.Number != number || d.Line.Opened {
		t.Errorf("the PC shows %+v, and the phone %s", d.Line, number)
	}
	ask(t, s, "POST", confirm, `{"number":"12345"}`, http.StatusConflict)

	// Somebody else with the phone's key gets a number of their own, and what the
	// owner saw before no longer lets anyone in.
	thief := &browser{from: "10.77.0.2"}
	stolen := thief.number(t, s)
	if stolen != number {
		ask(t, s, "POST", confirm, `{"number":"`+number+`"}`, http.StatusConflict)
	}
	number = phone.number(t, s)
	ask(t, s, "POST", confirm, `{"number":"`+number+`"}`, http.StatusOK)
	if !phone.opens(s) || thief.opens(s) || (&browser{from: "10.77.0.2"}).opens(s) {
		t.Fatal("not exactly the confirmed browser gets in")
	}
	if c := phone.cookie; !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Errorf("the cookie is %+v", c)
	}
	if code, body := phone.ask(s, "GET", "/v1/status", ""); code != http.StatusOK || !strings.Contains(body, `"overLine":true`) {
		t.Errorf("the confirmed browser gets %d %s", code, body)
	}
	// The cookie is worth nothing with another phone's key, nor over the tailnet.
	ask(t, s, "POST", "/v1/devices/u-tv/page", `{"on":true}`, http.StatusOK)
	if (&browser{from: "10.77.0.3", cookie: phone.cookie}).opens(s) {
		t.Error("another phone gets in with the cookie")
	}
	req := httptest.NewRequest("GET", "/v1/devices", nil)
	req.Host, req.RemoteAddr = "host", "10.77.0.2:0"
	req.AddCookie(phone.cookie)
	rec := httptest.NewRecorder()
	if s.RemoteHandler([]string{"host"}).ServeHTTP(rec, req); rec.Code != http.StatusForbidden {
		t.Errorf("the address from the line gets %d over the tailnet", rec.Code)
	}
	// The phone cannot let another one in, or itself stay.
	for _, path := range []string{page, confirm, "/v1/devices/u-phone/line"} {
		if code, _ := phone.ask(s, "POST", path, `{"on":true}`); code != http.StatusNotFound && code != http.StatusMethodNotAllowed {
			t.Errorf("the phone gets %d for %s", code, path)
		}
	}

	// A new code keeps the browser, which still needs the new key to get here.
	saved := s.state().Devices[1].Line.Browsers
	if len(saved) != 1 || strings.Contains(string(saved[0]), phone.cookie.Value) {
		t.Errorf("saved %q", saved)
	}

	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	nothing("while the PC is locked", phone)
	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	if !phone.opens(s) {
		t.Error("the phone does not get in after the PC was unlocked")
	}

	ask(t, s, "POST", page, `{"on":false}`, http.StatusOK)
	nothing("after the owner turned it off", phone)
	ask(t, s, "POST", page, `{"on":true}`, http.StatusOK)
	if phone.opens(s) {
		t.Error("turning it on again brings the old browser back")
	}
	ask(t, s, "POST", confirm, `{"number":"`+phone.number(t, s)+`"}`, http.StatusOK)

	ask(t, s, "POST", "/v1/devices/u-phone/until", `{"until":"`+time.Now().Add(time.Hour).Format(time.RFC3339)+`"}`, http.StatusOK)
	nothing("as a guest", phone)
	ask(t, s, "POST", page, `{"on":true}`, http.StatusConflict)
	ask(t, s, "POST", "/v1/devices/u-phone/until", `{"until":null}`, http.StatusOK)
	nothing("after it was a guest", phone)

	ask(t, s, "POST", page, `{"on":true}`, http.StatusOK)
	ask(t, s, "POST", "/v1/devices/u-phone/line/remove", "", http.StatusOK)
	nothing("after its key was taken back", phone)
	ask(t, s, "POST", page, `{"on":true}`, http.StatusConflict)
}

// An icon on the Home Screen has cookies of its own.
func TestLinePageBrowsers(t *testing.T) {
	s := pageServer(t)
	ask(t, s, "POST", "/v1/devices/u-phone/page", `{"on":true}`, http.StatusOK)
	var all []*browser
	for range maxBrowsers + 1 {
		b := &browser{from: "10.77.0.2"}
		ask(t, s, "POST", "/v1/devices/u-phone/page/confirm", `{"number":"`+b.number(t, s)+`"}`, http.StatusOK)
		all = append(all, b)
	}
	for i, b := range all {
		if b.opens(s) != (i > 0) {
			t.Errorf("browser %d gets in: %v", i, i == 0)
		}
	}
}

// Whoever locks the PC from a phone gets an answer, although that disconnects
// the phone.
func TestLockOverLine(t *testing.T) {
	s := pageServer(t)
	ask(t, s, "POST", "/v1/devices/u-phone/page", `{"on":true}`, http.StatusOK)
	phone := &browser{from: "10.77.0.2"}
	ask(t, s, "POST", "/v1/devices/u-phone/page/confirm", `{"number":"`+phone.number(t, s)+`"}`, http.StatusOK)
	if code, body := phone.ask(s, "POST", "/v1/lock", ""); code != http.StatusOK || s.state().Locked == nil {
		t.Errorf("got %d %s", code, body)
	}
	if code, _ := phone.ask(s, "POST", "/v1/unlock", ""); code != http.StatusForbidden {
		t.Errorf("unlocking from the phone gets %d", code)
	}
}

// orrery-direct says which phone a connection is from.
func TestLineListener(t *testing.T) {
	path := filepath.Join(t.TempDir(), "line.sock")
	ln, err := ListenLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go Serve(ctx, lineListener{ln}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.RemoteAddr)) }))
	if c, err := net.Dial("unix", path); err != nil {
		t.Fatal(err)
	} else {
		c.Write([]byte{10}) // which is no address
		c.Close()
	}
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	c.Write([]byte("\x0a\x4d\x00\x02GET / HTTP/1.0\r\n\r\n"))
	answer := make([]byte, 1024)
	n := 0
	for {
		m, err := c.Read(answer[n:])
		if n += m; err != nil {
			break
		}
	}
	if got := string(answer[:n]); !strings.HasSuffix(got, "10.77.0.2:0") {
		t.Errorf("got %q", got)
	}
}

// A phone in the line can be the PC's touchpad, even if this PC is not used away
// from home over Tailscale. Turning its page off ends that at once.
func TestControlOverLine(t *testing.T) {
	f := newControlFixture(t)
	f.server.Software, f.server.Line = &Software{}, &Line{Runner: &line.Runner{}}
	if err := f.server.editState(func(st *state.State) error {
		st.Usage = state.UsageHome
		st.Devices = []state.Device{{ID: "p", Name: "Phone", Line: &state.LineKey{Address: netip.MustParseAddr("10.77.0.2"), Page: true, Browsers: [][]byte{browserID("secret")}}}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f.turn("true")
	path := filepath.Join(t.TempDir(), "line.sock")
	ln, err := ListenLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	go Serve(t.Context(), lineListener{ln}, f.server.LineHandler())
	dial := func(origin, cookie string) (*phone, int) {
		conn, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		io.WriteString(conn, "\x0a\x4d\x00\x02GET /v1/control HTTP/1.1\r\nHost: 10.77.0.1\r\nOrigin: "+origin+"\r\nCookie: orrery="+cookie+
			"\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n")
		in := bufio.NewReader(conn)
		resp, err := http.ReadResponse(in, nil)
		if err != nil {
			t.Fatal(err)
		}
		return &phone{conn, in}, resp.StatusCode
	}
	if _, code := dial("http://10.77.0.1", "guess"); code != http.StatusUnauthorized {
		t.Errorf("a browser that nobody confirmed gets %d", code)
	}
	if _, code := dial("http://evil.example", "secret"); code != http.StatusForbidden {
		t.Errorf("another page gets %d", code)
	}
	p, code := dial("http://10.77.0.1", "secret")
	if code != http.StatusSwitchingProtocols {
		t.Fatalf("the phone gets %d", code)
	}
	if who := wait(t, "sign on the screen", f.shown); who != "Phone" {
		t.Errorf("the sign names %q", who)
	}
	p.say(`{"move":[3,-2.5]}`)
	wait(t, "movement", f.input.did)
	ask(t, f.server, "POST", "/v1/devices/p/page", `{"on":false}`, http.StatusOK)
	if _, code := p.hear(); code != closeOff {
		t.Errorf("ended with %d", code)
	}
	wait(t, "release of the buttons", f.input.released)
}
