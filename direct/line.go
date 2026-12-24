package main

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

// mtu leaves enough room for what WireGuard adds, also in mobile networks.
const mtu = 1280

const (
	// maxFlows is how many UDP flows one line carries. Moonlight needs four.
	maxFlows = 64
	// maxConns is how many TCP connections one line carries.
	maxConns = 64
	idle     = 2 * time.Minute
)

// Config is what Orrery wants the line to be.
type Config struct {
	// PrivateKey is this PC's key, in base64 like all others.
	PrivateKey string `json:"privateKey"`
	Port       uint16 `json:"port"`
	// V4 and V6 are this PC's addresses on the home network. One may be missing.
	V4 netip.Addr `json:"v4,omitzero"`
	V6 netip.Addr `json:"v6,omitzero"`
	// Address is where phones find the engine, inside of the line.
	Address netip.Addr `json:"address"`
	// Engine is where the streaming engine listens.
	Engine netip.Addr `json:"engine"`
	// TCP and UDP are the only ports of the engine that a phone reaches.
	TCP   []uint16 `json:"tcp"`
	UDP   []uint16 `json:"udp"`
	Peers []Peer   `json:"peers"`
	// Page is the socket where Orrery serves its page, and Pages are the phones
	// that may open it.
	Page  string       `json:"page"`
	Pages []netip.Addr `json:"pages"`
}

func (c Config) withoutPeers() Config {
	c.Peers, c.Pages = nil, nil
	return c
}

// home reports whether a phone at address is at home. Then it gets in without the
// router, which says nothing about the way from outside.
func (c Config) home(address netip.Addr) bool {
	// A provider gives a home up to this many addresses.
	const share = 56
	near, err := address.Prefix(share)
	return address.IsPrivate() || address.IsLinkLocalUnicast() || err == nil && address.Is6() && near.Contains(c.V6)
}

// Peer is a phone. It has to know its private key and the preshared one.
type Peer struct {
	PublicKey    string     `json:"publicKey"`
	PresharedKey string     `json:"presharedKey"`
	Address      netip.Addr `json:"address"`
}

// pagePort is where a browser looks if an address names no port.
const pagePort = 80

// Line is this PC's end. Phones talk to a network inside of this program, which
// has nothing but the engine's ports and Orrery's page. Windows does not see that
// network.
type Line struct {
	dev   *device.Device
	net   *netstack.Net
	done  chan struct{}
	wg    sync.WaitGroup
	peers []Peer
	// home reports whether an address is one of the home network.
	home func(netip.Addr) bool
	seen map[string]time.Time

	mu    sync.Mutex
	conns map[io.Closer]bool
	pages []netip.Addr
}

// Open starts the line on the network of bind.
func Open(c Config, bind conn.Bind) (*Line, error) {
	tun, inside, err := netstack.CreateNetTUN([]netip.Addr{c.Address}, nil, mtu)
	if err != nil {
		return nil, err
	}
	l := &Line{
		dev: device.NewDevice(tun, bind, device.NewLogger(device.LogLevelSilent, "")),
		net: inside, done: make(chan struct{}), conns: map[io.Closer]bool{},
		home: c.home, seen: map[string]time.Time{},
	}
	if err := errors.Join(l.setKey(c), l.SetPeers(c.Peers, c.Pages), l.serve(c), l.dev.Up()); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

func (l *Line) setKey(c Config) error {
	key, err := hexKey(c.PrivateKey)
	if err != nil {
		return err
	}
	return l.dev.IpcSet(fmt.Sprintf("private_key=%s\nlisten_port=%d\n", key, c.Port))
}

// SetPeers lets exactly these phones in, and those at the addresses in pages open
// Orrery's page. Those that were in already stay connected.
func (l *Line) SetPeers(peers []Peer, pages []netip.Addr) error {
	l.mu.Lock()
	l.pages = slices.Clone(pages)
	l.mu.Unlock()
	text := &strings.Builder{}
	for _, p := range l.peers {
		if !slices.Contains(peers, p) {
			public, _ := hexKey(p.PublicKey)
			fmt.Fprintf(text, "public_key=%s\nremove=true\n", public)
		}
	}
	for _, p := range peers {
		if slices.Contains(l.peers, p) {
			continue
		}
		public, err := hexKey(p.PublicKey)
		if err != nil {
			return err
		}
		shared, err := hexKey(p.PresharedKey)
		if err != nil {
			return err
		}
		// A phone can only send from its own address.
		fmt.Fprintf(text, "public_key=%s\npreshared_key=%s\nreplace_allowed_ips=true\nallowed_ip=%s\n",
			public, shared, netip.PrefixFrom(p.Address, p.Address.BitLen()))
	}
	if err := l.dev.IpcSet(text.String()); err != nil {
		return err
	}
	l.peers = slices.Clone(peers)
	return nil
}

func hexKey(s string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(key) != 32 {
		return "", errors.New("a key is not valid")
	}
	return hex.EncodeToString(key), nil
}

func (l *Line) serve(c Config) error {
	for _, port := range c.TCP {
		ln, err := l.net.ListenTCPAddrPort(netip.AddrPortFrom(c.Address, port))
		if err != nil {
			return err
		}
		l.wg.Go(func() {
			l.serveTCP(ln, func(netip.Addr) (net.Conn, error) {
				return net.DialTimeout("tcp", netip.AddrPortFrom(c.Engine, port).String(), 5*time.Second)
			})
		})
	}
	if c.Page != "" {
		ln, err := l.net.ListenTCPAddrPort(netip.AddrPortFrom(c.Address, pagePort))
		if err != nil {
			return err
		}
		l.wg.Go(func() { l.serveTCP(ln, func(phone netip.Addr) (net.Conn, error) { return l.dialPage(c.Page, phone) }) })
	}
	for _, port := range c.UDP {
		pc, err := l.net.ListenUDPAddrPort(netip.AddrPortFrom(c.Address, port))
		if err != nil {
			return err
		}
		l.wg.Go(func() { l.serveUDP(pc, netip.AddrPortFrom(c.Engine, port)) })
	}
	return nil
}

// keep remembers a connection, so that Close ends it, too. It reports whether
// there is room for it.
func (l *Line) keep(c io.Closer, limit int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.conns == nil || len(l.conns) >= limit {
		c.Close()
		return false
	}
	l.conns[c] = true
	return true
}

func (l *Line) drop(c io.Closer) {
	c.Close()
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.conns, c)
}

// dialPage connects a phone to Orrery's page, which learns the phone's address
// first. WireGuard takes nothing from a phone that has another one.
func (l *Line) dialPage(socket string, phone netip.Addr) (net.Conn, error) {
	l.mu.Lock()
	may := slices.Contains(l.pages, phone)
	l.mu.Unlock()
	if !may {
		return nil, errors.New("this phone may not open the page")
	}
	page, err := net.DialTimeout("unix", socket, 5*time.Second)
	if err != nil {
		return nil, err
	}
	if _, err := page.Write(phone.AsSlice()); err != nil {
		page.Close()
		return nil, err
	}
	return page, nil
}

// serveTCP connects phones to what dial returns for the address of each.
func (l *Line) serveTCP(ln net.Listener, dial func(phone netip.Addr) (net.Conn, error)) {
	go func() { <-l.done; ln.Close() }()
	for {
		phone, err := ln.Accept()
		if err != nil {
			return
		}
		if !l.keep(phone, maxConns+maxFlows) {
			continue
		}
		l.wg.Go(func() {
			defer l.drop(phone)
			from, _ := netip.ParseAddrPort(phone.RemoteAddr().String())
			pc, err := dial(from.Addr().Unmap())
			if err != nil {
				return
			}
			defer pc.Close()
			var both sync.WaitGroup
			for _, way := range [][2]net.Conn{{pc, phone}, {phone, pc}} {
				both.Go(func() {
					io.Copy(way[0], way[1])
					if half, ok := way[0].(interface{ CloseWrite() error }); ok {
						half.CloseWrite()
					}
				})
			}
			both.Wait()
		})
	}
}

// serveUDP gives each address that a phone sends from a socket of its own, on
// which the engine answers.
func (l *Line) serveUDP(phones net.PacketConn, engine netip.AddrPort) {
	go func() { <-l.done; phones.Close() }()
	flows, mu := map[string]*net.UDPConn{}, sync.Mutex{}
	buf := make([]byte, 64<<10)
	for {
		n, from, err := phones.ReadFrom(buf)
		if err != nil {
			return
		}
		mu.Lock()
		flow := flows[from.String()]
		mu.Unlock()
		if flow == nil {
			if flow, err = net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(engine)); err != nil {
				continue
			}
			if !l.keep(flow, maxFlows) {
				continue
			}
			// A key frame arrives all at once.
			flow.SetReadBuffer(4 << 20)
			mu.Lock()
			flows[from.String()] = flow
			mu.Unlock()
			l.wg.Go(func() {
				defer func() {
					mu.Lock()
					delete(flows, from.String())
					mu.Unlock()
					l.drop(flow)
				}()
				answer := make([]byte, 64<<10)
				for {
					flow.SetReadDeadline(time.Now().Add(idle))
					n, err := flow.Read(answer)
					if err != nil {
						return
					}
					phones.WriteTo(answer[:n], from)
				}
			})
		}
		flow.Write(buf[:n])
	}
}

// Seen returns when each phone last proved that it has its keys, from outside of
// the home. The router's own address, outside, counts as home.
func (l *Line) Seen(outside netip.Addr) (map[string]time.Time, error) {
	text, err := l.dev.IpcGet()
	if err != nil {
		return nil, err
	}
	seen, key, home := map[string]time.Time{}, "", false
	for _, line := range strings.Split(text, "\n") {
		name, value, _ := strings.Cut(line, "=")
		switch name {
		case "public_key":
			raw, _ := hex.DecodeString(value)
			key = base64.StdEncoding.EncodeToString(raw)
			if was, ok := l.seen[key]; ok {
				seen[key] = was
			}
		case "endpoint":
			from, _ := netip.ParseAddrPort(value)
			address := from.Addr().Unmap()
			home = l.home(address) || address == outside
		case "last_handshake_time_sec":
			var sec int64
			if fmt.Sscan(value, &sec); sec > 0 && !home {
				seen[key] = time.Unix(sec, 0)
			}
		}
	}
	l.seen = seen
	return maps.Clone(seen), nil
}

// Close ends the line and everything on it.
func (l *Line) Close() {
	close(l.done)
	l.mu.Lock()
	for c := range l.conns {
		c.Close()
	}
	l.conns = nil
	l.mu.Unlock()
	l.dev.Close()
	l.wg.Wait()
}

// bind is one address of this PC. Phones only take answers from the address that
// they sent to, which Windows does not see to by itself.
type bind struct {
	address netip.Addr
	socket  atomic.Pointer[net.UDPConn]
}

func (b *bind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	socket, err := net.ListenUDP("udp", net.UDPAddrFromAddrPort(netip.AddrPortFrom(b.address, port)))
	if err != nil {
		return nil, 0, err
	}
	socket.SetReadBuffer(1 << 20)
	socket.SetWriteBuffer(4 << 20)
	b.socket.Store(socket)
	receive := func(packets [][]byte, sizes []int, from []conn.Endpoint) (int, error) {
		n, addr, err := socket.ReadFromUDPAddrPort(packets[0])
		if err != nil {
			return 0, err
		}
		sizes[0], from[0] = n, &conn.StdNetEndpoint{AddrPort: addr}
		return 1, nil
	}
	return []conn.ReceiveFunc{receive}, port, nil
}

func (b *bind) Close() error {
	if socket := b.socket.Swap(nil); socket != nil {
		return socket.Close()
	}
	return nil
}

func (b *bind) Send(packets [][]byte, to conn.Endpoint) error {
	socket := b.socket.Load()
	if socket == nil {
		return net.ErrClosed
	}
	for _, p := range packets {
		if _, err := socket.WriteToUDPAddrPort(p, to.(*conn.StdNetEndpoint).AddrPort); err != nil {
			return err
		}
	}
	return nil
}

func (b *bind) ParseEndpoint(s string) (conn.Endpoint, error) {
	addr, err := netip.ParseAddrPort(s)
	return &conn.StdNetEndpoint{AddrPort: addr}, err
}

func (b *bind) SetMark(uint32) error { return nil }
func (b *bind) BatchSize() int       { return 1 }
