package engine

import (
	"context"
	"fmt"
	"strings"
)

// Screen is what a device shows and what happens to the PC's own screens
// meanwhile.
type Screen string

const (
	// ScreenOnly moves the whole desktop to the device and turns the PC's
	// screens off, so every window opens where the device sees it.
	ScreenOnly Screen = "only"
	// ScreenMirror shows the PC's main screen.
	ScreenMirror Screen = "mirror"
	// ScreenExtend makes the device one more screen beside the PC's, and the
	// main one, where new windows open.
	ScreenExtend Screen = "extend"
	// ScreenBeside is the same, but the main screen stays at the PC.
	ScreenBeside Screen = "beside"
)

const (
	modeKey   = "virtual_display_mode"
	layoutKey = "virtual_display_layout"
)

// screens maps each Screen to the engine's display mode and layout.
var screens = map[Screen][2]string{
	ScreenOnly:   {"per_client", "exclusive"},
	ScreenMirror: {"disabled", ""},
	ScreenExtend: {"per_client", "extended_primary"},
	ScreenBeside: {"per_client", "extended"},
}

// screenOf returns the Screen that a display mode and layout amount to. The
// engine uses per_client and exclusive when they are not set.
func screenOf(mode, layout string) Screen {
	switch {
	case mode == "disabled":
		return ScreenMirror
	case layout == "" || layout == "exclusive":
		return ScreenOnly
	case strings.HasPrefix(layout, "extended_primary"):
		return ScreenExtend
	default:
		return ScreenBeside
	}
}

// Screen returns what clients show that have no setting of their own.
func (c Config) Screen() Screen { return screenOf(c.Values[modeKey], c.Values[layoutKey]) }

// Screen returns the client's own setting. It is empty if the client has none,
// and ok is false if the engine does not offer one.
func (c Client) Screen() (s Screen, ok bool) {
	if c.DisplayMode == nil || c.DisplayLayout == nil {
		return "", false
	}
	if *c.DisplayMode == "" && *c.DisplayLayout == "" {
		return "", true
	}
	return screenOf(*c.DisplayMode, *c.DisplayLayout), true
}

// SetRole gives a client the permissions of a role. One that may only look
// leaves the main screen to the PC, unless the owner chose what it shows.
func (a *Admin) SetRole(ctx context.Context, c Client, role string) (Perm, error) {
	perm, err := RolePerm(role)
	if err != nil {
		return 0, err
	}
	if s, ok := c.Screen(); ok && s == "" && role == "monitor" {
		if err := a.SetScreen(ctx, c.UUID, ScreenBeside); err != nil {
			return 0, err
		}
	}
	return perm, a.SetPerm(ctx, c.UUID, perm)
}

// SetScreen changes what a client shows from its next connection on.
func (a *Admin) SetScreen(ctx context.Context, uuid string, s Screen) error {
	v, ok := screens[s]
	if !ok {
		return fmt.Errorf("unknown screen setting %q", s)
	}
	return a.setFields(ctx, uuid, map[string]any{modeKey: v[0], layoutKey: v[1]})
}
