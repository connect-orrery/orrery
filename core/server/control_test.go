package server

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/input"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// fakeInput passes on what it is told to do.
type fakeInput struct {
	did      chan input.Event
	released chan bool
	err      error
}

func (f *fakeInput) Do(e input.Event) error {
	err := f.err // a test may change it once it has received e
	f.did <- e
	return err
}

func (f *fakeInput) Release() { f.released <- true }

type controlFixture struct {
	*testing.T
	server *Server
	input  *fakeInput
	shown  chan string
	hidden chan bool
	stop   func()
	addr   string
	who    tailnet.Identity
}

func newControlFixture(t *testing.T) *controlFixture {
	f := &controlFixture{T: t, server: testServer(), shown: make(chan string, 9), hidden: make(chan bool, 9),
		input: &fakeInput{did: make(chan input.Event, 9), released: make(chan bool, 9)},
		who:   tailnet.Identity{LoginName: "owner@example.com", NodeName: "phone.example.ts.net."}}
	path := filepath.Join(t.TempDir(), "state.json")
	if err := state.Save(path, state.State{Usage: state.UsageAnywhere}); err != nil {
		t.Fatal(err)
	}
	f.server.StatePath = func() (string, error) { return path, nil }
	f.server.Whois = func(context.Context, string) (tailnet.Identity, error) { return f.who, nil }
	f.server.Control = &Control{Input: f.input, Ready: func() error { return nil }, Logger: log.New(io.Discard, "", 0),
		Show: func(who string, stop func()) (func(), error) {
			f.stop = stop
			f.shown <- who
			return func() { f.hidden <- true }, nil
		}}
	// Serve has the time limits of the real service, which a connection must
	// outlive.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f.addr = ln.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go Serve(ctx, ln, f.server.RemoteHandler([]string{f.addr}))
	return f
}

func (f *controlFixture) turn(on string) int {
	rec := httptest.NewRecorder()
	f.server.LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/control", strings.NewReader(`{"on":`+on+`}`)))
	return rec.Code
}

// phone is a browser's end of the connection.
type phone struct {
	net.Conn
	in *bufio.Reader
}

// dial opens the connection as the page at origin would, and returns the
// answer's status.
func (f *controlFixture) dial(origin string) (*phone, int) {
	f.Helper()
	conn, err := net.Dial("tcp", f.addr)
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	header := "GET /v1/control HTTP/1.1\r\nHost: " + f.addr + "\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
	if origin != "" {
		header += "Origin: " + origin + "\r\n"
	}
	io.WriteString(conn, header+"\r\n")
	in := bufio.NewReader(conn)
	resp, err := http.ReadResponse(in, nil)
	if err != nil {
		f.Fatal(err)
	}
	if resp.StatusCode == http.StatusSwitchingProtocols && resp.Header.Get("Sec-WebSocket-Accept") != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		f.Fatal("a browser would not take this answer")
	}
	return &phone{conn, in}, resp.StatusCode
}

func (p *phone) say(text string) {
	mask := []byte{1, 2, 3, 4}
	frame := []byte{0x81, 0x80 | 126}
	frame = append(binary.BigEndian.AppendUint16(frame, uint16(len(text))), mask...)
	for i := range len(text) {
		frame = append(frame, text[i]^mask[i%4])
	}
	p.Write(frame)
}

// hear returns the next message, or the code the connection was closed with.
func (p *phone) hear() (text string, code int) {
	var head [2]byte
	if _, err := io.ReadFull(p.in, head[:]); err != nil {
		return "", -1
	}
	data := make([]byte, head[1])
	io.ReadFull(p.in, data)
	if head[0] == 0x88 {
		return "", int(binary.BigEndian.Uint16(data))
	}
	return string(data), 0
}

func wait[T any](t *testing.T, what string, c chan T) (v T) {
	t.Helper()
	select {
	case v = <-c:
	case <-time.After(5 * time.Second):
		t.Fatalf("no %s", what)
	}
	return v
}

// TestControlIsTheOwners goes through everyone who must not control this PC.
func TestControlIsTheOwners(t *testing.T) {
	f := newControlFixture(t)
	own := "http://" + f.addr
	if _, code := f.dial(own); code != http.StatusForbidden {
		t.Fatalf("it was off, but the answer was %d", code)
	}
	// A phone cannot turn it on, neither directly nor with the settings.
	for path, body := range map[string]string{"/v1/control": `{"on":true}`, "/v1/settings": `{"language":"en","theme":"auto","phoneControl":true,"PhoneControl":true}`} {
		resp, err := http.Post(own+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if f.server.state().PhoneControl {
			t.Fatalf("a phone turned it on with %s", path)
		}
	}
	if code := f.turn("true"); code != http.StatusOK {
		t.Fatalf("turning it on got %d", code)
	}
	for _, origin := range []string{"", "null", "https://evil.example", "http://" + f.addr + ".evil.example"} {
		if _, code := f.dial(origin); code != http.StatusForbidden {
			t.Errorf("a page from %q got %d", origin, code)
		}
	}
	owner := f.who
	for _, who := range []tailnet.Identity{{LoginName: "guest@example.com", NodeName: "laptop"}, {LoginName: "owner@example.com", NodeName: "tv", Tags: []string{"tag:screen"}}, {}} {
		f.who = who
		if _, code := f.dial(own); code != http.StatusForbidden {
			t.Errorf("%+v got %d", who, code)
		}
	}
	f.who = owner
	for name, change := range map[string]func(*state.State){
		"locked":  func(st *state.State) { st.Locked = []string{"x"} },
		"at home": func(st *state.State) { st.Usage = state.UsageHome },
	} {
		path, _ := f.server.StatePath()
		before := f.server.state()
		st := before
		change(&st)
		state.Save(path, st)
		if _, code := f.dial(own); code != http.StatusForbidden {
			t.Errorf("%s: got %d", name, code)
		}
		state.Save(path, before)
	}
	// Without a sign on the screen there is no control.
	f.server.Control.Show = func(string, func()) (func(), error) { return nil, errors.New("no screen") }
	p, _ := f.dial(own)
	p.say(`{"key":"enter"}`)
	if _, code := p.hear(); code != closeOff {
		t.Errorf("without a sign the connection ended with %d", code)
	}
	f.server.Control.Ready = func() error { return errors.New("administrator") }
	if _, code := f.dial(own); code != http.StatusConflict {
		t.Errorf("not ready: got %d", code)
	}
	if code := f.turn("true"); code != http.StatusConflict {
		t.Errorf("not ready: turning it on got %d", code)
	}
	select {
	case e := <-f.input.did:
		t.Fatalf("%+v reached this PC", e)
	case who := <-f.shown:
		t.Fatalf("%s got through", who)
	default:
	}
}

// TestControl moves the mouse from a phone and stops that in every way there is.
func TestControl(t *testing.T) {
	f := newControlFixture(t)
	f.turn("true")
	connect := func() *phone {
		t.Helper()
		p, code := f.dial("http://" + f.addr)
		if code != http.StatusSwitchingProtocols {
			t.Fatalf("connecting got %d", code)
		}
		if who := wait(t, "sign on the screen", f.shown); who != "phone" {
			t.Fatalf("the sign names %q", who)
		}
		return p
	}
	ended := func(p *phone, want int) {
		t.Helper()
		if _, code := p.hear(); code != want {
			t.Fatalf("ended with %d, want %d", code, want)
		}
		wait(t, "release of the buttons", f.input.released)
		wait(t, "end of the sign", f.hidden)
	}

	p := connect()
	p.say(`{}`)
	p.say(`{"move":[3,-2.5]}`)
	if e := wait(t, "movement", f.input.did); e != (input.Event{Move: [2]float64{3, -2.5}}) {
		t.Fatalf("did %+v", e)
	}
	f.input.err = input.ErrBlocked
	p.say(`{"text":"你好 \u0041"}`)
	if e := wait(t, "text", f.input.did); e.Text != "你好 A" {
		t.Fatalf("typed %q", e.Text)
	}
	if text, _ := p.hear(); text != `{"blocked":true}` {
		t.Fatalf("heard %q", text)
	}
	f.input.err = nil

	// Another of the owner's devices takes over.
	second := connect()
	ended(p, closeReplaced)

	// Someone at the PC ends it, and the phone cannot come back by itself.
	f.stop()
	ended(second, closeOff)
	if _, code := f.dial("http://" + f.addr); code != http.StatusForbidden {
		t.Fatalf("after it was stopped the phone got %d", code)
	}

	f.turn("true")
	p = connect()
	f.turn("false")
	ended(p, closeOff)

	f.turn("true")
	p = connect()
	f.server.LocalHandler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/v1/usage", strings.NewReader(`{"usage":"home"}`)))
	ended(p, closeOff)
	f.server.LocalHandler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/v1/usage", strings.NewReader(`{"usage":"anywhere"}`)))

	// A message the page would never send ends it.
	p = connect()
	p.say(`nonsense`)
	ended(p, closeOff)
	p = connect()
	p.say(strings.Repeat("x", 60000))  // more than the PC takes in at once
	time.Sleep(100 * time.Millisecond) // a slow phone still hears why
	ended(p, closeOff)

	// The phone goes away.
	p = connect()
	p.Close()
	wait(t, "release of the buttons", f.input.released)
	wait(t, "end of the sign", f.hidden)
}
