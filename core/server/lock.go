package server

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
)

// LockResult reports what Lock or Unlock changed.
type LockResult struct {
	Clients  []string `json:"clients"`
	Problems []string `json:"problems,omitempty"`
}

// Lock blocks every enabled client and ends its session. The clients it
// blocks are saved so Unlock re-enables exactly those and leaves clients the
// owner disabled by hand alone.
func Lock(ctx context.Context, admin *engine.Admin, statePath string) (LockResult, error) {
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
	return res, state.Save(statePath, st)
}
