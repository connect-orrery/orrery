// Package tv is what the add-ons that change an Android TV have in common.
package tv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/drivers/adb"
	"github.com/connect-orrery/orrery/sdk"
)

// PackageName matches the name of an app, which is safe to put into a command.
var PackageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

// HomeIntent is how commands name the home screen.
const HomeIntent = "-a android.intent.action.MAIN -c android.intent.category.HOME"

// component matches a line that is an app and one of its screens.
var component = regexp.MustCompile(`(?m)^\s*([\w.]+/[\w.$]+)\s*$`)

// TV is the device being worked on.
type TV struct {
	Shell    func(ctx context.Context, command string) (string, error)
	Progress func(string)
	// Journal is the file that says how to undo what the add-on changed.
	Journal string
}

// Connect connects to the device of a request.
func Connect(ctx context.Context, req sdk.Request, progress func(string)) (*adb.Device, error) {
	if req.Device == nil || req.Device.Address == "" {
		return nil, errors.New("no device address was given")
	}
	progress("Connecting to " + req.Device.Name)
	return adb.Connect(ctx, req.Device.Address, func() {
		progress("Accept the debugging prompt on " + req.Device.Name)
	})
}

// Handler connects to the device of a request and runs do on it. A is what the
// command takes.
func Handler[A any](do func(t *TV, ctx context.Context, args A) (any, error)) sdk.Handler {
	return func(ctx context.Context, req sdk.Request, progress func(string)) (any, error) {
		var args A
		if len(req.Args) > 0 {
			if err := json.Unmarshal(req.Args, &args); err != nil {
				return nil, err
			}
		}
		d, err := Connect(ctx, req, progress)
		if err != nil {
			return nil, err
		}
		defer d.Close()
		serial, err := Serial(ctx, d.Shell)
		if err != nil {
			return nil, err
		}
		if serial == "" {
			return nil, errors.New("the TV did not give its serial number, so changes could not be undone later")
		}
		return do(&TV{Shell: d.Shell, Progress: progress, Journal: filepath.Join(req.DataDir, serial+".json")}, ctx, args)
	}
}

// Serial is the serial number, which unlike the address stays with the TV. It is
// empty if the TV has none.
func Serial(ctx context.Context, shell func(context.Context, string) (string, error)) (string, error) {
	out, err := shell(ctx, "getprop ro.serialno")
	return regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(out, ""), err
}

// Load reads the journal into v, which stays as it is if there is none.
func (t *TV) Load(v any) error {
	data, err := os.ReadFile(t.Journal)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// Save replaces the journal with v.
func (t *TV) Save(v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return state.WriteFile(t.Journal, data)
}

// Apps names the installed apps and says which of them are on.
func (t *TV) Apps(ctx context.Context) (map[string]bool, error) {
	all, err := t.Shell(ctx, "pm list packages")
	if err != nil {
		return nil, err
	}
	off, err := t.Shell(ctx, "pm list packages -d")
	if err != nil {
		return nil, err
	}
	apps := map[string]bool{}
	for _, name := range Packages(all) {
		apps[name] = true
	}
	for _, name := range Packages(off) {
		apps[name] = false
	}
	return apps, nil
}

// Packages returns the names in a list of packages.
func Packages(list string) []string {
	names := []string{}
	for line := range strings.Lines(list) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "package:"); ok {
			names = append(names, name)
		}
	}
	return names
}

// Off turns an app off, and On turns it back on.
func (t *TV) Off(ctx context.Context, name string) error {
	if out, err := t.Shell(ctx, "pm disable-user --user 0 "+name); err != nil || !strings.Contains(out, "disabled") {
		return fmt.Errorf("the TV refused to turn off %s", name)
	}
	return nil
}

// On turns an app back on.
func (t *TV) On(ctx context.Context, name string) error {
	if out, err := t.Shell(ctx, "pm enable --user 0 "+name); err != nil || !strings.Contains(out, "enabled") {
		return fmt.Errorf("the TV refused to turn on %s", name)
	}
	return nil
}

// Homes lists every home screen that is on, as an app and its screen, such as
// "com.example.home/.Main".
func (t *TV) Homes(ctx context.Context) ([]string, error) {
	return t.components(ctx, "cmd package query-activities --brief "+HomeIntent)
}

// Home is the home screen that the TV shows. It is empty if there is none, or if
// the TV would ask which one to use.
func (t *TV) Home(ctx context.Context) (string, error) {
	found, err := t.components(ctx, "cmd package resolve-activity --brief "+HomeIntent)
	if err != nil || len(found) == 0 {
		return "", err
	}
	return found[0], nil
}

func (t *TV) components(ctx context.Context, command string) ([]string, error) {
	out, err := t.Shell(ctx, command)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, m := range component.FindAllStringSubmatch(strings.ReplaceAll(out, "\r", ""), -1) {
		// Android shows its own question or an empty page while it has no
		// home screen.
		if App(m[1]) != "android" && !strings.HasSuffix(m[1], "FallbackHome") {
			found = append(found, m[1])
		}
	}
	return found, nil
}

// App is the app that a component belongs to.
func App(component string) string {
	name, _, _ := strings.Cut(component, "/")
	return name
}
