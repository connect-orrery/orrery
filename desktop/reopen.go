//go:build windows

package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var errNoShell = errors.New("nobody is signed in")

// reopen opens Orrery with the rights of the programs that the owner opens,
// and passes page on. The installer calls it, because what an installer starts
// has administrator rights, and Orrery must not.
func reopen(page string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	token, err := shellToken()
	// The shell is back within seconds when it has to restart.
	for end := time.Now().Add(15 * time.Second); err != nil && time.Now().Before(end); token, err = shellToken() {
		time.Sleep(time.Second)
	}
	if err != nil {
		return err
	}
	defer token.Close()
	dir := filepath.Dir(self)
	program, err := windows.UTF16PtrFromString(filepath.Join(dir, "orrery-desktop.exe"))
	if err != nil {
		return err
	}
	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{"orrery-desktop.exe", page}))
	if err != nil {
		return err
	}
	folder, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	start := windows.StartupInfo{}
	start.Cb = uint32(unsafe.Sizeof(start))
	var process windows.ProcessInformation
	const withProfile = 1
	// Without an environment of its own it gets the owner's.
	ok, _, err := windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateProcessWithTokenW").Call(uintptr(token), withProfile,
		uintptr(unsafe.Pointer(program)), uintptr(unsafe.Pointer(command)), 0, 0, uintptr(unsafe.Pointer(folder)),
		uintptr(unsafe.Pointer(&start)), uintptr(unsafe.Pointer(&process)))
	if ok == 0 {
		return err
	}
	windows.CloseHandle(process.Thread)
	windows.CloseHandle(process.Process)
	return nil
}

// shellToken is a copy of the rights of Windows' shell, which are those of the
// owner without administrator rights.
func shellToken() (windows.Token, error) {
	shell, _, _ := user32.NewProc("GetShellWindow").Call()
	if shell == 0 {
		return 0, errNoShell
	}
	var id uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(shell), &id); err != nil {
		return 0, err
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(process)
	var token, own windows.Token
	if err := windows.OpenProcessToken(process, syscall.TOKEN_DUPLICATE, &token); err != nil {
		return 0, err
	}
	defer token.Close()
	const access = windows.TOKEN_QUERY | windows.TOKEN_DUPLICATE | windows.TOKEN_ASSIGN_PRIMARY | windows.TOKEN_ADJUST_DEFAULT | windows.TOKEN_ADJUST_SESSIONID
	err = windows.DuplicateTokenEx(token, access, nil, windows.SecurityImpersonation, windows.TokenPrimary, &own)
	return own, err
}
