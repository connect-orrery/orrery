package server

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// Session is one time a device streamed.
type Session struct {
	Client string     `json:"client"`
	Name   string     `json:"name"`
	Start  time.Time  `json:"start"`
	End    *time.Time `json:"end,omitempty"` // missing while it lasts
	App    string     `json:"app,omitempty"`
	Width  int        `json:"width,omitempty"`
	Height int        `json:"height,omitempty"`
	FPS    int        `json:"fps,omitempty"`
	// Route is set if the stream went over the tailnet or the line.
	Route *tailnet.Route `json:"route,omitempty"`
	// Detour is what kept the device from a direct connection, if it stayed
	// without one.
	Detour string `json:"detour,omitempty"`
}

// Sessions is the history of sessions, kept in a file.
type Sessions struct {
	mu   sync.Mutex
	path string
	list []Session // oldest first
}

const (
	keepSessions   = 200
	recentSessions = 20
)

// OpenSessions reads the history at path. One that cannot be read starts
// empty: it is only a record.
func OpenSessions(path string) *Sessions {
	s := &Sessions{path: path}
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &s.list)
	}
	return s
}

// Record adds what an engine event says.
func (s *Sessions) Record(e Event) error {
	first := func(names ...string) string {
		for _, n := range names {
			if v := e.Env[n]; v != "" {
				return v
			}
		}
		return ""
	}
	client := first("APOLLO_CLIENT_UUID", "SUNSHINE_CLIENT_UUID")
	s.mu.Lock()
	defer s.mu.Unlock()
	// A start also ends what was open before: a device has one session, and
	// the engine may have stopped without saying so.
	s.end(client, e.Time)
	if e.Type == "session.start" {
		number := func(name string) int {
			f, _ := strconv.ParseFloat(e.Env[name], 64)
			return int(f + 0.5)
		}
		s.list = append(s.list, Session{
			Client: client, Name: first("APOLLO_CLIENT_NAME", "SUNSHINE_CLIENT_NAME"), Start: e.Time,
			App:   first("APOLLO_APP_NAME", "SUNSHINE_APP_NAME"),
			Width: number("SUNSHINE_CLIENT_WIDTH"), Height: number("SUNSHINE_CLIENT_HEIGHT"), FPS: number("SUNSHINE_CLIENT_FPS"),
		})
		if extra := len(s.list) - keepSessions; extra > 0 {
			s.list = slices.Delete(s.list, 0, extra)
		}
	}
	return s.save()
}

// end closes client's open session. An end that names no client closes all.
// The caller holds mu.
func (s *Sessions) end(client string, at time.Time) bool {
	changed := false
	for i := range s.list {
		if s.list[i].End == nil && (client == "" || s.list[i].Client == client) {
			s.list[i].End = &at
			changed = true
		}
	}
	return changed
}

// resumeTime is how soon a device has to come back for its session to go on.
const resumeTime = time.Minute

// follow brings the sessions up to date with what the engine streams now. The
// engine reports only the first start and the last end of an app, not when a
// device leaves in between or comes back. clientOf finds a device by its name.
func (s *Sessions) follow(active []engine.Stream, clientOf func(name string) string, now time.Time) {
	const starting = 30 * time.Second // the start event comes before the stream
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	its := func(x *Session, a engine.Stream) bool { return x.Name == a.Device || x.Client == clientOf(a.Device) }
	for i := range s.list {
		x := &s.list[i]
		if x.End == nil && now.Sub(x.Start) >= starting && !slices.ContainsFunc(active, func(a engine.Stream) bool { return its(x, a) }) {
			x.End, changed = &now, true
		}
	}
	for _, a := range active {
		last := -1
		for i := range s.list {
			if its(&s.list[i], a) {
				last = i
			}
		}
		client := clientOf(a.Device)
		switch {
		case last >= 0 && s.list[last].End == nil:
		case last >= 0 && now.Sub(*s.list[last].End) < resumeTime:
			s.list[last].End, changed = nil, true
		case client != "":
			s.list = append(s.list, Session{Client: client, Name: a.Device, Start: now, Width: a.Width, Height: a.Height, FPS: a.FPS})
			changed = true
		}
	}
	if changed {
		s.save()
	}
}

// leave ends a client's open session.
func (s *Sessions) leave(client string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.end(client, now) {
		s.save()
	}
}

// stop ends every open session, because the engine itself is gone.
func (s *Sessions) stop(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.end("", now) {
		s.save()
	}
}

// streaming reports whether any session is open.
func (s *Sessions) streaming() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.list, func(x Session) bool { return x.End == nil })
}

// of returns a client's open session and its last finished one.
func (s *Sessions) of(client string) (active, last *Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.list) - 1; i >= 0; i-- {
		x := s.list[i]
		if x.Client != client {
			continue
		}
		if x.End == nil && active == nil {
			active = &x
		} else if x.End != nil {
			return active, &x
		}
	}
	return active, nil
}

const (
	// routeTime is how long after its start a session's route is looked for. A
	// picture that does not change sends too little to tell.
	routeTime = 2 * time.Minute
	// settleTime is how long a device has to find the direct way. Every connection
	// may start with a detour.
	settleTime = time.Minute
)

// What keeps a device from a direct connection.
const (
	detourHome  = "home"  // this PC's network has no IPv6
	detourThere = "there" // the network that the device is on
)

// noteRoute finds the route of the session that runs now, until it is known. A
// detour only counts once the device had time to find the direct way. v6 says
// whether this PC's network has IPv6.
func (s *Sessions) noteRoute(now time.Time, v6 bool, find func() (tailnet.Route, bool)) {
	// open returns the session to look at, and whether it is the only one. Nobody
	// can tell which of several streams is on a detour.
	open := func() (found *Session, alone bool) {
		var last *Session
		count := 0
		for i := range s.list {
			x := &s.list[i]
			if x.End != nil {
				continue
			}
			last = x
			count++
			if found == nil && x.Route == nil && now.Sub(x.Start) < routeTime {
				found = x
			}
		}
		if found == nil && count == 1 && last.Route != nil && last.Route.Relay && last.Detour == "" {
			found = last
		}
		return found, count == 1
	}
	s.mu.Lock()
	x, _ := open()
	s.mu.Unlock()
	if x == nil {
		return
	}
	route, ok := find() // takes seconds
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	x, alone := open()
	if x == nil {
		return
	}
	x.Route = &route
	if route.Relay && alone && now.Sub(x.Start) >= settleTime {
		if x.Detour = detourThere; !v6 {
			x.Detour = detourHome
		}
	}
	s.save()
}

// detour returns what kept a client from a direct connection when it last streamed
// from away, or "" if nothing did, and whether it had IPv6 itself,
// which is nil if nobody knows.
func (s *Sessions) detour(client string) (why string, v6 *bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range slices.Backward(s.list) {
		if x.Client != client || x.Route == nil || x.Route.Near || x.Route.Relay && x.Detour == "" {
			continue // it says nothing about the way from outside
		}
		return x.Detour, x.Route.V6
	}
	return "", nil
}

// setRoute sets the route of a client's open session, unless it is known.
func (s *Sessions) setRoute(client string, route tailnet.Route) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.list {
		if x := &s.list[i]; x.Client == client && x.End == nil && x.Route == nil {
			x.Route = &route
			s.save()
		}
	}
}

// during reports whether x lasted at a time.
func (x *Session) during(at time.Time) bool {
	const slack = 30 * time.Second // the engine starts counting a little later
	return !at.Before(x.Start.Add(-slack)) && (x.End == nil || !at.After(x.End.Add(slack)))
}

// routeAt returns the route client had at a time, if it is known.
func (s *Sessions) routeAt(client string, at time.Time) *tailnet.Route {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.list) - 1; i >= 0; i-- {
		if x := s.list[i]; x.Client == client && x.during(at) {
			return x.Route
		}
	}
	return nil
}

// clientAt returns the client that streamed under a name at a time, or "" if
// that is not known. A device can take over the name another one had before.
func (s *Sessions) clientAt(name string, at time.Time) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.list) - 1; i >= 0; i-- {
		if x := s.list[i]; x.Name == name && x.during(at) {
			return x.Client
		}
	}
	return ""
}

// names returns every name a client had while it streamed.
func (s *Sessions) names(client string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var names []string
	for _, x := range s.list {
		if x.Client == client && x.Name != "" && !slices.Contains(names, x.Name) {
			names = append(names, x.Name)
		}
	}
	return names
}

// recent returns the latest n sessions, newest first.
func (s *Sessions) recent(n int) []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.list[max(0, len(s.list)-n):])
	slices.Reverse(out)
	return append([]Session{}, out...)
}

// save writes the history. The caller holds mu.
func (s *Sessions) save() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(s.list)
	if err != nil {
		return err
	}
	return state.WriteFile(s.path, data)
}
