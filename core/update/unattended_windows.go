package update

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"

	"github.com/connect-orrery/orrery/core/proc"
)

// failureName is the file in which an unattended update says why it failed.
const failureName = "failure.txt"

// finishWait is how long an unattended update may take until it closes Orrery.
const finishWait = 5 * time.Minute

// installed returns Orrery's folder, which only an administrator can change. It
// fails for a copy of Orrery elsewhere.
func installed() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	programs, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(programs, exe); err != nil || !filepath.IsLocal(rel) {
		return "", errNotInstalled
	}
	return filepath.Dir(exe), nil
}

// downloads is where an unattended update puts the installer. Only an
// administrator can write there, so nobody can swap what was checked.
func downloads(dir string) string { return filepath.Join(dir, "update") }

func schtasks(ctx context.Context, args ...string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	return proc.Command(ctx, filepath.Join(system, "schtasks.exe"), args...).Run()
}

// UnattendedAllowed reports whether the owner allowed unattended updates.
func UnattendedAllowed() bool {
	return schtasks(context.Background(), "/query", "/tn", updateTask) == nil
}

// AllowUnattended allows or forbids unattended updates. Windows asks the owner
// for permission first.
func AllowUnattended(ctx context.Context, on bool) error {
	dir, err := installed()
	if err != nil {
		return err
	}
	args := "self-update off"
	if on {
		args = "self-update on"
	}
	return RunElevated(ctx, filepath.Join(dir, "orrery.exe"), args)
}

// SetUnattended adds the task or removes it. It needs administrator rights.
func SetUnattended(ctx context.Context, on bool) error {
	if !on {
		if !UnattendedAllowed() {
			return nil
		}
		return schtasks(ctx, "/delete", "/tn", updateTask, "/f")
	}
	dir, err := installed()
	if err != nil {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	text, err := task{User: user.User.Sid.String(), Program: filepath.Join(dir, "orrery-desktop.exe"), Arguments: UnattendedCommand}.xml()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(downloads(dir), 0o700); err != nil {
		return err
	}
	path := filepath.Join(downloads(dir), "task.xml")
	data := []byte{0xFF, 0xFE}
	for _, unit := range utf16.Encode([]rune(text)) {
		data = binary.LittleEndian.AppendUint16(data, unit)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	defer os.Remove(path)
	return schtasks(ctx, "/create", "/tn", updateTask, "/xml", path, "/f")
}

// StartUnattended starts an unattended update. It closes this process when it
// goes well, so StartUnattended only returns an error.
func StartUnattended(ctx context.Context) error {
	dir, err := installed()
	if err != nil {
		return err
	}
	started := time.Now()
	if err := schtasks(ctx, "/run", "/tn", updateTask); err != nil {
		return ErrNotFinished
	}
	failure := filepath.Join(downloads(dir), failureName)
	for time.Since(started) < finishWait {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		if info, err := os.Stat(failure); err == nil && info.ModTime().After(started) {
			if text, err := os.ReadFile(failure); err == nil && len(text) > 0 {
				return errors.New(string(text))
			}
		}
	}
	return ErrNotFinished
}

// RunUnattended is the unattended update itself, which Windows runs with
// administrator rights. current is the version that is installed.
func RunUnattended(current string) error {
	dir, err := installed()
	if err != nil {
		return err
	}
	if err := cleanEnvironment(downloads(dir)); err != nil {
		return err
	}
	if err := installNewest(current, downloads(dir)); err != nil {
		os.MkdirAll(downloads(dir), 0o700)
		os.WriteFile(filepath.Join(downloads(dir), failureName), []byte(err.Error()), 0o600)
		return err
	}
	return nil
}

func installNewest(current, dir string) error {
	source, ok := Official()
	if !ok {
		return errNothingNewer
	}
	ctx := context.Background()
	r, err := source.Newer(ctx, current)
	if err != nil {
		return err
	}
	if r == nil {
		return errNothingNewer
	}
	path, err := source.Download(ctx, *r, dir)
	if err != nil {
		return err
	}
	f, err := Hold(path, r.SHA256)
	if err != nil {
		return err
	}
	defer f.Close()
	// The installer closes Orrery, this process too, and opens it again.
	return proc.Command(ctx, path, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/unattended=1").Start()
}

// cleanEnvironment replaces this process's environment with that of Windows and
// the folders of the user. Any program of the user's can change the rest, and
// so what programs with administrator rights load.
func cleanEnvironment(temp string) error {
	vars, err := windows.Token(0).Environ(false)
	if err != nil {
		return err
	}
	folders := map[string]*windows.KNOWNFOLDERID{"USERPROFILE": windows.FOLDERID_Profile, "APPDATA": windows.FOLDERID_RoamingAppData, "LOCALAPPDATA": windows.FOLDERID_LocalAppData}
	for name, id := range folders {
		path, err := windows.KnownFolderPath(id, 0)
		if err != nil {
			return err
		}
		vars = append(vars, name+"="+path)
	}
	vars = append(vars, "TEMP="+temp, "TMP="+temp)
	os.Clearenv()
	for _, v := range vars {
		if name, value, ok := strings.Cut(v, "="); ok && name != "" {
			if err := os.Setenv(name, value); err != nil {
				return err
			}
		}
	}
	return nil
}
