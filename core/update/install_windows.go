package update

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	hidden     = 0
	showNormal = 1
)

// Install starts the installer at path if it is the one r names. Windows asks
// the owner for permission first, and Install waits for the answer. The
// installer then closes Orrery by itself.
func Install(path string, r Release) error {
	f, err := Hold(path, r.SHA256)
	if err != nil {
		return err
	}
	process, err := elevate(path, "", showNormal)
	if err != nil {
		f.Close()
		return err
	}
	syscall.CloseHandle(process)
	running = f
	return nil
}

// running is the installer that Install started. It stays open, so that what
// was checked is also what the installer reads.
var running *os.File

// RunElevated runs a program with administrator rights, out of sight, and waits
// for it. Only an administrator must be able to change the program.
func RunElevated(ctx context.Context, path, args string) error {
	process, err := elevate(path, args, hidden)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(process)
	for {
		const step = 500 // milliseconds
		event, err := syscall.WaitForSingleObject(process, step)
		if err != nil {
			return err
		}
		if event == syscall.WAIT_OBJECT_0 {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(process, &code); err != nil {
		return err
	}
	return ExitError(int(code))
}

// Hold opens the file at path if it has the given hash. Nobody can change or
// replace the file until it is closed.
func Hold(path, sha256 string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(h), path)
	if err := genuine(f, sha256); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// WaitForWindows waits until Windows Installer has finished the installation it
// is busy with, but not beyond the deadline.
func WaitForWindows(ctx context.Context, deadline time.Time) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		if !installing() || time.Now().After(deadline) {
			return nil
		}
	}
}

// installing reports whether Windows Installer holds its lock.
func installing() bool {
	// A lock belongs to the thread that takes it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	name, _ := windows.UTF16PtrFromString(`Global\_MSIExecute`)
	lock, err := windows.OpenMutex(windows.SYNCHRONIZE|windows.MUTEX_MODIFY_STATE, false, name)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(lock)
	event, err := windows.WaitForSingleObject(lock, 0)
	if err != nil || event == uint32(windows.WAIT_TIMEOUT) {
		return err == nil
	}
	windows.ReleaseMutex(lock)
	return false
}

// executeInfo is SHELLEXECUTEINFOW.
type executeInfo struct {
	size       uint32
	mask       uint32
	window     uintptr
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instance   uintptr
	idList     uintptr
	class      *uint16
	classKey   uintptr
	hotKey     uint32
	icon       uintptr
	process    syscall.Handle
}

// elevate starts a program with administrator rights. It returns once the owner
// has answered Windows.
func elevate(path, args string, show int32) (syscall.Handle, error) {
	if path == "" {
		return 0, exec.ErrNotFound
	}
	const keepProcess, noAsync = 0x40, 0x100
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	parameters, err := syscall.UTF16PtrFromString(args)
	if err != nil {
		return 0, err
	}
	info := executeInfo{mask: keepProcess | noAsync, verb: verb, file: file, parameters: parameters, show: show}
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, err := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		const cancelled = syscall.Errno(1223)
		if errors.Is(err, cancelled) {
			return 0, ErrRefused
		}
		return 0, err
	}
	return info.process, nil
}
