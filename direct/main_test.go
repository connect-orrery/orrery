package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// TestRouterChanges is about a router that gets a new address and then stops
// answering while a phone streams, which has to go on.
func TestRouterChanges(t *testing.T) {
	was := renewal
	renewal = 0
	t.Cleanup(func() { renewal = was })
	tcp, udp, _ := engine(t)
	pc, owner := newKeys(t), newKeys(t)
	c := Config{PrivateKey: pc.private, Port: freePort(t), V4: local, Address: host, Engine: local, TCP: []uint16{tcp}, UDP: []uint16{udp},
		Peers: []Peer{{PublicKey: owner.public, PresharedKey: owner.shared, Address: first}}}
	g := &gateway{outside: "198.51.7.1", open: map[string]uint32{}}
	orders, said, ended := make(chan order), make(chan Status, 100), make(chan bool)
	go func() {
		defer close(ended)
		run(orders, func(context.Context) *Router { return &Router{mappers: []mapper{g}} }, func(v any) error { said <- v.(Status); return nil })
	}()
	expect := func(what string, want func(Status) bool) {
		t.Helper()
		for limit := time.After(15 * time.Second); ; {
			select {
			case s := <-said:
				if want(s) {
					return
				}
			case <-limit:
				t.Fatal("no word of", what)
			}
		}
	}
	orders <- order{c, t.Context()}
	expect("the open port", func(s Status) bool { return s.Open && s.Outside.Addr().String() == "198.51.7.1" })

	p := phone(t, &bind{address: local}, pc.public, owner, first, netip.AddrPortFrom(local, c.Port).String())
	stream, err := p.DialContext(t.Context(), "tcp", netip.AddrPortFrom(host, tcp).String())
	if err != nil {
		t.Fatal(err)
	}
	goesOn := func() {
		t.Helper()
		stream.SetDeadline(time.Now().Add(5 * time.Second))
		stream.Write([]byte("frame"))
		if _, err := io.ReadFull(stream, make([]byte, 5)); err != nil {
			t.Fatal("the stream ended:", err)
		}
	}
	goesOn()
	expect("the phone", func(s Status) bool { return !s.Seen[owner.public].IsZero() })
	g.set(func() { g.outside = "198.51.7.2" })
	expect("the new address", func(s Status) bool { return s.Outside.Addr().String() == "198.51.7.2" })
	goesOn()
	g.set(func() { g.refuses = true })
	expect("the closed port", func(s Status) bool { return !s.Open && s.Error == "" })
	goesOn()

	close(orders)
	<-ended
	if len(g.open) != 0 {
		t.Error("the router stays open")
	}
	if answers(p, "tcp", host, tcp) {
		t.Error("the phone still gets in")
	}
}

// TestNewPhone is about a router that started again and forgot the port before a
// phone gets its code.
func TestNewPhone(t *testing.T) {
	tcp, udp, _ := engine(t)
	pc, owner, guest := newKeys(t), newKeys(t), newKeys(t)
	c := Config{PrivateKey: pc.private, Port: freePort(t), V4: local, Address: host, Engine: local, TCP: []uint16{tcp}, UDP: []uint16{udp},
		Peers: []Peer{{PublicKey: owner.public, PresharedKey: owner.shared, Address: first}}}
	g := &gateway{outside: "198.51.7.1", open: map[string]uint32{}}
	orders, said, ended := make(chan order), make(chan Status, 100), make(chan bool)
	go func() {
		defer close(ended)
		run(orders, func(context.Context) *Router { return &Router{mappers: []mapper{g}} }, func(v any) error { said <- v.(Status); return nil })
	}()
	defer func() { close(orders); <-ended }()
	orders <- order{c, t.Context()}
	if s := <-said; !s.Open {
		t.Fatal("the port is closed:", s)
	}
	g.set(func() { clear(g.open) })
	c.Peers = append(c.Peers, Peer{PublicKey: guest.public, PresharedKey: guest.shared, Address: netip.MustParseAddr("10.9.8.3")})
	orders <- order{c, t.Context()}
	for limit := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		opened := 0
		g.set(func() { opened = len(g.open) })
		if opened == 1 {
			return
		}
		if time.Now().After(limit) {
			t.Fatal("the port stays closed")
		}
	}
}

// TestSlowRouter must end at once although the router takes its time.
func TestSlowRouter(t *testing.T) {
	from, to := io.Pipe()
	asked, ended := make(chan bool, 1), make(chan bool)
	go func() {
		defer close(ended)
		run(read(from), func(ctx context.Context) *Router { asked <- true; <-ctx.Done(); return &Router{} }, func(any) error { return nil })
	}()
	json.NewEncoder(to).Encode(Config{Port: 4000, V4: netip.MustParseAddr("127.0.0.1")})
	<-asked
	to.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("it waits for the router")
	}
}

// freePort is a UDP port that nobody has.
func freePort(t *testing.T) uint16 {
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return uint16(c.LocalAddr().(*net.UDPAddr).Port)
}

func TestDraw(t *testing.T) {
	var out strings.Builder
	if err := draw(strings.NewReader(strings.Repeat("x", 300)), &out); err != nil {
		t.Fatal(err)
	}
	rows := strings.Fields(out.String())
	if len(rows) < 21 || !strings.HasPrefix(rows[0], "11111110") || len(rows[0]) != len(rows) {
		t.Errorf("got %q", rows)
	}
}
