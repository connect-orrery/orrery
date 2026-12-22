// Package update finds newer releases of Orrery and installs them. Each release
// names its version and the hash of its installer in a file that is signed with
// the release key, so someone who can only change what GitHub serves cannot make
// Orrery install anything.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The files of a release.
const (
	InstallerName = "OrrerySetup.exe"
	ReleaseName   = "release.json"
	SignatureName = "release.sig"
)

const (
	releases      = "https://github.com/connect-orrery/orrery/releases"
	maxInstaller  = 256 << 20
	maxDescriptor = 4 << 10
	// purpose keeps the signature from being good for anything else.
	purpose = "orrery release\n"
)

// releaseKeys are the public halves of the release key and of a spare one, for
// when the first is lost. They are in base64, one on each line. Without any,
// Orrery offers no updates.
//
//go:embed release.pub
var releaseKeys string

var (
	// ErrOffline means GitHub could not be reached.
	ErrOffline = errors.New("GitHub could not be reached. Check this PC's internet connection")
	// ErrNotGenuine means a download did not come from Orrery's makers.
	ErrNotGenuine = errors.New("the download is not a genuine Orrery release, so nothing was installed")
	// ErrRestart means an installation went well and needs Windows to restart.
	ErrRestart = errors.New("Restart this PC to finish the update")
	// ErrBusy means Windows is installing something else.
	ErrBusy = errors.New("Windows is busy with another installation. Try again in a few minutes")
	// ErrRefused means the owner did not let the installer start.
	ErrRefused = errors.New("Windows did not get permission, so nothing was changed")
)

// Exit codes of Windows Installer.
const (
	installRunning        = 1618
	successRebootRequired = 3010
)

// ExitError explains the exit code of an installer. It is nil for 0.
func ExitError(code int) error {
	switch code {
	case 0:
		return nil
	case installRunning:
		return ErrBusy
	case successRebootRequired:
		return ErrRestart
	}
	return fmt.Errorf("the installer ended with code %d", code)
}

// Release is a version of Orrery.
type Release struct {
	Version string `json:"version"`
	// SHA256 is the hash of its installer.
	SHA256 string `json:"sha256"`
}

// Source is where releases come from, and the keys that may sign them.
type Source struct {
	URL    string
	Keys   []ed25519.PublicKey
	Client *http.Client
}

// Official is the source of Orrery's own releases. It is not ok in a build
// without a release key.
func Official() (s Source, ok bool) {
	for _, text := range strings.Fields(releaseKeys) {
		key, err := base64.StdEncoding.DecodeString(text)
		if err != nil || len(key) != ed25519.PublicKeySize {
			return Source{}, false
		}
		s.Keys = append(s.Keys, key)
	}
	s.URL, s.Client = releases, &http.Client{Timeout: 10 * time.Minute}
	return s, len(s.Keys) > 0
}

// Sign describes a release and signs the description.
func Sign(r Release, key ed25519.PrivateKey) (descriptor, signature []byte, err error) {
	if _, ok := parse(r.Version); !ok {
		return nil, nil, fmt.Errorf("%q is not a version", r.Version)
	}
	if descriptor, err = json.Marshal(r); err != nil {
		return nil, nil, err
	}
	sig := ed25519.Sign(key, append([]byte(purpose), descriptor...))
	return descriptor, []byte(base64.StdEncoding.EncodeToString(sig)), nil
}

// Newer returns the latest release if it is newer than current, or else nil.
func (s Source) Newer(ctx context.Context, current string) (*Release, error) {
	descriptor, err := s.get(ctx, "/latest/download/"+ReleaseName, maxDescriptor)
	if err != nil || descriptor == nil {
		return nil, err
	}
	text, err := s.get(ctx, "/latest/download/"+SignatureName, maxDescriptor)
	if err != nil {
		return nil, err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(text)))
	if err != nil || !slices.ContainsFunc(s.Keys, func(key ed25519.PublicKey) bool {
		return ed25519.Verify(key, append([]byte(purpose), descriptor...), sig)
	}) {
		return nil, ErrNotGenuine
	}
	var r Release
	if err := json.Unmarshal(descriptor, &r); err != nil {
		return nil, ErrNotGenuine
	}
	if !Later(r.Version, current) {
		return nil, nil
	}
	return &r, nil
}

// get fetches a small file. One that does not exist is nil, as before the first
// release.
func (s Source) get(ctx context.Context, path string, limit int64) ([]byte, error) {
	res, err := s.open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, ErrOffline
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil {
		return nil, ErrOffline
	}
	return data, nil
}

func (s Source) open(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+path, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.Client.Do(req)
	if err != nil {
		return nil, ErrOffline
	}
	return res, nil
}

// Download fetches the installer of r into dir, which it empties first, and
// returns its path.
func (s Source) Download(ctx context.Context, r Release, dir string) (string, error) {
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	res, err := s.open(ctx, "/download/v"+r.Version+"/"+InstallerName)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", ErrOffline
	}
	path := filepath.Join(dir, InstallerName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, io.LimitReader(res.Body, maxInstaller))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", ErrOffline
	}
	return path, nil
}

// genuine reports whether a file has the given hash.
func genuine(f io.Reader, sha string) error {
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), sha) {
		return ErrNotGenuine
	}
	return nil
}

var versionPattern = regexp.MustCompile(`^(\d{1,9})\.(\d{1,9})\.(\d{1,9})$`)

func parse(version string) (v [3]int, ok bool) {
	m := versionPattern.FindStringSubmatch(version)
	if m == nil {
		return v, false
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

// Later reports whether a is a later version than b. Nothing is later than
// something that has no version.
func Later(a, b string) bool {
	x, okA := parse(a)
	y, okB := parse(b)
	if !okA || !okB {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
