package server

import (
	"encoding/json"
	"errors"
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
	"moonlight":       "https://moonlight-stream.org",
	"tailscale":       tailnet.DownloadURL,
	"tailscale-dns":   tailnet.DNSSettingsURL,
	"tailscale-share": tailnet.MachinesURL,
	"releases":        "https://github.com/connect-orrery/orrery/releases/latest",
	"issues":          "https://github.com/connect-orrery/orrery/issues",
	"report":          "https://github.com/connect-orrery/orrery/issues/new?template=bug.yml",
	"repository":      "https://github.com/connect-orrery/orrery",
}

// network is one that this PC is on.
type network struct {
	Address netip.Addr
	// Tunnel means that it is neither a cable nor Wi-Fi, such as a VPN.
	Tunnel bool
	// Router means that it leads to other networks. Those between this PC and
	// its virtual machines do not.
	Router bool
	// Metric is lower for the networks that Windows prefers.
	Metric uint32
}

// homeAddress is this PC's address on the home network, which Moonlight takes
// when it does not find the PC by itself. nets are the networks that the PC is
// on.
func homeAddress(nets []network) string {
	home := network{Metric: math.MaxUint32}
	for _, n := range nets {
		if !n.Tunnel && n.Router && n.Address.IsPrivate() && n.Metric < home.Metric {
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
func (s *Server) getGuide(w http.ResponseWriter, _ *http.Request) {
	links := map[string]string{}
	for k, v := range Links {
		links[k] = v
	}
	if url := s.Remote().URL; url != "" {
		links["panel"] = url
		// The page shows phoneAddress, ready to copy.
		links["address"] = url + "/#address"
	}
	codes := map[string][]string{}
	for _, k := range []string{"moonlight", "tailscale", "panel", "address"} {
		if code, err := qr.Encode(links[k]); err == nil && links[k] != "" {
			codes[k] = code.Rows()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": links, "qr": codes, "address": homeAddress(networks())})
}

// postUsage saves where the owner streams, which turns the tailnet panel on
// or off.
func (s *Server) postUsage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Usage state.Usage `json:"usage"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !req.Usage.Valid() {
		writeError(w, http.StatusBadRequest, errors.New("usage must be home or anywhere"))
		return
	}
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	path, err := s.StatePath()
	if err == nil {
		var st state.State
		if st, err = state.Load(path); err == nil {
			st.Usage = req.Usage
			err = state.Save(path, st)
		}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if req.Usage == state.UsageHome {
		s.Control.stop()
	}
	s.UsageChanged()
	writeJSON(w, http.StatusOK, map[string]any{"usage": req.Usage})
}
