package server

import (
	"errors"
	"maps"
	"math"
	"net"
	"net/http"
	"net/netip"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/qr"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// Links are the outside pages the panel's device guide points to.
var Links = map[string]string{
	"moonlight": "https://moonlight-stream.org",
	"tailscale": tailnet.DownloadURL,
	// The apps' own pages in the stores of phones.
	"moonlight-android": "https://play.google.com/store/apps/details?id=com.limelight",
	"moonlight-iphone":  "https://apps.apple.com/app/id1000551566",
	"tailscale-android": "https://play.google.com/store/apps/details?id=com.tailscale.ipn",
	"tailscale-iphone":  "https://apps.apple.com/app/id1470499037",
	// The makers' newest files for Android devices without Google Play.
	"moonlight-apk": "https://github.com/moonlight-stream/moonlight-android/releases/latest/download/app-nonRoot-release.apk",
	// The same Moonlight from F-Droid, for mainland China, where GitHub does not
	// always answer. A workflow checks every week that it is still the right file.
	"moonlight-mirror": "https://mirror.nju.edu.cn/fdroid/repo/com.limelight_315.apk",
	"tailscale-apk":    "https://pkgs.tailscale.com/stable/tailscale-android-universal-latest.apk",
	"amneziawg":        "https://apps.apple.com/app/id6478942365",
	"apple-account":    "https://support.apple.com/108647",
	"tailscale-dns":    tailnet.DNSSettingsURL,
	"tailscale-share":  tailnet.MachinesURL,
	"releases":         "https://github.com/connect-orrery/orrery/releases/latest",
	"issues":           "https://github.com/connect-orrery/orrery/issues",
	"report":           "https://github.com/connect-orrery/orrery/issues/new?template=bug.yml",
	"repository":       "https://github.com/connect-orrery/orrery",
}

// network is one that this PC is on.
type network struct {
	Address netip.Addr
	// V6 is the address there that the whole internet knows and that lasts, if
	// there is one.
	V6 netip.Addr
	// V6Off means that IPv6 is turned off for it in Windows.
	V6Off bool
	// Tunnel means that it is neither a cable nor Wi-Fi, such as a VPN.
	Tunnel bool
	// Router is what leads to other networks. Those between this PC and its
	// virtual machines have none.
	Router netip.Addr
	// Metric is lower for the networks that Windows prefers.
	Metric uint32
}

// homeAddress is this PC's address on the home network, which Moonlight takes
// when it does not find the PC by itself. nets are the networks that the PC is
// on.
func homeAddress(nets []network) string {
	home := network{Metric: math.MaxUint32}
	for _, n := range nets {
		if !n.Tunnel && n.Router.IsValid() && n.Address.IsPrivate() && n.Metric < home.Metric {
			home = n
		}
	}
	if home.Address.IsValid() {
		return home.Address.String()
	}
	// Choosing a route sends nothing.
	conn, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return ""
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP.IsPrivate() {
		return addr.IP.String()
	}
	return ""
}

// homeNetwork is the one that this PC reaches the internet over, without a VPN. Its
// address is missing if it is not connected.
func homeNetwork(nets []network) network {
	home := network{Metric: math.MaxUint32}
	for _, n := range nets {
		if !n.Tunnel && n.Router.IsValid() && n.Metric < home.Metric {
			home = n
		}
	}
	return home
}

// home is the network that this PC is on.
func (s *Server) home() network {
	if s.Networks == nil {
		return network{}
	}
	return homeNetwork(s.Networks())
}

// routerPage is where the network's router has its settings, or empty if that is not
// known.
func (n network) routerPage() string {
	if n.Router.IsPrivate() {
		return "http://" + n.Router.String()
	}
	return ""
}

// Link returns the page behind a name, which is one of Links or "router".
func Link(name string) string {
	if name == "router" {
		return homeNetwork(networks()).routerPage()
	}
	return Links[name]
}

// phoneAddress is what a phone away from home enters in Moonlight, or empty if
// the engine does not listen on IPv6. Mobile networks that only have IPv6 make
// Moonlight on an iPhone send its stream to the wrong place when it is given an
// IPv4 address. Moonlight takes an IPv6 address only in brackets.
func phoneAddress(ts tailnet.Status, c engine.Config) string {
	if !ts.Running() || !c.IPv6() {
		return ""
	}
	for _, s := range ts.IPs {
		if ip, err := netip.ParseAddr(s); err == nil && ip.Is6() {
			if port := c.Port(); port != engine.DefaultPort {
				return netip.AddrPortFrom(ip, uint16(port)).String()
			}
			return "[" + ip.String() + "]"
		}
	}
	return ""
}

// getGuide serves the device guide's links, with QR codes for the ones a
// phone opens.
func (s *Server) getGuide(*http.Request) (any, error) {
	links := maps.Clone(Links)
	if url := s.Remote().URL; url != "" {
		links["panel"] = url
		// The page shows phoneAddress, ready to copy.
		links["address"] = url + "/#address"
	}
	codes := map[string][]string{}
	for _, k := range []string{"tailscale", "moonlight-android", "moonlight-iphone", "moonlight-apk", "moonlight-mirror",
		"tailscale-android", "tailscale-iphone", "tailscale-apk", "amneziawg", "panel", "address"} {
		if code, err := qr.Encode(links[k]); err == nil && links[k] != "" {
			codes[k] = code.Rows()
		}
	}
	return map[string]any{"links": links, "qr": codes, "address": homeAddress(networks())}, nil
}

// postUsage saves where the owner streams, which turns the tailnet panel on
// or off.
func (s *Server) postUsage(_ *http.Request, req struct {
	Usage state.Usage `json:"usage"`
}) (any, error) {
	if !req.Usage.Valid() {
		return nil, fail(http.StatusBadRequest, errors.New("usage must be home or anywhere"))
	}
	if err := s.editState(func(st *state.State) error { st.Usage = req.Usage; return nil }); err != nil {
		return nil, err
	}
	if req.Usage == state.UsageHome {
		s.Control.stop()
	}
	s.UsageChanged()
	return req, nil
}
