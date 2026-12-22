package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/discover"
	"github.com/connect-orrery/orrery/core/engine"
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
}

// deviceTypes are the types a device can have, and the role a new one gets.
var deviceTypes = map[string]string{"tv": "tv", "phone": "mobile", "pc": "monitor"}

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
// none for a while, which must not pass for the owner's devices being gone.
func pairedClients(ctx context.Context, admin *engine.Admin, st state.State) ([]engine.Client, error) {
	clients, err := admin.Clients(ctx)
	if err == nil && len(clients) == 0 && len(st.Devices) > 0 {
		return nil, errEngineStarting
	}
	return clients, err
}

// silence measures how long the engine has listed no clients.
type silence struct {
	mu          sync.Mutex
	since, last time.Time
}

// long notes that the engine lists none now, and reports whether that has gone
// on for longer than an engine takes to start. Nobody may have looked for hours,
// and what the engine listed meanwhile is not known, so a long pause between two
// looks starts it over.
func (n *silence) long(now time.Time) bool {
	const pause = 30 * time.Second
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.since.IsZero() || now.Sub(n.last) > pause {
		n.since = now
	}
	n.last = now
	return now.Sub(n.since) > time.Minute
}

func (n *silence) reset() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.since = time.Time{}
}

// loadDevices reads the paired clients and brings the saved devices up to
// date with them.
func (s *Server) loadDevices(ctx context.Context) ([]Device, error) {
	admin, err := s.Admin()
	if err != nil {
		return nil, err
	}
	clients, err := pairedClients(ctx, admin, s.state())
	if errors.Is(err, errEngineStarting) && s.noClients.long(time.Now()) {
		// The engine has had its time, so the devices are gone.
		clients, err = nil, nil
	}
	if state.AccessLost(err) {
		return nil, state.ErrAccessLost
	}
	if err != nil {
		return nil, err
	}
	s.noClients.reset()
	st, err := s.matchDevices(clients)
	if err != nil {
		return nil, err
	}
	devices := []Device{}
	for i, d := range st.Devices {
		active, last := s.Sessions.of(d.ID)
		view := Device{Device: d, Role: engine.RoleOf(clients[i].Perm), Enabled: clients[i].Enabled, Active: active, Last: last}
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
	mux.HandleFunc("GET /v1/devices", s.getDevices)
	mux.HandleFunc("POST /v1/devices/pair", s.postPair)
	mux.HandleFunc("POST /v1/devices/{id}/name", s.postName)
	mux.HandleFunc("POST /v1/devices/{id}/type", s.postType)
	mux.HandleFunc("POST /v1/devices/{id}/role", s.postRole)
	mux.HandleFunc("POST /v1/devices/{id}/screen", s.postScreen)
	mux.HandleFunc("POST /v1/devices/{id}/disconnect", s.postDisconnect)
	mux.HandleFunc("POST /v1/devices/{id}/remove", s.postRemove)
	mux.HandleFunc("POST /v1/devices/{id}/until", s.postUntil)
	mux.HandleFunc("GET /v1/devices/{id}/diagnosis", s.getDiagnosis)
	mux.HandleFunc("GET /v1/sessions", s.getSessions)
	if s.Addons != nil {
		mux.HandleFunc("POST /v1/devices/find", s.postFind)
		mux.HandleFunc("POST /v1/devices/{id}/connect", s.postConnect)
	}
}

func (s *Server) getDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := s.loadDevices(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
}

func (s *Server) getSessions(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"sessions": s.Sessions.recent(recentSessions)})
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

// postPair finishes pairing a device that shows a PIN.
func (s *Server) postPair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN  string `json:"pin"`
		Name string `json:"name"`
		Type string `json:"type"`
		// Role replaces the one the type comes with.
		Role string `json:"role"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	role, ok := deviceTypes[req.Type]
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown type of device %q", req.Type))
		return
	}
	if req.Role != "" {
		role = req.Role
	}
	name, err := checkName(req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	pair := engine.PairRequest{PIN: req.PIN, Name: name, Role: role}
	if _, err := pair.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if s.state().Locked != nil {
		writeError(w, http.StatusConflict, errors.New("unlock this PC before adding a device"))
		return
	}
	admin, err := s.Admin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	c, err := engine.Pair(r.Context(), admin, pair)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	// A PC that may only look is meant as an extra screen. It also works
	// without this, so a failure does not undo the pairing.
	if _, ok := c.Screen(); ok && role == "monitor" {
		admin.SetScreen(r.Context(), c.UUID, engine.ScreenExtend)
	}
	s.changeState(w, func(st *state.State) error {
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
func (s *Server) changeClient(w http.ResponseWriter, r *http.Request, change func(context.Context, *engine.Admin, []engine.Client, string) error) bool {
	admin, err := s.Admin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return false
	}
	clients, err := admin.Clients(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return false
	}
	id := r.PathValue("id")
	if !slices.ContainsFunc(clients, func(c engine.Client) bool { return c.UUID == id }) {
		writeError(w, http.StatusNotFound, errNoDevice)
		return false
	}
	// A device's type is guessed from its role, so save it before that can
	// change.
	if _, err := s.matchDevices(clients); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return false
	}
	if err := change(r.Context(), admin, clients, id); err != nil {
		writeError(w, http.StatusConflict, err)
		return false
	}
	return true
}

var errNoDevice = errors.New("this device is not paired any more")

var errNoAddress = errors.New("this device has no address yet")

func (s *Server) postName(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name, err := checkName(req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ok := s.changeClient(w, r, func(ctx context.Context, admin *engine.Admin, clients []engine.Client, id string) error {
		if slices.ContainsFunc(clients, func(c engine.Client) bool { return c.UUID != id && strings.EqualFold(c.Name, name) }) {
			return engine.ErrNameTaken
		}
		return admin.SetName(ctx, id, name)
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]string{"name": name})
	}
}

// postType corrects the type of a device, which is a guess if Orrery did not
// pair it.
func (s *Server) postType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type string `json:"type"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if _, ok := deviceTypes[req.Type]; !ok {
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown type of device %q", req.Type))
		return
	}
	ok := s.changeClient(w, r, func(_ context.Context, _ *engine.Admin, _ []engine.Client, id string) error {
		return s.editState(func(st *state.State) error {
			d := findDevice(st, id)
			if d == nil {
				return errNoDevice
			}
			d.Type = req.Type
			return nil
		})
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]string{"type": req.Type})
	}
}

func (s *Server) postRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	perm, err := engine.RolePerm(req.Role)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ok := s.changeClient(w, r, func(ctx context.Context, admin *engine.Admin, _ []engine.Client, id string) error {
		return admin.SetPerm(ctx, id, perm)
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]string{"role": req.Role})
	}
}

// postScreen sets what a device shows from the next time it connects.
func (s *Server) postScreen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Screen engine.Screen `json:"screen"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	ok := s.changeClient(w, r, func(ctx context.Context, admin *engine.Admin, _ []engine.Client, id string) error {
		return admin.SetScreen(ctx, id, req.Screen)
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]engine.Screen{"screen": req.Screen})
	}
}

// postDisconnect ends a device's stream. The device may connect again.
func (s *Server) postDisconnect(w http.ResponseWriter, r *http.Request) {
	ok := s.changeClient(w, r, func(ctx context.Context, admin *engine.Admin, clients []engine.Client, id string) error {
		if err := admin.Disconnect(ctx, id); err != nil {
			return err
		}
		name := clients[slices.IndexFunc(clients, func(c engine.Client) bool { return c.UUID == id })].Name
		if err := waitUntilGone(ctx, admin, name); err != nil {
			return err
		}
		s.Sessions.leave(id, time.Now().UTC())
		// Nobody expects the device to come back, so the PC gets its screens back
		// at once. Any other app may have unsaved work.
		if running, err := admin.Running(ctx); err == nil && running.Paused && running.App == engine.DesktopApp {
			admin.CloseApp(ctx) // watchPaused tries again if this fails
		}
		return nil
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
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
func (s *Server) postRemove(w http.ResponseWriter, r *http.Request) {
	ok := s.changeClient(w, r, func(ctx context.Context, admin *engine.Admin, _ []engine.Client, id string) error {
		// Unpairing decides; a session that cannot be ended loses its access
		// with it.
		admin.Disconnect(ctx, id)
		return admin.Unpair(ctx, id)
	})
	if !ok {
		return
	}
	s.changeState(w, func(st *state.State) error {
		st.Devices = slices.DeleteFunc(st.Devices, func(d state.Device) bool { return d.ID == r.PathValue("id") })
		st.Locked = slices.DeleteFunc(st.Locked, func(id string) bool { return id == r.PathValue("id") })
		return nil
	})
}

// postFind looks for devices on the home network that add-ons can work on.
func (s *Server) postFind(w http.ResponseWriter, r *http.Request) {
	found, err := discover.AndroidTVs(r.Context(), findTime)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	for i := range found {
		found[i].Name = suggestName(found[i].Name)
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": found})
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
	return s.editState(func(st *state.State) error {
		d := findDevice(st, device.ID)
		if d == nil {
			return errNoDevice
		}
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
func (s *Server) postConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string `json:"address"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	st := s.state()
	d := findDevice(&st, r.PathValue("id"))
	if d == nil {
		writeError(w, http.StatusBadRequest, errNoDevice)
		return
	}
	if req.Address != "" {
		const kind = "android-tv"
		address, err := s.Addons.CheckAddress(kind, req.Address)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		d.Kind, d.Address, d.Identity = kind, address, ""
	}
	if d.Address == "" {
		writeError(w, http.StatusBadRequest, errNoAddress)
		return
	}
	writeJSON(w, http.StatusAccepted, s.Addons.check(*d, s.reach))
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
