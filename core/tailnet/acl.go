package tailnet

import (
	"encoding/json"
	"fmt"
	"net/netip"
)

// streamPorts are the ports Moonlight clients need of an engine whose own port is
// port, 47989 if it was not changed. The engine's admin port is deliberately
// absent.
func streamPorts(port int) []string {
	return []string{fmt.Sprintf("tcp:%d", port-5), fmt.Sprintf("tcp:%d", port), fmt.Sprintf("tcp:%d", port+21), fmt.Sprintf("udp:%d-%d", port+9, port+11)}
}

// PanelPorts are the ports the Orrery panel tries, in order, at the host's
// tailnet address. On the first its address needs no port number.
var PanelPorts = []int{443, 47900}

// RedirectPort sends browsers that ask for plain HTTP to the panel.
const RedirectPort = 80

// HostAlias is the name the policy snippet gives the streaming host.
const HostAlias = "orrery-host"

// Policy is the part of a Tailscale policy file Orrery generates.
type Policy struct {
	Hosts  map[string]string `json:"hosts"`
	Grants []Grant           `json:"grants"`
}

// Grant is one Tailscale access grant.
type Grant struct {
	Src []string `json:"src"`
	Dst []string `json:"dst"`
	IP  []string `json:"ip"`
}

// HostPolicy lets the tailnet's members reach the ports of the host's engine, which
// has the port enginePort, and lets owners reach the panel. Nothing else on the
// host is opened.
func HostPolicy(hostIP string, enginePort int, owners []string) (Policy, error) {
	addr, err := netip.ParseAddr(hostIP)
	if err != nil || !addr.Is4() {
		return Policy{}, fmt.Errorf("host address %q is not an IPv4 tailnet address", hostIP)
	}
	p := Policy{
		Hosts: map[string]string{HostAlias: addr.String()},
		Grants: []Grant{{
			Src: []string{"autogroup:member"},
			Dst: []string{HostAlias},
			IP:  streamPorts(enginePort),
		}},
	}
	if len(owners) > 0 {
		var ports []string
		for _, port := range append([]int{RedirectPort}, PanelPorts...) {
			ports = append(ports, fmt.Sprintf("tcp:%d", port))
		}
		p.Grants = append(p.Grants, Grant{Src: owners, Dst: []string{HostAlias}, IP: ports})
	}
	return p, nil
}

// IPv4 returns the node's first IPv4 tailnet address.
func (s Status) IPv4() (string, bool) {
	for _, ip := range s.IPs {
		if a, err := netip.ParseAddr(ip); err == nil && a.Is4() {
			return ip, true
		}
	}
	return "", false
}

// JSON renders the policy for pasting into the tailnet policy file.
func (p Policy) JSON() ([]byte, error) { return json.MarshalIndent(p, "", "  ") }
