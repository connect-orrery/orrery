package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/state"
)

// RunState is how far an add-on run has got.
type RunState string

const (
	RunWaiting RunState = "waiting" // for the owner's approval
	RunRunning RunState = "running"
	RunDone    RunState = "done"
	RunFailed  RunState = "failed"
	RunDenied  RunState = "denied"
	RunExpired RunState = "expired"
)

func (s RunState) ended() bool { return s != RunWaiting && s != RunRunning }

// Run is one add-on command. A command that changes a device starts only
// after the owner approves exactly what the run shows.
type Run struct {
	ID       string          `json:"id"`
	Addon    string          `json:"addon"`
	Command  string          `json:"command"`
	Title    string          `json:"title"`
	Device   string          `json:"device,omitempty"`
	Args     json.RawMessage `json:"args,omitempty"`
	Reason   string          `json:"reason,omitempty"`
	State    RunState        `json:"state"`
	Progress string          `json:"progress,omitempty"`
	Result   json.RawMessage `json:"result,omitempty"`
	Error    string          `json:"error,omitempty"`
	Created  time.Time       `json:"created"`
}

const (
	approvalWindow = 30 * time.Minute
	keepRuns       = 50
	maxWaiting     = 5
	maxReason      = 2000
	maxWait        = 25 * time.Second
	checkTimeout   = 2 * time.Minute
	findTime       = 3 * time.Second
)

// Addons runs add-ons for the API and holds their runs.
type Addons struct {
	Installed []addonhost.Addon
	Host      addonhost.Host
	// CheckAddress checks and completes the address of a kind of device.
	CheckAddress func(kind, address string) (string, error)
	// CheckDevice connects to a device to show that add-ons can reach it, and
	// tells which one it is, or nothing if the device does not say.
	CheckDevice func(ctx context.Context, kind, address string, progress func(string)) (identity string, err error)
	// Program is the orrery program, which AI clients start to use add-ons.
	Program string
	// AuditPath is the file every change to a device is recorded in.
	AuditPath string

	mu   sync.Mutex
	runs []*Run
	// running keeps add-ons from working on devices at the same time.
	running sync.Mutex
}

// RunRequest asks for an add-on command.
type RunRequest struct {
	Addon   string          `json:"addon"`
	Command string          `json:"command"`
	Device  string          `json:"device"`
	Args    json.RawMessage `json:"args"`
	// Reason tells the owner why a change is wanted.
	Reason string `json:"reason"`
}

// reachFunc connects to a device before an add-on does, and fails if it is not
// the one that the owner connected.
type reachFunc func(ctx context.Context, device state.Device, progress func(string)) error

// start records a run, and begins it when it needs no approval.
func (a *Addons) start(req RunRequest, st state.State, reach reachFunc) (Run, error) {
	i := slices.IndexFunc(a.Installed, func(x addonhost.Addon) bool { return x.Manifest.ID == req.Addon })
	if i < 0 {
		return Run{}, fmt.Errorf("there is no add-on %q", req.Addon)
	}
	addon := a.Installed[i]
	command, ok := addon.Manifest.Commands[req.Command]
	if !ok {
		return Run{}, fmt.Errorf("%s has no command %q", req.Addon, req.Command)
	}
	args, err := command.CheckArgs(req.Args)
	if err != nil {
		return Run{}, err
	}
	if command.Writes && strings.TrimSpace(req.Reason) == "" {
		return Run{}, errors.New("a change needs a reason for the owner to read")
	}
	if len(req.Reason) > maxReason {
		return Run{}, fmt.Errorf("the reason is longer than %d bytes", maxReason)
	}
	device, err := pickDevice(st, addon.Manifest, req.Device)
	if err != nil {
		return Run{}, err
	}
	run := &Run{
		ID: rand.Text(), Addon: req.Addon, Command: req.Command, Title: command.Title,
		Device: device.Name, Args: args, Reason: req.Reason, State: RunRunning, Created: time.Now().UTC(),
	}
	if command.Writes {
		run.State = RunWaiting
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.expire()
	if command.Writes && a.count(RunWaiting) >= maxWaiting {
		return Run{}, errors.New("too many changes are already waiting for approval")
	}
	a.add(run)
	if command.Writes {
		a.audit("requested", *run)
	} else {
		go a.execute(run, addon, device, reach)
	}
	return *run, nil
}

// check starts a run that only connects to device, with reach.
func (a *Addons) check(device state.Device, reach reachFunc) Run {
	return a.task(Run{Command: "check", Title: "Connect to the device", Device: device.Name}, checkTimeout,
		func(ctx context.Context, progress func(string)) error { return reach(ctx, device, progress) })
}

// task runs Orrery's own work on devices as a run that can be followed.
func (a *Addons) task(r Run, timeout time.Duration, do func(context.Context, func(string)) error) Run {
	run := &r
	run.ID, run.State, run.Created = rand.Text(), RunRunning, time.Now().UTC()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.add(run)
	go func() {
		a.running.Lock()
		defer a.running.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		a.finish(run, nil, do(ctx, func(text string) { a.setProgress(run, text) }))
	}()
	return *run
}

// add keeps run, dropping the oldest ended one when there are too many. The
// caller holds mu.
func (a *Addons) add(run *Run) {
	a.runs = append(a.runs, run)
	if len(a.runs) > keepRuns {
		if old := slices.IndexFunc(a.runs, func(r *Run) bool { return r.State.ended() }); old >= 0 {
			a.runs = slices.Delete(a.runs, old, old+1)
		}
	}
}

func (a *Addons) setProgress(run *Run, text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	run.Progress = text
}

func (a *Addons) finish(run *Run, result json.RawMessage, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	run.Progress = ""
	if err != nil {
		run.State, run.Error = RunFailed, err.Error()
	} else {
		run.State, run.Result = RunDone, result
	}
}

// decide approves or denies a waiting run. The device is looked up again, so
// that a run never reaches one the owner has since removed or changed.
func (a *Addons) decide(id string, approve bool, st state.State, reach reachFunc) (Run, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expire()
	i := slices.IndexFunc(a.runs, func(r *Run) bool { return r.ID == id })
	if i < 0 {
		return Run{}, errors.New("there is no such request")
	}
	run := a.runs[i]
	if run.State != RunWaiting {
		return Run{}, fmt.Errorf("this request is already %s", run.State)
	}
	if !approve {
		run.State = RunDenied
		a.audit("denied", *run)
		return *run, nil
	}
	addon := a.Installed[slices.IndexFunc(a.Installed, func(x addonhost.Addon) bool { return x.Manifest.ID == run.Addon })]
	device, err := pickDevice(st, addon.Manifest, run.Device)
	if err != nil {
		return Run{}, err
	}
	if err := a.audit("approved", *run); err != nil {
		return Run{}, fmt.Errorf("the change was not started because it could not be recorded: %w", err)
	}
	run.State = RunRunning
	go a.execute(run, addon, device, reach)
	return *run, nil
}

func (a *Addons) execute(run *Run, addon addonhost.Addon, device state.Device, reach reachFunc) {
	a.running.Lock()
	defer a.running.Unlock()
	progress := func(text string) { a.setProgress(run, text) }
	var result json.RawMessage
	var err error
	if slices.Contains(addon.Manifest.Needs, "adb") {
		ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
		err = reach(ctx, device, progress)
		cancel()
	}
	if err == nil {
		result, err = a.Host.Run(context.Background(), addon, run.Command, run.Args, device, progress)
	}
	a.finish(run, result, err)
	if addon.Manifest.Commands[run.Command].Writes {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.audit(string(run.State), *run)
	}
}

// expire drops requests the owner left unanswered. The caller holds mu.
func (a *Addons) expire() {
	for _, r := range a.runs {
		if r.State == RunWaiting && time.Since(r.Created) > approvalWindow {
			r.State = RunExpired
			a.audit("expired", *r)
		}
	}
}

func (a *Addons) count(s RunState) int {
	n := 0
	for _, r := range a.runs {
		if r.State == s {
			n++
		}
	}
	return n
}

// waiting lists the runs that need the owner's approval, oldest first.
func (a *Addons) waiting() []Run {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expire()
	runs := []Run{}
	for _, r := range a.runs {
		if r.State == RunWaiting {
			runs = append(runs, *r)
		}
	}
	return runs
}

func (a *Addons) find(id string) (Run, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expire()
	for _, r := range a.runs {
		if r.ID == id {
			return *r, true
		}
	}
	return Run{}, false
}

// audit appends what happened to a change to the audit file.
func (a *Addons) audit(event string, r Run) error {
	line, err := json.Marshal(map[string]any{"time": time.Now().UTC(), "event": event, "run": r})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.AuditPath), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(a.AuditPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

// pickDevice returns the device with a name or ID, or the only one the add-on
// is installed for. An add-on never reaches a device it is not installed for.
func pickDevice(st state.State, m addonhost.Manifest, key string) (state.Device, error) {
	if key != "" {
		d := findDevice(&st, key)
		if d == nil {
			return state.Device{}, fmt.Errorf("there is no device %q", key)
		}
		if !slices.Contains(d.Addons, m.ID) {
			return state.Device{}, fmt.Errorf("%s is not installed for %s. The owner can install it in Orrery", m.ID, d.Name)
		}
		return *d, nil
	}
	var found []state.Device
	for _, d := range st.Devices {
		if slices.Contains(d.Addons, m.ID) {
			found = append(found, d)
		}
	}
	switch len(found) {
	case 0:
		return state.Device{}, fmt.Errorf("%s is not installed for any device. The owner can install it in Orrery", m.ID)
	case 1:
		return found[0], nil
	}
	return state.Device{}, errors.New("it is installed for several devices; name the one to use")
}

func (s *Server) addonRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/addons", s.getAddons)
	mux.HandleFunc("POST /v1/addons/install", s.postInstall(true))
	mux.HandleFunc("POST /v1/addons/uninstall", s.postInstall(false))
	mux.HandleFunc("POST /v1/addons/runs", s.postRun)
	mux.HandleFunc("GET /v1/addons/runs/{id}", s.getRun)
	mux.HandleFunc("POST /v1/addons/runs/{id}/approve", s.postDecision(true))
	mux.HandleFunc("POST /v1/addons/runs/{id}/deny", s.postDecision(false))
}

func (s *Server) getAddons(w http.ResponseWriter, _ *http.Request) {
	st := s.state()
	type row struct {
		addonhost.Manifest
		Guide string `json:"guideText,omitempty"`
	}
	rows := []row{}
	for _, a := range s.Addons.Installed {
		rows = append(rows, row{a.Manifest, a.Guide})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"addons": rows, "devices": append([]state.Device{}, st.Devices...), "waiting": s.Addons.waiting(),
		"program": s.Addons.Program,
	})
}

func (s *Server) postRun(w http.ResponseWriter, r *http.Request) {
	var req RunRequest
	if !readJSON(w, r, &req) {
		return
	}
	run, err := s.Addons.start(req, s.state(), s.reach)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, run)
}

// getRun returns a run. With ?wait=seconds it first gives the run that long
// to end.
func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	seconds, _ := strconv.Atoi(r.URL.Query().Get("wait"))
	deadline := time.Now().Add(min(time.Duration(seconds)*time.Second, maxWait))
	for {
		run, ok := s.Addons.find(r.PathValue("id"))
		if !ok {
			writeError(w, http.StatusNotFound, errors.New("there is no such request"))
			return
		}
		if run.State.ended() || !time.Now().Before(deadline) {
			writeJSON(w, http.StatusOK, run)
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *Server) postDecision(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		run, err := s.Addons.decide(r.PathValue("id"), approve, s.state(), s.reach)
		if err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusOK, run)
	}
}

// postInstall installs an add-on for a device or uninstalls it. Add-ons come
// with Orrery, so installing one gives it the device rather than downloading it.
func (s *Server) postInstall(install bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Addon  string `json:"addon"`
			Device string `json:"device"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		s.changeState(w, func(st *state.State) error {
			return installAddon(st, s.Addons.Installed, req.Addon, req.Device, install)
		})
	}
}

// errUnchanged tells editState that there is nothing to save.
var errUnchanged = errors.New("unchanged")

// editState applies change to the saved state. An error from change leaves the
// state as it was.
func (s *Server) editState(change func(*state.State) error) error {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	path, err := s.StatePath()
	if err != nil {
		return err
	}
	st, err := state.Load(path)
	if err != nil {
		return err
	}
	if err := change(&st); errors.Is(err, errUnchanged) {
		return nil
	} else if err != nil {
		return err
	}
	return state.Save(path, st)
}

// changeState is editState for a request that has nothing else to answer.
func (s *Server) changeState(w http.ResponseWriter, change func(*state.State) error) {
	if err := s.editState(change); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// readJSON decodes the request's body, answering the request itself when the
// body is invalid.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}
