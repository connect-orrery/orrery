package server

import (
	"context"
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
//
// A network that only loses a packet now and then makes the picture stutter. More
// repair data then helps, and less of the bitrate is left for the picture.
const (
	// A device asks for this many whole pictures when a stream starts.
	startRestarts = 2
	// tooMany is how many more within a few seconds mean that the picture stands
	// still. One or two can also be a short disturbance.
	tooMany = 3
	// A device gets the first share of repair data, and the second one if that is
	// not enough.
	someRepair, moreRepair = 50, 100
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

// loss is how many pictures a stream had lost parts of at a time.
type loss struct {
	uptime  float64
	repairs int64
}

// lookForLoss reports whether a stream lost parts of a picture every second
// since the look before, which can be seen as stutter. What the engine tells
// about a stream grows with it, so every look waits twice as long as the last.
func lookForLoss(ctx context.Context, admin *engine.Admin, a engine.Stream, before loss) (now loss, lossy bool) {
	if a.Uptime < 2*max(before.uptime, lookSeconds) {
		return before, false
	}
	full, err := admin.Stream(ctx, a.UUID)
	if err != nil || len(full.Samples) == 0 {
		return before, false
	}
	now = loss{a.Uptime, full.Samples[len(full.Samples)-1].Repairs}
	return now, float64(now.repairs-before.repairs) >= now.uptime-before.uptime
}

// setAt is when a device got its limit. It counts for the streams after that.
func setAt(l *state.Limit) time.Time { return l.Until.Add(-limitTime) }

// fitStreams limits the devices whose network does not suit their stream, and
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
	looks, losses := map[string]engine.Stream{}, map[string]loss{}
	for _, a := range active {
		losses[a.UUID] = s.losses[a.UUID]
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
		fit := engine.Fit{Kbps: kbps}
		if kbps == 0 {
			var lossy bool
			if losses[a.UUID], lossy = lookForLoss(ctx, admin, a, losses[a.UUID]); lossy {
				fit.Repair = someRepair
			}
		}
		var had engine.Fit
		counts := false // for this stream, which began after it was set
		if d.Limit != nil {
			had = d.Limit.Fit
			counts = now.Add(-time.Duration(a.Uptime * float64(time.Second))).After(setAt(d.Limit))
		}
		switch {
		case fit != (engine.Fit{}):
			if fit.Repair > 0 && had.Repair > 0 && counts {
				fit.Repair = moreRepair
			}
			fit.Repair = max(fit.Repair, had.Repair)
			if had.Kbps > 0 && (fit.Kbps == 0 || had.Kbps < fit.Kbps) { // the engine may have lost it
				fit.Kbps = had.Kbps
			}
			next[d.ID] = &state.Limit{Fit: fit, Away: away}
		case d.Limit == nil:
		case counts && known && away != d.Limit.Away: // another network
			next[d.ID] = nil
		case had.Kbps > 0 && a.Asked > had.Kbps && fine: // it does not count yet, and needs not to
			next[d.ID] = nil
			if had.Repair > 0 {
				next[d.ID] = &state.Limit{Fit: engine.Fit{Repair: had.Repair}, Away: d.Limit.Away}
			}
		}
	}
	s.looks, s.losses = looks, losses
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
		var before, fit engine.Fit
		if d.Limit != nil {
			before = d.Limit.Fit
		}
		if limit != nil {
			fit = limit.Fit
		}
		fit, err := admin.SetFit(ctx, id, before, fit)
		if err != nil {
			return err
		}
		switch {
		case fit == before && (d.Limit == nil || limit.Away == d.Limit.Away):
			return errUnchanged
		case fit == before: // where the device is shows only after a while
			d.Limit.Away = limit.Away
			return nil
		case fit == (engine.Fit{}):
			d.Limit = nil
			return nil
		}
		d.Limit = &state.Limit{Fit: fit, Away: limit.Away, Until: now.Add(limitTime)}
		return nil
	})
}

// postLift lifts a device's limit.
func (s *Server) postLift(r *http.Request) (any, error) {
	return done, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		return s.setLimit(ctx, admin, c.UUID, nil, time.Now().UTC())
	})
}
