package tailnet

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestStreamingPolicy(t *testing.T) {
	p, err := HostPolicy([]string{"100.64.0.1", "fd7a:115c:a1e0::1"}, 47989, []string{"owner@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := p.JSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "hosts": {
    "orrery-host": "100.64.0.1",
    "orrery-host-ipv6": "fd7a:115c:a1e0::1"
  },
  "grants": [
    {
      "src": ["autogroup:member", "autogroup:shared"],
      "dst": ["orrery-host", "orrery-host-ipv6"],
      "ip": ["tcp:47984", "tcp:47989", "tcp:48010", "udp:47998-48000"]
    },
    {
      "src": ["owner@example.com"],
      "dst": ["orrery-host", "orrery-host-ipv6"],
      "ip": ["tcp:80", "tcp:443", "tcp:47900"]
    }
  ],
  "tests": [
    {
      "src": "owner@example.com",
      "accept": ["orrery-host:47989", "orrery-host:443", "orrery-host-ipv6:47989", "orrery-host-ipv6:443"],
      "deny": ["orrery-host:445", "orrery-host-ipv6:445"]
    }
  ]
}`
	var got, expected any
	if err := errors.Join(json.Unmarshal(data, &got), json.Unmarshal([]byte(want), &expected)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %s", data)
	}
}

func TestHostPolicyRejectsBadAddress(t *testing.T) {
	for _, ips := range [][]string{nil, {""}, {"100.64.0.1", "not-an-ip"}} {
		if _, err := HostPolicy(ips, 47989, nil); err == nil {
			t.Errorf("expected an error for %q", ips)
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
	p, err := HostPolicy([]string{"100.64.0.1"}, 47989, nil)
	if err != nil || len(p.Grants) != 1 || len(p.Tests) != 0 {
		t.Fatalf("grants=%+v err=%v", p.Grants, err)
	}
}
