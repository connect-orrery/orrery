package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// look is what the engine says about a stream of 20 Mbit/s.
func look(uptime float64, restarts int64) engine.Stream {
	return engine.Stream{Asked: 20000, Uptime: uptime, Restarts: restarts, Sent: 16500}
}

// TestFits has what the engine recorded over lines of a known width.
func TestFits(t *testing.T) {
	still := look(20, 2)
	still.Sent = 300
	for _, c := range []struct {
		name        string
		before, now engine.Stream
		kbps        int
		fine        bool
	}{
		{"wide enough", look(0, 2), look(10, 2), 0, true},
		{"too early to tell", look(0, 2), look(5, 2), 0, false},
		{"a picture that hardly moves", look(10, 2), still, 0, false},
		{"a short disturbance", look(10, 2), look(20, 4), 0, false},
		{"15 Mbit/s", look(9, 5), look(17, 11), 10000, false},
		{"5 Mbit/s", look(0, 2), look(8, 5), 10000, false},
		{"never too little for a picture", engine.Stream{}, engine.Stream{Asked: 3000, Uptime: 5, Restarts: 30}, leastKbps, false},
		{"no less than that", engine.Stream{}, engine.Stream{Asked: leastKbps, Uptime: 5, Restarts: 30}, 0, false},
	} {
		if kbps, fine := fits(c.before, c.now); kbps != c.kbps || fine != c.fine {
			t.Errorf("%s: %d kbit/s, fine %v; want %d, %v", c.name, kbps, fine, c.kbps, c.fine)
		}
	}
}

func TestLimit(t *testing.T) {
	s, e := newDeviceServer(t)
	for _, c := range e.clients {
		c["virtual_display_mode"], c["virtual_display_layout"] = "", ""
	}
	e.clients[1]["config_overrides"] = map[string]any{"fec_percentage": "30"}
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK)

	now := time.Now().UTC()
	var route *tailnet.Route
	s.Route = func(ctx context.Context) (tailnet.Route, bool) {
		if route == nil {
			return tailnet.Route{}, false
		}
		return *route, true
	}
	n := 0
	// stream has the phone stream anew and looks at it once.
	stream := func(asked, uptime, restarts int) {
		t.Helper()
		n++
		s.Sessions.leave("u-phone", now.Add(-2*resumeTime))
		e.stream, e.load = "Phone", map[string]any{"uuid": fmt.Sprint(n), "requested_bitrate_kbps": asked, "uptime_seconds": uptime, "idr_requests": restarts, "actual_bitrate_kbps": asked}
		admin, _ := s.Admin()
		if err := s.followStreams(t.Context(), admin); err != nil {
			t.Fatal(err)
		}
	}
	want := func(what string, kbps int) {
		t.Helper()
		own := fmt.Sprint(e.clients[1]["config_overrides"])
		in := "map[fec_percentage:30]"
		if kbps > 0 {
			in = fmt.Sprintf("map[fec_percentage:30 max_bitrate:%d]", kbps)
		}
		var saved int
		if d := findDevice(new(s.state()), "u-phone"); d.Limit != nil {
			saved = d.Limit.Kbps
		}
		if own != in || saved != kbps {
			t.Fatalf("%s: the engine has %s and Orrery %d, want %d", what, own, saved, kbps)
		}
	}
	away := &tailnet.Route{}

	stream(20000, 10, 2)
	want("a good network", 0)
	route = away
	stream(20000, 5, 7)
	want("the picture stands still", 10000)
	stream(10000, 10, 2)
	want("it moves with the limit", 10000)
	stream(10000, 5, 30)
	want("the limit is too high", 5000)
	e.clients[1]["config_overrides"] = map[string]any{"fec_percentage": "30"}
	stream(20000, 5, 7)
	want("the engine lost the limit", 5000)
	route = &tailnet.Route{Near: true}
	stream(5000, 10, 2)
	want("back home", 0)

	stream(20000, 5, 7)
	want("too slow at home", 10000)
	stream(20000, 10, 2)
	want("it was only a disturbance", 0)

	stream(20000, 5, 7)
	e.stream = ""
	admin, _ := s.Admin()
	if err := s.fitStreams(t.Context(), admin, nil, nil, now.Add(limitTime+time.Minute)); err != nil {
		t.Fatal(err)
	}
	want("a day later", 0)

	stream(20000, 5, 7)
	ask(t, s, "POST", "/v1/devices/u-phone/lift", "", http.StatusOK)
	want("the owner lifts it", 0)

	// A limit that the owner set in the engine is theirs.
	e.clients[1]["config_overrides"] = map[string]any{"max_bitrate": "15000"}
	stream(15000, 5, 7)
	if got := fmt.Sprint(e.clients[1]["config_overrides"]); got != "map[max_bitrate:15000]" || findDevice(new(s.state()), "u-phone").Limit != nil {
		t.Errorf("the owner's limit became %s", got)
	}

	// The engine may have none of its own settings for a device.
	e.clients[1]["config_overrides"] = nil
	stream(20000, 5, 7)
	if got := fmt.Sprint(e.clients[1]["config_overrides"]); got != "map[max_bitrate:10000]" {
		t.Errorf("without other settings: %s", got)
	}
}
