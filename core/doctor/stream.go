package doctor

import (
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// StreamInput is what is known about one stream.
type StreamInput struct {
	Stream engine.Stream
	// Type is the device's type: "tv", "phone" or "pc".
	Type string
	// Link is the network connection this PC streams over.
	Link string
	// Route is set if the stream went over the tailnet.
	Route *tailnet.Route
	// NoV6 means that this PC's network has no IPv6, which a direct connection
	// often needs.
	NoV6 bool
	// Fit is what Orrery has changed for the device since the stream began.
	Fit engine.Fit
}

// Diagnosis says which part of a stream is slow. Checks are the PC, the
// network and the device, in the order the picture takes.
type Diagnosis struct {
	// Part is "pc" or "network", "device" if neither is slow, or empty if the
	// stream was too short to tell.
	Part   string  `json:"part"`
	Checks []Check `json:"checks"`
}

const (
	// minSamples is how many samples a diagnosis needs, about 20 seconds.
	minSamples = 10
	// busy is how many percent of the samples have to be bad to count.
	busy = 20
	// A device on a good network asks for a repair less than once a minute.
	someRepairs = 1.0
	manyRepairs = 6.0
	farAway     = 80 * time.Millisecond
)

var wireless = regexp.MustCompile(`(?i)wi-?fi|wlan|wireless`)

// Diagnose finds the slow part of a stream. The engine sends fewer frames
// while the picture does not change, so a low frame rate alone means nothing.
func Diagnose(in StreamInput) Diagnosis {
	if len(in.Stream.Samples) < minSamples {
		return Diagnosis{Checks: []Check{}}
	}
	pc, network := diagnosePC(in), diagnoseNetwork(in)
	d := Diagnosis{Part: "device", Checks: []Check{pc, network}}
	switch {
	case pc.Level == Fail || pc.Level == Warn && network.Level != Fail:
		d.Part = "pc"
	case network.Level != OK:
		d.Part = "network"
	}
	d.Checks = append(d.Checks, diagnoseDevice(in, d.Part))
	return d
}

// share returns how many percent of the samples are bad.
func share(samples []engine.StreamSample, bad func(engine.StreamSample) bool) int {
	n := 0
	for _, s := range samples {
		if bad(s) {
			n++
		}
	}
	return 100 * n / len(samples)
}

func diagnosePC(in StreamInput) Check {
	fps := max(in.Stream.FPS, 1)
	budget := 1000 / float64(fps)
	drawn := slices.DeleteFunc(slices.Clone(in.Stream.Samples), func(s engine.StreamSample) bool { return s.EncodeMS <= 0 })
	if len(drawn) == 0 {
		return newCheck("stream.pc", OK, "The picture did not change, so this PC had nothing to do.", "")
	}
	quality := []string{"size", strconv.Itoa(in.Stream.Height) + "p", "fps", strconv.Itoa(fps)}
	if share(drawn, func(s engine.StreamSample) bool { return s.EncodeMS > budget }) >= busy {
		return newCheck("stream.pc", Fail, "This PC can't keep up with {size} at {fps} frames per second.",
			"Choose a lower resolution or frame rate in Moonlight's settings.", quality...)
	}
	slow := func(load func(engine.StreamSample) float64) bool {
		return share(drawn, func(s engine.StreamSample) bool { return load(s) >= 97 && s.FPS < 0.9*float64(fps) }) >= busy
	}
	if slow(func(s engine.StreamSample) float64 { return s.GPU }) {
		return newCheck("stream.pc", Warn, "The graphics card is maxed out, so frames arrive late.",
			"Lower the game's graphics settings, or limit its frame rate.")
	}
	if slow(func(s engine.StreamSample) float64 { return s.CPU }) {
		return newCheck("stream.pc", Warn, "The processor is maxed out, so frames arrive late.", "Close other programs on this PC.")
	}
	if share(drawn, func(s engine.StreamSample) bool { return s.EncodeMS > 0.7*budget }) >= busy {
		return newCheck("stream.pc", Warn, "This PC only just keeps up with {size} at {fps} frames per second.",
			"Choose a lower resolution or frame rate in Moonlight's settings.", quality...)
	}
	slices.SortFunc(drawn, func(a, b engine.StreamSample) int { return int(1000 * (a.EncodeMS - b.EncodeMS)) })
	return newCheck("stream.pc", OK, "This PC is fast enough. It prepares a frame in {ms} ms and has {budget} ms for it.", "",
		"ms", strconv.FormatFloat(drawn[len(drawn)*95/100].EncodeMS, 'f', 1, 64), "budget", strconv.FormatFloat(budget, 'f', 1, 64))
}

func diagnoseNetwork(in StreamInput) Check {
	first, last := in.Stream.Samples[0], in.Stream.Samples[len(in.Stream.Samples)-1]
	repairs := last.Repairs + max(last.Restarts-1, 0)
	if len(in.Stream.Samples) > 1 && first.Frames > 0 && last.Frames > 0 && 200*last.Lost > last.Frames {
		repairs = max(repairs, last.Lost)
	}
	perMinute := float64(repairs) / max((last.Time-first.Time)/60, 0.5)
	advice := "Move the device closer to the router, use its 5 GHz Wi-Fi, or choose a lower bitrate in Moonlight's settings."
	switch {
	case in.Fit.Kbps > 0:
		advice = "Connect the device again. Orrery has lowered the quality to what the network can carry."
	case in.Fit.Repair > 0:
		advice = "Orrery now sends extra data for repairs. If the picture still stutters, connect the device again."
	case in.Route != nil && !in.Route.Near:
		advice = "Choose a lower bitrate in Moonlight's settings, or try another network."
	case wireless.MatchString(in.Link):
		advice = "This PC is on Wi-Fi. Connecting it to the router with a cable helps the most. If you cannot, choose a lower bitrate in Moonlight's settings."
	}
	count := strconv.FormatInt(repairs, 10)
	if repairs >= 2 && perMinute >= manyRepairs {
		return newCheck("stream.network", Fail, "The network often loses parts of the picture: {n} times in this stream.", advice, "n", count)
	}
	if in.Route != nil && in.Route.Relay {
		if in.NoV6 {
			return newCheck("stream.network", Warn, "The connection goes through a Tailscale server, which slows it down.",
				"This PC has no public IPv6 address. Turn on IPv6 at home, and most devices connect directly.")
		}
		return newCheck("stream.network", Warn, "The connection goes through a Tailscale server, which slows it down.",
			"Turn Tailscale off and on on the device. If it stays like this, the network there blocks direct connections, so try another one.")
	}
	if repairs >= 2 && perMinute >= someRepairs {
		return newCheck("stream.network", Warn, "The network sometimes loses parts of the picture: {n} times in this stream.", advice, "n", count)
	}
	if in.Route != nil && in.Route.Delay >= farAway {
		return newCheck("stream.network", Warn, "The device is far away: {ms} ms there and back. Clicks and button presses will feel delayed.",
			"This depends on the distance and the network there. A network closer to home or a cable helps.", "ms", strconv.FormatInt(in.Route.Delay.Milliseconds(), 10))
	}
	if in.Route != nil && in.Route.Delay > 0 {
		return newCheck("stream.network", OK, "The network is fine. The device is connected directly, {ms} ms there and back.", "",
			"ms", strconv.FormatInt(in.Route.Delay.Milliseconds(), 10))
	}
	return newCheck("stream.network", OK, "The network is fine. Hardly anything got lost.", "")
}

// diagnoseDevice can only give advice: the engine does not know how fast the
// device shows what it receives.
func diagnoseDevice(in StreamInput, part string) Check {
	if part != "device" {
		return newCheck("stream.device", OK, "Fix that first, then see if it's better.", "")
	}
	fix := "If it still stutters, choose a lower resolution or frame rate in Moonlight's settings, and close other apps on the device."
	if in.Type == "tv" {
		fix = "If it still stutters, choose 60 frames per second or a lower resolution in Moonlight's settings, and turn on the TV's game mode."
	}
	return newCheck("stream.device", OK, "This PC cannot see how fast the device is.", fix)
}
