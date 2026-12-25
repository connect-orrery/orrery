// Package server is Orrery's background service. It serves the API to this
// machine over a per-user local socket and to the host's owners over the
// tailnet.
package server

import (
	"cmp"
	"context"
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/update"
)

// Server holds the API's dependencies.
type Server struct {
	Gather func(context.Context) doctor.Input
	// Examine runs every check on this host.
	Examine func(context.Context) (doctor.Input, []doctor.Check)
	Admin   func() (*engine.Admin, error)
	Whois   func(ctx context.Context, remoteAddr string) (tailnet.Identity, error)
	Owners  func() []string
	// Route finds how the running stream reaches a device on the tailnet.
	Route func(context.Context) (tailnet.Route, bool)
	// StatePath locates the state file that records locked clients.
	StatePath func() (string, error)
	// RestartEngine starts the engine, or starts it again if it runs. It needs
	// the owner at this PC.
	RestartEngine func(context.Context) error
	// Remote reports on the tailnet panel; UsageChanged makes it catch up
	// after the owner changes where they stream.
	Remote       func() RemoteStatus
	UsageChanged func()

	// Addons runs add-ons. It is nil on a host without them.
	Addons *Addons
	// Autostart is nil where Orrery has no desktop app to start.
	Autostart Autostart
	Version   string
	// Updates is nil in a build that cannot update itself.
	Updates *Updates
	// Software updates the engine and Tailscale. It is nil where Orrery cannot.
	Software *Software

	// Control lets a phone be this PC's mouse and keyboard. It is nil where
	// nothing can show that it does.
	Control *Control

	// Line lets phones without Tailscale in. It is nil without its program.
	Line *Line
	// pageAsks are the browsers that want to open the panel over the line.
	pageAsks pageAsks
	// Networks lists the networks that this PC is on.
	Networks func() []network

	// Sessions is the history of sessions.
	Sessions *Sessions
	paused   paused
	// looks and losses are the last looks at the streams that run, and trying
	// means that one just got more data. Only watchPaused uses them.
	looks  map[string]engine.Stream
	losses map[string]loss
	trying bool
	// stateMu serializes changes to the state file.
	stateMu sync.Mutex
	// lineMu keeps an older wish for the line from replacing a newer one.
	lineMu sync.Mutex
}

// Event is something the engine reports, such as a session starting.
type Event struct {
	Time time.Time         `json:"time"`
	Type string            `json:"type"`
	Env  map[string]string `json:"env,omitempty"`
}

// EventTypes are the event types the local API accepts.
var EventTypes = []string{"session.start", "session.end"}

const maxBody = 64 << 10

// LocalHandler serves the full API, including what only concerns this PC, such
// as event ingestion and turning remote use on. Only the local socket uses it.
func (s *Server) LocalHandler() http.Handler {
	mux := s.routes()
	mux.HandleFunc("POST /v1/events", answerTo(s.postEvent))
	mux.HandleFunc("POST /v1/usage", answerTo(s.postUsage))
	mux.HandleFunc("POST /v1/lock", s.postLock(Lock))
	mux.HandleFunc("POST /v1/unlock", s.postLock(Unlock))
	if s.Control != nil {
		mux.HandleFunc("POST /v1/control", answerTo(s.postControl))
	}
	if s.Updates != nil {
		mux.HandleFunc("POST /v1/update/install", answer(s.postUpdateInstall))
		mux.HandleFunc("POST /v1/update/phone", answerTo(s.postPhoneUpdates))
	}
	if s.Software != nil {
		mux.HandleFunc("POST /v1/software/{id}/update", answer(s.postSoftwareUpdate))
		mux.HandleFunc("POST /v1/engine/restart", answer(s.postRestartEngine))
		mux.HandleFunc("POST /v1/engine/repair", answer(s.postRepair))
		mux.HandleFunc("POST /v1/engine/mobile-data", answer(s.postMobileData))
		mux.HandleFunc("POST /v1/tailscale/install", answer(s.postTailscaleInstall))
		mux.HandleFunc("POST /v1/tailscale/connect", answer(s.postTailscaleConnect))
		if s.Line != nil {
			mux.HandleFunc("POST /v1/line/allow", answer(s.postLineAllow))
			mux.HandleFunc("POST /v1/devices/{id}/line", answer(s.postLine))
			mux.HandleFunc("POST /v1/devices/{id}/page", answerTo(s.postPage))
			mux.HandleFunc("POST /v1/devices/{id}/page/confirm", answerTo(s.postPageConfirm))
		}
	}
	return finish(mux)
}

// RemoteHandler serves the panel and the API to tailnet peers. Requests must
// name one of hosts in the Host header, come from an owner, and not be
// cross-site.
func (s *Server) RemoteHandler(hosts []string) http.Handler {
	return checkHost(hosts, s.requireOwner(http.NewCrossOriginProtection().Handler(s.unlessLockedAtPC(finish(s.phoneRoutes())))))
}

// phoneRoutes are what the owner's other devices may use, whichever way they
// come.
func (s *Server) phoneRoutes() *http.ServeMux {
	mux := s.routes()
	mux.HandleFunc("GET /{$}", s.getPanel)
	mux.HandleFunc("GET /icon.png", getIcon)
	mux.HandleFunc("GET /worker.js", getWorker)
	mux.HandleFunc("POST /v1/lock", s.postLock(lockFromPhone))
	mux.HandleFunc("POST /v1/unlock", s.postLock(unlockFromPhone))
	if s.Control != nil {
		mux.HandleFunc("GET /v1/control", s.getControl)
	}
	if s.Updates != nil {
		mux.HandleFunc("POST /v1/update/install", s.fromPhone(func(p *PhoneUpdates, r *http.Request) (any, error) {
			return s.startUpdate(r, updateInstalling, p.Update)
		}))
		if s.Software != nil {
			mux.HandleFunc("POST /v1/software/engine/update", s.fromPhone(func(p *PhoneUpdates, r *http.Request) (any, error) {
				return s.updateSoftware(r, softwareEngine, func(ctx context.Context, _ setup.Release) error { return p.UpdateEngine(ctx) })
			}))
			mux.HandleFunc("POST /v1/engine/restart", s.fromPhone(func(p *PhoneUpdates, r *http.Request) (any, error) {
				return s.Software.run(r, engineRestart, p.RestartEngine)
			}))
		}
	}
	return mux
}

// finish lets a change go on when whoever asked for it is gone. A phone that
// loses its connection must not leave half of the devices unlocked.
func finish(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			r = r.WithContext(context.WithoutCancel(r.Context()))
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/status", answer(s.getStatus))
	mux.HandleFunc("GET /v1/doctor", answer(s.getDoctor))
	mux.HandleFunc("GET /v1/report", answer(s.getReport))
	mux.HandleFunc("POST /v1/end", answer(s.postEnd))
	mux.HandleFunc("GET /v1/guide", answer(s.getGuide))
	mux.HandleFunc("GET /v1/settings", answer(s.getSettings))
	mux.HandleFunc("POST /v1/settings", answerTo(s.postSettings))
	mux.HandleFunc("POST /v1/news", answer(s.postNews))
	s.deviceRoutes(mux)
	if s.Updates != nil {
		mux.HandleFunc("POST /v1/update/check", answer(s.postUpdateCheck))
	}
	if s.Software != nil {
		mux.HandleFunc("GET /v1/software", answer(s.getSoftware))
		mux.HandleFunc("POST /v1/tailscale/unattended", answer(s.postUnattended))
	}
	if s.Addons != nil {
		s.addonRoutes(mux)
	}
	return mux
}

func checkHost(hosts []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(hosts, strings.ToLower(r.Host)) {
			writeError(w, http.StatusMisdirectedRequest, errors.New("unknown host"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The device at a tailnet address, if it is one of an owner's.
		owner := func(ctx context.Context) (node string, ok bool) {
			id, err := s.Whois(ctx, r.RemoteAddr)
			return id.NodeName, err == nil && id.LoginName != "" && len(id.Tags) == 0 && slices.Contains(s.Owners(), id.LoginName)
		}
		node, ok := owner(r.Context())
		if !ok {
			writeError(w, http.StatusForbidden, errors.New("only this host's owners may use the panel"))
			return
		}
		name, _, _ := strings.Cut(node, ".")
		next.ServeHTTP(w, withVisitor(r, visitor{name: name, still: func(ctx context.Context) bool { _, ok := owner(ctx); return ok }}))
	})
}

// visitor is a device other than this PC that uses the panel.
type visitor struct {
	name string
	// line means that it came over the line and not over Tailscale.
	line bool
	// still reports whether it may still do so.
	still func(context.Context) bool
}

type visitorKey struct{}

func withVisitor(r *http.Request, v visitor) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), visitorKey{}, v))
}

func visitorOf(r *http.Request) (visitor, bool) {
	v, ok := r.Context().Value(visitorKey{}).(visitor)
	return v, ok
}

func (s *Server) getStatus(r *http.Request) (any, error) {
	in := s.Gather(r.Context())
	st, home := s.state(), s.home()
	v := map[string]any{"home": map[string]any{"v6": home.V6.IsValid(), "off": home.V6Off, "router": home.routerPage()}, "tailnet": in.Tailnet, "locked": st.Locked != nil, "usage": st.Usage, "settings": st.Settings.WithDefaults(), "remote": s.Remote(), "phoneAddress": phoneAddress(in.Tailnet, in.Config), "paused": s.paused.waiting(), "screen": in.Config.Screen(), "streaming": s.Sessions.streaming()}
	if port := in.Config.Port(); port != engine.DefaultPort {
		v["port"] = port // Moonlight has to be told
	}
	if update := s.Updates.Status(); update != nil {
		v["update"] = update
	}
	if m := s.mobileDataStatus(in); m != nil {
		v["mobileData"] = m
	}
	if s.Software != nil {
		v["restart"], v["repair"] = s.Software.job(engineRestart), s.Software.job(engineRepair)
	}
	if s.Control != nil {
		v["control"] = st.PhoneControl
	}
	if s.Line != nil && s.Software != nil {
		v["line"] = s.lineStatus()
	}
	if from, _ := visitorOf(r); from.line {
		v["overLine"] = true
	}
	if st.Engine != nil && st.News != update.Latest.Version {
		v["news"] = update.Latest
	}
	if s.Addons != nil {
		v["waiting"] = len(s.Addons.waiting())
	}
	if in.EngineErr != nil {
		v["engineError"] = in.EngineErr.Error()
	} else {
		v["engine"] = in.Engine
	}
	return v, nil
}

func (s *Server) getDoctor(r *http.Request) (any, error) {
	_, checks := s.Examine(r.Context())
	return map[string]any{"checks": checks}, nil
}

// getReport describes this host for a public report of a problem.
func (s *Server) getReport(r *http.Request) (any, error) {
	in, checks := s.Examine(r.Context())
	var kinds []string
	devices, err := s.loadDevices(r.Context())
	for _, d := range devices {
		kind := d.Type + ", may: " + cmp.Or(d.Role, "custom")
		if d.Kind != "" {
			kind += ", add-ons: " + d.Kind
		}
		kinds = append(kinds, kind)
	}
	text := doctor.Report(s.Version, in, checks, kinds)
	if errors.Is(err, state.ErrNoEngineAccess) {
		text += "fail engine.access: " + err.Error() + "\n"
	} else if err != nil {
		text += "fail engine.devices: The engine did not list its devices.\n"
	}
	return map[string]string{"text": text}, nil
}

// postLock serves lock and unlock, which share their shape.
func (s *Server) postLock(change func(context.Context, *engine.Admin, string) (LockResult, error)) http.HandlerFunc {
	return answer(func(r *http.Request) (any, error) {
		admin, err := s.Admin()
		if err != nil {
			return nil, fail(http.StatusServiceUnavailable, err)
		}
		path, err := s.StatePath()
		if err != nil {
			return nil, err
		}
		s.stateMu.Lock()
		defer s.stateMu.Unlock()
		res, err := change(r.Context(), admin, path)
		s.Control.stop()
		if from, _ := visitorOf(r); from.line {
			// The phone that asked gets its answer before the line closes.
			time.AfterFunc(time.Second, func() { s.setLine() })
		} else {
			s.setLine()
		}
		return res, fail(http.StatusBadGateway, err)
	})
}

// state loads the state file; one that cannot be read counts as empty.
func (s *Server) state() state.State {
	path, err := s.StatePath()
	if err != nil {
		return state.State{}
	}
	st, _ := state.Load(path)
	return st
}

func (s *Server) postEvent(_ *http.Request, e Event) (any, error) {
	if !slices.Contains(EventTypes, e.Type) {
		return nil, fail(http.StatusBadRequest, errors.New("unknown event type"))
	}
	e.Time = time.Now().UTC()
	return nil, s.Sessions.Record(e)
}

// Owners combines the owners saved in st with the user this host is signed
// in to Tailscale as.
func Owners(st state.State, ts tailnet.Status) []string {
	owners := slices.Clone(st.Owners)
	if ts.OwnerLogin != "" && !slices.Contains(owners, ts.OwnerLogin) {
		owners = append(owners, ts.OwnerLogin)
	}
	return owners
}

// Serve runs h on ln until ctx is cancelled.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
