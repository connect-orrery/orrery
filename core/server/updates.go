package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/connect-orrery/orrery/core/update"
)

const (
	// updateDelay keeps the first check out of the way of signing in.
	updateDelay    = 2 * time.Minute
	updateInterval = 24 * time.Hour
	// updateRetry is for a PC that has just woken up and is not online yet.
	updateRetry = 10 * time.Minute
	// checkPatience is how long the owner waits for a check, which is less than
	// the desktop app waits for an answer.
	checkPatience = 20 * time.Second
)

// Updates finds new releases of Orrery and installs one when the owner says so.
type Updates struct {
	Source update.Source
	// Dir is where an installer is downloaded to. It holds nothing else.
	Dir     string
	Install func(path string, r update.Release) error
	// Phone lets the owner's phone start an update. It is nil where it cannot.
	Phone *PhoneUpdates

	mu      sync.Mutex
	found   *update.Release
	checked time.Time
	// working is what it does right now, or empty.
	working string
	err     string
}

// PhoneUpdates are updates and repairs that the owner starts from a phone, which
// nobody has to confirm at this PC. Only this PC can allow them.
type PhoneUpdates struct {
	Allowed func() bool
	// Allow allows or forbids them, once the owner has confirmed that here.
	Allow func(ctx context.Context, on bool) error
	// Update installs the newest release of Orrery, which closes it. It only
	// returns if that fails.
	Update func(context.Context) error
	// UpdateEngine installs the newest tested version of the engine.
	UpdateEngine func(context.Context) error
	// RestartEngine starts the engine, or starts it again if it runs.
	RestartEngine func(context.Context) error

	on atomic.Bool
}

// look finds out whether they are allowed.
func (p *PhoneUpdates) look() { p.on.Store(p.Allowed()) }

// What Updates can be doing.
const (
	updateAsking      = "asking"
	updateChecking    = "checking"
	updateDownloading = "downloading"
	updateInstalling  = "installing"
)

var (
	errUpdateBusy      = errors.New("an update is already running")
	errUpdateStreaming = errors.New("a device is streaming. Update when it is done")
	errNoUpdate        = errors.New("there is no update to install")
	errNotFromPhone    = errors.New("updates and repairs from a phone are off. Turn them on in Orrery's settings on the PC")
)

// UpdateStatus is what the panel shows about updates.
type UpdateStatus struct {
	// Version is the release that can be installed, or empty.
	Version string     `json:"version,omitempty"`
	Checked *time.Time `json:"checked,omitempty"`
	Working string     `json:"working,omitempty"`
	Error   string     `json:"error,omitempty"`
	// Phone reports whether a phone may start an update. It is nil where none
	// can.
	Phone *bool `json:"phone,omitempty"`
}

// Status reports on updates, or returns nil in a build without them.
func (u *Updates) Status() *UpdateStatus {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	st := &UpdateStatus{Working: u.working, Error: u.err}
	if u.Phone != nil {
		on := u.Phone.on.Load()
		st.Phone = &on
	}
	if u.found != nil {
		st.Version = u.found.Version
	}
	if !u.checked.IsZero() {
		checked := u.checked
		st.Checked = &checked
	}
	return st
}

// begin claims Updates for one piece of work.
func (u *Updates) begin(work string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.working != "" {
		return errUpdateBusy
	}
	if (work == updateDownloading || work == updateInstalling) && u.found == nil {
		return errNoUpdate
	}
	u.working, u.err = work, ""
	return nil
}

func (u *Updates) end(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.working = ""
	if err != nil {
		u.err = err.Error()
	}
}

// Check looks for a release newer than current.
func (u *Updates) Check(ctx context.Context, current string) error {
	if err := u.begin(updateChecking); err != nil {
		return err
	}
	r, err := u.Source.Newer(ctx, current)
	if err == nil {
		u.mu.Lock()
		u.found, u.checked = r, time.Now().UTC()
		u.mu.Unlock()
	}
	u.end(err)
	return err
}

// install downloads the release it found and starts its installer, which then
// closes Orrery.
func (u *Updates) install(ctx context.Context) error {
	u.mu.Lock()
	r := *u.found
	u.mu.Unlock()
	path, err := u.Source.Download(ctx, r, u.Dir)
	if err != nil {
		return err
	}
	u.mu.Lock()
	u.working = updateInstalling
	u.mu.Unlock()
	return u.Install(path, r)
}

// watchUpdates looks for updates of Orrery and for tested engine versions once a
// day while the owner wants that.
func (s *Server) watchUpdates(ctx context.Context) {
	for wait := updateDelay; ; {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = updateInterval
		if s.state().Settings.NoUpdateCheck {
			continue
		}
		s.Software.look(ctx)
		if s.Updates != nil && s.Updates.Check(ctx, s.Version) != nil { // the panel shows what went wrong
			wait = updateRetry
		}
	}
}

func (s *Server) postUpdateCheck(r *http.Request) (any, error) {
	ctx, cancel := context.WithTimeout(r.Context(), checkPatience)
	defer cancel()
	var looking sync.WaitGroup
	looking.Go(func() { s.Software.look(ctx) })
	err := s.Updates.Check(ctx, s.Version)
	looking.Wait()
	return s.Updates.Status(), fail(http.StatusBadGateway, err)
}

// postUpdateInstall starts the update. Its progress is part of the status.
func (s *Server) postUpdateInstall(r *http.Request) (any, error) {
	return s.startUpdate(r, updateDownloading, s.Updates.install)
}

// startUpdate runs an update, which begins with work, unless a device is
// streaming.
func (s *Server) startUpdate(r *http.Request, work string, run func(context.Context) error) (any, error) {
	if s.Sessions.streaming() {
		return nil, fail(http.StatusConflict, errUpdateStreaming)
	}
	return s.Updates.run(r, work, run)
}

// run starts a piece of work. How it goes is part of the status.
func (u *Updates) run(r *http.Request, work string, do func(context.Context) error) (any, error) {
	if err := u.begin(work); err != nil {
		return nil, fail(http.StatusConflict, err)
	}
	ctx := r.Context()
	go func() { u.end(do(ctx)) }()
	return accepted{u.Status()}, nil
}

// fromPhone serves what a phone may only do once this PC has allowed it.
func (s *Server) fromPhone(do func(*PhoneUpdates, *http.Request) (any, error)) http.HandlerFunc {
	return answer(func(r *http.Request) (any, error) {
		phone := s.Updates.Phone
		if phone == nil || !phone.on.Load() {
			return nil, fail(http.StatusForbidden, errNotFromPhone)
		}
		return do(phone, r)
	})
}

// postPhoneUpdates allows updates from a phone or forbids them. Windows asks
// for permission, so its outcome is part of the status.
func (s *Server) postPhoneUpdates(r *http.Request, req struct {
	On bool `json:"on"`
}) (any, error) {
	phone := s.Updates.Phone
	if phone == nil {
		return nil, fail(http.StatusNotFound, errNotFromPhone)
	}
	return s.Updates.run(r, updateAsking, func(ctx context.Context) error {
		defer phone.look()
		return phone.Allow(ctx, req.On)
	})
}
