package tailnet

import "testing"

func TestClosedPorts(t *testing.T) {
	tcp, udp := ClosedPorts([]uint16{47984, 47989, 48010}, []uint16{47998, 47999, 48000})
	if tcp != "1-79,81-442,444-47899,47901-47983,47985-47988,47990-48009,48011-65535" || udp != "1-47997,48001-65535" {
		t.Errorf("closed: TCP %s, UDP %s", tcp, udp)
	}
	// One port between two others, two next to each other, one twice, and the last.
	if tcp, udp = ClosedPorts([]uint16{82, 83, 443}, []uint16{65535}); tcp != "1-79,81,84-442,444-47899,47901-65535" || udp != "1-65534" {
		t.Errorf("closed: TCP %s, UDP %s", tcp, udp)
	}
}
