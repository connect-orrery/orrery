package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/input"
	"github.com/connect-orrery/orrery/core/state"
)

// Control lets the owner's phone be this PC's mouse and keyboard. Only this PC
// can turn it on, one device at a time uses it, and the PC shows when one does.
type Control struct {
	Input interface {
		Do(input.Event) error
		// Release lets go of what is still held down.
		Release()
	}
	// Ready reports why this PC cannot be controlled now, if so.
	Ready func() error
	// Show shows on this PC's screen that the device called who controls it,
	// with a way to stop that, until hide is called. Nothing is controlled
	// without it.
	Show   func(who string, stop func()) (hide func(), err error)
	Logger *log.Logger

	// turn is held by the connection that is in use.
	turn    sync.Mutex
	mu      sync.Mutex // guards current
	current *socket
}

// Why a connection ended, as WebSocket close codes.
const (
	closeOff      = 4000
	closeReplaced = 4001
)

const (
	// controlSilence is how long a phone may say nothing. Its page speaks up
	// every few seconds, so a longer silence means it is gone.
	controlSilence = 15 * time.Second
	// controlCheck is how often a connection has to prove itself again.
	controlCheck = 10 * time.Second
)

// replace makes next the connection in use, and ends the one before it.
func (c *Control) replace(next *socket, why uint16) {
	c.mu.Lock()
	last := c.current
	c.current = next
	c.mu.Unlock()
	if last != nil {
		last.close(why)
	}
}

// stop ends the connection in use, if there is one.
func (c *Control) stop() {
	if c != nil {
		c.replace(nil, closeOff)
	}
}

// mayControl reports whether the owner lets a phone control this PC now.
func (s *Server) mayControl() bool {
	st := s.state()
	return s.Control != nil && st.PhoneControl && st.Usage != state.UsageHome && st.Locked == nil
}

// setControl saves whether a phone may control this PC. Turning it off also
// ends the connection in use, even if that cannot be saved.
func (s *Server) setControl(on bool) error {
	if on {
		if err := s.Control.Ready(); err != nil {
			return err
		}
	}
	err := s.editState(func(st *state.State) error {
		st.PhoneControl = on
		return nil
	})
	if !on {
		s.Control.stop()
	}
	return err
}

func (s *Server) postControl(w http.ResponseWriter, r *http.Request) {
	var req struct {
		On bool `json:"on"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.setControl(req.On); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// getControl carries a phone's mouse and keyboard to this PC until either side
// ends it.
func (s *Server) getControl(w http.ResponseWriter, r *http.Request) {
	c := s.Control
	if !s.mayControl() {
		writeError(w, http.StatusForbidden, errors.New("controlling this PC from a phone is off"))
		return
	}
	if err := c.Ready(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	id, err := s.Whois(r.Context(), r.RemoteAddr)
	if err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}
	who, _, _ := strings.Cut(id.NodeName, ".")
	sock, err := openSocket(w, r)
	if err != nil {
		return
	}
	c.replace(sock, closeReplaced)
	c.turn.Lock()
	defer c.turn.Unlock()
	defer func() {
		c.mu.Lock()
		if c.current == sock {
			c.current = nil
		}
		c.mu.Unlock()
		sock.close(closeOff)
		go sock.finish()
	}()

	hide, err := c.Show(who, func() {
		if err := s.setControl(false); err != nil {
			c.Logger.Printf("turning off control from a phone: %v", err)
		}
	})
	if err != nil {
		c.Logger.Printf("%s may not control this PC, because the PC cannot show it: %v", who, err)
		return
	}
	defer hide()
	// It may have been turned off since the first look.
	if !s.mayControl() {
		return
	}
	c.Logger.Printf("%s controls this PC", who)
	defer c.Logger.Printf("%s no longer controls this PC", who)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.checkControl(ctx, sock, r.RemoteAddr)

	defer c.Input.Release()
	blocked := false
	for {
		data, err := sock.read(controlSilence)
		if err != nil {
			return
		}
		var e input.Event
		if err := json.Unmarshal(data, &e); err != nil {
			return
		}
		if e == (input.Event{}) {
			continue
		}
		now := errors.Is(c.Input.Do(e), input.ErrBlocked)
		// The page only needs to know when this changes. The mouse still moves
		// over a window that takes nothing else.
		moved := e.Move != [2]float64{} || e.Scroll != [2]float64{}
		if now != blocked && (now || !moved) {
			blocked = now
			answer, _ := json.Marshal(map[string]bool{"blocked": blocked})
			if sock.write(opText, answer) != nil {
				return
			}
		}
	}
}

// checkControl ends sock once the device at addr is no longer one of the
// owner's, or the owner no longer lets it control this PC.
func (s *Server) checkControl(ctx context.Context, sock *socket, addr string) {
	tick := time.NewTicker(controlCheck)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if !s.mayControl() || !s.isOwner(ctx, addr) {
			sock.close(closeOff)
			return
		}
	}
}
