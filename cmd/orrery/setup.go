package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"strings"

	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/update"
)

func runSetup(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	usage := fs.String("for", "", "where you stream: home, or anywhere (also turns Tailscale on)")
	replace := fs.Bool("replace-engine", false, "with --yes, let Vibepollo take the place of Sunshine or Apollo; their settings and paired devices stay")
	return runPlan(ctx, fs, args, out, setup.SetupPlan, "Setup", &choices{usage, replace})
}

func runMobileData(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runPlan(ctx, fs, args, out, setup.MobileDataPlan, "Setup", nil)
}

func runTailscale(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runPlan(ctx, fs, args, out, setup.TailscalePlan, "Setup", nil)
}

func runLine(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runPlan(ctx, fs, args, out, setup.LinePlan, "Setup", nil)
}

// runSelfUpdate needs administrator rights. Orrery's settings ask for
// them and run it.
func runSelfUpdate(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 || pos[0] != "on" && pos[0] != "off" {
		fmt.Fprintln(out.stderr, "usage: orrery self-update <on|off>")
		return 2
	}
	if err := update.SetUnattended(ctx, pos[0] == "on"); err != nil {
		return out.fail(err)
	}
	return 0
}

func runUninstall(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	goes := fs.Bool("engine-goes", false, "do not restart the engine, which is uninstalled next")
	return runPlan(ctx, fs, args, out, func(h setup.Host, r *setup.Run) []setup.Step {
		r.EngineGoes = *goes
		return setup.UninstallPlan(h, r)
	}, "Uninstall", nil)
}

// choices are what the owner decides about a setup.
type choices struct {
	usage         *string
	replaceEngine *bool
}

func runPlan(ctx context.Context, fs *flag.FlagSet, args []string, out output, plan setup.Planner, verb string, owners *choices) int {
	dryRun := fs.Bool("dry-run", false, "show what would change without changing anything")
	yes := fs.Bool("yes", false, "apply every step without asking")
	admin := fs.Bool("admin-steps", false, "skip the steps that work without administrator rights")
	progress := fs.Bool("progress", false, "with --yes, print only the ID of each step as it starts and of those left to you, for the installer")
	owner := fs.String("owner", "", "stop unless the Windows account with this SID runs this, for Orrery's own use")
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	if me, err := user.Current(); *owner != "" && (err != nil || me.Uid != *owner) {
		return out.fail(errors.New("another Windows account set Orrery up on this PC"))
	}
	sys := setup.OS{}
	observe := func(ctx context.Context) (setup.Host, error) { return setup.Observe(ctx, sys) }
	run := &setup.Run{Sys: sys}
	if owners != nil {
		run.Usage = state.Usage(*owners.usage)
		if run.Usage != "" && !run.Usage.Valid() {
			return out.fail(fmt.Errorf("--for must be home or anywhere, not %q", run.Usage))
		}
		// Without --yes the owner is asked before each step.
		run.ReplaceEngine = *owners.replaceEngine || !*yes
	}

	if *dryRun {
		h, err := observe(ctx)
		if err != nil {
			return out.fail(err)
		}
		steps := plan(h, run)
		if *out.json {
			return out.writeJSON(map[string]any{"steps": steps})
		}
		printSteps(out.stdout, steps)
		return 0
	}
	if *out.json && !*yes {
		return out.fail(errors.New("--json needs --yes or --dry-run, because it cannot ask before each step"))
	}

	in := bufio.NewReader(os.Stdin)
	opts := setup.Options{AdminSteps: *admin, Started: func(s setup.Step) {
		switch {
		case *progress:
			fmt.Fprintln(out.stdout, "step", s.ID)
		case !*out.json:
			fmt.Fprintln(out.stdout, "==>", s.Title)
		}
	}}
	if owners != nil && run.Usage == "" && !*yes {
		h, err := observe(ctx)
		if err != nil {
			return out.fail(err)
		}
		if h.State.Usage == "" {
			run.Usage = askUsage(out.stdout, in)
		}
	}
	if !*yes {
		opts.Confirm = func(s setup.Step) bool { return confirm(out.stdout, in, s) }
	}
	manual, err := setup.Execute(ctx, run, observe, plan, opts)
	if err != nil {
		return out.fail(err)
	}
	if *progress {
		for _, s := range manual {
			fmt.Fprintln(out.stdout, "manual", s.ID)
		}
		return 0
	}
	if *out.json {
		return out.writeJSON(map[string]any{"done": true, "manual": manual})
	}
	fmt.Fprintf(out.stdout, "%s finished.\n", verb)
	for _, s := range manual {
		fmt.Fprintf(out.stdout, "Still to do yourself: %s. %s\n", s.Title, s.Detail)
	}
	if owners != nil {
		fmt.Fprintln(out.stdout, "Next, open Orrery from the Start menu and choose Add a device. It guides you through your TV, phone or another PC.")
	}
	return 0
}

// askUsage asks where the owner streams. Anything but a clear second choice
// means home, which installs less.
func askUsage(w io.Writer, in *bufio.Reader) state.Usage {
	fmt.Fprint(w, "Where will you use it?\n"+
		"  1. At home only. Your screens need nothing but Moonlight.\n"+
		"  2. At home and away. Also turns Tailscale on, which you sign in to on this PC and on your phone.\n"+
		"You can change this later in Orrery. Choose 1 or 2 [1]: ")
	line, _ := in.ReadString('\n')
	if strings.TrimSpace(line) == "2" {
		return state.UsageAnywhere
	}
	return state.UsageHome
}

func printSteps(w io.Writer, steps []setup.Step) {
	for _, s := range steps {
		mark := "todo"
		switch {
		case s.Done:
			mark = "done"
		case s.Manual:
			mark = "you "
		}
		fmt.Fprintf(w, "[%s] %s\n", mark, s.Title)
		if s.Detail != "" && !s.Done {
			fmt.Fprintf(w, "       %s\n", s.Detail)
		}
	}
}

func confirm(w io.Writer, in *bufio.Reader, s setup.Step) bool {
	fmt.Fprintf(w, "%s\n", s.Title)
	if s.Detail != "" {
		fmt.Fprintf(w, "  %s\n", s.Detail)
	}
	fmt.Fprint(w, "Apply this step? [y/N] ")
	line, _ := in.ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}
