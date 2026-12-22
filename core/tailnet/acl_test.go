package tailnet

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStreamingPolicy(t *testing.T) {
	p, err := HostPolicy("100.64.0.1", 47989, []string{"owner@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := p.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var back Policy
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Hosts[HostAlias] != "100.64.0.1" || len(back.Grants) != 2 || back.Grants[1].Src[0] != "owner@example.com" || strings.Join(back.Grants[1].IP, " ") != "tcp:80 tcp:443 tcp:47900" {
		t.Fatalf("unexpected policy: %s", data)
	}
	if got := strings.Join(back.Grants[0].IP, " "); got != "tcp:47984 tcp:47989 tcp:48010 udp:47998-48000" {
		t.Errorf("devices reach %s", got)
	}
}

func TestHostPolicyRejectsBadAddress(t *testing.T) {
	for _, ip := range []string{"", "not-an-ip", "fd7a:115c:a1e0::1"} {
		if _, err := HostPolicy(ip, 47989, nil); err == nil {
			t.Errorf("expected an error for %q", ip)
		}
	}
}

func TestIPv4(t *testing.T) {
	s := Status{IPs: []string{"fd7a:115c:a1e0::1", "100.64.0.7"}}
	if ip, ok := s.IPv4(); !ok || ip != "100.64.0.7" {
		t.Fatalf("got %q %v", ip, ok)
	}
}

func TestHostPolicyWithoutOwnersOpensNoPanel(t *testing.T) {
	p, err := HostPolicy("100.64.0.1", 47989, nil)
	if err != nil || len(p.Grants) != 1 {
		t.Fatalf("grants=%+v err=%v", p.Grants, err)
	}
}
