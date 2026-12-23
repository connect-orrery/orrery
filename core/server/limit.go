package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
)

// A network that cannot carry a stream drops a part of every picture. The device
// then shows none at all and asks for a whole new one, again and again, which
// makes it worse. Moonlight cannot send less by itself, so Orrery sees to it that
// the device gets less from its next connection on.
const (
	// A device asks for this many whole pictures when a stream starts.
	startRestarts = 2
	// tooMany is how many more within a few seconds mean that the picture stands
	// still. One or two can also be a short disturbance.
	tooMany = 3
	// lookSeconds is how long a stream is watched before its network counts as
	// good enough for it.
	lookSeconds = 8
	// leastKbps is the least a picture that moves can do with.
	leastKbps = 2000

	// limitTime is how long a limit lasts. Tomorrow the network may be a better
	// one.
	limitTime = 24 * time.Hour
)

// fits compares two looks at a stream. It returns the most kbit/s to send from
// the next connection on if the network cannot carry the stream, and otherwise 0
// and whether it has shown that it can.
func fits(before, now engine.Stream) (kbps int, fine bool) {
	seconds := now.Uptime - before.Uptime
	restarts := now.Restarts - before.Restarts
	if restarts < tooMany {
		return 0, restarts <= 0 && seconds >= lookSeconds && now.Sent >= 0.7*float64(now.Asked)
	}
	// How often the device asks says nothing about how much too narrow the
	// network is, so this halves until it fits.
	if kbps = max(now.Asked/2, leastKbps); kbps >= now.Asked {
		return 0, false
	}
	return kbps, false
}

// fitStreams limits the devices whose network cannot carry their stream, and
// lifts the limits that are no longer needed.
func (s *Server) fitStreams(ctx context.Context, admin *engine.Admin, active []engine.Stream, clients []engine.Client, now time.Time) error {
	st := s.state()
	if len(active) > 0 && len(clients) > 0 {
		var err error
		if st, err = s.matchDevices(clients); err != nil {
			return err
		}
	}
	next := map[string]*state.Limit{}
	for _, d := range st.Devices {
		if d.Limit != nil && !now.Before(d.Limit.Until) {
			next[d.ID] = nil
		}
	}
	looks := map[string]engine.Stream{}
	for _, a := range active {
		before, ok := s.looks[a.UUID]
		if !ok {
			before = engine.Stream{Restarts: startRestarts}
		}
		kbps, fine := fits(before, a)
		if kbps > 0 || a.Uptime-before.Uptime >= lookSeconds {
			before = a
		}
		looks[a.UUID] = before

		i := slices.IndexFunc(clients, func(c engine.Client) bool { return c.Name == a.Device })
		if i < 0 {
			continue
		}
		if _, ok := clients[i].Screen(); !ok {
			continue // an engine without settings for each device
		}
		d := findDevice(&st, clients[i].UUID)
		x, _ := s.Sessions.of(d.ID)
		if x == nil {
			continue
		}
		away := x.Route != nil && !x.Route.Near
		// Whether a stream goes over the tailnet shows only after a while.
		known := x.Route != nil || now.Sub(x.Start) >= routeTime
		switch {
		case kbps > 0:
			if d.Limit != nil { // the engine may have lost it
				kbps = min(kbps, d.Limit.Kbps)
			}
			next[d.ID] = &state.Limit{Kbps: kbps, Away: away}
		case d.Limit == nil:
		case a.Asked > d.Limit.Kbps && fine: // it does not count yet, and needs not to
			next[d.ID] = nil
		case a.Asked <= d.Limit.Kbps && known && away != d.Limit.Away: // another network
			next[d.ID] = nil
		}
	}
	s.looks = looks
	for id, limit := range next {
		if err := s.setLimit(ctx, admin, id, limit, now); err != nil {
			return err
		}
	}
	return nil
}

// setLimit gives a device a limit from its next connection on, or lifts it.
func (s *Server) setLimit(ctx context.Context, admin *engine.Admin, id string, limit *state.Limit, now time.Time) error {
	return s.editState(func(st *state.State) error {
		d := findDevice(st, id)
		if d == nil || d.Limit == nil && limit == nil {
			return errUnchanged
		}
		var before, kbps int
		if d.Limit != nil {
			before = d.Limit.Kbps
		}
		if limit != nil {
			kbps, limit.Until = limit.Kbps, now.Add(limitTime)
		}
		err := admin.SetLimit(ctx, id, before, kbps)
		if errors.Is(err, engine.ErrOwnLimit) {
			if before == 0 {
				return errUnchanged
			}
			limit, err = nil, nil
		}
		d.Limit = limit
		return err
	})
}

// postLift lifts a device's limit.
func (s *Server) postLift(r *http.Request) (any, error) {
	return done, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		return s.setLimit(ctx, admin, c.UUID, nil, time.Now().UTC())
	})
}
