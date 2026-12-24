package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/secret"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// Line lets phones without Tailscale in from outside, each with a key of its own.
// It is closed as long as no device has one.
type Line struct {
	Runner *line.Runner
	// EnginePort is the engine's own port.
	EnginePort func() int
	// Page is the socket where phones get the panel. It is empty if there is none.
	Page string
}

// DeviceLine is what the panel sees of a device's key.
type DeviceLine struct {
	// Seen is when the device last connected from outside, if it did since Orrery
	// started.
	Seen *time.Time `json:"seen,omitempty"`
	// Changed means that this PC has another address now than when the device
	// got its key, so that it needs a new one.
	Changed bool `json:"changed,omitempty"`
	// Page means that the device may open the panel, and Opened that it did.
	Page   bool `json:"page,omitempty"`
	Opened bool `json:"opened,omitempty"`
	// Number is what a browser on it shows that waits to be confirmed.
	Number string `json:"number,omitempty"`
}

const (
	lineJob  = "line"
	linePoll = 10 * time.Second
	// lineWait is how long the router may take to answer.
	lineWait = 25 * time.Second
	// lineFresh is how long a phone counts as connected after it proved that it
	// has its keys. It does so every two minutes while it sends anything.
	lineFresh = 3 * time.Minute
)

var (
	errLineLocked = errors.New("unlock this PC first")
	errLineEnded  = errors.New("the time of this device is up. Let it in again first")
	errLineHome   = errors.New("this PC is not connected to a home network")
	errLineNoWay  = errors.New("your internet connection does not let anyone reach this PC from outside. Use Tailscale instead, which works everywhere")
	errLineFailed = errors.New("the way for this phone could not be opened. Restart this PC, then try again")
)

// watchLine keeps the line as the devices and the home network want it.
func (s *Server) watchLine(ctx context.Context, logger *log.Logger) {
	if s.Line == nil {
		return
	}
	defer s.Line.Runner.Set(nil)
	tick := time.NewTicker(linePoll)
	defer tick.Stop()
	for last := ""; ; {
		problem := ""
		if err := s.setLine(); err != nil {
			problem = err.Error()
		} else if now := s.Line.Runner.Status(); now != nil {
			problem = now.Error
			if problem == "" && now.Outside.IsValid() && !now.Open {
				problem = fmt.Sprintf("the router did not confirm that UDP port %d is open", now.Outside.Port())
			}
		}
		if problem != "" && problem != last {
			logger.Printf("the way for phones without Tailscale: %s", problem)
		}
		last = problem
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// setLine opens the line for the devices that may use it now, or closes it.
func (s *Server) setLine() error {
	if s.Line == nil {
		return nil
	}
	s.lineMu.Lock()
	defer s.lineMu.Unlock()
	c, err := s.lineConfig(s.state(), time.Now())
	return errors.Join(err, s.Line.Runner.Set(c))
}

// lineConfig is nil if nobody may use the line.
func (s *Server) lineConfig(st state.State, now time.Time) (*line.Config, error) {
	if st.Line == nil || st.Locked != nil {
		return nil, nil
	}
	var peers []line.Peer
	var pages []netip.Addr
	for _, d := range st.Devices {
		if d.Line == nil || d.Ended(now) {
			continue
		}
		shared, err := secret.Unprotect(d.Line.SharedKey)
		if err != nil {
			return nil, err
		}
		peers = append(peers, line.Peer{PublicKey: d.Line.PublicKey, PresharedKey: string(shared), Address: d.Line.Address})
		if d.OpensPage() {
			pages = append(pages, d.Line.Address)
		}
	}
	if len(peers) == 0 {
		return nil, nil
	}
	private, err := secret.Unprotect(st.Line.PrivateKey)
	if err != nil {
		return nil, err
	}
	home := s.home()
	if !home.Address.IsValid() {
		return nil, errLineHome
	}
	c := &line.Config{PrivateKey: string(private), Port: st.Line.Port, V4: home.Address, V6: home.V6, Address: line.Address, Engine: home.Address, Peers: peers, Page: s.Line.Page, Pages: pages}
	c.TCP, c.UDP = line.EnginePorts(s.Line.EnginePort())
	return c, nil
}

// lineStatus is what the panel shows about the line.
func (s *Server) lineStatus() map[string]any {
	job := s.Software.job(lineJob)
	v := map[string]any{"working": job.Working, "error": job.Error}
	if now := s.Line.Runner.Status(); now != nil && now.Outside.IsValid() {
		v["way"] = map[string]any{"open": now.Open, "v6": now.Outside.Addr().Is6(), "port": now.Outside.Port()}
	}
	return v
}

// deviceLine is what the panel shows about a device's key.
func (s *Server) deviceLine(d state.Device) *DeviceLine {
	if s.Line == nil || d.Line == nil {
		return nil
	}
	view := &DeviceLine{Page: d.OpensPage(), Opened: d.OpensPage() && len(d.Line.Browsers) > 0}
	if ask, ok := s.pageAsks.get(d.ID); ok && view.Page {
		view.Number = ask.number
	}
	if now := s.Line.Runner.Status(); now != nil {
		view.Changed = now.Outside.IsValid() && now.Outside != d.Line.Outside
		if seen, ok := now.Seen[d.Line.PublicKey]; ok {
			view.Seen = &seen
		}
	}
	return view
}

// noteLine marks the streams of the phones that come in over the line, which
// Tailscale knows nothing about.
func (s *Server) noteLine(now time.Time) {
	for _, d := range s.state().Devices {
		if l := s.deviceLine(d); l != nil && l.Seen != nil && now.Sub(*l.Seen) < lineFresh {
			s.Sessions.setRoute(d.ID, tailnet.Route{})
		}
	}
}

// postLineAllow lets the line through Windows' firewall. Windows asks the owner
// unless that was done before.
func (s *Server) postLineAllow(r *http.Request) (any, error) {
	return s.Software.run(r, lineJob, s.Software.AllowLine)
}

// postLine gives a device a new key and returns the code with it, which nobody
// can see again: the PC only keeps what it needs to recognize the device.
func (s *Server) postLine(r *http.Request) (any, error) {
	id := r.PathValue("id")
	private, public := line.NewKey()
	phone := line.Peer{PublicKey: public, PresharedKey: line.NewSharedKey()}
	shared, err := secret.Protect([]byte(phone.PresharedKey))
	if err != nil {
		return nil, err
	}
	var pc string
	err = s.editDevice(id, func(st *state.State, d *state.Device) error {
		if st.Locked != nil {
			return errLineLocked
		}
		if d.Ended(time.Now()) {
			return errLineEnded
		}
		if pc, err = lineHost(st); err != nil {
			return err
		}
		phone.Address = freeAddress(st.Devices, id)
		key := &state.LineKey{PublicKey: public, SharedKey: shared, Address: phone.Address}
		if d.Line != nil {
			// A browser that was confirmed still has its cookie.
			key.Page, key.Browsers = d.Line.Page, d.Line.Browsers
		}
		d.Line = key
		return nil
	})
	if err != nil {
		return nil, fail(http.StatusConflict, err)
	}
	code, err := s.openLine(r.Context(), id, private, phone, pc)
	if err != nil {
		// A key that nobody has must not keep the line open.
		s.dropLine(id)
		return nil, fail(http.StatusConflict, err)
	}
	return code, nil
}

func (s *Server) openLine(ctx context.Context, id, private string, phone line.Peer, pc string) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, lineWait)
	defer cancel()
	if err := s.setLine(); errors.Is(err, errLineHome) {
		return nil, err
	} else if err != nil {
		return nil, errLineFailed
	}
	now, err := s.Line.Runner.Wait(ctx)
	switch {
	case now.Error == line.NoWay:
		return nil, errLineNoWay
	case err != nil || now.Error != "" || !now.Outside.IsValid():
		return nil, errLineFailed
	}
	rows, err := s.Line.Runner.Draw(ctx, line.Code(private, phone, pc, now.Outside))
	if err != nil {
		return nil, errLineFailed
	}
	err = s.editDevice(id, func(_ *state.State, d *state.Device) error {
		if d.Line == nil || d.Line.PublicKey != phone.PublicKey {
			return errLineFailed // it was taken back meanwhile
		}
		d.Line.Outside = now.Outside
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"qr": rows, "address": line.Address.String()}, nil
}

// postLineRemove takes a device's key back.
func (s *Server) postLineRemove(r *http.Request) (any, error) {
	return done, fail(http.StatusNotFound, s.dropLine(r.PathValue("id")))
}

func (s *Server) dropLine(id string) error {
	err := s.editDevice(id, func(_ *state.State, d *state.Device) error { d.Line = nil; return nil })
	s.setLine()
	return err
}

// lineHost returns the PC's public key, which it makes the first time.
func lineHost(st *state.State) (string, error) {
	if st.Line != nil {
		if private, err := secret.Unprotect(st.Line.PrivateKey); err == nil {
			return line.PublicKey(string(private))
		}
	}
	private, public := line.NewKey()
	protected, err := secret.Protect([]byte(private))
	if err != nil {
		return "", err
	}
	// Below the ports that Windows gives to programs, and away from the well-known
	// ones that strangers try first.
	st.Line = &state.Line{Port: uint16(20000 + rand.IntN(25000)), PrivateKey: protected}
	return public, nil
}

// freeAddress is one in the line that no other device has.
func freeAddress(devices []state.Device, id string) netip.Addr {
	a := line.Address.Next()
	for slices.ContainsFunc(devices, func(d state.Device) bool { return d.ID != id && d.Line != nil && d.Line.Address == a }) {
		a = a.Next()
	}
	return a
}
