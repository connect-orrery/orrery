package server

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
)

// holdAwake asks Windows to stay awake until the thread ends or asks for the
// opposite.
func holdAwake(on bool) {
	const continuous, systemRequired = 0x80000000, 0x00000001
	state := uintptr(continuous)
	if on {
		state |= systemRequired
	}
	kernel32.NewProc("SetThreadExecutionState").Call(state)
}

// onMains reports whether this PC has mains power, which is also so when
// Windows cannot tell.
func onMains() bool {
	var status struct {
		acLine, batteryFlag, batteryPercent, systemFlag byte
		lifeTime, fullLifeTime                          uint32
	}
	ok, _, _ := kernel32.NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&status)))
	return ok == 0 || status.acLine != 0
}

// lastInput is when somebody last used the mouse or keyboard, here or from a
// device. It is zero when Windows cannot tell.
func lastInput() time.Time {
	var last struct{ size, tick uint32 }
	last.size = uint32(unsafe.Sizeof(last))
	if ok, _, _ := user32.NewProc("GetLastInputInfo").Call(uintptr(unsafe.Pointer(&last))); ok == 0 {
		return time.Time{}
	}
	now, _, _ := kernel32.NewProc("GetTickCount").Call()
	return time.Now().Add(-time.Duration(uint32(now)-last.tick) * time.Millisecond)
}
