// Package homescreen is the android-tv/home-screen add-on. It gives a TV another
// home screen and remembers how to bring the old one back.
package homescreen

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/addons/android-tv/tv"
	"github.com/connect-orrery/orrery/sdk"
)

// Manifest is the add-on's addon.json, and Guide the text it names.
var (
	//go:embed addon.json
	Manifest []byte
	//go:embed GUIDE.md
	Guide string
)

// Handlers are the add-on's commands.
var Handlers = map[string]sdk.Handler{
	"look":   tv.Handler(look),
	"store":  tv.Handler(store),
	"switch": tv.Handler(change),
	"insist": tv.Handler(insist),
	"undo":   tv.Handler(undo),
}

type args struct {
	App string `json:"app"`
}

// googleSetup opens Google's own home screen again when that is off.
const googleSetup = "com.google.android.tungsten.setupwraith"

var errNotChanged = errors.New("this add-on has not changed the TV's home screen")

// pause is how long to wait between two looks at the TV's screen.
var pause = time.Second

// record says how to undo a change. An empty Home means that there is none.
type record struct {
	// Home is the home screen that the TV had.
	Home string `json:"home"`
	// New is the home screen that it has instead.
	New string `json:"new"`
	// Off are the apps that this add-on turned off.
	Off  []string  `json:"off"`
	Time time.Time `json:"time"`
}

func look(t *tv.TV, ctx context.Context, _ args) (any, error) {
	var r record
	if err := t.Load(&r); err != nil {
		return nil, err
	}
	home, err := t.Home(ctx)
	if err != nil {
		return nil, err
	}
	homes, err := t.Homes(ctx)
	if err != nil {
		return nil, err
	}
	installed := []string{}
	for _, h := range homes {
		installed = append(installed, tv.App(h))
	}
	out := map[string]any{"home": tv.App(home), "installed": installed}
	if r.Home != "" {
		off, err := t.Packages(ctx, "-d")
		if err != nil {
			return nil, err
		}
		// A system update can turn apps on again.
		backOn := slices.DeleteFunc(slices.Clone(r.Off), func(name string) bool { return off[name] })
		out["replaced"] = map[string]any{"home": tv.App(r.Home), "turnedOff": append([]string{}, r.Off...), "backOn": append([]string{}, backOn...), "time": r.Time}
	}
	return out, nil
}

// store shows an app in the TV's Play Store. The owner installs it there with
// the remote.
func store(t *tv.TV, ctx context.Context, a args) (any, error) {
	if !tv.PackageName.MatchString(a.App) {
		return nil, fmt.Errorf("%q is not a package name", a.App)
	}
	if _, err := t.Shell(ctx, "input keyevent KEYCODE_WAKEUP"); err != nil {
		return nil, err
	}
	out, err := t.Shell(ctx, "am start -a android.intent.action.VIEW -d 'market://details?id="+a.App+"'")
	if err != nil || strings.Contains(out, "Error") {
		return nil, errors.New("the TV has no Play Store that could open")
	}
	return map[string]any{"opened": a.App}, nil
}

// change makes an installed home screen the TV's own.
func change(t *tv.TV, ctx context.Context, a args) (any, error) {
	before, err := t.Home(ctx)
	if err != nil {
		return nil, err
	}
	if tv.App(before) == a.App {
		return nil, fmt.Errorf("%s already is the home screen", a.App)
	}
	homes, err := t.Homes(ctx)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(homes, func(h string) bool { return tv.App(h) == a.App })
	if i < 0 {
		return nil, fmt.Errorf("%q is not a home screen on this TV; nothing was changed", a.App)
	}
	next := homes[i]
	if homes = slices.Delete(homes, i, i+1); before == "" && len(homes) > 0 {
		before = homes[0] // the TV asks which one to use
	}
	if before == "" {
		return nil, errors.New("the TV has no home screen to come back to, so nothing was changed")
	}
	var old record
	if err := t.Load(&old); err != nil {
		return nil, err
	}
	r := old
	if r.Home == "" {
		r = record{Home: before, Time: time.Now().UTC()}
	}
	r.New = next
	return try(t, ctx, before, old, r, before, false)
}

// insist turns the old home screen off, for a TV that goes back to it.
func insist(t *tv.TV, ctx context.Context, _ args) (any, error) {
	var r record
	if err := t.Load(&r); err != nil {
		return nil, err
	}
	if r.Home == "" {
		return nil, errNotChanged
	}
	before, err := t.Home(ctx)
	if err != nil {
		return nil, err
	}
	if before == "" {
		before = r.Home
	}
	return try(t, ctx, before, r, r, r.Home, true)
}

// try makes r.New the home screen, and turns off rival if off says so or if the TV
// does not show the new one otherwise. If that does not work either, it brings
// back the home screen before and saves the record old.
func try(t *tv.TV, ctx context.Context, before string, old, r record, rival string, off bool) (any, error) {
	// The record is written before each change, so that an interrupted one can
	// still be undone.
	if err := t.Save(r); err != nil {
		return nil, fmt.Errorf("nothing was changed, because the undo record could not be saved: %w", err)
	}
	var err error
	if !off {
		t.Progress("Changing the home screen")
		err = use(t, ctx, r.New)
	}
	turnedOff := []string{}
	if ctx.Err() == nil && (off || err != nil) {
		// Some TVs insist on their own home screen for as long as it is on.
		t.Progress("Turning off the old home screen")
		if turnedOff, err = turnOff(t, ctx, tv.App(rival), &r); err == nil {
			err = use(t, ctx, r.New)
		}
	}
	if err == nil {
		return map[string]any{"home": tv.App(r.New), "turnedOff": turnedOff}, nil
	}

	t.Progress("Putting the old home screen back")
	ctx = context.WithoutCancel(ctx)
	if back := bringBack(t, ctx, before, turnedOff); back != nil {
		return nil, fmt.Errorf("%w. Putting the old home screen back also failed: %w", err, back)
	}
	return nil, errors.Join(fmt.Errorf("%w. The old home screen was put back", err), t.Save(old))
}

// turnOff turns off a home screen and what would open it again, and notes that in
// r before. It returns what it turned off.
func turnOff(t *tv.TV, ctx context.Context, home string, r *record) ([]string, error) {
	turnedOff := []string{}
	all, err := t.Packages(ctx, "")
	if err != nil {
		return turnedOff, err
	}
	off, err := t.Packages(ctx, "-d")
	if err != nil {
		return turnedOff, err
	}
	for _, name := range []string{home, googleSetup} {
		if !all[name] || off[name] {
			continue
		}
		if !slices.Contains(r.Off, name) {
			r.Off = append(slices.Clone(r.Off), name)
			if err := t.Save(r); err != nil {
				return turnedOff, err
			}
		}
		if err := t.Off(ctx, name); err == nil {
			turnedOff = append(turnedOff, name)
		} else if name == home {
			return turnedOff, err
		}
	}
	return turnedOff, nil
}

// undo brings back the home screen that the TV had before the first change.
func undo(t *tv.TV, ctx context.Context, _ args) (any, error) {
	var r record
	if err := t.Load(&r); err != nil {
		return nil, err
	}
	if r.Home == "" {
		return nil, errNotChanged
	}
	if err := bringBack(t, ctx, r.Home, r.Off); err != nil {
		return nil, err
	}
	if err := t.Save(record{}); err != nil {
		return nil, err
	}
	return map[string]any{"home": tv.App(r.Home), "turnedOn": append([]string{}, r.Off...)}, nil
}

// bringBack turns apps on and uses a home screen that was there before. Another
// add-on may have turned that off once it was no longer in use.
func bringBack(t *tv.TV, ctx context.Context, home string, off []string) error {
	var problems error
	if name := tv.App(home); !slices.Contains(off, name) {
		off = append(slices.Clone(off), name)
	}
	for _, name := range off {
		problems = errors.Join(problems, t.On(ctx, name))
	}
	return errors.Join(problems, set(t, ctx, home))
}

// set makes home the home screen and shows it.
func set(t *tv.TV, ctx context.Context, home string) error {
	t.Shell(ctx, "cmd package set-home-activity --user 0 "+home) // what counts is what the TV then uses
	if now, err := t.Home(ctx); err != nil {
		return err
	} else if tv.App(now) != tv.App(home) {
		return fmt.Errorf("the TV did not accept %s as its home screen", tv.App(home))
	}
	_, err := t.Shell(ctx, "input keyevent KEYCODE_WAKEUP; input keyevent KEYCODE_HOME")
	return err
}

// inFront matches the screen that the TV shows.
var inFront = regexp.MustCompile(`(?:[rR]esumedActivity|mFocusedApp)[=:].*?\s([\w.]+)/`)

// use sets home and checks that the TV really shows it. Some TVs accept a home
// screen and open their own all the same.
func use(t *tv.TV, ctx context.Context, home string) error {
	if err := set(t, ctx, home); err != nil {
		return err
	}
	for range 10 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
		out, err := t.Shell(ctx, "dumpsys activity activities")
		if err != nil {
			return err
		}
		// A new home screen may first ask for a permission.
		if m := inFront.FindStringSubmatch(out); m != nil && (m[1] == tv.App(home) || strings.HasSuffix(m[1], ".permissioncontroller")) {
			return nil
		}
	}
	return fmt.Errorf("the TV did not show %s", tv.App(home))
}
