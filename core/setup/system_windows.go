package setup

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Elevated reports whether the process token is elevated.
func (OS) Elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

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
