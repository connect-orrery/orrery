package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
)

const (
	// guestPoll is how late a guest's access may end.
	guestPoll = 10 * time.Second
	maxGuest  = 366 * 24 * time.Hour
)

var errUntil = errors.New("choose a time in the future, at most a year away")

// watchGuests ends the access of devices whose time is up.
func (s *Server) watchGuests(ctx context.Context, logger *log.Logger) {
	tick := time.NewTicker(guestPoll)
	defer tick.Stop()
	for last := ""; ; {
		problem := ""
		if err := s.endGuests(ctx, time.Now()); err != nil {
			problem = err.Error()
		}
		if problem != "" && problem != last {
			logger.Printf("ending a guest's access: %s", problem)
		}
		last = problem
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// endGuests blocks and disconnects every device whose time is up. It also
// blocks one again that came back by other means.
func (s *Server) endGuests(ctx context.Context, now time.Time) error {
	if !slices.ContainsFunc(s.state().Devices, func(d state.Device) bool { return d.Ended(now) }) {
		return nil
	}
	admin, err := s.Admin()
	if err != nil {
		return err
	}
	return s.editState(func(st *state.State) error {
		clients, err := admin.Clients(ctx)
		if err != nil {
			return nil // the engine is down, so nobody is connected
		}
		var problems error
		for _, c := range clients {
			d := findDevice(st, c.UUID)
			if d == nil || !d.Ended(now) {
				continue
			}
			// Unlocking must not let it in again.
			st.Locked = slices.DeleteFunc(st.Locked, func(id string) bool { return id == c.UUID })
			if c.Enabled {
				if err := admin.SetEnabled(ctx, c.UUID, false); err != nil {
					problems = errors.Join(problems, err)
					continue
				}
			} else if active, _ := s.Sessions.of(c.UUID); active == nil {
				continue
			}
			// A blocked device keeps the stream it is in, until that is ended.
			problems = errors.Join(problems, admin.Disconnect(ctx, c.UUID))
		}
		return problems
	})
}

// postUntil sets when a device's access ends, or lets it stay without a time. It
// lets a blocked device in again.
func (s *Server) postUntil(r *http.Request, req struct {
	Until *time.Time `json:"until"`
}) (any, error) {
	now := time.Now()
	if req.Until != nil && (!req.Until.After(now) || req.Until.After(now.Add(maxGuest))) {
		return nil, fail(http.StatusBadRequest, errUntil)
	}
	return done, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		return s.editDevice(c.UUID, func(st *state.State, d *state.Device) error {
			d.Until = req.Until
			if d.Until != nil && d.Line != nil {
				d.Line.Page, d.Line.Browsers = false, nil
			}
			switch {
			case c.Enabled || slices.Contains(st.Locked, c.UUID):
				return nil
			case st.Locked != nil:
				st.Locked = append(st.Locked, c.UUID) // it comes back with the others
				return nil
			}
			return admin.SetEnabled(ctx, c.UUID, true)
		})
	})
}
