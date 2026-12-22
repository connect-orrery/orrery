package proc

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// errNoShell also means that Explorer is restarting.
var errNoShell = errors.New("nobody is signed in")

// wentOutside tells the copy that RunOutside starts not to start another one.
const wentOutside = "ORRERY_OUTSIDE"

// RunOutside runs this program again with the same arguments and the same rights
// if a packaged app started it, as some AI apps are, and returns its exit code.
// Windows can give such an app and all it starts a private copy of AppData, and
// nothing else on the PC, not even the Start menu, sees what is saved there. ok
// is false if this program can go on by itself.
func RunOutside() (code int, ok bool) {
	if os.Getenv(wentOutside) != "" {
		os.Unsetenv(wentOutside)
		return 0, false
	}
	if !contained() {
		return 0, false
	}
	program, err := os.Executable()
	if err != nil {
		return 0, false
	}
	// A child of Explorer is outside, whoever starts it.
	shell, err := Shell(windows.PROCESS_CREATE_PROCESS | windows.PROCESS_DUP_HANDLE)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(shell)
	var rights windows.Token
	const access = windows.TOKEN_QUERY | windows.TOKEN_DUPLICATE | windows.TOKEN_ASSIGN_PRIMARY
	if err := windows.OpenProcessToken(windows.CurrentProcess(), access, &rights); err != nil {
		return 0, false
	}
	defer rights.Close()

	cmd := exec.Command(program, os.Args[1:]...)
	cmd.Env = append(os.Environ(), wentOutside+"=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{ParentProcess: syscall.Handle(shell), Token: syscall.Token(rights), CreationFlags: createNoWindow}
	// It has no part in this program's console, so what it reads and writes goes
	// through pipes.
	cmd.Stdout, cmd.Stderr = struct{ io.Writer }{os.Stdout}, struct{ io.Writer }{os.Stderr}
	in, err := cmd.StdinPipe()
	if err != nil || cmd.Start() != nil {
		return 0, false
	}
	go func() {
		io.Copy(in, os.Stdin)
		in.Close()
	}()
	cmd.Wait() // also fails if there is nowhere to write to
	return cmd.ProcessState.ExitCode(), true
}

// Shell opens the process of Windows' shell, Explorer, which runs with the
// rights of the user who is signed in.
func Shell(access uint32) (windows.Handle, error) {
	window, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("GetShellWindow").Call()
	if window == 0 {
		return 0, errNoShell
	}
	var id uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(window), &id); err != nil {
		return 0, err
	}
	return windows.OpenProcess(access, false, id)
}

// contained reports whether a new file in AppData ends up somewhere else.
func contained() bool {
	dir, err := os.UserCacheDir()
	if err != nil {
		return false
	}
	folder, err := os.Open(dir)
	if err != nil {
		return false
	}
	defer folder.Close()
	file, err := os.CreateTemp(dir, "orrery-*.tmp")
	if err != nil {
		return false
	}
	defer os.Remove(file.Name())
	defer file.Close()
	asked, got := realPath(folder), realPath(file)
	return asked != "" && got != "" && !strings.EqualFold(filepath.Dir(got), asked)
}

// realPath is where an open file or folder really is.
func realPath(f *os.File) string {
	path := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(windows.Handle(f.Fd()), &path[0], uint32(len(path)), 0)
	if err != nil {
		return ""
	}
	return windows.UTF16ToString(path[:n])
}
