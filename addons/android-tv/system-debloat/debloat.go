// Package systemdebloat is the android-tv/system-debloat add-on. Its guide
// tells an AI how to choose the apps; this code decides what may be turned off
// and remembers how to undo it.
package systemdebloat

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
	"status":  tv.Handler(status),
	"verify":  tv.Handler(verify),
	"disable": tv.Handler(disable),
	"restore": tv.Handler(restore),
}

const (
	maxBatch  = 10
	moonlight = "com.limelight"
)

// protected lists packages a TV does not work properly without. A name ending
// in a dot covers everything under it.
var protected = []string{
	"android.", "com.android.systemui", "com.android.settings", "com.android.tv.settings",
	"com.android.providers.", "com.android.shell", "com.android.bluetooth", "com.android.networkstack",
	"com.android.networkstack.", "com.android.wifi.", "com.android.captiveportallogin", "com.android.permissioncontroller",
	"com.android.packageinstaller", "com.android.keychain", "com.android.certinstaller", "com.android.location.fused",
	"com.android.externalstorage", "com.android.webview", "com.android.vending", "com.android.se", "com.android.server.",
	"com.android.ext.", "com.android.tv.remote.service", "com.google.android.gms", "com.google.android.gsf",
	"com.google.android.webview", "com.google.android.packageinstaller", "com.google.android.permissioncontroller",
	"com.google.android.networkstack", "com.google.android.networkstack.", "com.google.android.ext.",
	"com.google.android.modulemetadata", "com.google.android.tv.remote.service", "com.google.android.tv.frameworkpackagestubs",
	"com.tcl.ttvs", // system updates
	moonlight,
}

// vendorCore matches the parts of any maker's software that run the remote,
// the inputs, the settings and updates, whatever the maker calls itself.
var vendorCore = regexp.MustCompile(`(?i)(system\.?server|tv_?input|settings|provider|rcu|remote|bluetooth|factory|update|\bota\b|firmware|hdmi|\bcec\b|tuner|audio)|^com\.\w+\.tv$`)

func isProtected(name string) bool {
	if vendorCore.MatchString(name) {
		return true
	}
	return slices.ContainsFunc(protected, func(p string) bool {
		return name == p || strings.HasSuffix(p, ".") && strings.HasPrefix(name, p)
	})
}

type args struct {
	Packages []string `json:"packages"`
}

// journalEntry is an app this add-on turned off.
type journalEntry struct {
	Package string    `json:"package"`
	Time    time.Time `json:"time"`
}

// status lists the apps this add-on turned off, oldest first.
func status(t *tv.TV, ctx context.Context, _ args) (any, error) {
	var entries []journalEntry
	if err := t.Load(&entries); err != nil {
		return nil, err
	}
	off, err := t.Packages(ctx, "-d")
	if err != nil {
		return nil, err
	}
	type row struct {
		journalEntry
		// BackOn means something else, such as a system update, turned the
		// app on again.
		BackOn bool `json:"backOn,omitempty"`
	}
	rows := []row{}
	for _, e := range entries {
		rows = append(rows, row{e, !off[e.Package]})
	}
	return map[string]any{"turnedOff": rows}, nil
}

var component = regexp.MustCompile(`([A-Za-z][\w]*(?:\.\w+)+)/`)

// Health is what must keep working on the TV.
type Health struct {
	OK        bool     `json:"ok"`
	Launcher  string   `json:"launcher"`
	Keyboard  string   `json:"keyboard"`
	Moonlight string   `json:"moonlight"`
	Problems  []string `json:"problems,omitempty"`
}

func health(t *tv.TV, ctx context.Context) (Health, error) {
	h := Health{Moonlight: "not installed"}
	home, err := t.Home(ctx)
	if err != nil {
		return h, err
	}
	if h.Launcher = tv.App(home); home == "" {
		h.Problems = append(h.Problems, "no home screen")
	}
	out, err := t.Shell(ctx, "settings get secure default_input_method")
	if err != nil {
		return h, err
	}
	if m := component.FindStringSubmatch(out); m != nil {
		h.Keyboard = m[1]
	}
	all, err := t.Packages(ctx, "")
	if err != nil {
		return h, err
	}
	off, err := t.Packages(ctx, "-d")
	if err != nil {
		return h, err
	}
	if h.Keyboard != "" && (!all[h.Keyboard] || off[h.Keyboard]) {
		h.Problems = append(h.Problems, "the keyboard is off")
	}
	if all[moonlight] {
		h.Moonlight = "ready"
		if off[moonlight] {
			h.Moonlight = "off"
			h.Problems = append(h.Problems, "Moonlight is off")
		}
	}
	h.OK = len(h.Problems) == 0
	return h, nil
}

func verify(t *tv.TV, ctx context.Context, _ args) (any, error) { return health(t, ctx) }

// disable turns off a batch of apps and puts the batch back when the TV is not
// healthy afterwards.
func disable(t *tv.TV, ctx context.Context, a args) (any, error) {
	packages := a.Packages
	if len(packages) == 0 || len(packages) > maxBatch {
		return nil, fmt.Errorf("turn off between 1 and %d apps at a time", maxBatch)
	}
	before, err := health(t, ctx)
	if err != nil {
		return nil, err
	}
	if !before.OK {
		return nil, fmt.Errorf("the TV already has a problem (%s), so nothing was changed", strings.Join(before.Problems, ", "))
	}
	// TV inputs, such as the HDMI ports, are ordinary apps on many models.
	out, err := t.Shell(ctx, "dumpsys tv_input")
	if err != nil {
		return nil, err
	}
	inUse := map[string]string{before.Launcher: "the home screen", before.Keyboard: "the keyboard"}
	for _, m := range component.FindAllStringSubmatch(out, -1) {
		inUse[m[1]] = "a TV input"
	}
	all, err := t.Packages(ctx, "")
	if err != nil {
		return nil, err
	}
	off, err := t.Packages(ctx, "-d")
	if err != nil {
		return nil, err
	}
	var batch []string
	for _, p := range packages {
		switch {
		case !tv.PackageName.MatchString(p):
			return nil, fmt.Errorf("%q is not a package name; nothing was changed", p)
		case isProtected(p):
			return nil, fmt.Errorf("%s is protected because the TV needs it; nothing was changed", p)
		case inUse[p] != "":
			return nil, fmt.Errorf("%s is %s; nothing was changed", p, inUse[p])
		case !all[p]:
			return nil, fmt.Errorf("%s is not on this TV; nothing was changed", p)
		case !off[p] && !slices.Contains(batch, p):
			batch = append(batch, p)
		}
	}

	// The journal is written first, so that an interrupted batch can still
	// be undone.
	var entries []journalEntry
	if err := t.Load(&entries); err != nil {
		return nil, err
	}
	for _, p := range batch {
		if !slices.ContainsFunc(entries, func(e journalEntry) bool { return e.Package == p }) {
			entries = append(entries, journalEntry{Package: p, Time: time.Now().UTC()})
		}
	}
	if err := t.Save(entries); err != nil {
		return nil, fmt.Errorf("nothing was changed, because the undo record could not be saved: %w", err)
	}
	var failed error
	for _, p := range batch {
		t.Progress("Turning off " + p)
		if failed = t.Off(ctx, p); failed != nil {
			break
		}
	}
	after, err := health(t, ctx)
	if failed == nil && err == nil && !after.OK {
		failed = fmt.Errorf("the TV was not healthy afterwards (%s)", strings.Join(after.Problems, ", "))
	}
	if failed = errors.Join(failed, err); failed != nil {
		if _, err := restore(t, context.WithoutCancel(ctx), args{batch}); err != nil {
			return nil, fmt.Errorf("%w. Turning the batch back on also failed: %w", failed, err)
		}
		return nil, fmt.Errorf("%w. The whole batch was turned back on", failed)
	}
	return map[string]any{"turnedOff": append([]string{}, batch...), "health": after}, nil
}

// restore turns apps back on: the named ones, or all this add-on turned off. It
// forgets those that are no longer on the TV.
// It never touches an app it did not turn off.
func restore(t *tv.TV, ctx context.Context, a args) (any, error) {
	packages := a.Packages
	var entries []journalEntry
	if err := t.Load(&entries); err != nil {
		return nil, err
	}
	for _, p := range packages {
		if !slices.ContainsFunc(entries, func(e journalEntry) bool { return e.Package == p }) {
			return nil, fmt.Errorf("%q was not turned off by this add-on; nothing was changed", p)
		}
	}
	all, err := t.Packages(ctx, "")
	if err != nil {
		return nil, err
	}
	restored, gone := []string{}, []string{}
	var left []journalEntry
	var failed []string
	for _, e := range entries {
		if len(packages) > 0 && !slices.Contains(packages, e.Package) {
			left = append(left, e)
			continue
		}
		if !all[e.Package] {
			gone = append(gone, e.Package) // the owner uninstalled it
			continue
		}
		t.Progress("Turning on " + e.Package)
		if t.On(ctx, e.Package) != nil {
			failed = append(failed, e.Package)
			left = append(left, e)
			continue
		}
		restored = append(restored, e.Package)
	}
	if err := t.Save(left); err != nil {
		return nil, err
	}
	if len(failed) > 0 {
		return nil, fmt.Errorf("these apps could not be turned back on: %s", strings.Join(failed, ", "))
	}
	out := map[string]any{"turnedOn": restored}
	if len(gone) > 0 {
		out["gone"] = gone
	}
	return out, nil
}
