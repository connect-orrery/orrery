//go:build windows

package desktop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var user32 = syscall.NewLazyDLL("user32.dll")

// claim takes a name that only one process of this user can have at a time, and
// reports whether it was free. Windows frees it when the process ends.
func claim(name string) (mutex windows.Handle, first bool) {
	n, _ := windows.UTF16PtrFromString(`Local\` + name)
	mutex, err := windows.CreateMutex(nil, true, n)
	return mutex, err != windows.ERROR_ALREADY_EXISTS
}

// claimPanel makes this process the one that shows the panel. An open panel
// comes to the front and stays if page is empty; otherwise it gives way to this
// one, which opens on that page.
func claimPanel(page string) bool {
	mutex, first := claim("OrreryPanel")
	if first {
		return true
	}
	if page == "" {
		raisePanel()
		return false
	}
	const wmClose, wait = 0x0010, 5000 // milliseconds
	if window := panelWindow(); window != 0 {
		user32.NewProc("PostMessageW").Call(window, wmClose, 0, 0)
	}
	got, _ := windows.WaitForSingleObject(mutex, wait)
	return got == windows.WAIT_OBJECT_0 || got == windows.WAIT_ABANDONED
}

// panelWindow finds the panel's window. Other programs can have the same title,
// so it also goes by the kind of window.
func panelWindow() uintptr {
	class, _ := syscall.UTF16PtrFromString("webview")
	title, _ := syscall.UTF16PtrFromString(panelTitle)
	window, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
	return window
}

// raisePanel brings an open panel to the front, and reports whether there is
// one.
func raisePanel() bool {
	window := panelWindow()
	if window == 0 {
		return false
	}
	const swRestore = 9
	if minimized, _, _ := user32.NewProc("IsIconic").Call(window); minimized != 0 {
		user32.NewProc("ShowWindow").Call(window, swRestore)
	}
	user32.NewProc("SetForegroundWindow").Call(window)
	return true
}
