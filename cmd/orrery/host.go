package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/tailnet"
)

func runStatus(ctx context.Context, _ []string, out output) int {
	in := doctor.Gather(ctx)
	if *out.json {
		v := map[string]any{"version": version, "tailnet": in.Tailnet}
		if in.TailnetErr != nil {
			v["tailnetError"] = in.TailnetErr.Error()
		}
		if in.EngineErr != nil {
			v["engineError"] = in.EngineErr.Error()
		} else {
			v["engine"] = in.Engine
		}
		return out.writeJSON(v)
	}

	w := out.stdout
	switch s := in.Tailnet; {
	case !s.Installed:
		fmt.Fprintln(w, "Tailscale  not installed")
	case in.TailnetErr != nil:
		fmt.Fprintln(w, "Tailscale  not responding:", in.TailnetErr)
	default:
		fmt.Fprintf(w, "Tailscale  %s  %s  %s  (%d peers)\n", strings.ToLower(s.BackendState), strings.TrimSuffix(s.DNSName, "."), strings.Join(s.IPs, " "), s.Peers)
	}
	if in.EngineErr != nil {
		fmt.Fprintf(w, "Engine     not reachable on port %d\n", in.EnginePort)
	} else {
		fmt.Fprintf(w, "Engine     running  %s  %s\n", in.Engine.HostName, in.Engine.AppVersion)
	}
	return 0
}

func runDoctor(ctx context.Context, _ []string, out output) int {
	_, checks := doctor.Examine(ctx)
	if *out.json {
		out.writeJSON(map[string]any{"checks": checks})
	} else {
		out.writeChecks(checks, "fix: ")
	}
	if doctor.Failed(checks) {
		return 1
	}
	return 0
}

// runReport prints what helps others to find a problem. The service knows the
// devices too, but a report also has to work when that is the problem.
func runReport(ctx context.Context, _ []string, out output) int {
	var report struct {
		Text string `json:"text"`
	}
	if err := server.Call(ctx, http.MethodGet, "/v1/report", nil, &report); err != nil {
		in, checks := doctor.Examine(ctx)
		report.Text = doctor.Report(version, in, checks, nil) + "fail service: Orrery is not running.\n"
	}
	if *out.json {
		return out.writeJSON(report)
	}
	fmt.Fprint(out.stdout, report.Text)
	return 0
}

// writeChecks prints checks, with label in front of what to do.
func (o output) writeChecks(checks []doctor.Check, label string) {
	levels := map[doctor.Level]string{doctor.OK: "OK  ", doctor.Warn: "WARN", doctor.Fail: "FAIL"}
	for _, c := range checks {
		fmt.Fprintf(o.stdout, "%s  %s\n", levels[c.Level], c.Summary)
		if c.Fix != "" {
			fmt.Fprintf(o.stdout, "      %s%s\n", label, c.Fix)
		}
	}
}

// aclHelp says what to do with the policy. A tailnet starts with a rule that
// allows everything, and next to that one no other rule changes anything.
const aclHelp = `These rules let your devices and your guests reach the streaming ports of this PC, and only you Orrery's page.

1. Open https://login.tailscale.com/admin/acls and find the rule that allows everything. It has "*" as its src and its dst.
2. Put these sections in its place. If you keep it, they change nothing, because Tailscale adds all rules up.
3. Add a rule for everything else that your devices use among each other, such as a NAS. What no rule names stops working.

The tests at the end fail as long as the old rule or another one opens more of this PC. Tailscale does not save the file then.

`

func runACL(ctx context.Context, _ []string, out output) int {
	s, err := tailnet.Query(ctx)
	if err != nil {
		return out.fail(err)
	}
	if !s.Running() {
		return out.fail(fmt.Errorf("this host is not connected to a tailnet"))
	}
	config, _ := engine.FindConfig() // without one the ports are the usual ones
	policy, err := tailnet.HostPolicy(s.IPs, config.Port(), owners(s))
	if err != nil {
		return out.fail(err)
	}
	data, err := policy.JSON()
	if err != nil {
		return out.fail(err)
	}
	if !*out.json {
		fmt.Fprint(out.stderr, aclHelp)
	}
	fmt.Fprintln(out.stdout, string(data))
	return 0
}
