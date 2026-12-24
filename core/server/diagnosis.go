package server

import (
	"net/http"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
)

// StreamDiagnosis says what slows down a device's stream.
type StreamDiagnosis struct {
	doctor.Diagnosis
	// Session is the stream it is about, or nil if there is none.
	Session *Session `json:"session"`
}

// enoughSeconds is how long a finished stream has to be to learn something
// from it.
const enoughSeconds = 25

// pickStream returns the stream to look at for the device whose streams its
// tells apart: the one it is in, or the last one that was long enough.
func pickStream(active, finished []engine.Stream, its func(engine.Stream) bool) (s engine.Stream, live, ok bool) {
	if i := slices.IndexFunc(active, its); i >= 0 {
		return active[i], true, true
	}
	if i := slices.IndexFunc(finished, func(s engine.Stream) bool { return its(s) && s.Seconds >= enoughSeconds }); i >= 0 {
		return finished[i], false, true
	}
	if i := slices.IndexFunc(finished, its); i >= 0 {
		return finished[i], false, true
	}
	return engine.Stream{}, false, false
}

func startOf(s engine.Stream) time.Time { return time.UnixMilli(int64(1000 * s.Start)).UTC() }

func (s *Server) getDiagnosis(r *http.Request) (any, error) {
	ctx, id := r.Context(), r.PathValue("id")
	devices, err := s.loadDevices(ctx)
	if err != nil {
		return nil, fail(http.StatusServiceUnavailable, err)
	}
	i := slices.IndexFunc(devices, func(d Device) bool { return d.ID == id })
	if i < 0 {
		return nil, fail(http.StatusNotFound, errNoDevice)
	}
	admin, err := s.Admin()
	if err != nil {
		return nil, fail(http.StatusServiceUnavailable, err)
	}
	active, err := admin.ActiveStreams(ctx)
	if err != nil {
		return nil, fail(http.StatusBadGateway, err)
	}
	finished, err := admin.FinishedStreams(ctx)
	if err != nil {
		return nil, fail(http.StatusBadGateway, err)
	}
	out := StreamDiagnosis{Diagnosis: doctor.Diagnosis{Checks: []doctor.Check{}}}
	// The engine knows a stream only by the name the device had then.
	names := append(s.Sessions.names(id), devices[i].Name)
	stream, live, ok := pickStream(active, finished, func(x engine.Stream) bool {
		at := startOf(x)
		if x.Start == 0 { // the engine leaves it out while a stream runs
			at = time.Now()
		}
		if client := s.Sessions.clientAt(x.Device, at); client != "" {
			return client == id
		}
		return slices.Contains(names, x.Device)
	})
	if ok {
		in := doctor.StreamInput{Type: devices[i].Type, NoV6: s.Networks != nil && !s.home().V6.IsValid()}
		if in.Stream, err = admin.Stream(ctx, stream.UUID); err != nil {
			return nil, fail(http.StatusBadGateway, err)
		}
		in.Link, _, _ = admin.Link(ctx)
		start := startOf(in.Stream)
		if limit := devices[i].Limit; limit != nil && setAt(limit).After(start) {
			in.Fit = limit.Fit
		}
		in.Route = s.Sessions.routeAt(id, start)
		if live && s.Route != nil {
			if route, ok := s.Route(ctx); ok {
				in.Route = &route
			}
		}
		out.Diagnosis = doctor.Diagnose(in)
		out.Session = &Session{Client: id, Name: devices[i].Name, Start: start, Width: in.Stream.Width, Height: in.Stream.Height, FPS: in.Stream.FPS, Route: in.Route}
		if !live {
			end := start.Add(time.Duration(in.Stream.Seconds * float64(time.Second)))
			out.Session.End = &end
		}
	}
	return out, nil
}
