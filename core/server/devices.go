package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/discover"
	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/state"
)

// Device is one of the owner's screens, with what the engine, the saved state
// and the session history know about it.
type Device struct {
	state.Device
	Role    string `json:"role"` // empty when its permissions match no role
	Enabled bool   `json:"enabled"`
	// Screen is what it shows. It is nil if the engine does not offer the
	// choice, and empty if the device follows the engine's own setting.
	Screen *engine.Screen `json:"screen,omitempty"`
	// Active is the session it is in, and Last the one before.
	Active *Session `json:"active,omitempty"`
	Last   *Session `json:"last,omitempty"`
	// Line stands for the key in state.Device, which stays on this PC.
	Line *DeviceLine `json:"line,omitempty"`
	// Detour is set if it could not connect directly the last time that it was
	// away, and nothing has changed about that since.
	Detour *Detour `json:"detour,omitempty"`
}

// Detour is why a device could not connect directly.
type Detour struct {
	// Why is detourHome or detourThere.
	Why string `json:"why"`
	// V6 is the same as in tailnet.Route.
	V6 *bool `json:"v6,omitempty"`
}

// detour returns nil if there is nothing to do about a device's way from outside.
func (s *Server) detour(d state.Device) *Detour {
	why, v6 := s.Sessions.detour(d.ID)
	if d.Line != nil { // it has no detour to take, it either gets in or not
		why, v6 = "", nil
		if s.Line != nil {
			if now := s.Line.Runner.Status(); now != nil && now.Error == line.NoWay {
				why = detourHome
			}
		}
	}
	if why == "" || why == detourHome && s.home().V6.IsValid() {
		return nil
	}
	return &Detour{Why: why, V6: v6}
}

// postHelp saves that the owner was offered help with a detour.
func (s *Server) postHelp(r *http.Request, req state.Help) (any, error) {
	if req.Detour != detourHome && req.Detour != detourThere {
		return nil, fail(http.StatusBadRequest, fmt.Errorf("unknown detour %q", req.Detour))
	}
	return done, fail(http.StatusNotFound, s.editDevice(r.PathValue("id"), func(_ *state.State, d *state.Device) error {
		d.Help = &req
		return nil
	}))
}

// deviceTypes are the types a device can have, and the role a new one gets.
var deviceTypes = map[string]string{"tv": "tv", "phone": "mobile", "pc": "monitor"}

func roleOf(deviceType string) (string, error) {
	role, ok := deviceTypes[deviceType]
	if !ok {
		return "", fmt.Errorf("unknown type of device %q", deviceType)
	}
	return role, nil
}

var (
	pcName    = regexp.MustCompile(`(?i)book|laptop|desktop|windows|linux|deck|\b(mac|pc)\b`)
	phoneName = regexp.MustCompile(`(?i)phone|ipad|tablet|pixel|galaxy`)
)

// typeOf guesses the type of a device paired elsewhere from its role, or from
// its name if its permissions match no role.
func typeOf(c engine.Client) string {
	switch role := engine.RoleOf(c.Perm); {
	case role == "mobile", role == "" && phoneName.MatchString(c.Name) && !pcName.MatchString(c.Name):
		return "phone"
	case role == "pc", role == "monitor", role == "" && pcName.MatchString(c.Name):
		return "pc"
	default:
		return "tv"
	}
}

// matchClients makes the saved devices the same as the paired clients, which
// are what decides. It keeps what is saved about each and reports whether
// anything changed.
func matchClients(st *state.State, clients []engine.Client) bool {
	var devices []state.Device
	for _, c := range clients {
		d := state.Device{ID: c.UUID, Type: typeOf(c)}
		i := slices.IndexFunc(st.Devices, func(o state.Device) bool {
			return o.ID == c.UUID || o.ID == "" && strings.EqualFold(o.Name, c.Name)
		})
		if i >= 0 {
			d = st.Devices[i]
			d.ID = c.UUID
			if d.Type == "" {
				d.Type = typeOf(c)
			}
		}
		d.Name = c.Name
		devices = append(devices, d)
	}
	same := slices.EqualFunc(devices, st.Devices, func(a, b state.Device) bool {
		return a.ID == b.ID && a.Name == b.Name && a.Type == b.Type
	})
	st.Devices = devices
	return !same
}

var errEngineStarting = errors.New("the streaming engine is starting. Try again in a moment")

// pairedClients lists the paired clients. An engine that has just started lists
// none for a while, which must not pass for the owner's devices being gone: what
// is saved about them, such as when a guest's access ends, would go with them.
func pairedClients(ctx context.Context, admin *engine.Admin, st state.State) ([]engine.Client, error) {
	clients, err := admin.Clients(ctx)
	if err != nil || len(clients) > 0 || len(st.Devices) == 0 {
		return clients, err
	}
	if !admin.Ready(ctx) {
		return nil, errEngineStarting
	}
	return admin.Clients(ctx)
}

// loadDevices reads the paired clients and brings the saved devices up to
// date with them.
func (s *Server) loadDevices(ctx context.Context) ([]Device, error) {
	admin, err := s.Admin()
	if err != nil {
		return nil, err
	}
	clients, err := pairedClients(ctx, admin, s.state())
	if state.AccessLost(err) {
		return nil, state.ErrAccessLost
	}
	if err != nil {
		return nil, err
	}
	st, err := s.matchDevices(clients)
	if err != nil {
		return nil, err
	}
	devices := []Device{}
	for i, d := range st.Devices {
		active, last := s.Sessions.of(d.ID)
		view := Device{Device: d, Role: engine.RoleOf(clients[i].Perm), Enabled: clients[i].Enabled, Active: active, Last: last, Line: s.deviceLine(d), Detour: s.detour(d)}
		if screen, ok := clients[i].Screen(); ok {
			view.Screen = &screen
		}
		devices = append(devices, view)
	}
	return devices, nil
}

// matchDevices brings the saved devices up to date with the paired clients and
// returns the state they are in.
func (s *Server) matchDevices(clients []engine.Client) (state.State, error) {
	var st state.State
	err := s.editState(func(saved *state.State) error {
		changed := matchClients(saved, clients)
		st = *saved
		if !changed {
			return errUnchanged
		}
		return nil
	})
	return st, err
}

func (s *Server) deviceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/devices", answer(s.getDevices))
	mux.HandleFunc("POST /v1/devices/pair", answerTo(s.postPair))
	mux.HandleFunc("POST /v1/devices/{id}/name", answerTo(s.postName))
	mux.HandleFunc("POST /v1/devices/{id}/type", answerTo(s.postType))
	mux.HandleFunc("POST /v1/devices/{id}/role", answerTo(s.postRole))
	mux.HandleFunc("POST /v1/devices/{id}/screen", answerTo(s.postScreen))
	mux.HandleFunc("POST /v1/devices/{id}/help", answerTo(s.postHelp))
	mux.HandleFunc("POST /v1/devices/{id}/lift", answer(s.postLift))
	mux.HandleFunc("POST /v1/devices/{id}/disconnect", answer(s.postDisconnect))
	mux.HandleFunc("POST /v1/devices/{id}/remove", answer(s.postRemove))
	mux.HandleFunc("POST /v1/devices/{id}/until", answerTo(s.postUntil))
	mux.HandleFunc("POST /v1/devices/{id}/line/remove", answer(s.postLineRemove))
	mux.HandleFunc("GET /v1/devices/{id}/diagnosis", answer(s.getDiagnosis))
	mux.HandleFunc("GET /v1/sessions", answer(s.getSessions))
	if s.Addons != nil {
		mux.HandleFunc("POST /v1/devices/find", answer(s.postFind))
		mux.HandleFunc("POST /v1/devices/{id}/connect", answerTo(s.postConnect))
	}
}

func (s *Server) getDevices(r *http.Request) (any, error) {
	devices, err := s.loadDevices(r.Context())
	return map[string]any{"devices": devices}, fail(http.StatusServiceUnavailable, err)
}

func (s *Server) getSessions(*http.Request) (any, error) {
	return map[string]any{"sessions": s.Sessions.recent(recentSessions)}, nil
}

// deviceName is what a device can be called. Names end up in the text owners
// paste to their AI and in command lines, so nothing a shell gives meaning to
// is allowed.
var deviceName = regexp.MustCompile(`^[\p{L}\p{M}\p{N}][\p{L}\p{M}\p{N} ._'()-]*$`)

const maxName = 64 // bytes

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if len(name) > maxName || !deviceName.MatchString(name) {
		return "", errors.New("a name can have letters, digits, spaces and . _ - ' ( ), and not be too long")
	}
	return name, nil
}

// suggestName turns the name a device gives itself into one that is allowed.
func suggestName(s string) string {
	s = strings.Map(func(r rune) rune {
		if deviceName.MatchString("a" + string(r)) {
			return r
		}
		return -1
	}, s)
	s = strings.TrimLeft(s, " ._'()-")
	for len(s) > maxName {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	if s = strings.TrimSpace(s); s == "" {
		return "TV"
	}
	return s
}

// pairing is a device that shows a PIN.
type pairing struct {
	PIN  string `json:"pin"`
	Name string `json:"name"`
	Type string `json:"type"`
	// Role replaces the one the type comes with.
	Role string `json:"role"`
}

// postPair finishes pairing a device.
func (s *Server) postPair(r *http.Request, req pairing) (any, error) {
	role, err := roleOf(req.Type)
	if err != nil {
		return nil, fail(http.StatusBadRequest, err)
	}
	name, err := checkName(req.Name)
	if err != nil {
		return nil, fail(http.StatusBadRequest, err)
	}
	pair := engine.PairRequest{PIN: req.PIN, Name: name, Role: cmp.Or(req.Role, role)}
	if _, err := pair.Validate(); err != nil {
		return nil, fail(http.StatusBadRequest, err)
	}
	if s.state().Locked != nil {
		return nil, fail(http.StatusConflict, errors.New("unlock this PC before adding a device"))
	}
	admin, err := s.Admin()
	if err != nil {
		return nil, fail(http.StatusServiceUnavailable, err)
	}
	c, err := engine.Pair(r.Context(), admin, pair)
	if err != nil {
		return nil, fail(http.StatusConflict, err)
	}
	// A PC that may only look is meant as an extra screen. It also works
	// without this, so a failure does not undo the pairing.
	if _, ok := c.Screen(); ok && pair.Role == "monitor" {
		admin.SetScreen(r.Context(), c.UUID, engine.ScreenBeside)
	}
	return s.changeState(func(st *state.State) error {
		// A refresh of the panel may have seen it already.
		if d := findDevice(st, c.UUID); d != nil {
			d.Name, d.Type = c.Name, req.Type
			return nil
		}
		st.Devices = append(st.Devices, state.Device{ID: c.UUID, Name: c.Name, Type: req.Type})
		return nil
	})
}

// changeClient runs change on the paired client the request names.
func (s *Server) changeClient(r *http.Request, change func(context.Context, *engine.Admin, engine.Client) error) error {
	admin, err := s.Admin()
	if err != nil {
		return fail(http.StatusServiceUnavailable, err)
	}
	clients, err := pairedClients(r.Context(), admin, s.state())
	if err != nil {
		return fail(http.StatusBadGateway, err)
	}
	i := slices.IndexFunc(clients, func(c engine.Client) bool { return c.UUID == r.PathValue("id") })
	if i < 0 {
		return fail(http.StatusNotFound, errNoDevice)
	}
	// A device's type is guessed from its role, so save it before that can
	// change.
	if _, err := s.matchDevices(clients); err != nil {
		return err
	}
	return fail(http.StatusConflict, change(r.Context(), admin, clients[i]))
}

var errNoDevice = errors.New("this device is not paired any more")

var errNoAddress = errors.New("this device has no address yet")

func (s *Server) postName(r *http.Request, req struct {
	Name string `json:"name"`
}) (any, error) {
	name, err := checkName(req.Name)
	if err != nil {
		return nil, fail(http.StatusBadRequest, err)
	}
	return map[string]string{"name": name}, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		if slices.ContainsFunc(s.state().Devices, func(d state.Device) bool { return d.ID != c.UUID && strings.EqualFold(d.Name, name) }) {
			return engine.ErrNameTaken
		}
		return admin.SetName(ctx, c.UUID, name)
	})
}

// postType corrects the type of a device, which is a guess if Orrery did not
// pair it.
func (s *Server) postType(r *http.Request, req struct {
	Type string `json:"type"`
}) (any, error) {
	if _, err := roleOf(req.Type); err != nil {
		return nil, fail(http.StatusBadRequest, err)
	}
	return req, s.changeClient(r, func(_ context.Context, _ *engine.Admin, c engine.Client) error {
		return s.editDevice(c.UUID, func(_ *state.State, d *state.Device) error {
			d.Type = req.Type
			return nil
		})
	})
}

func (s *Server) postRole(r *http.Request, req struct {
	Role string `json:"role"`
}) (any, error) {
	if _, err := engine.RolePerm(req.Role); err != nil {
		return nil, fail(http.StatusBadRequest, err)
	}
	return req, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		_, err := admin.SetRole(ctx, c, req.Role)
		return err
	})
}

// postScreen sets what a device shows from the next time it connects.
func (s *Server) postScreen(r *http.Request, req struct {
	Screen engine.Screen `json:"screen"`
}) (any, error) {
	return req, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		return admin.SetScreen(ctx, c.UUID, req.Screen)
	})
}

// postDisconnect ends a device's stream. The device may connect again.
func (s *Server) postDisconnect(r *http.Request) (any, error) {
	return done, s.changeClient(r, func(ctx context.Context, admin *engine.Admin, c engine.Client) error {
		if err := admin.Disconnect(ctx, c.UUID); err != nil {
			return err
		}
		if err := waitUntilGone(ctx, admin, c.Name); err != nil {
			return err
		}
		s.Sessions.leave(c.UUID, time.Now().UTC())
		// Nobody expects the device to come back, so the PC gets its screens back
		// at once. Any other app may have unsaved work.
		if running, err := admin.Running(ctx); err == nil && running.Paused && running.App == engine.DesktopApp {
			admin.CloseApp(ctx) // watchPaused tries again if this fails
		}
		return nil
	})
}

var errStillStreaming = errors.New("the stream did not stop, so try again")

// waitUntilGone waits until the engine no longer streams to a device.
func waitUntilGone(ctx context.Context, admin *engine.Admin, name string) error {
	for range 20 {
		active, err := admin.ActiveStreams(ctx)
		// An engine that cannot tell has taken the request all the same.
		if err != nil || !slices.ContainsFunc(active, func(a engine.Stream) bool { return a.Device == name }) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return errStillStreaming
}

// postRemove ends a device's session and takes back its access.
func (s *Server) postRemove(r *http.Request) (any, error) {
	id := r.PathValue("id")
	err := s.changeClient(r, func(ctx context.Context, admin *engine.Admin, _ engine.Client) error {
		// Unpairing decides; a session that cannot be ended loses its access
		// with it.
		admin.Disconnect(ctx, id)
		return admin.Unpair(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	defer s.setLine()
	return s.changeState(func(st *state.State) error {
		st.Devices = slices.DeleteFunc(st.Devices, func(d state.Device) bool { return d.ID == id })
		st.Locked = slices.DeleteFunc(st.Locked, func(locked string) bool { return locked == id })
		return nil
	})
}

// postFind looks for devices on the home network that add-ons can work on.
func (s *Server) postFind(r *http.Request) (any, error) {
	found, err := discover.AndroidTVs(r.Context(), findTime)
	for i := range found {
		found[i].Name = suggestName(found[i].Name)
	}
	return map[string]any{"devices": found}, fail(http.StatusServiceUnavailable, err)
}

// errOtherTV means that the TV at the saved address is not the one that the owner
// connected, as after a new router gave out other addresses.
var errOtherTV = errors.New("another TV has this address now. Choose “Change” next to the address and pick the right TV")

var errTaken = errors.New("another device already has this address")

// reach connects to a device and saves how add-ons reach it. It fails if the
// device is another than the owner once connected.
func (s *Server) reach(ctx context.Context, device state.Device, progress func(string)) error {
	if device.Address == "" {
		return errNoAddress
	}
	identity, err := s.Addons.CheckDevice(ctx, device.Kind, device.Address, progress)
	if err != nil {
		return err
	}
	if device.Identity != "" && device.Identity != identity {
		return errOtherTV
	}
	return s.editDevice(device.ID, func(st *state.State, d *state.Device) error {
		if d.Kind == device.Kind && d.Address == device.Address && d.Identity == identity {
			return errUnchanged
		}
		for i := range st.Devices {
			o := &st.Devices[i]
			if o.ID == d.ID || o.Address != device.Address && (identity == "" || o.Identity != identity) {
				continue
			}
			if identity == "" || o.Identity == "" || o.Identity == identity {
				return errTaken
			}
			o.Address = "" // it has another one by now
		}
		d.Kind, d.Address, d.Identity = device.Kind, device.Address, identity
		return nil
	})
}

// postConnect starts connecting to the device at an address and returns the run
// to follow. Add-ons then use that address. Without one it tries the saved one.
func (s *Server) postConnect(r *http.Request, req struct {
	Address string `json:"address"`
}) (any, error) {
	st := s.state()
	d := findDevice(&st, r.PathValue("id"))
	if d == nil {
		return nil, fail(http.StatusBadRequest, errNoDevice)
	}
	if req.Address != "" {
		const kind = "android-tv"
		address, err := s.Addons.CheckAddress(kind, req.Address)
		if err != nil {
			return nil, fail(http.StatusBadRequest, err)
		}
		d.Kind, d.Address, d.Identity = kind, address, ""
	}
	if d.Address == "" {
		return nil, fail(http.StatusBadRequest, errNoAddress)
	}
	return accepted{s.Addons.check(*d, s.reach)}, nil
}

// findDevice returns the saved device with an ID or a name.
func findDevice(st *state.State, key string) *state.Device {
	for i := range st.Devices {
		if d := &st.Devices[i]; d.ID != "" && d.ID == key || strings.EqualFold(d.Name, key) {
			return d
		}
	}
	return nil
}

// installAddon gives an add-on a device, or takes it away.
func installAddon(st *state.State, installed []addonhost.Addon, addonID, device string, install bool) error {
	a := slices.IndexFunc(installed, func(a addonhost.Addon) bool { return a.Manifest.ID == addonID })
	if a < 0 {
		return fmt.Errorf("there is no add-on %q", addonID)
	}
	d := findDevice(st, device)
	if d == nil {
		return fmt.Errorf("there is no device %q", device)
	}
	m := installed[a].Manifest
	if install && !m.Supports(d.Kind) {
		return fmt.Errorf("%s cannot work on %s until it is connected for add-ons", m.Name, d.Name)
	}
	d.Addons = slices.DeleteFunc(d.Addons, func(id string) bool { return id == addonID })
	if !install {
		return nil
	}
	for _, id := range append([]string{addonID}, m.Uses...) {
		if !slices.Contains(d.Addons, id) {
			d.Addons = append(d.Addons, id)
		}
	}
	return nil
}
