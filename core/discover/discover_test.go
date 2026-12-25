package discover

import (
	"encoding/binary"
	"testing"
)

// answer builds a reply that names the service in the question and points back
// to it from the answer, as devices do.
func answer(instance string) []byte {
	msg := buildQuery(service, true)
	binary.BigEndian.PutUint16(msg[2:], 0x8400)
	binary.BigEndian.PutUint16(msg[6:], 1)
	msg = append(msg, 0xc0, 12, 0, typePTR, 0, classIN, 0, 0, 0, 120)
	msg = binary.BigEndian.AppendUint16(msg, uint16(len(instance)+3))
	msg = append(append(msg, byte(len(instance))), instance...)
	return append(msg, 0xc0, 12)
}

func TestInstanceName(t *testing.T) {
	if name, ok := instanceName(answer("Living room TV"), service); !ok || name != "Living room TV" {
		t.Fatalf("got %q, %v", name, ok)
	}
	if _, ok := instanceName(answer("Living room TV"), "_other._tcp.local"); ok {
		t.Fatal("accepted another service")
	}
}

func FuzzInstanceName(f *testing.F) {
	f.Add(answer("TV"))
	f.Add([]byte{0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0xc0, 12})
	f.Fuzz(func(t *testing.T, msg []byte) { instanceName(msg, service) })
}

func TestReplyMode(t *testing.T) {
	for multicast, want := range map[bool]uint16{true: 1, false: 0x8001} {
		q := buildQuery(service, multicast)
		if len(q) != 46 || binary.BigEndian.Uint16(q[len(q)-2:]) != want {
			t.Fatalf("multicast=%t: unexpected query %x", multicast, q)
		}
	}
}

func TestQuestionIsNoAnswer(t *testing.T) {
	msg := answer("Living room TV")
	msg[2] = 0
	if name, ok := instanceName(msg, service); ok {
		t.Fatalf("a question that lists known answers was taken for the TV %q", name)
	}
}
