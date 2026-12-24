package server

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
	"github.com/connect-orrery/orrery/core/update"
)

// RunHost serves the local API and, when the owner also uses this host away
// from home, the tailnet panel, until ctx is cancelled. It returns
// ErrAlreadyRunning when another Orrery service owns the local socket.
// The addons it runs come with the checks for the devices they work on. Without
// control, no phone can be this PC's mouse and keyboard.
func RunHost(ctx context.Context, logger *log.Logger, version string, autostart Autostart, addons *Addons, control *Control) error {
	sock, err := SocketPath()
	if err != nil {
		return err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dataDir := filepath.Join(cacheDir, "Orrery")
	ln, err := ListenLocal(sock)
	if err != nil {
		return err
	}
	addons.Host = addonhost.Host{DataDir: filepath.Join(dataDir, "addons")}
	addons.AuditPath = filepath.Join(dataDir, "audit.jsonl")
	if control != nil {
		control.Logger = logger
	}
	remote := newRemotePanel(logger)
	remote.srv = &Server{
		Gather:  doctor.Gather,
		Examine: doctor.Examine,
		Admin:   state.OpenAdmin,
		Whois:   tailnet.Whois,
		Route:   tailnet.StreamRoute,
		Owners: func() []string {
			st, _ := state.Open()
			return Owners(st, remote.tailnet())
		},
		StatePath:     state.Path,
		Remote:        remote.Status,
		UsageChanged:  remote.Wake,
		RestartEngine: update.RestartEngineJob.StartHere,
		Sessions:      OpenSessions(filepath.Join(dataDir, "sessions.json")),
		Addons:        addons,
		Control:       control,
		Networks:      networks,
		Software:      NewSoftware(),
		Autostart:     autostart,
		Version:       version,
	}
	if program, err := os.Executable(); err == nil {
		program = filepath.Join(filepath.Dir(program), line.Program)
		if _, err := os.Stat(program); err == nil {
			remote.srv.Line = &Line{Runner: &line.Runner{Path: program}, EnginePort: func() int { c, _ := engine.FindConfig(); return c.Port() }}
			page := linePageSocket(sock)
			if ln, err := ListenLocal(page); err != nil {
				logger.Printf("the page for phones without Tailscale: %v", err)
			} else {
				remote.srv.Line.Page = page
				defer ln.Close()
				go remote.srv.serveLinePage(ctx, ln, logger)
			}
		}
	}
	if source, ok := update.Official(); ok {
		remote.srv.Updates = &Updates{Source: source, Dir: filepath.Join(dataDir, "update"), Install: update.Install,
			Phone: &PhoneUpdates{Allowed: update.UnattendedAllowed, Allow: update.AllowUnattended,
				Update: update.UpdateJob.Start, UpdateEngine: update.UpdateEngineJob.Start, RestartEngine: update.RestartEngineJob.Start}}
		go remote.srv.Updates.Phone.look()
	}
	logger.Printf("local API on %s", sock)

	ctx, stop := context.WithCancel(ctx)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		remote.run(ctx)
	}()
	go remote.srv.watchLine(ctx, logger)
	go remote.srv.watchPaused(ctx, logger)
	go remote.srv.watchGuests(ctx, logger)
	go remote.srv.keepAwake(ctx)
	go remote.srv.watchUpdates(ctx)
	err = Serve(ctx, ln, remote.srv.LocalHandler())
	stop()
	<-stopped
	return err
}

// usage is where the owner streams. An unreadable state file counts as home
// use, which keeps the tailnet panel closed.
func usage() state.Usage {
	st, err := state.Open()
	if err != nil {
		return state.UsageHome
	}
	return st.Usage
}
