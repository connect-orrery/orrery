// Package line runs orrery-direct, through which phones reach the streaming
// engine from outside if their app store has no Tailscale. They use AmneziaWG,
// which speaks WireGuard. The program answers nobody without a key.
package line

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/proc"
)

// Program is the name of the program, which is beside Orrery's own.
const Program = "orrery-direct.exe"

// Address is where phones find the engine, inside of the line.
var Address = netip.MustParseAddr("10.77.0.1")

// Config is what the program is told. Keys are in base64.
type Config struct {
	PrivateKey string `json:"privateKey"`
	// Port is the one that is open to the outside.
	Port uint16 `json:"port"`
	// V4 and V6 are this PC's addresses on the home network. V6 may be missing.
	V4      netip.Addr `json:"v4,omitzero"`
	V6      netip.Addr `json:"v6,omitzero"`
	Address netip.Addr `json:"address"`
	// Engine is where the engine listens, on TCP and UDP. Phones reach nothing
	// else on this PC, except for Page.
	Engine netip.Addr `json:"engine"`
	TCP    []uint16   `json:"tcp"`
	UDP    []uint16   `json:"udp"`
	Peers  []Peer     `json:"peers"`
	// Page is the socket where Orrery serves its page, and Pages are the phones
	// that may open it.
	Page  string       `json:"page,omitempty"`
	Pages []netip.Addr `json:"pages,omitempty"`
}

// Peer is a phone.
type Peer struct {
	PublicKey    string     `json:"publicKey"`
	PresharedKey string     `json:"presharedKey"`
	Address      netip.Addr `json:"address"`
}

// EnginePorts are those that Moonlight needs of an engine whose own port is port.
func EnginePorts(port int) (tcp, udp []uint16) {
	p := uint16(port)
	return []uint16{p - 5, p, p + 21}, []uint16{p + 9, p + 10, p + 11}
}

// NoWay is the Error of a PC that nobody can reach from outside.
const NoWay = "no way"

// Status is how the line is doing.
type Status struct {
	// Outside is what phones connect to.
	Outside netip.AddrPort `json:"outside,omitzero"`
	// Open means that the router said that it lets them through. Otherwise it may
	// still do so.
	Open bool `json:"open"`
	// Seen is when each phone, by its public key, last connected from outside.
	Seen  map[string]time.Time `json:"seen,omitempty"`
	Error string               `json:"error,omitempty"`
}

// NewKey makes a private key and the public one that belongs to it.
func NewKey() (private, public string) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		panic(err) // rand.Reader never fails
	}
	return base64.StdEncoding.EncodeToString(key.Bytes()), base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
}

// PublicKey is the one that belongs to a private key.
func PublicKey(private string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(private)
	if err != nil {
		return "", err
	}
	key, err := ecdh.X25519().NewPrivateKey(data)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}

// NewSharedKey makes the second secret that a phone has to know.
func NewSharedKey() string {
	key := make([]byte, 32)
	rand.Read(key)
	return base64.StdEncoding.EncodeToString(key)
}

// Code is what a phone scans. Only this PC's address in the line goes through it,
// so everything else on the phone stays as it is.
func Code(private string, phone Peer, pc string, outside netip.AddrPort) string {
	return fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s/32
MTU = 1280
[Peer]
PublicKey = %s
PresharedKey = %s
AllowedIPs = %s/32
Endpoint = %s
PersistentKeepalive = 25
`, private, phone.Address, pc, phone.PresharedKey, Address, outside)
}

// Runner keeps the program running. It ends with Orrery, and closes the router
// again when it does.
type Runner struct {
	// Path is where the program is.
	Path string

	mu     sync.Mutex
	in     io.WriteCloser
	sent   Config
	status *Status
	news   chan struct{} // closed when status changes
}

var errEnded = errors.New("the program for phones without Tailscale ended")

// Set makes the line as c wants it, and closes it if c is nil.
func (r *Runner) Set(c *Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c == nil {
		r.drop(nil)
		return nil
	}
	if r.in != nil && reflect.DeepEqual(*c, r.sent) {
		return nil
	}
	if r.in == nil {
		if err := r.start(); err != nil {
			return err
		}
	}
	now, before := *c, r.sent
	now.Peers, before.Peers = nil, nil
	now.Pages, before.Pages = nil, nil
	if !reflect.DeepEqual(now, before) || r.status != nil && r.status.Error != "" {
		r.tell(nil) // it starts anew
	}
	if err := json.NewEncoder(r.in).Encode(c); err != nil {
		r.drop(nil)
		return err
	}
	r.sent = *c
	return nil
}

func (r *Runner) start() error {
	cmd := proc.Command(context.Background(), r.Path)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	r.in = in
	go func() {
		for lines := json.NewDecoder(out); ; {
			var s Status
			if lines.Decode(&s) != nil {
				break
			}
			r.mu.Lock()
			if r.in == in {
				r.tell(&s)
			}
			r.mu.Unlock()
		}
		in.Close()
		cmd.Wait()
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.in == in {
			r.drop(&Status{Error: errEnded.Error()})
		}
	}()
	return nil
}

// drop lets go of the program, which then ends. The mutex is held.
func (r *Runner) drop(s *Status) {
	if r.in != nil {
		r.in.Close()
	}
	r.in, r.sent = nil, Config{}
	r.tell(s)
}

// tell keeps a new status. The mutex is held.
func (r *Runner) tell(s *Status) {
	r.status = s
	if r.news != nil {
		close(r.news)
		r.news = nil
	}
}

// Status is the newest one. It is nil while there is no line or it starts.
func (r *Runner) Status() *Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

// Wait is Status once there is one.
func (r *Runner) Wait(ctx context.Context) (Status, error) {
	for {
		r.mu.Lock()
		s := r.status
		if r.news == nil {
			r.news = make(chan struct{})
		}
		news := r.news
		r.mu.Unlock()
		if s != nil {
			return *s, nil
		}
		select {
		case <-ctx.Done():
			return Status{}, ctx.Err()
		case <-news:
		}
	}
}

// Draw turns a text into the rows of a QR code, with 1 for a dark square.
func (r *Runner) Draw(ctx context.Context, text string) ([]string, error) {
	cmd := proc.Command(ctx, r.Path, "qr")
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}
