package server

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// When a device disconnects, the engine keeps what it streamed open, and with
// it the virtual display, so that the device can come back. That display is
// often the main one, which leaves the owner at the PC without a taskbar.
const (
	pausedPoll = 10 * time.Second
	// streamPoll is the same while a device streams or may come back, so that
	// even a short stream is seen and its wait starts anew.
	streamPoll = 5 * time.Second
	// tryPoll is the same just after a stream got more data than before.
	tryPoll = time.Second
	// pausedGrace is how long a device whose connection dropped has to come
	// back to the desktop while somebody uses the PC. It has resumeTime if
	// nobody does: ending the desktop just as a device comes back cuts it off.
	pausedGrace = 20 * time.Second
)

// paused follows what the engine holds open for a device that left.
type paused struct {
	mu    sync.Mutex
	app   string
	since time.Time
}

// see takes what the engine runs now and when the mouse or keyboard was last
// used, and reports whether to end it: the desktop loses nothing, while any
// other app may have unsaved work and is the owner's to end.
func (p *paused) see(r engine.Running, used, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !r.Paused {
		p.app = ""
		return false
	}
	if p.app != r.App {
		p.app, p.since = r.App, now
	}
	grace := resumeTime
	if used.After(p.since) {
		grace = pausedGrace
	}
	if r.App != engine.DesktopApp || now.Sub(p.since) < grace {
		return false
	}
	// A device that connects next looks paused, too, until its picture starts.
	p.app = ""
	return true
}

// open reports whether the engine held anything open at the last look.
func (p *paused) open() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.app != ""
}

// waiting returns the app the owner may want to end, if any.
func (p *paused) waiting() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.app == engine.DesktopApp {
		return ""
	}
	return p.app
}

// watchPaused gives the PC its screens back after a device has left, and notes
// how a device that streams is connected and whether its network keeps up.
func (s *Server) watchPaused(ctx context.Context, logger *log.Logger) {
	for {
		wait := pausedPoll
		switch {
		case s.trying:
			wait = tryPoll
		case s.Sessions.streaming(), s.paused.open():
			wait = streamPoll
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		admin, err := s.Admin()
		if err == nil {
			err = s.followStreams(ctx, admin)
		}
		if err != nil {
			s.noticeStop(ctx)
			continue
		}
		running, err := admin.Running(ctx)
		if err != nil {
			continue
		}
		if !s.paused.see(running, lastInput(), time.Now()) {
			continue
		}
		if err := admin.CloseApp(ctx); err != nil {
			logger.Printf("ending the paused desktop: %v", err)
		}
	}
}

// noticeStop ends the open sessions if the engine does not run. It can no longer
// say that they ended, and an open one holds up the updates that may repair it.
func (s *Server) noticeStop(ctx context.Context) {
	if s.Sessions.streaming() && s.Gather(ctx).EngineErr != nil {
		s.Sessions.stop(time.Now().UTC())
	}
}

// followStreams brings the session history up to date.
func (s *Server) followStreams(ctx context.Context, admin *engine.Admin) error {
	active, err := admin.ActiveStreams(ctx)
	if err != nil {
		return err
	}
	var clients []engine.Client
	if len(active) > 0 {
		if clients, err = admin.Clients(ctx); err != nil {
			return err
		}
	}
	s.Sessions.follow(active, func(name string) string {
		for _, c := range clients {
			if c.Name == name {
				return c.UUID
			}
		}
		return ""
	}, time.Now().UTC())
	if len(active) > 0 {
		s.noteLine(time.Now())
	}
	if len(active) > 0 && s.Route != nil {
		s.Sessions.noteRoute(time.Now(), s.home().V6.IsValid(), func() (tailnet.Route, bool) { return s.Route(ctx) })
	}
	s.fitStreams(ctx, admin, active, clients, time.Now().UTC()) // the next look tries again if this fails
	return nil
}

// postEnd ends what a device that left has paused.
func (s *Server) postEnd(r *http.Request) (any, error) {
	admin, err := s.Admin()
	if err == nil {
		err = admin.CloseApp(r.Context())
	}
	if err == nil {
		s.paused.see(engine.Running{}, time.Time{}, time.Now())
	}
	return done, fail(http.StatusServiceUnavailable, err)
}
