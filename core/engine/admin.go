package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"
	"time"
)

// Scope grants an API token access to one path for the listed methods.
type Scope struct {
	Path    string   `json:"path"`
	Methods []string `json:"methods"`
}

// OrreryScopes are the admin API calls Orrery's own token is limited to.
var OrreryScopes = []Scope{
	{Path: "/api/pin", Methods: []string{"POST"}},
	{Path: "/api/clients/list", Methods: []string{"GET"}},
	{Path: "/api/clients/update", Methods: []string{"POST"}},
	{Path: "/api/clients/unpair", Methods: []string{"POST"}},
	{Path: "/api/clients/disconnect", Methods: []string{"POST"}},
	{Path: "/api/session/status", Methods: []string{"GET"}},
	{Path: "/api/apps/close", Methods: []string{"POST"}},
	{Path: "/api/history/sessions", Methods: []string{"GET"}},
	{Path: "/api/history/sessions/active", Methods: []string{"GET"}},
	{Path: "/api/history/sessions/([A-Fa-f0-9-]+)", Methods: []string{"GET"}},
	{Path: "/api/host/info", Methods: []string{"GET"}},
	{Path: "/api/config", Methods: []string{"GET", "PATCH"}},
}

// ScopesVersion changes whenever OrreryScopes does, so setup knows to mint a
// new token.
const ScopesVersion = 5

// ErrCertMismatch means the admin endpoint presented a certificate other than
// the pinned one.
var ErrCertMismatch = errors.New("engine certificate does not match the pinned fingerprint")

// ErrUnauthorized means the engine rejected Orrery's credentials.
var ErrUnauthorized = errors.New("the engine rejected the credentials")

// ErrNoPendingPair means the engine had no pairing request matching the PIN.
var ErrNoPendingPair = errors.New("these digits do not match, or the device stopped waiting. Enter the ones Moonlight shows now")

// Client is a paired device as the engine reports it.
type Client struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	Perm    Perm   `json:"perm"`
	Enabled bool   `json:"enabled"`
	// DisplayMode and DisplayLayout are nil if the engine does not have them.
	DisplayMode   *string `json:"virtual_display_mode"`
	DisplayLayout *string `json:"virtual_display_layout"`
}

// Admin calls the engine's admin API over HTTPS on this machine.
type Admin struct {
	port          int
	base          string
	authorization string
	http          *http.Client
}

// BasicAuth builds an Authorization header for the engine's admin account.
func BasicAuth(user, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
}

// BearerAuth builds an Authorization header for an API token.
func BearerAuth(token string) string { return "Bearer " + token }

// NewAdmin returns a client for the admin API on the given port. The engine's
// certificate is self-signed, so it is checked against certSHA256 instead of
// a certificate authority.
func NewAdmin(port int, certSHA256 [32]byte, authorization string) *Admin {
	tr := &http.Transport{TLSClientConfig: &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || sha256.Sum256(cs.PeerCertificates[0].Raw) != certSHA256 {
				return ErrCertMismatch
			}
			return nil
		},
	}}
	return &Admin{
		port:          port,
		base:          fmt.Sprintf("https://127.0.0.1:%d", port),
		authorization: authorization,
		http:          &http.Client{Transport: tr, Timeout: 10 * time.Second},
	}
}

// CreateToken mints an API token limited to scopes.
func (a *Admin) CreateToken(ctx context.Context, scopes []Scope) (string, error) {
	var out struct {
		Token string `json:"token"`
		Error string `json:"error"`
	}
	if err := a.call(ctx, http.MethodPost, "/api/token", map[string]any{"scopes": scopes}, &out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", fmt.Errorf("create token: %s", out.Error)
	}
	return out.Token, nil
}

// SubmitPIN completes a pairing request started by a Moonlight client and
// names the new client.
func (a *Admin) SubmitPIN(ctx context.Context, pin, name string) error {
	return a.change(ctx, "/api/pin", map[string]string{"pin": pin, "name": name}, ErrNoPendingPair)
}

// Ready reports whether the engine has read its devices, which can take minutes
// after its start. Until then its admin API lists none. It answers devices only
// afterwards, one port below.
func (a *Admin) Ready(ctx context.Context) bool {
	_, err := Probe(ctx, a.port-1)
	return err == nil
}

// Clients lists every paired client.
func (a *Admin) Clients(ctx context.Context) ([]Client, error) {
	var out struct {
		NamedCerts []Client `json:"named_certs"`
	}
	if err := a.call(ctx, http.MethodGet, "/api/clients/list", nil, &out); err != nil {
		return nil, err
	}
	return out.NamedCerts, nil
}

// SetPerm replaces a client's permissions.
func (a *Admin) SetPerm(ctx context.Context, uuid string, perm Perm) error {
	return a.setFields(ctx, uuid, map[string]any{"perm": uint32(perm)})
}

// SetName renames a client.
func (a *Admin) SetName(ctx context.Context, uuid, name string) error {
	return a.setFields(ctx, uuid, map[string]any{"name": name})
}

// setFields changes fields of a client.
func (a *Admin) setFields(ctx context.Context, uuid string, fields map[string]any) error {
	return a.edit(ctx, uuid, func(record map[string]json.RawMessage) error {
		for k, v := range fields {
			var err error
			if record[k], err = json.Marshal(v); err != nil {
				return err
			}
		}
		return nil
	})
}

// edit changes the record of a client. The engine resets every field an update
// omits, so the full record is read and written back.
func (a *Admin) edit(ctx context.Context, uuid string, change func(map[string]json.RawMessage) error) error {
	var list struct {
		NamedCerts []map[string]json.RawMessage `json:"named_certs"`
	}
	if err := a.call(ctx, http.MethodGet, "/api/clients/list", nil, &list); err != nil {
		return err
	}
	for _, record := range list.NamedCerts {
		var id string
		if json.Unmarshal(record["uuid"], &id) != nil || id != uuid {
			continue
		}
		if err := change(record); err != nil {
			return err
		}
		return a.change(ctx, "/api/clients/update", record, fmt.Errorf("engine refused to update client %s", uuid))
	}
	return fmt.Errorf("no paired client with uuid %s", uuid)
}

// Fit is what a client gets so that the picture suits its network.
type Fit struct {
	// Kbps is how many kbit/s it gets at most, whatever it asks for. 0 is no
	// limit.
	Kbps int `json:"kbps,omitempty"`
	// Repair is how many percent of the picture's packets are sent on top, from
	// which the client restores lost ones by itself. They count towards the
	// bitrate. 0 is the engine's usual share.
	Repair int `json:"repair,omitempty"`
}

// repairShare is the engine's setting for the share of repair data.
const repairShare = "fec_percentage"

// settings returns what is set in the engine for all clients.
func (a *Admin) settings(ctx context.Context) (values map[string]any, err error) {
	err = a.call(ctx, http.MethodGet, "/api/config", nil, &values)
	return values, err
}

// RepairNow changes the share of repair data in the streams that run, until the
// last one ends. 0 is the usual share. One that the owner set stays.
//
// The engine sends every picture with the share in its settings, but reads them
// again only when no stream runs or when one changes that cannot disturb a stream.
// So this sets the share, touches such a setting and takes the share out again,
// which then counts from the next stream on.
func (a *Admin) RepairNow(ctx context.Context, percent int) error {
	const harmless = "session_history_ttl_days"
	old, err := a.settings(ctx)
	if err != nil {
		return err
	}
	if old[repairShare] != nil {
		return errors.New("the owner set the share of repair data")
	}
	set := func(ctx context.Context, name string, value any) (applied bool, err error) {
		var out struct {
			Applied bool `json:"appliedNow"`
		}
		err = a.call(ctx, http.MethodPatch, "/api/config", map[string]any{name: value}, &out)
		return out.Applied, err
	}
	if percent > 0 {
		defer set(context.WithoutCancel(ctx), repairShare, nil)
		if _, err := set(ctx, repairShare, strconv.Itoa(percent)); err != nil {
			return err
		}
	}
	applied, err := set(ctx, harmless, old[harmless])
	if err == nil && !applied {
		err = errors.New("the engine did not read its settings again")
	}
	return err
}

// SetFit changes what a client gets from its next connection on. A setting that
// is not what Orrery made it before is the owner's own and stays, and SetFit
// returns fit without it.
func (a *Admin) SetFit(ctx context.Context, uuid string, before, fit Fit) (Fit, error) {
	const settings = "config_overrides"
	unchanged := errors.New("nothing to change")
	if fit.Repair > 0 {
		if all, err := a.settings(ctx); err == nil && all[repairShare] != nil {
			fit.Repair = 0
		}
	}
	err := a.edit(ctx, uuid, func(record map[string]json.RawMessage) error {
		var own map[string]string
		if record[settings] != nil {
			if err := json.Unmarshal(record[settings], &own); err != nil {
				return err
			}
		}
		if own == nil {
			own = map[string]string{}
		}
		old := maps.Clone(own)
		for name, x := range map[string]struct {
			before int
			now    *int
		}{"max_bitrate": {before.Kbps, &fit.Kbps}, repairShare: {before.Repair, &fit.Repair}} {
			if now, ok := own[name]; ok && now != strconv.Itoa(x.before) {
				*x.now = 0
				continue
			}
			delete(own, name)
			if *x.now > 0 {
				own[name] = strconv.Itoa(*x.now)
			}
		}
		if maps.Equal(old, own) {
			return unchanged
		}
		var err error
		record[settings], err = json.Marshal(own)
		return err
	})
	if errors.Is(err, unchanged) {
		err = nil
	}
	return fit, err
}

// SetEnabled allows or blocks a client without touching its other settings.
func (a *Admin) SetEnabled(ctx context.Context, uuid string, enabled bool) error {
	return a.change(ctx, "/api/clients/update", map[string]any{"uuid": uuid, "enabled": enabled}, fmt.Errorf("engine refused to change client %s", uuid))
}

// Unpair takes back a client's access for good.
func (a *Admin) Unpair(ctx context.Context, uuid string) error {
	return a.change(ctx, "/api/clients/unpair", map[string]string{"uuid": uuid}, fmt.Errorf("engine refused to remove client %s", uuid))
}

// Disconnect ends a client's active session.
func (a *Admin) Disconnect(ctx context.Context, uuid string) error {
	return a.change(ctx, "/api/clients/disconnect", map[string]string{"uuid": uuid}, nil)
}

// DesktopApp is the engine's name for streaming the whole desktop.
const DesktopApp = "Desktop"

// Running is what the engine streams or holds open.
type Running struct {
	App string `json:"appName"`
	// Paused means the app is open, but no device is connected to it.
	Paused bool `json:"paused"`
}

// Running returns what the engine streams or holds open.
func (a *Admin) Running(ctx context.Context) (Running, error) {
	var out Running
	err := a.call(ctx, http.MethodGet, "/api/session/status", nil, &out)
	return out, err
}

// CloseApp ends what the engine streams or holds open, which also removes its
// virtual display.
func (a *Admin) CloseApp(ctx context.Context) error {
	return a.change(ctx, "/api/apps/close", struct{}{}, errors.New("the engine could not close the app"))
}

// change has the engine change something. It returns refused if the engine answers
// that it did not.
func (a *Admin) change(ctx context.Context, path string, in any, refused error) error {
	var out struct {
		Status bool `json:"status"`
	}
	err := a.call(ctx, http.MethodPost, path, in, &out)
	if err == nil && !out.Status {
		return refused
	}
	return err
}

func (a *Admin) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", a.authorization)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		if errors.Is(err, ErrCertMismatch) {
			return ErrCertMismatch
		}
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("%s %s: %w", method, path, ErrUnauthorized)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: HTTP %d", method, path, resp.StatusCode)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	return nil
}
