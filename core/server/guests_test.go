package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/state"
)

func TestGuest(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	enabled := func(id string) bool {
		for _, d := range ask(t, s, "GET", "/v1/devices", "", http.StatusOK) {
			if d.ID == id {
				return d.Enabled
			}
		}
		t.Fatalf("%s is gone", id)
		return false
	}
	end := func(now time.Time) {
		t.Helper()
		if err := s.endGuests(t.Context(), now); err != nil {
			t.Fatal(err)
		}
	}
	until := func(at string, want int) {
		t.Helper()
		ask(t, s, "POST", "/v1/devices/u-phone/until", `{"until":`+at+`}`, want)
	}
	soon := time.Now().Add(time.Hour)
	later := soon.Add(time.Minute)
	stamp := `"` + soon.Format(time.RFC3339) + `"`

	until(`"2020-01-01T00:00:00Z"`, http.StatusBadRequest)
	until(`"2999-01-01T00:00:00Z"`, http.StatusBadRequest)
	until(stamp, http.StatusOK)
	end(time.Now())
	if !enabled("u-phone") {
		t.Fatal("its time is not up yet")
	}
	end(later)
	if enabled("u-phone") || !enabled("u-tv") {
		t.Fatal("only the guest's access should end")
	}

	// Time goes by for the saved state too, so that requests see it ended.
	past := time.Now().Add(-time.Minute)
	expire := func() {
		s.editState(func(st *state.State) error { findDevice(st, "u-phone").Until = &past; return nil })
	}
	expire()

	// Locking and unlocking does not let it in.
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	if enabled("u-phone") || !enabled("u-tv") {
		t.Fatal("unlocking let the guest in")
	}

	// The owner does, and from then on there is no limit.
	until("null", http.StatusOK)
	end(later)
	if !enabled("u-phone") {
		t.Fatal("the owner could not let it in again")
	}

	// Its time ends while the PC is locked.
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	expire()
	end(time.Now())
	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	if enabled("u-phone") {
		t.Fatal("unlocking let a guest in whose time ended meanwhile")
	}

	// Letting it in while locked takes effect with the unlock.
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	until(stamp, http.StatusOK)
	if enabled("u-phone") {
		t.Fatal("a device came in while locked")
	}
	ask(t, s, "POST", "/v1/unlock", "", http.StatusOK)
	if !enabled("u-phone") {
		t.Fatal("the guest did not come back with the others")
	}

	// A device that was blocked by other means can come back too.
	for _, c := range e.clients {
		c["enabled"] = c["uuid"] != "u-phone"
	}
	until("null", http.StatusOK)
	if !enabled("u-phone") {
		t.Fatal("the owner could not let a blocked device in again")
	}

	// An engine that is down ends nothing and is no problem.
	expire()
	e.refuse = true
	if err := s.endGuests(t.Context(), time.Now()); err == nil {
		t.Error("a refusal went unnoticed")
	}
	e.refuse = false
	end(time.Now())
	if enabled("u-phone") {
		t.Error("it was not tried again")
	}

	// A guest that is blocked but still in its stream is cut off, too.
	e.clients[1]["name"], e.stream = "Phone", "Phone"
	s.Sessions.Record(Event{Time: time.Now(), Type: "session.start", Env: map[string]string{"APOLLO_CLIENT_UUID": "u-phone", "APOLLO_CLIENT_NAME": "Phone"}})
	end(time.Now())
	if e.stream != "" {
		t.Error("a guest whose time is up went on watching")
	}

	req := httptest.NewRequest("POST", "/v1/devices/u-phone/until", strings.NewReader(`{"until":null}`))
	req.Host, req.RemoteAddr = "host", "100.64.0.3:1000"
	rec := httptest.NewRecorder()
	s.RemoteHandler([]string{"host"}).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("a guest extended its own time: %d", rec.Code)
	}
}
