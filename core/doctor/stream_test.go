package doctor

import (
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// stream makes a minute of samples and lets each case change them.
func stream(fps int, change func(i int, s *engine.StreamSample)) engine.Stream {
	st := engine.Stream{Height: 1080, FPS: fps}
	for i := range 31 {
		s := engine.StreamSample{Time: float64(2 * i), FPS: float64(fps), EncodeMS: 2, CPU: 20, GPU: 40, Frames: int64(2 * i * fps), Restarts: 1}
		if change != nil {
			change(i, &s)
		}
		st.Samples = append(st.Samples, s)
	}
	return st
}

func TestDiagnose(t *testing.T) {
	short := stream(60, nil)
	short.Samples = short.Samples[:minSamples-1]
	cases := []struct {
		name        string
		in          StreamInput
		part        string
		pc, network Level
	}{
		{"good", StreamInput{Stream: stream(60, nil)}, "device", OK, OK},
		{"still picture", StreamInput{Stream: stream(60, func(_ int, s *engine.StreamSample) { s.EncodeMS, s.FPS = 0, 3 })}, "device", OK, OK},
		{"busy card that keeps up", StreamInput{Stream: stream(60, func(_ int, s *engine.StreamSample) { s.GPU = 99 })}, "device", OK, OK},
		{"busy card", StreamInput{Stream: stream(60, func(_ int, s *engine.StreamSample) { s.GPU, s.FPS = 99, 40 })}, "pc", Warn, OK},
		{"slow encoder", StreamInput{Stream: stream(120, func(_ int, s *engine.StreamSample) { s.EncodeMS = 10 })}, "pc", Fail, OK},
		{"close to the limit", StreamInput{Stream: stream(60, func(_ int, s *engine.StreamSample) { s.EncodeMS = 14 })}, "pc", Warn, OK},
		{"one bad moment", StreamInput{Stream: stream(60, func(i int, s *engine.StreamSample) {
			if i == 3 {
				s.EncodeMS = 40
			}
		})}, "device", OK, OK},
		{"many repairs", StreamInput{Stream: stream(60, func(i int, s *engine.StreamSample) { s.Repairs = int64(i) })}, "network", OK, Fail},
		{"some repairs", StreamInput{Stream: stream(60, func(i int, s *engine.StreamSample) { s.Repairs = int64(i / 15) })}, "network", OK, Warn},
		{"one restart", StreamInput{Stream: stream(60, func(_ int, s *engine.StreamSample) { s.Restarts = 2 })}, "device", OK, OK},
		{"relay", StreamInput{Stream: stream(60, nil), Route: &tailnet.Route{Relay: true}}, "network", OK, Warn},
		{"far away", StreamInput{Stream: stream(60, nil), Route: &tailnet.Route{Delay: 200 * time.Millisecond}}, "network", OK, Warn},
		{"lossy beats a tight PC", StreamInput{Stream: stream(60, func(i int, s *engine.StreamSample) { s.EncodeMS, s.Repairs = 14, int64(i) })}, "network", Warn, Fail},
	}
	for _, c := range cases {
		d := Diagnose(c.in)
		if d.Part != c.part || len(d.Checks) != 3 || d.Checks[0].Level != c.pc || d.Checks[1].Level != c.network {
			t.Errorf("%s: %+v", c.name, d)
		}
	}
	if d := Diagnose(StreamInput{Stream: short}); d.Part != "" || len(d.Checks) != 0 {
		t.Errorf("judged a stream that was too short: %+v", d)
	}
	lossy := stream(60, func(i int, s *engine.StreamSample) { s.Repairs = int64(i) })
	if wifi, wired := Diagnose(StreamInput{Stream: lossy, Link: "Wi-Fi 2"}), Diagnose(StreamInput{Stream: lossy, Link: "Ethernet"}); wifi.Checks[1].Fix == wired.Checks[1].Fix {
		t.Error("the advice ignores that the PC is on Wi-Fi")
	}
	detour := StreamInput{Stream: stream(60, nil), Route: &tailnet.Route{Relay: true}}
	there := Diagnose(detour).Checks[1]
	if detour.NoV6 = true; Diagnose(detour).Checks[1].Fix == there.Fix {
		t.Error("the advice ignores that there is no IPv6 at home")
	}
}
