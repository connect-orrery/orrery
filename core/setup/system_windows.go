package setup

import (
	"path/filepath"
	"unicode/utf8"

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

// SetHidden hides a file or shows it again.
func (OS) SetHidden(path string, on bool) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attributes, err := windows.GetFileAttributes(name)
	if err != nil {
		return err
	}
	if attributes &^= windows.FILE_ATTRIBUTE_HIDDEN; on {
		attributes |= windows.FILE_ATTRIBUTE_HIDDEN
	}
	return windows.SetFileAttributes(name, attributes)
}

func isHidden(path string) bool {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attributes, err := windows.GetFileAttributes(name)
	return err == nil && attributes&windows.FILE_ATTRIBUTE_HIDDEN != 0
}

// engineLink is where the engine's installer puts its Start menu shortcut.
func engineLink() string {
	programs, err := windows.KnownFolderPath(windows.FOLDERID_CommonPrograms, 0)
	if err != nil {
		return ""
	}
	return filepath.Join(programs, EngineName, EngineName+".lnk")
}

// consoleText reads what a program of Windows prints, which is in the old
// character set of Windows' language.
func consoleText(out []byte) string {
	const oem = 1 // CP_OEMCP
	if len(out) == 0 || utf8.Valid(out) {
		return string(out)
	}
	text := make([]uint16, len(out))
	n, err := windows.MultiByteToWideChar(oem, 0, &out[0], int32(len(out)), &text[0], int32(len(text)))
	if err != nil {
		return string(out)
	}
	return windows.UTF16ToString(text[:n])
}
