package line

import (
	"encoding/json"
	"net/netip"
	"os"
	"testing"
	"time"
)

// fakeLine makes this program stand for orrery-direct on a PC whose router only
// answers the second time.
const fakeLine = "ORRERY_TEST_RUNNER"

func init() {
	if os.Getenv(fakeLine) == "" {
		return
	}
	for in, answer := json.NewDecoder(os.Stdin), (Status{Error: NoWay}); ; answer = (Status{Outside: netip.MustParseAddrPort("198.51.7.1:4000")}) {
		if in.Decode(new(Config)) != nil {
			os.Exit(0)
		}
		if answer.Error == "" {
			time.Sleep(200 * time.Millisecond)
		}
		json.NewEncoder(os.Stdout).Encode(answer)
	}
}

// TestWaitForTheNewAnswer is about a phone that is added right after the PC
// started, when the router was not there yet.
func TestWaitForTheNewAnswer(t *testing.T) {
	t.Setenv(fakeLine, "yes")
	r := &Runner{Path: os.Args[0]}
	defer r.Set(nil)
	c := Config{Port: 4000, Peers: []Peer{{PublicKey: "phone"}}}
	for _, want := range []string{NoWay, ""} {
		if err := r.Set(&c); err != nil {
			t.Fatal(err)
		}
		if s, err := r.Wait(t.Context()); err != nil || s.Error != want {
			t.Errorf("got %+v, %v, want the error %q", s, err, want)
		}
		c.Peers = append(c.Peers, Peer{PublicKey: "another phone"})
	}
}
