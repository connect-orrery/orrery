package tailnet

import (
	"encoding/json"
	"errors"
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

// HostAlias and HostAlias6 are the names the policy snippet gives the streaming
// host's addresses. A name stands for one address only.
const (
	HostAlias  = "orrery-host"
	HostAlias6 = "orrery-host-ipv6"
)

// Policy is the part of a Tailscale policy file Orrery generates.
type Policy struct {
	Hosts  map[string]string `json:"hosts"`
	Grants []Grant           `json:"grants"`
	Tests  []Test            `json:"tests,omitempty"`
}

// Test is what Tailscale checks before it takes a policy file.
type Test struct {
	Src    string   `json:"src"`
	Accept []string `json:"accept"`
	Deny   []string `json:"deny"`
}

// Grant is one Tailscale access grant.
type Grant struct {
	Src []string `json:"src"`
	Dst []string `json:"dst"`
	IP  []string `json:"ip"`
}

// fileSharing is a port of Windows that no grant of a Policy opens.
const fileSharing = 445

// HostPolicy lets the tailnet's members, and guests that the host is shared with,
// reach the ports of the host's engine, which has the port enginePort. It lets
// owners reach the panel. Nothing else on the host is opened. Its tests fail as
// long as another rule opens more, because the rules of a policy file add up.
func HostPolicy(hostIPs []string, enginePort int, owners []string) (Policy, error) {
	p := Policy{Hosts: map[string]string{}}
	var hosts []string
	for _, ip := range hostIPs {
		addr, err := netip.ParseAddr(ip)
		if err != nil {
			return Policy{}, fmt.Errorf("host address %q: %w", ip, err)
		}
		alias := HostAlias
		if addr.Is6() {
			alias = HostAlias6
		}
		p.Hosts[alias] = addr.String()
		hosts = append(hosts, alias)
	}
	if len(hosts) == 0 {
		return Policy{}, errors.New("this host has no tailnet address")
	}
	p.Grants = []Grant{{
		Src: []string{"autogroup:member", "autogroup:shared"},
		Dst: hosts,
		IP:  streamPorts(enginePort),
	}}
	if len(owners) > 0 {
		var ports []string
		for _, port := range append([]int{RedirectPort}, PanelPorts...) {
			ports = append(ports, fmt.Sprintf("tcp:%d", port))
		}
		p.Grants = append(p.Grants, Grant{Src: owners, Dst: hosts, IP: ports})
	}
	for _, owner := range owners {
		test := Test{Src: owner}
		for _, host := range hosts {
			test.Accept = append(test.Accept, fmt.Sprintf("%s:%d", host, enginePort), fmt.Sprintf("%s:%d", host, PanelPorts[0]))
			test.Deny = append(test.Deny, fmt.Sprintf("%s:%d", host, fileSharing))
		}
		p.Tests = append(p.Tests, test)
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
