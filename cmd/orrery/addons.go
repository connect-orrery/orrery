package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/connect-orrery/orrery/addons"
	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/mcp"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/state"
)

// runMCP serves an AI client on standard input and output.
func runMCP(ctx context.Context, _ []string, out output) int {
	s := &mcp.Server{Service: server.Call, Version: version}
	if err := s.Serve(ctx, os.Stdin, out.stdout); err != nil {
		fmt.Fprintln(out.stderr, "orrery:", err)
		return 1
	}
	return 0
}

type addonList struct {
	Addons  []addonhost.Manifest `json:"addons"`
	Devices []state.Device       `json:"devices"`
}

// findDevice asks the service for its devices and returns where its API has the
// one with a name.
func findDevice(ctx context.Context, name string) (path string, err error) {
	devices, err := listDevices(ctx)
	if err != nil {
		return "", err
	}
	for _, d := range devices {
		if strings.EqualFold(d.Name, name) {
			return "/v1/devices/" + url.PathEscape(d.ID), nil
		}
	}
	return "", fmt.Errorf("there is no device named %q", name)
}

func listDevices(ctx context.Context) ([]server.Device, error) {
	var list struct {
		Devices []server.Device `json:"devices"`
	}
	err := server.Call(ctx, http.MethodGet, "/v1/devices", nil, &list)
	return list.Devices, err
}

// runDiagnose says what slows down a device's stream.
func runDiagnose(ctx context.Context, pos []string, out output) int {
	if len(pos) != 1 {
		return out.fail(errors.New("use: orrery diagnose <device>"))
	}
	path, err := findDevice(ctx, pos[0])
	if err != nil {
		return out.fail(err)
	}
	var d server.StreamDiagnosis
	if err := server.Call(ctx, http.MethodGet, path+"/diagnosis", nil, &d); err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(d)
	}
	if d.Part == "" {
		fmt.Fprintln(out.stdout, "Not enough to go by yet. Stream for half a minute, then run this again.")
		return 0
	}
	when := "Streaming now"
	if d.Session.End != nil {
		when = "Last stream, " + d.Session.Start.Local().Format("2006-01-02 15:04")
	}
	fmt.Fprintf(out.stdout, "%s: %dx%d at %d frames per second\n", when, d.Session.Width, d.Session.Height, d.Session.FPS)
	out.writeChecks(d.Checks, "")
	return 0
}

func runDevice(ctx context.Context, pos []string, out output) int {
	if len(pos) == 1 && pos[0] == "list" {
		return printDevices(ctx, out)
	}
	if len(pos) >= 2 {
		path, err := findDevice(ctx, pos[1])
		if err != nil {
			return out.fail(err)
		}
		switch {
		case pos[0] == "connect" && len(pos) <= 3:
			body := map[string]string{}
			if len(pos) == 3 {
				body["address"] = pos[2]
			}
			var run server.Run
			if err := server.Call(ctx, http.MethodPost, path+"/connect", body, &run); err != nil {
				return out.fail(err)
			}
			return followRun(ctx, run, out)
		case pos[0] == "rename" && len(pos) == 3:
			return change(ctx, out, path+"/name", map[string]string{"name": pos[2]}, "Renamed "+pos[1]+" to "+pos[2]+".")
		case pos[0] == "stop" && len(pos) == 2:
			return change(ctx, out, path+"/disconnect", nil, pos[1]+" no longer streams.")
		case pos[0] == "remove" && len(pos) == 2:
			return change(ctx, out, path+"/remove", nil, "Removed "+pos[1]+".")
		}
	}
	return out.fail(errors.New("use: orrery device list | connect <name> [address] | stop <name> | rename <name> <new name> | remove <name>"))
}

func printDevices(ctx context.Context, out output) int {
	devices, err := listDevices(ctx)
	if err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(map[string]any{"devices": devices})
	}
	w := tabwriter.NewWriter(out.stdout, 0, 4, 2, ' ', 0)
	for _, d := range devices {
		state := "idle"
		if d.Active != nil {
			state = "streaming"
		} else if !d.Enabled {
			state = "blocked"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", d.Name, d.Role, state, d.Address)
	}
	w.Flush()
	return 0
}

func runAddon(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	device := fs.String("device", "", "name of the device to work on; run needs it when the add-on is installed for several")
	reason := fs.String("reason", "", "why a change is wanted")
	pos, err := parse(fs, args)
	if err != nil {
		return 2
	}
	switch {
	case len(pos) == 2 && pos[0] == "exec":
		if err := addons.Exec(ctx, pos[1], os.Stdin, out.stdout); err != nil {
			return out.fail(err)
		}
		return 0
	case len(pos) == 1 && pos[0] == "list":
		return listAddons(ctx, out)
	case len(pos) == 2 && (pos[0] == "install" || pos[0] == "uninstall"):
		return change(ctx, out, "/v1/addons/"+pos[0], map[string]string{"addon": pos[1], "device": *device}, fmt.Sprintf("%sed %s for %s.", pos[0], pos[1], *device))
	case len(pos) == 2 && pos[0] == "guide":
		return printGuide(ctx, pos[1], *device, out)
	case len(pos) == 2 && pos[0] == "check":
		return followRun(ctx, server.Run{ID: pos[1], State: server.RunRunning}, out)
	case len(pos) >= 3 && pos[0] == "run":
		req := server.RunRequest{Addon: pos[1], Command: pos[2], Device: *device, Reason: *reason}
		if req.Args, err = commandArgs(ctx, req, pos[3:]); err != nil {
			return out.fail(err)
		}
		var run server.Run
		if err := server.Call(ctx, http.MethodPost, "/v1/addons/runs", req, &run); err != nil {
			return out.fail(err)
		}
		return followRun(ctx, run, out)
	}
	return out.fail(errors.New("use: orrery addon list | install <id> --device N | uninstall <id> --device N | guide <id> | run <id> <command> [name=value ...] [--device N] [--reason TEXT] | check <request>"))
}

// findAddon asks the service for one add-on.
func findAddon(ctx context.Context, id string) (guidedAddon, error) {
	var list struct {
		Addons []guidedAddon `json:"addons"`
	}
	if err := server.Call(ctx, http.MethodGet, "/v1/addons", nil, &list); err != nil {
		return guidedAddon{}, err
	}
	for _, a := range list.Addons {
		if a.ID == id {
			return a, nil
		}
	}
	return guidedAddon{}, fmt.Errorf("there is no add-on %q", id)
}

type guidedAddon struct {
	addonhost.Manifest
	GuideText string `json:"guideText"`
}

// commandArgs turns name=value arguments into the JSON a command takes. The
// values of a list are separated by commas.
func commandArgs(ctx context.Context, req server.RunRequest, given []string) (json.RawMessage, error) {
	if len(given) == 0 {
		return nil, nil
	}
	a, err := findAddon(ctx, req.Addon)
	if err != nil {
		return nil, err
	}
	return parseArgs(a.Commands[req.Command], given)
}

func parseArgs(c addonhost.Command, given []string) (json.RawMessage, error) {
	args := map[string]any{}
	for _, g := range given {
		name, value, ok := strings.Cut(g, "=")
		if !ok {
			return nil, fmt.Errorf("%q is not name=value", g)
		}
		if c.Args[name].Type == addonhost.TypeStrings {
			args[name] = strings.Split(value, ",")
		} else {
			args[name] = value
		}
	}
	return json.Marshal(args)
}

// printGuide shows an AI how to do an add-on's job from the command line.
func printGuide(ctx context.Context, id, device string, out output) int {
	a, err := findAddon(ctx, id)
	if err != nil {
		return out.fail(err)
	}
	if a.GuideText == "" {
		return out.fail(fmt.Errorf("%s has no guide; its commands can be used directly", id))
	}
	exe, err := os.Executable()
	if err != nil {
		return out.fail(err)
	}
	text := a.GuideText + "\n## Commands\n\nRun these on this PC. In PowerShell, put & in front.\n\n"
	for _, id := range append([]string{a.ID}, a.Uses...) {
		used, err := findAddon(ctx, id)
		if err != nil {
			return out.fail(err)
		}
		text += commandHelp(exe, used.Manifest, device)
	}
	text += fmt.Sprintf("\nA command that changes the device waits for the owner to approve it in Orrery.\n"+
		"If it is still waiting after a minute it prints a request id. Follow it with:\n\n    \"%s\" addon check <request>\n", exe)
	fmt.Fprint(out.stdout, text)
	return 0
}

func commandHelp(exe string, m addonhost.Manifest, device string) string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(m.Commands)) {
		c := m.Commands[name]
		fmt.Fprintf(&b, "- %s:\n\n    \"%s\" addon run %s %s", c.Title, exe, m.ID, name)
		for _, arg := range slices.Sorted(maps.Keys(c.Args)) {
			value := "<text>"
			if c.Args[arg].Type == addonhost.TypeStrings {
				value = "<one>,<two>"
			}
			if c.Args[arg].Required {
				fmt.Fprintf(&b, " %s=%s", arg, value)
			} else {
				fmt.Fprintf(&b, " [%s=%s]", arg, value)
			}
		}
		if device != "" {
			fmt.Fprintf(&b, " --device %q", device)
		}
		if c.Writes {
			b.WriteString(` --reason "<what changes and why, in the owner's language>"`)
		}
		b.WriteString("\n\n")
	}
	return b.String()
}

// patience is how long a command waits for the owner before it hands back
// control. An AI's shell would stop it before long.
const patience = time.Minute

// followRun reports on a run until it ends.
func followRun(ctx context.Context, run server.Run, out output) int {
	shown, deadline := "", time.Now().Add(patience)
	for run.State == server.RunWaiting || run.State == server.RunRunning {
		note := run.Progress
		if run.State == server.RunWaiting {
			note = "Waiting for the owner to approve this in Orrery"
			if time.Now().After(deadline) {
				fmt.Fprintf(out.stdout, "Still waiting for approval. Nothing has changed yet. Check again with: orrery addon check %s\n", run.ID)
				return 0
			}
		}
		if note != "" && note != shown {
			fmt.Fprintln(out.stderr, note)
			shown = note
		}
		if err := server.Call(ctx, http.MethodGet, "/v1/addons/runs/"+url.PathEscape(run.ID)+"?wait=1", nil, &run); err != nil {
			return out.fail(err)
		}
	}
	if run.State != server.RunDone {
		if run.Error == "" {
			run.Error = "the request was " + string(run.State)
		}
		return out.fail(errors.New(run.Error))
	}
	return out.writeJSON(run.Result)
}

func listAddons(ctx context.Context, out output) int {
	var list addonList
	if err := server.Call(ctx, http.MethodGet, "/v1/addons", nil, &list); err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(map[string]any{"addons": list.Addons})
	}
	for _, a := range list.Addons {
		var on []string
		for _, d := range list.Devices {
			if slices.Contains(d.Addons, a.ID) {
				on = append(on, d.Name)
			}
		}
		where := "not installed"
		if len(on) > 0 {
			where = "installed for " + strings.Join(on, ", ")
		}
		fmt.Fprintf(out.stdout, "%s (%s)\n  %s\n", a.ID, where, a.Description)
	}
	return 0
}

func change(ctx context.Context, out output, path string, body any, done string) int {
	var result map[string]any
	if err := server.Call(ctx, http.MethodPost, path, body, &result); err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(result)
	}
	fmt.Fprintln(out.stdout, strings.ToUpper(done[:1])+done[1:])
	return 0
}
