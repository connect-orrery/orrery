package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/update"
)

// The programs Orrery works with, which it can update.
const (
	softwareEngine    = "engine"
	softwareTailscale = "tailscale"
	// These are not programs, but they must not touch the engine during an update either.
	mobileData    = "mobile data"
	engineRestart = "restart"
	engineRepair  = "repair"
)

var (
	errInstalled = errors.New("Tailscale is already installed")
	errStreaming = errors.New("a device is streaming. Try again when it is done")
	errInstall   = errors.New("Tailscale could not be installed. Download it from tailscale.com instead")
)

var errUpdateSlow = errors.New("the update is not finished yet. Look again in a few minutes")

// SoftwareStatus is a program, its version and the one it can be updated to.
type SoftwareStatus struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	// Next is the version an update installs, or empty.
	Next string `json:"next,omitempty"`
	// Tested is the newest version that Orrery was tested with. Choice says
	// that the owner can choose to get such versions early.
	Tested  string `json:"tested,omitempty"`
	Choice  bool   `json:"choice,omitempty"`
	Working bool   `json:"working,omitempty"`
	Restart bool   `json:"restart,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Software updates the programs Orrery works with, one at a time.
type Software struct {
	// Update starts the update of each program and waits for it. The engine's
	// installs the given release.
	Update map[string]func(context.Context, setup.Release) error
	// Engines lists the engine versions that were tested after this Orrery was
	// built. It is nil in a build that cannot check the list.
	Engines *setup.EngineSource
	// InstallTailscale installs Tailscale, and Connect turns it on. Connect
	// returns an address if the owner has to sign in there, which Open opens.
	InstallTailscale func(context.Context) error
	Connect          func(context.Context) (signIn string, err error)
	Open             func(address string) error
	// StayConnected keeps Tailscale connected while nobody is signed in to
	// Windows.
	StayConnected func(context.Context) error
	// AllowMobileData lets phones on mobile data reach the engine.
	AllowMobileData func(context.Context) error
	// Repair sets the engine up again.
	Repair func(context.Context) error

	mu   sync.Mutex
	jobs map[string]SoftwareStatus // only Working, Restart and Error
	list setup.EngineList
}

// NewSoftware updates the programs on this PC.
func NewSoftware() *Software {
	s := &Software{
		Update: map[string]func(context.Context, setup.Release) error{
			softwareEngine: setup.UpdateEngine,
			softwareTailscale: func(ctx context.Context, _ setup.Release) error {
				return update.RunElevated(ctx, tailnet.Program(), "update --yes")
			},
		},
		InstallTailscale: tailnet.Install,
		Connect:          tailnet.Connect,
		Open:             proc.OpenURL,
		StayConnected:    tailnet.SetUnattended,
		AllowMobileData:  setup.AllowMobileData,
		Repair:           setup.Repair,
	}
	if source, ok := setup.OfficialEngines(); ok {
		s.Engines = &source
	}
	return s
}

// look reads the list of tested engine versions. It keeps the one it has when
// that fails, which leaves the owner with an update less until the next day.
func (p *Software) look(ctx context.Context) {
	if p == nil || p.Engines == nil {
		return
	}
	if list, err := p.Engines.Read(ctx); err == nil {
		p.mu.Lock()
		p.list = list
		p.mu.Unlock()
	}
}

// engine is the newest release of the engine that the owner can have.
func (s *Server) engine() setup.Release {
	early := s.state().Settings.EarlyEngine
	s.Software.mu.Lock()
	defer s.Software.mu.Unlock()
	return s.Software.list.Best(s.Version, early)
}

// softwareIn lists the programs as in describes them. The engine is only
// updated to a tested version, and never taken back.
func softwareIn(in doctor.Input, tested setup.Release) map[string]SoftwareStatus {
	engine := SoftwareStatus{Name: in.EngineName, Version: in.EngineVersion}
	if engine.Name == setup.EngineName {
		engine.Tested = tested.Version
		if update.Later(engine.Tested, engine.Version) {
			engine.Next = engine.Tested
		}
	}
	return map[string]SoftwareStatus{
		softwareEngine:    engine,
		softwareTailscale: {Version: in.Tailnet.Version, Next: in.Tailnet.Latest},
	}
}

func (s *Server) software(ctx context.Context) map[string]SoftwareStatus {
	all := softwareIn(s.Gather(ctx), s.engine())
	s.Software.mu.Lock()
	defer s.Software.mu.Unlock()
	for id, p := range all {
		job := s.Software.jobs[id]
		p.Working, p.Restart, p.Error = job.Working, job.Restart, job.Error
		p.Choice = p.Tested != "" && s.Software.Engines != nil
		all[id] = p
	}
	return all
}

func (s *Server) getSoftware(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.software(r.Context()))
}

func (s *Server) postSoftwareUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.updateSoftware(w, r, id, s.Software.Update[id])
}

// updateSoftware updates a program with run.
func (s *Server) updateSoftware(w http.ResponseWriter, r *http.Request, id string, run func(context.Context, setup.Release) error) {
	engine := s.engine()
	next := softwareIn(s.Gather(r.Context()), engine)[id].Next
	switch {
	case run == nil || next == "":
		writeError(w, http.StatusConflict, errNoUpdate)
		return
	case s.Sessions.streaming():
		writeError(w, http.StatusConflict, errUpdateStreaming)
		return
	case !s.Software.begin(id):
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := r.Context()
	go func() {
		err := run(ctx, engine)
		if err == nil {
			err = s.awaitVersion(ctx, id, next)
		}
		s.Software.end(id, err)
	}()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// postRestartEngine starts the engine, or starts it again. Windows asks the owner
// unless they have allowed this for their phone.
func (s *Server) postRestartEngine(w http.ResponseWriter, r *http.Request) {
	run := s.RestartEngine
	if u := s.Updates; u != nil && u.Phone != nil && u.Phone.on.Load() {
		run = u.Phone.RestartEngine
	}
	s.restartEngine(w, r, run)
}

// restartEngine restarts the engine with run. How that goes is part of the
// status. Streams end, which is what the owner may want when one hangs.
func (s *Server) restartEngine(w http.ResponseWriter, r *http.Request, run func(context.Context) error) {
	if !s.Software.begin(engineRestart) {
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := r.Context()
	go func() { s.Software.end(engineRestart, run(ctx)) }()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// postRepair sets the engine up again, which restarts it. How that goes is part of
// the status.
func (s *Server) postRepair(w http.ResponseWriter, r *http.Request) {
	if !s.Software.begin(engineRepair) {
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := r.Context()
	go func() { s.Software.end(engineRepair, s.Software.Repair(ctx)) }()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// postTailscaleInstall installs Tailscale. Its progress is that of an update.
func (s *Server) postTailscaleInstall(w http.ResponseWriter, r *http.Request) {
	switch {
	case s.Gather(r.Context()).Tailnet.Installed:
		writeError(w, http.StatusConflict, errInstalled)
		return
	case !s.Software.begin(softwareTailscale):
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := r.Context()
	go func() {
		err := s.Software.InstallTailscale(ctx)
		// winget can fail after the installation went well.
		if err != nil && !s.Gather(ctx).Tailnet.Installed {
			s.Software.end(softwareTailscale, errInstall)
			return
		}
		s.Software.end(softwareTailscale, nil)
	}()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// postTailscaleConnect turns Tailscale on and opens the page to sign in at if
// that is needed.
func (s *Server) postTailscaleConnect(w http.ResponseWriter, r *http.Request) {
	address, err := s.Software.Connect(r.Context())
	if err == nil && address != "" {
		err = s.Software.Open(address)
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"signIn": address != ""})
}

// postUnattended keeps this PC reachable after a restart. A phone may ask for it
// too, because the owner may think of it only when they are away.
func (s *Server) postUnattended(w http.ResponseWriter, r *http.Request) {
	if err := s.Software.StayConnected(r.Context()); err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// mobileDataStatus is what there is to do before phones on mobile data can reach
// the engine, or nil.
func (s *Server) mobileDataStatus(in doctor.Input) *SoftwareStatus {
	if s.Software == nil || !in.MobileDataOff() {
		return nil
	}
	job := s.Software.job(mobileData)
	return &job
}

// postMobileData lets phones on mobile data reach the engine, which restarts it.
func (s *Server) postMobileData(w http.ResponseWriter, r *http.Request) {
	switch {
	case !s.Gather(r.Context()).MobileDataOff():
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	case s.Sessions.streaming():
		writeError(w, http.StatusConflict, errStreaming)
		return
	case !s.Software.begin(mobileData):
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := r.Context()
	go func() { s.Software.end(mobileData, s.Software.AllowMobileData(ctx)) }()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// job says how the last work on a program went, or that it goes on.
func (p *Software) job(id string) SoftwareStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.jobs[id]
}

// begin claims Software for the update of a program.
func (p *Software) begin(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, job := range p.jobs {
		if job.Working {
			return false
		}
	}
	if p.jobs == nil {
		p.jobs = map[string]SoftwareStatus{}
	}
	p.jobs[id] = SoftwareStatus{Working: true}
	return true
}

func (p *Software) end(id string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	job := SoftwareStatus{Restart: errors.Is(err, update.ErrRestart)}
	if err != nil && !job.Restart {
		job.Error = err.Error()
	}
	p.jobs[id] = job
}

// versionWait is how long an update may go on after its program ended.
var versionWait = 4 * time.Minute

// awaitVersion waits until a program has the version next, because Tailscale
// goes on updating after its command has ended.
func (s *Server) awaitVersion(ctx context.Context, id, next string) error {
	for end := time.Now().Add(versionWait); ; time.Sleep(time.Second) {
		if v := softwareIn(s.Gather(ctx), setup.Release{})[id].Version; v != "" && !update.Later(next, v) {
			return nil
		}
		if time.Now().After(end) {
			return errUpdateSlow
		}
	}
}
