package doctor

import (
	"fmt"
	"slices"
	"strings"
)

// harmless are the parts of a check's text that say nothing about who the owner
// is or where this host is.
var harmless = []string{"version", "minutes", "days", "port", "state", "origin"}

// Report describes this host for a public report of a problem. It holds no
// names, addresses or paths: what is not known to be harmless is left out.
// Devices are described by whoever calls it, by the same rule.
func Report(version string, in Input, checks []Check, devices []string) string {
	var b strings.Builder
	line := func(name, value string) {
		if value != "" {
			fmt.Fprintf(&b, "%-10s %s\n", name, value)
		}
	}
	line("Orrery", version)
	for _, f := range hostFacts() {
		line(f[0], f[1])
	}
	line("Engine", strings.TrimSpace(in.EngineName+" "+in.EngineVersion))
	if in.Tailnet.Installed {
		line("Tailscale", strings.TrimSpace(in.Tailnet.Version+" "+in.Tailnet.BackendState))
	}
	line("Used", string(in.Usage))
	for _, d := range devices {
		line("Device", d)
	}
	b.WriteString("\n")
	for _, c := range checks {
		var pairs []string
		for name, value := range c.Args {
			if !slices.Contains(harmless, name) {
				value = "…"
			}
			pairs = append(pairs, "{"+name+"}", value)
		}
		fmt.Fprintf(&b, "%-4s %s: %s\n", c.Level, c.ID, strings.NewReplacer(pairs...).Replace(c.SummaryText))
	}
	return b.String()
}
