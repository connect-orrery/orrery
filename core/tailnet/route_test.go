package tailnet

import (
	"testing"
	"time"
)

func TestStreaming(t *testing.T) {
	at := func(phone, laptop string) map[string]traffic {
		return parseTraffic([]byte(`{"Peer":{
			"a":{"DNSName":"phone.","CurAddr":"","Relay":"sfo","TxBytes":` + phone + `},
			"b":{"DNSName":"laptop.","CurAddr":"192.0.2.1:41641","Relay":"sfo","TxBytes":` + laptop + `}}}`))
	}
	before := at("1000", "5000000")
	if p, ok := streaming(before, at("3001000", "5001000"), 2*time.Second); !ok || p.DNSName != "phone." || p.CurAddr != "" {
		t.Fatalf("got %+v %v, want the phone", p, ok)
	}
	if p, ok := streaming(before, at("2000", "5001000"), 2*time.Second); ok {
		t.Fatalf("took %+v for a stream", p)
	}
}

func TestHasV6(t *testing.T) {
	for endpoints, want := range map[string]bool{
		`"192.168.1.5:41641","[2001:db8::1]:41641"`:                        true,
		`"203.0.113.7:7986"`:                                               false,
		`"[fe80::1]:41641","[fd00::1]:41641","[::ffff:203.0.113.7]:41641"`: false,
	} {
		if got := hasV6([]byte(`{"Node":{"Endpoints":[` + endpoints + `]}}`)); got == nil || *got != want {
			t.Errorf("%s: got %v, want %v", endpoints, got, want)
		}
	}
	for _, answer := range []string{"", `{"Node":{}}`} {
		if got := hasV6([]byte(answer)); got != nil {
			t.Errorf("%q: got %v without any address", answer, *got)
		}
	}
}

func TestNear(t *testing.T) {
	for addr, want := range map[string]bool{"192.168.1.5:41641": true, "203.0.113.7:7986": false, "[2001:db8::1]:41641": false, "[fe80::1]:41641": true, "": false} {
		if near(addr) != want {
			t.Errorf("near(%q) = %v", addr, !want)
		}
	}
}
