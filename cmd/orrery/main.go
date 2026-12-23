// Command orrery manages streaming from one host to every screen in the home.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/server"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `Usage: orrery <command> [flags]

Commands:
  status                        Show the tailnet and streaming engine state
  doctor                        Check that this host is set up correctly
  report                        Print details for a public report of a problem, without names or addresses
  pair <PIN> --name N [--role R] Finish pairing a Moonlight client and set its permissions
  clients                       List paired clients and their permissions
  role <client> <role>          Replace a paired client's permissions with a role's
  lock                          Block every client and end their sessions
  unlock                        Re-enable the clients lock blocked
  device <list|connect|stop|rename|remove>  Manage your devices; stop ends its stream
  diagnose <device>             Say why a device's stream is slow: this PC, the network or the device
  addon <list|install|uninstall|guide|run|check>  Manage and run add-ons
  mcp                           Let an AI client use Orrery (Model Context Protocol)
  acl                           Print a Tailscale policy for the streaming ports and the panel
  setup [--for home|anywhere]   Install and configure what this PC needs; --dry-run only shows it
  mobile-data                   Let phones on mobile data reach the engine
  tailscale                     Turn on the Tailscale that comes with Orrery
  line                          Let phones with a key, without Tailscale, through Windows' firewall
  self-update <on|off>          Let the owner's phone update and repair this host without a permission prompt
  uninstall                     Undo setup's changes to the engine
  desktop [background|add]      Open the desktop app (Windows only)
  serve                         Run the background service (local API and tailnet panel)
  hook <session-start|session-end>  Report a session event (called by the engine)
  version                       Print the Orrery version

Every command accepts --json for machine-readable output.
`

// command is one subcommand. It receives its own flag set so it can add
// flags before parsing.
type command func(ctx context.Context, fs *flag.FlagSet, args []string, out output) int

// plain is a command without flags of its own. do gets what else is on the command
// line.
func plain(do func(ctx context.Context, pos []string, out output) int) command {
	return func(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
		pos, err := parse(fs, args)
		if err != nil {
			return 2
		}
		return do(ctx, pos, out)
	}
}

var commands = map[string]command{
	"status":      plain(runStatus),
	"doctor":      plain(runDoctor),
	"report":      plain(runReport),
	"pair":        runPair,
	"clients":     plain(runClients),
	"role":        plain(runRole),
	"lock":        lockCommand(server.Lock, "Blocked"),
	"unlock":      lockCommand(server.Unlock, "Re-enabled"),
	"device":      plain(runDevice),
	"diagnose":    plain(runDiagnose),
	"addon":       runAddon,
	"mcp":         plain(runMCP),
	"acl":         plain(runACL),
	"setup":       runSetup,
	"mobile-data": runMobileData,
	"line":        runLine,
	"tailscale":   runTailscale,
	"uninstall":   runUninstall,
	"self-update": runSelfUpdate,
	"serve":       plain(runServe),
	"hook":        runHook,
	"version":     plain(runVersion),
}

// output carries the writers and the --json choice to a command.
type output struct {
	stdout, stderr io.Writer
	json           *bool
}

func (o output) writeJSON(v any) int {
	enc := json.NewEncoder(o.stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return 1
	}
	return 0
}

func (o output) fail(err error) int {
	if *o.json {
		o.writeJSON(map[string]string{"error": err.Error()})
	} else {
		fmt.Fprintln(o.stderr, "orrery:", err)
	}
	return 1
}

func main() {
	if code, ok := proc.RunOutside(); ok {
		os.Exit(code)
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	name := args[0]
	if name == "help" || name == "-h" || name == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "orrery: unknown command %q\n\n%s", name, usage)
		return 2
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := output{stdout: stdout, stderr: stderr, json: fs.Bool("json", false, "print machine-readable JSON")}

	ctx := context.Background()
	if !slices.Contains([]string{"desktop", "serve", "setup", "mobile-data", "line", "tailscale", "uninstall", "device", "addon", "mcp"}, name) {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}
	return cmd(ctx, fs, args[1:], out)
}

// parse parses flags that may appear before or after positional arguments and
// returns the positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

func runVersion(_ context.Context, _ []string, out output) int {
	if *out.json {
		return out.writeJSON(map[string]string{"version": version})
	}
	fmt.Fprintln(out.stdout, "orrery", version)
	return 0
}
