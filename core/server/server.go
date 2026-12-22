// Package server is Orrery's background service. It serves the API to this
// machine over a per-user local socket and to the host's owners over the
// tailnet.
package server

import (
	"cmp"
	"context"
	"encoding/json"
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

	// Sessions is the history of sessions.
	Sessions *Sessions
	paused   paused
	// noClients is when the engine began to list no devices.
	noClients silence
	// stateMu serializes changes to the state file.
	stateMu sync.Mutex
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
	mux.HandleFunc("POST /v1/events", s.postEvent)
	mux.HandleFunc("POST /v1/usage", s.postUsage)
	if s.Control != nil {
		mux.HandleFunc("POST /v1/control", s.postControl)
	}
	if s.Updates != nil {
		mux.HandleFunc("POST /v1/update/install", s.postUpdateInstall)
		mux.HandleFunc("POST /v1/update/phone", s.postPhoneUpdates)
	}
	if s.Software != nil {
		mux.HandleFunc("POST /v1/software/{id}/update", s.postSoftwareUpdate)
		mux.HandleFunc("POST /v1/engine/restart", s.postRestartEngine)
		mux.HandleFunc("POST /v1/engine/repair", s.postRepair)
		mux.HandleFunc("POST /v1/engine/mobile-data", s.postMobileData)
		mux.HandleFunc("POST /v1/tailscale/install", s.postTailscaleInstall)
		mux.HandleFunc("POST /v1/tailscale/connect", s.postTailscaleConnect)
	}
	return finish(mux)
}

// RemoteHandler serves the panel and the API to tailnet peers. Requests must
// name one of hosts in the Host header, come from an owner, and not be
// cross-site.
func (s *Server) RemoteHandler(hosts []string) http.Handler {
	mux := s.routes()
	mux.HandleFunc("GET /{$}", s.getPanel)
	mux.HandleFunc("GET /icon.png", getIcon)
	mux.HandleFunc("GET /worker.js", getWorker)
	if s.Control != nil {
		mux.HandleFunc("GET /v1/control", s.getControl)
	}
	if s.Updates != nil {
		mux.HandleFunc("POST /v1/update/install", s.fromPhone(func(p *PhoneUpdates, w http.ResponseWriter, r *http.Request) {
			s.startUpdate(w, r, updateInstalling, p.Update)
		}))
		if s.Software != nil {
			mux.HandleFunc("POST /v1/software/engine/update", s.fromPhone(func(p *PhoneUpdates, w http.ResponseWriter, r *http.Request) {
				s.updateSoftware(w, r, softwareEngine, func(ctx context.Context, _ setup.Release) error { return p.UpdateEngine(ctx) })
			}))
			mux.HandleFunc("POST /v1/engine/restart", s.fromPhone(func(p *PhoneUpdates, w http.ResponseWriter, r *http.Request) {
				s.restartEngine(w, r, p.RestartEngine)
			}))
		}
	}
	return checkHost(hosts, s.requireOwner(http.NewCrossOriginProtection().Handler(finish(mux))))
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
	mux.HandleFunc("GET /v1/status", s.getStatus)
	mux.HandleFunc("GET /v1/doctor", s.getDoctor)
	mux.HandleFunc("GET /v1/report", s.getReport)
	mux.HandleFunc("POST /v1/lock", s.postLock(Lock))
	mux.HandleFunc("POST /v1/unlock", s.postLock(Unlock))
	mux.HandleFunc("POST /v1/end", s.postEnd)
	mux.HandleFunc("GET /v1/guide", s.getGuide)
	mux.HandleFunc("GET /v1/settings", s.getSettings)
	mux.HandleFunc("POST /v1/settings", s.postSettings)
	s.deviceRoutes(mux)
	if s.Updates != nil {
		mux.HandleFunc("POST /v1/update/check", s.postUpdateCheck)
	}
	if s.Software != nil {
		mux.HandleFunc("GET /v1/software", s.getSoftware)
		mux.HandleFunc("POST /v1/tailscale/unattended", s.postUnattended)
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
		if !s.isOwner(r.Context(), r.RemoteAddr) {
			writeError(w, http.StatusForbidden, errors.New("only this host's owners may use the panel"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isOwner reports whether the device at a tailnet address is one of an owner's.
func (s *Server) isOwner(ctx context.Context, addr string) bool {
	id, err := s.Whois(ctx, addr)
	return err == nil && id.LoginName != "" && len(id.Tags) == 0 && slices.Contains(s.Owners(), id.LoginName)
}

func (s *Server) getStatus(w http.ResponseWriter, r *http.Request) {
	in := s.Gather(r.Context())
	st := s.state()
	v := map[string]any{"tailnet": in.Tailnet, "locked": st.Locked != nil, "usage": st.Usage, "settings": st.Settings.WithDefaults(), "remote": s.Remote(), "phoneAddress": phoneAddress(in.Tailnet, in.Config), "paused": s.paused.waiting(), "screen": in.Config.Screen(), "streaming": s.Sessions.streaming()}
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
	if s.Addons != nil {
		v["waiting"] = len(s.Addons.waiting())
	}
	if in.EngineErr != nil {
		v["engineError"] = in.EngineErr.Error()
	} else {
		v["engine"] = in.Engine
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) getDoctor(w http.ResponseWriter, r *http.Request) {
	_, checks := s.Examine(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"checks": checks})
}

// getReport describes this host for a public report of a problem.
func (s *Server) getReport(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]string{"text": text})
}

// postLock serves lock and unlock, which share their shape.
func (s *Server) postLock(change func(context.Context, *engine.Admin, string) (LockResult, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin, err := s.Admin()
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err)
			return
		}
		path, err := s.StatePath()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		s.stateMu.Lock()
		defer s.stateMu.Unlock()
		res, err := change(r.Context(), admin, path)
		s.Control.stop()
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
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

func (s *Server) postEvent(w http.ResponseWriter, r *http.Request) {
	var e Event
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !slices.Contains(EventTypes, e.Type) {
		writeError(w, http.StatusBadRequest, errors.New("unknown event type"))
		return
	}
	e.Time = time.Now().UTC()
	if err := s.Sessions.Record(e); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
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
