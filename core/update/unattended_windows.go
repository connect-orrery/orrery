package update

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"

	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/state"
)

// resultName is the file in which a job says how it ended. It is empty when the
// job went well.
const resultName = "result.txt"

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
		return "", ErrNotInstalled
	}
	return filepath.Dir(exe), nil
}

// folder is where a job puts its files. Only an administrator can write there, so
// nobody can swap what was checked.
func (j Job) folder(orrery string) string { return filepath.Join(orrery, j.Command) }

func schtasks(ctx context.Context, args ...string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	return proc.Command(ctx, filepath.Join(system, "schtasks.exe"), args...).Run()
}

func (j Job) allowed() bool { return schtasks(context.Background(), "/query", "/tn", j.task) == nil }

// UnattendedAllowed reports whether the owner allowed a phone to start jobs.
func UnattendedAllowed() bool { return UpdateJob.allowed() }

// UnattendedComplete reports whether every job has its task. A version of Orrery
// that knew fewer jobs left some out.
func UnattendedComplete() bool {
	return !slices.ContainsFunc(jobs, func(j Job) bool { return !j.allowed() })
}

// AllowUnattended allows or forbids a phone to start jobs. Windows asks the owner
// for permission first.
func AllowUnattended(ctx context.Context, on bool) error {
	if on {
		return RunInstalled(ctx, "self-update on")
	}
	return RunInstalled(ctx, "self-update off")
}

// RunInstalled runs the installed orrery.exe with administrator rights and args.
// Windows asks the owner for permission first.
func RunInstalled(ctx context.Context, args string) error {
	dir, err := installed()
	if err != nil {
		return err
	}
	return RunElevated(ctx, filepath.Join(dir, "orrery.exe"), args)
}

// SetUnattended adds the tasks or removes them. It needs administrator rights.
func SetUnattended(ctx context.Context, on bool) error {
	if !on {
		var problems error
		for _, j := range jobs {
			if j.allowed() {
				problems = errors.Join(problems, schtasks(ctx, "/delete", "/tn", j.task, "/f"))
			}
		}
		return problems
	}
	dir, err := installed()
	if err != nil {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if err := j.add(ctx, dir, user.User.Sid.String()); err != nil {
			return err
		}
	}
	return nil
}

// add gives Windows the job's task.
func (j Job) add(ctx context.Context, orrery, user string) error {
	text, err := task{User: user, Program: filepath.Join(orrery, "orrery-desktop.exe"), Arguments: j.Command, About: j.about}.xml()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(j.folder(orrery), 0o700); err != nil {
		return err
	}
	path := filepath.Join(j.folder(orrery), "task.xml")
	data := []byte{0xFF, 0xFE}
	for _, unit := range utf16.Encode([]rune(text)) {
		data = binary.LittleEndian.AppendUint16(data, unit)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	defer os.Remove(path)
	return schtasks(ctx, "/create", "/tn", j.task, "/xml", path, "/f")
}

// Start runs the job with the permission that the owner gave ahead of time, and
// waits for its end. UpdateJob closes this process when it goes well.
func (j Job) Start(ctx context.Context) error {
	return j.follow(ctx, func() error {
		if schtasks(ctx, "/run", "/tn", j.task) != nil {
			return ErrNotFinished
		}
		return nil
	})
}

// StartHere runs the job after Windows has asked the owner, who is at the PC.
func (j Job) StartHere(ctx context.Context) error {
	return j.follow(ctx, func() error {
		if err := RunInstalled(ctx, "desktop "+j.Command); errors.Is(err, ErrRefused) {
			return err
		}
		return nil // the job itself says what went wrong
	})
}

// follow starts the job and waits until it has written how it ended.
func (j Job) follow(ctx context.Context, start func() error) error {
	dir, err := installed()
	if err != nil {
		return err
	}
	started := time.Now()
	if err := start(); err != nil {
		return err
	}
	result := filepath.Join(j.folder(dir), resultName)
	for time.Since(started) < j.patience {
		if info, err := os.Stat(result); err == nil && info.ModTime().After(started) {
			text, err := os.ReadFile(result)
			if err == nil && len(text) > 0 {
				return asError(string(text))
			}
			if err == nil && !j.closes {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return ErrNotFinished
}

// Run is the job itself, which has administrator rights. It gives work a folder
// that only an administrator can write to, and notes how work ended.
func (j Job) Run(work func(ctx context.Context, folder string) error) error {
	dir, err := installed()
	if err != nil {
		return err
	}
	folder := j.folder(dir)
	os.RemoveAll(folder) // what the last run left, such as logs
	if err := cleanEnvironment(folder); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), j.patience)
	defer cancel()
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	err = work(ctx, folder)
	text := ""
	if err != nil {
		text = err.Error()
	}
	// Whoever waits must not see a half-written file.
	return errors.Join(err, state.WriteFile(filepath.Join(folder, resultName), []byte(text)))
}

// InstallNewest updates Orrery to the newest release, if that is newer than
// current. It is the work of UpdateJob, and dir the folder for the installer.
func InstallNewest(ctx context.Context, current, dir string) error {
	source, ok := Official()
	if !ok {
		return ErrNothingNewer
	}
	r, err := source.Newer(ctx, current)
	if err != nil {
		return err
	}
	if r == nil {
		return ErrNothingNewer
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
	return proc.Command(context.WithoutCancel(ctx), path, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/unattended=1").Start()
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
