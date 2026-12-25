// Package state stores what Orrery has learned about this host between runs.
package state

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/secret"
)

// TVKeyFile is the file beside the state file with the key that TVs know this
// PC by.
const TVKeyFile = "tv-key"

// SchemaVersion is the current layout of the state file.
const SchemaVersion = 1

// Engine is how Orrery reaches the engine's admin API.
type Engine struct {
	Port       int    `json:"port"`
	CertSHA256 string `json:"certSha256"`
	// Token is the API token encrypted with the secret package.
	Token []byte `json:"token,omitempty"`
	// ScopesVersion is the engine.ScopesVersion the token was minted for.
	ScopesVersion int `json:"scopesVersion,omitempty"`
	// AdminUser and AdminPassword are the engine admin account Orrery
	// created; the password is encrypted with the secret package.
	AdminUser     string `json:"adminUser"`
	AdminPassword []byte `json:"adminPassword"`
}

// Usage is where the owner streams from, which decides what setup installs.
type Usage string

const (
	// UsageHome is streaming on the home network only. It needs no Tailscale.
	UsageHome Usage = "home"
	// UsageAnywhere adds streaming and managing this host away from home.
	UsageAnywhere Usage = "anywhere"
)

// Valid reports whether u is a known usage.
func (u Usage) Valid() bool { return u == UsageHome || u == UsageAnywhere }

// Settings are the owner's preferences for the app.
type Settings struct {
	// Language is the code of a language, or "auto" to follow the system.
	Language string `json:"language,omitempty"`
	// Theme is "auto", "light" or "dark".
	Theme string `json:"theme,omitempty"`
	// KeepAwake keeps this PC from going to sleep while it has mains power.
	KeepAwake bool `json:"keepAwake,omitempty"`
	// NoUpdateCheck stops Orrery from looking for new releases by itself.
	NoUpdateCheck bool `json:"noUpdateCheck,omitempty"`
	// EarlyEngine offers new versions of the engine as soon as they passed
	// Orrery's tests.
	EarlyEngine bool `json:"earlyEngine,omitempty"`
}

// WithDefaults fills in what the owner has not chosen.
func (s Settings) WithDefaults() Settings {
	if s.Language == "" {
		s.Language = "auto"
	}
	if s.Theme == "" {
		s.Theme = "auto"
	}
	return s
}

// State is the contents of the state file.
type State struct {
	SchemaVersion int `json:"schemaVersion"`
	// Usage is empty until the owner chooses; the host then works as for
	// UsageAnywhere if it has Tailscale.
	Usage Usage `json:"usage,omitempty"`
	// PhoneControl lets the owner's phone be this PC's mouse and keyboard. It
	// is not one of the Settings, because those can be changed from the phone.
	PhoneControl bool     `json:"phoneControl,omitempty"`
	Engine       *Engine  `json:"engine,omitempty"`
	Settings     Settings `json:"settings,omitzero"`
	// Owners are tailnet login names allowed to use the panel remotely, in
	// addition to the user this host is signed in to Tailscale as.
	Owners []string `json:"owners,omitempty"`
	// PreviousWebUIOrigin is the engine's origin_web_ui_allowed value before
	// setup changed it, so uninstall can restore it. An empty string means
	// the key was unset.
	PreviousWebUIOrigin *string `json:"previousWebUIOrigin,omitempty"`
	// PreviousTray is the same for its system_tray.
	PreviousTray *string `json:"previousTray,omitempty"`
	// ScreensStayOn means that setup set what the engine does with the PC's
	// screens, which was unset before.
	ScreensStayOn bool `json:"screensStayOn,omitempty"`
	// ReplacingEngine means that setup has begun to put another engine in the
	// place of the one that was there, and has not finished.
	ReplacingEngine bool `json:"replacingEngine,omitempty"`
	// Locked lists the clients that lock disabled, so unlock re-enables
	// exactly those. The PC is locked until it is nil: an empty list is a lock
	// whose devices are gone.
	Locked []string `json:"locked,omitzero"`
	// LockedAtPC means that the PC was locked by whoever is at it, so that no
	// phone can unlock it.
	LockedAtPC bool `json:"lockedAtPC,omitempty"`
	// News is the version whose news the owner has seen, or began with.
	News string `json:"news,omitempty"`
	// Devices are the paired devices, with what the engine does not know
	// about them.
	Devices []Device `json:"devices,omitempty"`
	// Line is this PC's end of the way in for phones without Tailscale. It is nil
	// until the first of them got a key.
	Line *Line `json:"line,omitempty"`
}

// Line is what the program for phones without Tailscale is told about this PC.
type Line struct {
	Port uint16 `json:"port"`
	// PrivateKey is encrypted with the secret package.
	PrivateKey []byte `json:"privateKey"`
}

// LineKey is what this PC knows a device by that comes in this way.
type LineKey struct {
	PublicKey string `json:"publicKey"`
	// SharedKey is encrypted with the secret package.
	SharedKey []byte     `json:"sharedKey"`
	Address   netip.Addr `json:"address"`
	// Outside is where the device looks for this PC.
	Outside netip.AddrPort `json:"outside,omitzero"`
	// Page means that the owner lets the device open Orrery's page this way.
	// Browsers are the hashes of the cookies that the owner confirmed for that.
	Page     bool     `json:"page,omitempty"`
	Browsers [][]byte `json:"browsers,omitempty"`
}

// Device is one of the owner's screens.
type Device struct {
	// ID is the UUID the engine gave it when it was paired.
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	// Type is "tv", "phone" or "pc".
	Type string `json:"type,omitempty"`
	// Kind is the platform add-ons work on, such as "android-tv", and Address
	// where they reach it. Both are empty until it is connected for add-ons.
	Kind    string `json:"kind,omitempty"`
	Address string `json:"address,omitempty"`
	// Identity tells it apart from another device that has its address now. It
	// is empty until add-ons have reached it.
	Identity string `json:"identity,omitempty"`
	// Addons are the IDs of the add-ons the owner installed for it.
	Addons []string `json:"addons,omitempty"`
	// Limit is set while its network cannot carry the picture it asks for, or
	// loses parts of it.
	Limit *Limit `json:"limit,omitempty"`
	// Until is when its access ends. Nil is never.
	Until *time.Time `json:"until,omitempty"`
	// Line is set if it also gets in from outside without Tailscale.
	Line *LineKey `json:"line,omitempty"`
	// Help is what the owner was last offered help with, if it could not connect
	// directly.
	Help *Help `json:"help,omitempty"`
}

// Help is an offer to the owner.
type Help struct {
	// Detour is what kept the device from a direct connection.
	Detour string `json:"detour"`
	// Hidden means that the owner does not want help with that.
	Hidden bool `json:"hidden,omitempty"`
}

// Ended reports whether the device's time is up.
func (d Device) Ended(now time.Time) bool { return d.Until != nil && !now.Before(*d.Until) }

// OpensPage reports whether the device may open Orrery's page with its key. One
// that is here for a limited time never may.
func (d Device) OpensPage() bool { return d.Line != nil && d.Line.Page && d.Until == nil }

// Limit is what a device gets for a while because of its network.
type Limit struct {
	engine.Fit
	// Away means that the device was away from home when it got the limit.
	Away  bool      `json:"away,omitempty"`
	Until time.Time `json:"until"`
}

// Path returns the state file location in the user's config directory.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Orrery", "state.json"), nil
}

// Load reads the state file at path. A missing file yields an empty State.
func Load(path string) (State, error) {
	var data []byte
	err := patiently(func() (err error) { data, err = os.ReadFile(path); return err })
	if errors.Is(err, os.ErrNotExist) {
		return State{SchemaVersion: SchemaVersion}, nil
	}
	if err != nil {
		return State{}, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, fmt.Errorf("%s: %w", path, err)
	}
	if s.SchemaVersion > SchemaVersion {
		return State{}, fmt.Errorf("%s was written by a newer Orrery (schema %d)", path, s.SchemaVersion)
	}
	return s, nil
}

// Open loads this user's state.
func Open() (State, error) {
	path, err := Path()
	if err != nil {
		return State{}, err
	}
	return Load(path)
}

// Save writes s to path.
func Save(path string, s State) error {
	s.SchemaVersion = SchemaVersion
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return WriteFile(path, data)
}

// WriteFile replaces the file at path in one step, so that nobody finds half of
// it. Only the current user can read it.
func WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync() // a power cut must not leave an empty file
	}
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return patiently(func() error { return os.Rename(tmp.Name(), path) })
}

// patiently repeats do for a moment while it fails, because Windows does not let
// one program read a file while another replaces it.
func patiently(do func() error) error {
	for tries := 0; ; tries++ {
		err := do()
		if err == nil || errors.Is(err, os.ErrNotExist) || tries == 50 {
			return err
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// ErrNoEngineAccess means setup has not saved engine access yet.
var ErrNoEngineAccess = errors.New("engine access is not set up on this host yet")

// ErrAccessLost means that what setup saved no longer opens the engine, as after
// the engine was installed anew.
var ErrAccessLost = errors.New("Orrery can't sign in to the streaming engine")

// AccessLost reports whether err is one that only another setup ends.
func AccessLost(err error) bool {
	return errors.Is(err, ErrAccessLost) || errors.Is(err, engine.ErrUnauthorized) || errors.Is(err, engine.ErrCertMismatch)
}

// CheckAccess signs in to the engine.
func (s State) CheckAccess(ctx context.Context) error {
	admin, err := s.EngineAdmin()
	if err == nil {
		_, err = admin.Clients(ctx)
	}
	return err
}

// OpenAdmin opens the engine admin API with what setup saved for this user.
func OpenAdmin() (*engine.Admin, error) {
	s, err := Open()
	if err != nil {
		return nil, err
	}
	return s.EngineAdmin()
}

// EngineAdmin opens the engine admin API with the saved token and pinned
// certificate.
func (s State) EngineAdmin() (*engine.Admin, error) {
	if s.Engine == nil || len(s.Engine.Token) == 0 {
		return nil, ErrNoEngineAccess
	}
	fp, err := hex.DecodeString(s.Engine.CertSHA256)
	if err != nil || len(fp) != 32 {
		return nil, ErrAccessLost
	}
	token, err := secret.Unprotect(s.Engine.Token)
	if err != nil {
		// Windows only decrypts it for the account and the installation of
		// Windows that encrypted it.
		return nil, ErrAccessLost
	}
	return engine.NewAdmin(s.Engine.Port, [32]byte(fp), engine.BearerAuth(string(token))), nil
}
