package tailnet

import (
	"context"
	"encoding/json"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"time"
)

// Route is how this host reaches a device on the tailnet.
type Route struct {
	Device string `json:"device"`
	// Near means the device is on this host's own network.
	Near bool `json:"near"`
	// Relay means the traffic takes a detour over a Tailscale server.
	Relay bool `json:"relay"`
	// V6 is whether the device had an IPv6 address that the internet knows. It is
	// only looked for on a detour, and nil if Tailscale did not say.
	V6 *bool `json:"v6,omitempty"`
	// Delay is the time there and back, or 0 if the device did not answer.
	Delay time.Duration `json:"delay"`
}

// streamRate is more than anything but a stream sends, in bytes per second.
const streamRate = 100 << 10

type traffic struct {
	DNSName string
	CurAddr string
	Relay   string
	TxBytes int64
	// TailscaleIPs are the addresses in the tailnet.
	TailscaleIPs []string
}

func parseTraffic(data []byte) map[string]traffic {
	var status struct{ Peer map[string]traffic }
	json.Unmarshal(data, &status)
	return status.Peer
}

// streaming returns the device that was sent the most between two looks, if
// that was enough for a stream.
func streaming(before, after map[string]traffic, d time.Duration) (traffic, bool) {
	var best traffic
	most := int64(d.Seconds() * streamRate)
	found := false
	for k, p := range after {
		if b, ok := before[k]; ok && p.TxBytes-b.TxBytes >= most {
			best, most, found = p, p.TxBytes-b.TxBytes, true
		}
	}
	return best, found
}

// near reports whether a device reached at addr is on a home network.
func near(addr string) bool {
	a, err := netip.ParseAddrPort(addr)
	return err == nil && (a.Addr().IsPrivate() || a.Addr().IsLinkLocalUnicast())
}

// hasV6 reports whether a device, as whois describes it, has an IPv6 address that
// the internet knows, or nil if its addresses are missing.
func hasV6(whois []byte) *bool {
	var raw struct{ Node struct{ Endpoints []string } }
	if json.Unmarshal(whois, &raw) != nil || len(raw.Node.Endpoints) == 0 {
		return nil
	}
	return new(slices.ContainsFunc(raw.Node.Endpoints, func(s string) bool {
		a, err := netip.ParseAddrPort(s)
		return err == nil && a.Addr().Is6() && !a.Addr().Is4In6() && a.Addr().IsGlobalUnicast() && !a.Addr().IsPrivate()
	}))
}

var pongDelay = regexp.MustCompile(` in (\d+)ms`)

// StreamRoute returns the route of the stream this host sends over the
// tailnet now. ok is false if it sends none, as with a device at home.
func StreamRoute(ctx context.Context) (r Route, ok bool) {
	look := func() map[string]traffic {
		out, _ := run(ctx, "status", "--json")
		return parseTraffic(out)
	}
	const apart = 2 * time.Second
	before, start := look(), time.Now()
	select {
	case <-ctx.Done():
		return Route{}, false
	case <-time.After(apart):
	}
	p, ok := streaming(before, look(), time.Since(start))
	if !ok {
		return Route{}, false
	}
	r = Route{Device: p.DNSName, Near: near(p.CurAddr), Relay: p.CurAddr == "" && p.Relay != ""}
	if r.Relay && len(p.TailscaleIPs) > 0 {
		out, _ := run(ctx, "whois", "--json", p.TailscaleIPs[0])
		r.V6 = hasV6(out)
	}
	out, _ := run(ctx, "ping", "--c", "1", "--until-direct=false", "--timeout", "3s", p.DNSName)
	if m := pongDelay.FindSubmatch(out); m != nil {
		ms, _ := strconv.Atoi(string(m[1]))
		r.Delay = time.Duration(ms) * time.Millisecond
	}
	return r, true
}
