package main

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/conn/bindtest"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

var (
	host  = netip.MustParseAddr("10.9.8.1")
	first = netip.MustParseAddr("10.9.8.2")
	other = netip.MustParseAddr("10.9.8.3")
	local = netip.MustParseAddr("127.0.0.1")
)

type keys struct{ private, public, shared string }

func newKeys(t *testing.T) keys {
	private, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	shared := make([]byte, 32)
	rand.Read(shared)
	text := base64.StdEncoding.EncodeToString
	return keys{text(private.Bytes()), text(private.PublicKey().Bytes()), text(shared)}
}

// engine answers on a TCP and a UDP port, and has a third that phones must not
// reach.
func engine(t *testing.T) (tcp, udp, admin uint16) {
	echo := func() uint16 {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ln.Close() })
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go func() { io.Copy(c, c); c.Close() }()
			}
		}()
		return uint16(ln.Addr().(*net.TCPAddr).Port)
	}
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		buf := make([]byte, 2048)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			pc.WriteTo(buf[:n], from)
		}
	}()
	return echo(), uint16(pc.LocalAddr().(*net.UDPAddr).Port), echo()
}

// phone is a stock WireGuard app that was given keys and address.
func phone(t *testing.T, bind conn.Bind, pc string, k keys, address netip.Addr, endpoint string) *netstack.Net {
	tun, inside, err := netstack.CreateNetTUN([]netip.Addr{address}, nil, mtu)
	if err != nil {
		t.Fatal(err)
	}
	dev := device.NewDevice(tun, bind, device.NewLogger(device.LogLevelSilent, ""))
	t.Cleanup(dev.Close)
	private, _ := hexKey(k.private)
	public, _ := hexKey(pc)
	shared, _ := hexKey(k.shared)
	if err := dev.IpcSet(fmt.Sprintf("private_key=%s\npublic_key=%s\npreshared_key=%s\nendpoint=%s\nallowed_ip=0.0.0.0/0\n", private, public, shared, endpoint)); err != nil {
		t.Fatal(err)
	}
	if err := dev.Up(); err != nil {
		t.Fatal(err)
	}
	return inside
}

// answers reports whether the port of address sends back what it gets.
func answers(from *netstack.Net, network string, address netip.Addr, port uint16) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	c, err := from.DialContext(ctx, network, netip.AddrPortFrom(address, port).String())
	if err != nil {
		return false
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	c.Write([]byte("hello"))
	buf := make([]byte, 5)
	_, err = io.ReadFull(c, buf)
	return err == nil && string(buf) == "hello"
}

func within(limit time.Duration, works func() bool) bool {
	for end := time.Now().Add(limit); ; {
		if works() {
			return true
		}
		if time.Now().After(end) {
			return false
		}
	}
}

func TestLine(t *testing.T) {
	tcp, udp, admin := engine(t)
	pc, owner, guest := newKeys(t), newKeys(t), newKeys(t)
	config := Config{PrivateKey: pc.private, Port: 1, Address: host, Engine: local, TCP: []uint16{tcp}, UDP: []uint16{udp}, Peers: []Peer{
		{PublicKey: owner.public, PresharedKey: owner.shared, Address: first},
		{PublicKey: guest.public, PresharedKey: guest.shared, Address: other},
	}}
	open := func(t *testing.T, c Config) (*Line, conn.Bind) {
		binds := bindtest.NewChannelBinds()
		l, err := Open(c, binds[0])
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(l.Close)
		return l, binds[1]
	}
	const endpoint = "127.0.0.1:2"

	t.Run("a phone reaches the engine and nothing else", func(t *testing.T) {
		t.Parallel()
		l, bind := open(t, config)
		p := phone(t, bind, pc.public, owner, first, endpoint)
		if !answers(p, "tcp", host, tcp) || !answers(p, "udp", host, udp) {
			t.Fatal("the engine does not answer")
		}
		if seen, err := l.Seen(local); err != nil || len(seen) != 0 {
			t.Errorf("seen from outside through the home's own address: %v, %v", seen, err)
		}
		// It stays seen after it comes home.
		for _, outside := range []netip.Addr{{}, local} {
			seen, err := l.Seen(outside)
			if err != nil || time.Since(seen[owner.public]) > time.Minute || len(seen) != 1 {
				t.Errorf("seen: %v, %v", seen, err)
			}
		}
		for name, reached := range map[string]bool{
			"another TCP port": answers(p, "tcp", host, admin),
			"another UDP port": answers(p, "udp", host, udp+1),
			"this PC itself":   answers(p, "tcp", local, admin),
			"another phone":    answers(p, "tcp", other, tcp),
			"the home network": answers(p, "tcp", netip.MustParseAddr("192.168.1.1"), tcp),
		} {
			if reached {
				t.Errorf("the phone reaches %s", name)
			}
		}
	})
	t.Run("a phone is let in and out again while another streams", func(t *testing.T) {
		t.Parallel()
		c := config
		c.Peers = config.Peers[1:]
		l, bind := open(t, c)
		p := phone(t, bind, pc.public, owner, first, endpoint)
		if answers(p, "tcp", host, tcp) {
			t.Fatal("the phone is in too early")
		}
		if err := l.SetPeers(config.Peers, nil); err != nil || !within(8*time.Second, func() bool { return answers(p, "tcp", host, tcp) }) {
			t.Fatal("the phone does not get in", err)
		}
		if err := l.SetPeers(config.Peers[1:], nil); err != nil || answers(p, "tcp", host, tcp) || answers(p, "udp", host, udp) {
			t.Fatal("the phone stays in", err)
		}
	})
	t.Run("only a phone that may opens the page", func(t *testing.T) {
		t.Parallel()
		// Orrery's side says whose connection it is, then sends back what it gets.
		socket := filepath.Join(t.TempDir(), "page.sock")
		ln, err := net.Listen("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		from := make(chan netip.Addr, 9)
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go func() {
					defer c.Close()
					var phone [4]byte
					io.ReadFull(c, phone[:])
					from <- netip.AddrFrom4(phone)
					io.Copy(c, c)
				}()
			}
		}()
		c := config
		c.Page = socket
		l, bind := open(t, c)
		p := phone(t, bind, pc.public, owner, first, endpoint)
		if answers(p, "tcp", host, pagePort) || len(from) != 0 {
			t.Fatal("the page opens before the phone may")
		}
		if err := l.SetPeers(c.Peers, []netip.Addr{other}); err != nil || answers(p, "tcp", host, pagePort) || len(from) != 0 {
			t.Fatal("the page opens for the wrong phone", err)
		}
		if err := l.SetPeers(c.Peers, []netip.Addr{first}); err != nil || !answers(p, "tcp", host, pagePort) || <-from != first {
			t.Fatal("the page does not open", err)
		}
		if err := l.SetPeers(c.Peers, nil); err != nil || answers(p, "tcp", host, pagePort) || !answers(p, "tcp", host, tcp) {
			t.Fatal("not only the page is closed again", err)
		}
	})
	stranger := newKeys(t)
	halfLeaked := keys{private: owner.private, public: owner.public, shared: stranger.shared}
	for name, try := range map[string]struct {
		keys    keys
		address netip.Addr
		peers   []Peer
	}{
		"keys that were never given out":  {stranger, first, config.Peers},
		"without the preshared key":       {halfLeaked, first, config.Peers},
		"with the address of another":     {guest, first, config.Peers},
		"after its keys were taken away":  {owner, first, config.Peers[1:]},
		"when nobody was let in any more": {owner, first, nil},
	} {
		t.Run("nobody gets in "+name, func(t *testing.T) {
			t.Parallel()
			c := config
			c.Peers = try.peers
			_, bind := open(t, c)
			p := phone(t, bind, pc.public, try.keys, try.address, endpoint)
			if answers(p, "tcp", host, tcp) || answers(p, "udp", host, udp) {
				t.Error("the engine answers")
			}
		})
	}
}

func TestHome(t *testing.T) {
	c := Config{V4: netip.MustParseAddr("192.168.1.10"), V6: netip.MustParseAddr("2001:db8:1:200::10")}
	for address, home := range map[string]bool{
		"192.168.1.20":       true,
		"fe80::1":            true,
		"2001:db8:1:200::20": true,
		"2001:db8:1:2ff::20": true, // the network for guests
		"2001:db8:1:300::20": false,
		"203.0.113.5":        false,
	} {
		if got := c.home(netip.MustParseAddr(address)); got != home {
			t.Errorf("%s is at home: %t", address, got)
		}
	}
	if (Config{V4: c.V4}).home(netip.MustParseAddr("2001:db8::1")) {
		t.Error("without IPv6 at home, a phone with it is outside")
	}
}

// TestOutside measures the line over the real network of a PC that is there for
// tests, and knocks on its port without keys.
func TestOutside(t *testing.T) {
	if os.Getenv("ORRERY_DIRECT_TEST") == "" {
		t.Skip("this opens a port. Set ORRERY_DIRECT_TEST on a PC for tests")
	}
	source, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	udp := uint16(source.LocalAddr().(*net.UDPAddr).Port)
	pc, owner := newKeys(t), newKeys(t)
	l, err := Open(Config{PrivateKey: pc.private, Port: 51999, Address: host, Engine: local, UDP: []uint16{udp},
		Peers: []Peer{{PublicKey: owner.public, PresharedKey: owner.shared, Address: first}}}, &bind{address: local})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	knock, err := net.Dial("udp", "127.0.0.1:51999")
	if err != nil {
		t.Fatal(err)
	}
	defer knock.Close()
	hello := make([]byte, 148)
	hello[0] = 1 // the first message of WireGuard
	for _, message := range [][]byte{hello, []byte("GET / HTTP/1.1\r\n\r\n"), {0}, bytes.Repeat([]byte{4}, 1200)} {
		knock.Write(message)
	}
	knock.SetReadDeadline(time.Now().Add(2 * time.Second))
	if n, err := knock.Read(make([]byte, 2048)); err == nil {
		t.Errorf("a stranger got an answer of %d bytes", n)
	}

	p := phone(t, conn.NewDefaultBind(), pc.public, owner, first, "127.0.0.1:51999")
	c, err := p.Dial("udp", netip.AddrPortFrom(host, udp).String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.Write([]byte("ping"))
	source.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, to, err := source.ReadFrom(make([]byte, 64))
	if err != nil {
		t.Fatal(err)
	}
	const size = 1040
	for _, mbit := range []int{50, 150, 400} {
		// A picture every 1/120 s, all of its packets at once, as the engine does it.
		frame := mbit * 1e6 / 8 / 120 / size
		const frames = 4 * 120
		go func() {
			packet, tick := make([]byte, size), time.NewTicker(time.Second/120)
			defer tick.Stop()
			for range frames {
				<-tick.C
				for range frame {
					binary.BigEndian.PutUint64(packet, uint64(time.Now().UnixNano()))
					source.WriteTo(packet, to)
				}
			}
		}()
		var late []time.Duration
		buf := make([]byte, 2048)
		for c.SetReadDeadline(time.Now().Add(6 * time.Second)); len(late) < frames*frame; c.SetReadDeadline(time.Now().Add(time.Second)) {
			if _, err := c.Read(buf); err != nil {
				break
			}
			late = append(late, time.Since(time.Unix(0, int64(binary.BigEndian.Uint64(buf)))))
		}
		if len(late) == 0 {
			t.Fatal("nothing arrived")
		}
		slices.Sort(late)
		t.Logf("%d Mbit/s: lost %.2f%%, delay %v in the middle, %v for 99%%", mbit, 100-100*float64(len(late))/float64(frames*frame), late[len(late)/2], late[len(late)*99/100])
	}
}
