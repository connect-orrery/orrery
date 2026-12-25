package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
)

var errLockedAtPC = errors.New("this PC was locked by someone at the PC. Only there can it be unlocked")

// LockResult reports what Lock or Unlock changed.
type LockResult struct {
	Clients  []string `json:"clients"`
	Problems []string `json:"problems,omitempty"`
}

// Lock blocks every enabled client and ends its session. The clients it
// blocks are saved so Unlock re-enables exactly those and leaves clients the
// owner disabled by hand alone. It is for whoever is at this PC, whose lock no
// phone can undo.
func Lock(ctx context.Context, admin *engine.Admin, statePath string) (LockResult, error) {
	return lock(ctx, admin, statePath, true)
}

func lockFromPhone(ctx context.Context, admin *engine.Admin, statePath string) (LockResult, error) {
	return lock(ctx, admin, statePath, false)
}

func lock(ctx context.Context, admin *engine.Admin, statePath string, atPC bool) (LockResult, error) {
	st, err := state.Load(statePath)
	if err != nil {
		return LockResult{}, err
	}
	clients, err := pairedClients(ctx, admin, st)
	if err != nil {
		return LockResult{}, err
	}
	res := LockResult{Clients: []string{}}
	for _, c := range clients {
		if !c.Enabled {
			continue
		}
		if err := admin.SetEnabled(ctx, c.UUID, false); err != nil {
			res.Problems = append(res.Problems, fmt.Sprintf("%s: %v", c.Name, err))
			continue
		}
		if !slices.Contains(st.Locked, c.UUID) {
			st.Locked = append(st.Locked, c.UUID)
		}
		res.Clients = append(res.Clients, c.Name)
		if err := admin.Disconnect(ctx, c.UUID); err != nil {
			res.Problems = append(res.Problems, fmt.Sprintf("%s is blocked, but its session could not be ended: %v", c.Name, err))
		}
	}
	if st.Locked == nil && len(res.Problems) == 0 {
		st.Locked = []string{} // there was nobody to block
	}
	st.LockedAtPC = st.LockedAtPC || atPC && st.Locked != nil
	// Nobody can come back to the desktop now, so the PC gets its screens back
	// at once. The engine may not offer this, and the lock holds without it.
	if running, err := admin.Running(ctx); err == nil && running.App == engine.DesktopApp {
		if err := admin.CloseApp(ctx); err != nil {
			res.Problems = append(res.Problems, fmt.Sprintf("the streamed screen could not be removed: %v", err))
		}
	}
	return res, state.Save(statePath, st)
}

// Unlock re-enables the clients Lock blocked.
func Unlock(ctx context.Context, admin *engine.Admin, statePath string) (LockResult, error) {
	st, err := state.Load(statePath)
	if err != nil {
		return LockResult{}, err
	}
	clients, err := pairedClients(ctx, admin, st)
	if err != nil {
		return LockResult{}, err
	}
	names := map[string]string{}
	for _, c := range clients {
		names[c.UUID] = c.Name
	}
	res := LockResult{Clients: []string{}}
	var still []string
	for _, uuid := range st.Locked {
		name, paired := names[uuid]
		if d := findDevice(&st, uuid); !paired || d != nil && d.Ended(time.Now()) {
			continue
		}
		if err := admin.SetEnabled(ctx, uuid, true); err != nil {
			res.Problems = append(res.Problems, fmt.Sprintf("%s: %v", name, err))
			still = append(still, uuid)
			continue
		}
		res.Clients = append(res.Clients, name)
	}
	st.Locked = still
	st.LockedAtPC = st.LockedAtPC && still != nil
	return res, state.Save(statePath, st)
}

func unlockFromPhone(ctx context.Context, admin *engine.Admin, statePath string) (LockResult, error) {
	if st, err := state.Load(statePath); err != nil || st.LockedAtPC {
		return LockResult{}, cmp.Or(err, errLockedAtPC)
	}
	return Unlock(ctx, admin, statePath)
}

// unlessLockedAtPC keeps phones away from everything while this PC is locked by
// whoever is at it. Their page then only learns that.
func (s *Server) unlessLockedAtPC(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case !s.state().LockedAtPC || slices.Contains([]string{"/", "/icon.png", "/worker.js"}, r.URL.Path):
			next.ServeHTTP(w, r)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/status":
			writeJSON(w, http.StatusOK, map[string]bool{"locked": true, "lockedAtPC": true})
		default:
			writeError(w, http.StatusLocked, errLockedAtPC)
		}
	})
}
