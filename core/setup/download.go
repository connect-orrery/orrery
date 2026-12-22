package setup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/update"
)

// Release is an engine installer pinned by version and SHA-256. Orrery only
// installs the exact file that its own release or a signed EngineList names.
type Release struct {
	Version string
	URL     string
	SHA256  string
}

// EngineRelease is the Vibepollo release setup installs, and the oldest one that
// an update installs.
var EngineRelease = Release{
	Version: "2.18.9",
	URL:     "https://github.com/Nonary/Vibepollo/releases/download/2.18.9/VibepolloSetup-v2.18.9.exe",
	SHA256:  "cc840f867ed4b4462f10d12a5572e8a17748e75aefd495b5af54951a81278bed",
}

// EngineName is the engine that EngineRelease is a version of.
const EngineName = "Vibepollo"

// ToReplace names the engine that cfg belongs to if it is one that Vibepollo is
// built on. Those lack what Orrery needs to sign in and to manage devices.
func ToReplace(cfg engine.Config) string {
	name, _ := engine.Installed(cfg)
	if name == "Sunshine" || name == "Apollo" {
		return name
	}
	return ""
}

// UpdateEngine replaces an older engine with r. Its settings and paired devices
// stay. Windows asks the owner for permission.
func UpdateEngine(ctx context.Context, r Release) error {
	installer, err := download(ctx, r, os.TempDir())
	if err != nil {
		return err
	}
	defer os.Remove(installer)
	return update.RunChecked(ctx, installer, r.SHA256, "/qn /norestart")
}

// installEngine downloads r and installs it into dir, for which the process needs
// administrator rights. Without dir the engine goes where it is, or where its
// installer puts it. It returns update.ErrRestart if Windows has to restart
// afterwards. While Windows is busy with another installation it waits, and it
// stops when already says that the engine is there.
func installEngine(ctx context.Context, sys System, r Release, dir string, already func() bool) error {
	installer, err := download(ctx, r, os.TempDir())
	if err != nil {
		return err
	}
	defer os.Remove(installer)
	held, err := update.Hold(installer, r.SHA256)
	if err != nil {
		return err
	}
	defer held.Close()
	args := []string{"/qn", "/norestart"}
	if dir != "" {
		args = append(args, "INSTALL_ROOT="+dir)
	}
	for deadline := time.Now().Add(busyWait); ; {
		err := sys.Exec(ctx, installer, args...)
		var exit interface{ ExitCode() int }
		if !errors.As(err, &exit) {
			return err
		}
		switch known := update.ExitError(exit.ExitCode()); {
		case known == update.ErrRestart:
			return known
		case known != update.ErrBusy:
			return known
		case time.Now().After(deadline):
			return known
		}
		if err := update.WaitForWindows(ctx, deadline); err != nil {
			return err
		}
		if already() {
			return nil
		}
	}
}

// UpdateEngineNow is the work of update.UpdateEngineJob: it updates the engine to
// the newest version that Orrery, whose own version it is given, works with.
func UpdateEngineNow(ctx context.Context, orrery string) error {
	list := EngineList{}
	if source, ok := OfficialEngines(); ok {
		var err error
		if list, err = source.Read(ctx); err != nil {
			return err
		}
	}
	early := false
	if path, err := state.Path(); err == nil {
		st, _ := state.Load(path)
		early = st.Settings.EarlyEngine
	}
	cfg, err := engine.FindConfig()
	if err != nil {
		return err
	}
	next := list.Best(orrery, early)
	if name, version := engine.Installed(cfg); name != EngineName || !update.Later(next.Version, version) {
		return update.ErrNothingNewer
	}
	err = installEngine(ctx, OS{}, next, "", func() bool { return false })
	if err == nil && waitForEngine(ctx, cfg.Port()) != nil {
		return ErrEngineDown
	}
	return err
}

// ErrEngineDown means the engine did not come back after a restart.
var ErrEngineDown = errors.New("the streaming engine did not start. Restart this PC")

// RestartEngineNow is the work of update.RestartEngineJob: it starts the engine,
// or starts it again if it runs.
func RestartEngineNow(ctx context.Context) error {
	service := engineService(ctx, OS{})
	if service == "" {
		return errNoEngine
	}
	OS{}.Exec(ctx, "net", "stop", service) // fails when it does not run
	if err := (OS{}).Exec(ctx, "net", "start", service); err != nil {
		return ErrEngineDown
	}
	cfg, _ := engine.FindConfig()
	if waitForEngine(ctx, cfg.Port()) != nil {
		return ErrEngineDown
	}
	return nil
}

var errNoEngine = errors.New("no streaming engine was found on this PC. Run OrrerySetup again")

const maxInstallerSize = 512 << 20

var downloadClient = &http.Client{Timeout: 15 * time.Minute}

// download fetches r into a new file in dir and returns its path. The file is
// removed again unless its SHA-256 matches r.SHA256. Trouble with the network is
// update.ErrOffline.
func download(ctx context.Context, r Release, dir string) (string, error) {
	if !strings.HasPrefix(r.URL, "https://") {
		return "", errors.New("engine installer URL must use HTTPS")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return "", update.ErrOffline
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading %s: HTTP %d", r.URL, resp.StatusCode)
	}
	f, err := os.CreateTemp(dir, "engine-*.exe")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxInstallerSize+1))
	if disk := new(fs.PathError); err != nil && !errors.As(err, &disk) {
		err = update.ErrOffline
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxInstallerSize {
		err = errors.New("engine installer is larger than expected")
	}
	if got := hex.EncodeToString(h.Sum(nil)); err == nil && got != r.SHA256 {
		err = fmt.Errorf("engine installer checksum mismatch: got %s, want %s", got, r.SHA256)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
