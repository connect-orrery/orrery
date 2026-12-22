package setup

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const tokenElevation = 20

// Elevated reports whether the process token is elevated.
func (OS) Elevated() bool {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	var elevated, size uint32
	err = syscall.GetTokenInformation(token, tokenElevation, (*byte)(unsafe.Pointer(&elevated)), uint32(unsafe.Sizeof(elevated)), &size)
	return err == nil && elevated != 0
}

// LeavePath takes dirs out of the PATH of Windows.
func (OS) LeavePath(dirs ...string) error {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	path, kind, err := key.GetStringValue("Path")
	if err != nil {
		return err
	}
	switch rest := withoutDirs(path, dirs...); {
	case rest == path:
		return nil
	case kind == registry.EXPAND_SZ:
		return key.SetExpandStringValue("Path", rest)
	default:
		return key.SetStringValue("Path", rest)
	}
}
