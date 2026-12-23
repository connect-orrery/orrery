package engine

import (
	"context"
	"net/http"
	"net/url"
)

// Stream is one time a device streamed, as the engine recorded it.
type Stream struct {
	UUID   string `json:"uuid"`
	Device string `json:"device_name"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	FPS    int    `json:"target_fps"`
	// Asked is how many kbit/s the device asked for, or the most it may get.
	Asked int `json:"requested_bitrate_kbps"`
	// Start is in seconds since 1970.
	Start   float64        `json:"start_time_unix"`
	Seconds float64        `json:"duration_seconds"`
	Samples []StreamSample `json:"samples"`
	Events  []struct {
		Type string `json:"event_type"`
	} `json:"events"`

	// These are only known of a stream that runs: for how many seconds it has,
	// how many kbit/s it sends now, and how often the device asked for a whole
	// new picture.
	Uptime   float64 `json:"uptime_seconds"`
	Sent     float64 `json:"actual_bitrate_kbps"`
	Restarts int64   `json:"idr_requests"`
}

// StreamSample is what the engine measured over about two seconds. The loss
// counters add up from the start of the stream. Percentages are -1 if unknown.
type StreamSample struct {
	Time float64 `json:"timestamp_unix"`
	FPS  float64 `json:"actual_fps"`
	// EncodeMS is 0 while the picture does not change.
	EncodeMS float64 `json:"encode_latency_ms"`
	CPU      float64 `json:"host_cpu_percent"`
	GPU      float64 `json:"host_gpu_percent"`
	Frames   int64   `json:"frames_sent"`
	Lost     int64   `json:"client_reported_losses"`
	// Restarts and Repairs count how often the device asked for a whole new
	// picture or for one without the frames it missed. One restart is normal.
	Restarts int64 `json:"idr_requests"`
	Repairs  int64 `json:"ref_invalidations"`
}

// ActiveStreams lists what devices stream now. It has no start times and no
// samples.
func (a *Admin) ActiveStreams(ctx context.Context) ([]Stream, error) {
	return a.streams(ctx, "/api/history/sessions/active")
}

// FinishedStreams lists the latest streams that ended, newest first, without
// samples.
func (a *Admin) FinishedStreams(ctx context.Context) ([]Stream, error) {
	return a.streams(ctx, "/api/history/sessions?limit=100")
}

func (a *Admin) streams(ctx context.Context, path string) ([]Stream, error) {
	var out struct {
		Sessions []Stream `json:"sessions"`
	}
	err := a.call(ctx, http.MethodGet, path, nil, &out)
	return out.Sessions, err
}

// Stream returns a recorded stream with its samples.
func (a *Admin) Stream(ctx context.Context, uuid string) (Stream, error) {
	var out Stream
	err := a.call(ctx, http.MethodGet, "/api/history/sessions/"+url.PathEscape(uuid), nil, &out)
	return out, err
}

// Link returns the name and speed in Mbit/s of the network connection this PC
// streams over.
func (a *Admin) Link(ctx context.Context) (name string, mbps int, err error) {
	var out struct {
		Name string `json:"net_interface"`
		Mbps int    `json:"net_link_speed_mbps"`
	}
	err = a.call(ctx, http.MethodGet, "/api/host/info", nil, &out)
	return out.Name, out.Mbps, err
}
