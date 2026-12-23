package tailnet

import (
	"strings"
	"testing"
)

func TestParseStatusRunning(t *testing.T) {
	data := []byte(`{
		"BackendState": "Running",
		"Self": {"HostName": "gaming-pc", "DNSName": "gaming-pc.example.ts.net.", "TailscaleIPs": ["100.64.0.1", "fd7a:115c:a1e0::1"], "UserID": 42, "KeyExpiry": "2027-06-12T10:00:00Z"},
		"User": {"42": {"LoginName": "owner@example.com"}},
		"CertDomains": ["gaming-pc.example.ts.net"],
		"Peer": {"nodekey:a": {"HostName": "localhost", "DNSName": "phone.example.ts.net.", "OS": "iOS", "Online": true, "UserID": 42}, "nodekey:b": {"DNSName": "guest.example.ts.net.", "UserID": 7}}
	}`)
	s, err := parseStatus(data)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Installed || !s.Running() || s.HostName != "gaming-pc" || len(s.IPs) != 2 || s.Peers != 2 || s.OwnerLogin != "owner@example.com" {
		t.Fatalf("unexpected status: %+v", s)
	}
	if !s.HTTPS || len(s.Devices) != 1 || s.Devices[0] != (Device{Name: "phone", OS: "iOS", Online: true}) {
		t.Fatalf("https=%v devices=%+v, want only the owner's phone", s.HTTPS, s.Devices)
	}
}

func TestParseStatusNeedsLogin(t *testing.T) {
	s, err := parseStatus([]byte(`{"BackendState": "NeedsLogin", "Self": null, "Peer": null}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Running() || s.BackendState != "NeedsLogin" || s.Peers != 0 {
		t.Fatalf("unexpected status: %+v", s)
	}
}

func TestParseUnattended(t *testing.T) {
	for out, want := range map[string][2]bool{"true\r\n": {true, true}, "false\n": {false, true}, "": {}, "unknown setting": {}} {
		if on, ok := parseUnattended(out); on != want[0] || ok != want[1] {
			t.Errorf("%q: %v %v", out, on, ok)
		}
	}
}

func TestParseStatusInvalid(t *testing.T) {
	if _, err := parseStatus([]byte("not json")); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}

func TestParseStatusTaggedHasNoOwner(t *testing.T) {
	s, err := parseStatus([]byte(`{"BackendState": "Running", "Self": {"UserID": 42, "Tags": ["tag:server"]}, "User": {"42": {"LoginName": "tagged-devices"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.OwnerLogin != "" {
		t.Fatalf("tagged node reported owner %q", s.OwnerLogin)
	}
}

func TestParseWhois(t *testing.T) {
	id, err := parseWhois([]byte(`{"Node": {"Name": "phone.example.ts.net.", "Tags": null}, "UserProfile": {"LoginName": "owner@example.com"}}`))
	if err != nil || id.LoginName != "owner@example.com" || id.NodeName != "phone.example.ts.net." || len(id.Tags) != 0 {
		t.Fatalf("id=%+v err=%v", id, err)
	}
	tagged, err := parseWhois([]byte(`{"Node": {"Name": "tv", "Tags": ["tag:screen"]}, "UserProfile": {"LoginName": "tagged-devices"}}`))
	if err != nil || len(tagged.Tags) != 1 {
		t.Fatalf("tagged=%+v err=%v", tagged, err)
	}
	if _, err := parseWhois([]byte(`{}`)); err == nil {
		t.Fatal("expected an error when the node is missing")
	}
}

// A service of the owner's own Tailscale is never taken for the built-in one,
// which Orrery removes when it is uninstalled.
func TestBuiltInRuns(t *testing.T) {
	for service, want := range map[string]bool{
		"": false, BuiltIn(): true, `"` + BuiltIn() + `"`: true, strings.ToUpper(BuiltIn()): true,
		`"C:\Program Files\Tailscale\tailscaled.exe"`: false,
	} {
		if got := builtInRuns(service); got != want {
			t.Errorf("%q: %t", service, got)
		}
	}
}
