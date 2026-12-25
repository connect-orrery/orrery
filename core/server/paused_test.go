package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
)

func TestPaused(t *testing.T) {
	var p paused
	now := time.Now()
	desktop := engine.Running{App: engine.DesktopApp, Paused: true}
	before, after := now.Add(-time.Second), now.Add(time.Second)
	if p.see(desktop, before, now) || p.see(desktop, after, now.Add(pausedGrace-time.Second)) {
		t.Fatal("ended the desktop before its device could come back")
	}
	if !p.open() {
		t.Fatal("looks less often although a device may come back")
	}
	if p.see(desktop, before, now.Add(resumeTime-time.Second)) {
		t.Fatal("ended the desktop early although nobody uses the PC")
	}
	if !p.see(desktop, after, now.Add(pausedGrace)) {
		t.Fatal("left the desktop paused for whoever uses the PC")
	}
	if p.see(desktop, after, now.Add(pausedGrace+pausedPoll)) {
		t.Fatal("ended the desktop of a device that was just connecting again")
	}
	// A device that came back starts a new wait.
	p.see(engine.Running{App: engine.DesktopApp}, before, now)
	if p.see(desktop, before, now.Add(time.Hour)) {
		t.Fatal("the wait went on while the device streamed")
	}
	if !p.see(desktop, before, now.Add(time.Hour+resumeTime)) {
		t.Fatal("left the desktop paused for good")
	}
	game := engine.Running{App: "Some game", Paused: true}
	if p.see(game, before, now) || p.see(game, after, now.Add(time.Hour)) {
		t.Fatal("ended an app that may have unsaved work")
	}
	if p.waiting() != "Some game" {
		t.Fatalf("waiting: %q", p.waiting())
	}
	p.see(engine.Running{}, before, now)
	if p.waiting() != "" || p.open() {
		t.Fatal("an ended app still waits")
	}
}

// TestEngineGone ends the open session of an engine that stopped, which would
// otherwise hold up every update for good.
func TestEngineGone(t *testing.T) {
	for _, gone := range []bool{true, false} {
		s := &Server{Sessions: OpenSessions("")}
		s.Gather = func(context.Context) doctor.Input {
			if gone {
				return doctor.Input{EngineErr: errors.New("connection refused")}
			}
			return doctor.Input{}
		}
		s.Sessions.Record(Event{Type: "session.start", Time: time.Now(), Env: map[string]string{"APOLLO_CLIENT_UUID": "tv"}})
		s.noticeStop(t.Context())
		if s.Sessions.streaming() == gone {
			t.Errorf("engine gone %v: streaming %v", gone, !gone)
		}
	}
}
