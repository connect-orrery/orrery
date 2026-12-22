package input

import (
	"errors"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	sendInput     = user32.NewProc("SendInput")
	mapVirtualKey = user32.NewProc("MapVirtualKeyW")
)

// mouseEvent and keyEvent are INPUT for a mouse and for a keyboard.
type mouseEvent struct {
	kind  uint32
	mouse struct {
		dx, dy            int32
		data, flags, time uint32
		extra             uintptr
	}
}

type keyEvent struct {
	kind uint32
	key  struct {
		vk, scan    uint16
		flags, time uint32
		extra       uintptr
	}
	_ [8]byte
}

const (
	kindMouse = 0
	kindKey   = 1

	mouseMove      = 0x0001
	mouseWheel     = 0x0800
	mouseWheelSide = 0x1000

	keyExtended = 0x0001
	keyUp       = 0x0002
	keyUnicode  = 0x0004
)

// buttons holds the flags that press and let go of each mouse button.
var buttons = map[string][2]uint32{"left": {0x0002, 0x0004}, "right": {0x0008, 0x0010}}

// physical names the button that does what button should do. Windows swaps the
// two if the owner chose that for the left hand, and does so here too.
func physical(button string) string {
	const swapped = 23 // SM_SWAPBUTTON
	if on, _, _ := user32.NewProc("GetSystemMetrics").Call(swapped); on == 0 {
		return button
	}
	return map[string]string{"left": "right", "right": "left"}[button]
}

// PC is this PC's mouse and keyboard. One goroutine may use it at a time.
type PC struct {
	x, y, side, wheel float64
	held              map[string]bool
}

// Ready reports why a phone must not control this PC, if so. With administrator
// rights, its input would reach the windows that Windows keeps for whoever
// sits at the PC.
func Ready() error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Orrery is running with administrator rights, which a phone must not get. Quit Orrery and open it again from the Start menu")
	}
	return nil
}

// Do carries out e. It returns ErrBlocked if Windows does not let it.
func (p *PC) Do(e Event) error {
	if locked() {
		return ErrBlocked
	}
	if err := p.do(e); err != nil {
		return err
	}
	// Windows drops what is meant for a window with more rights than Orrery,
	// but does not say so.
	if e.Button != "" && above(underMouse()) || (e.Key != "" || e.Text != "") && above(inFront()) {
		return ErrBlocked
	}
	return nil
}

func (p *PC) do(e Event) error {
	switch {
	case e.Move != [2]float64{}:
		scale := 1.0
		if dpi, _, _ := user32.NewProc("GetDpiForSystem").Call(); dpi > 0 {
			scale = float64(dpi) / 96
		}
		if dx, dy := whole(&p.x, e.Move[0]*scale), whole(&p.y, e.Move[1]*scale); dx != 0 || dy != 0 {
			return mouse(dx, dy, 0, mouseMove)
		}
	case e.Scroll != [2]float64{}:
		if n := whole(&p.side, e.Scroll[0]); n != 0 {
			if err := mouse(0, 0, uint32(n), mouseWheelSide); err != nil {
				return err
			}
		}
		if n := whole(&p.wheel, e.Scroll[1]); n != 0 {
			return mouse(0, 0, uint32(n), mouseWheel)
		}
	case e.Button != "":
		button := physical(e.Button)
		flags, ok := buttons[button]
		if !ok || p.held[button] == e.Down {
			return nil
		}
		if !e.Down {
			delete(p.held, button)
			return mouse(0, 0, 0, flags[1])
		}
		if err := mouse(0, 0, 0, flags[0]); err != nil {
			return err
		}
		if p.held == nil {
			p.held = map[string]bool{}
		}
		p.held[button] = true
	case e.Key != "":
		return press(Keys[e.Key])
	case e.Text != "":
		return write(e.Text)
	}
	return nil
}

// Release lets go of the mouse buttons that are still down.
func (p *PC) Release() {
	for button := range p.held {
		mouse(0, 0, 0, buttons[button][1])
	}
	*p = PC{}
}

// locked reports whether the lock screen or a permission prompt has the screen.
func locked() bool {
	const readObjects = 0x0001
	desktop, _, _ := user32.NewProc("OpenInputDesktop").Call(0, 0, readObjects)
	if desktop == 0 {
		return true
	}
	user32.NewProc("CloseDesktop").Call(desktop)
	return false
}

func inFront() uintptr {
	window, _, _ := user32.NewProc("GetForegroundWindow").Call()
	return window
}

func underMouse() uintptr {
	var at [2]int32
	user32.NewProc("GetPhysicalCursorPos").Call(uintptr(unsafe.Pointer(&at)))
	window, _, _ := user32.NewProc("WindowFromPhysicalPoint").Call(*(*uintptr)(unsafe.Pointer(&at)))
	return window
}

// above reports whether a window belongs to a program with administrator
// rights, which keeps others from looking at its rights.
func above(window uintptr) bool {
	var pid uint32
	user32.NewProc("GetWindowThreadProcessId").Call(window, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer token.Close()
	return token.IsElevated()
}

func mouse(dx, dy int32, data, flags uint32) error {
	e := mouseEvent{kind: kindMouse}
	e.mouse.dx, e.mouse.dy, e.mouse.data, e.mouse.flags = dx, dy, data, flags
	if n, _, _ := sendInput.Call(1, uintptr(unsafe.Pointer(&e)), unsafe.Sizeof(e)); n != 1 {
		return ErrBlocked
	}
	return nil
}

// press holds the keys of a shortcut down in order and lets go in reverse.
func press(keys []uint16) error {
	var events []keyEvent
	for _, vk := range keys {
		events = append(events, key(vk, 0))
	}
	for i := len(keys) - 1; i >= 0; i-- {
		events = append(events, key(keys[i], keyUp))
	}
	return keyboard(events)
}

// write types text in any script, without going through the input method. Line
// breaks and tabs become their keys, and other control characters nothing.
func write(text string) error {
	var events []keyEvent
	for _, r := range text {
		switch {
		case r == '\n':
			events = append(events, key(Keys["enter"][0], 0), key(Keys["enter"][0], keyUp))
		case r == '\t':
			events = append(events, key(Keys["tab"][0], 0), key(Keys["tab"][0], keyUp))
		case r >= ' ' && r != 0x7F:
			for _, unit := range utf16.Encode([]rune{r}) {
				for _, flags := range []uint32{keyUnicode, keyUnicode | keyUp} {
					e := keyEvent{kind: kindKey}
					e.key.scan, e.key.flags = unit, flags
					events = append(events, e)
				}
			}
		}
	}
	return keyboard(events)
}

func key(vk uint16, flags uint32) keyEvent {
	// The arrows, the Windows key and the media keys share their scan codes
	// with other keys and are told apart by this flag.
	if vk >= 0x25 && vk <= 0x28 || vk == 0x5B || vk >= 0xAD {
		flags |= keyExtended
	}
	scan, _, _ := mapVirtualKey.Call(uintptr(vk), 0)
	e := keyEvent{kind: kindKey}
	e.key.vk, e.key.scan, e.key.flags = vk, uint16(scan), flags
	return e
}

func keyboard(events []keyEvent) error {
	if len(events) == 0 {
		return nil
	}
	if n, _, _ := sendInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(events[0])); int(n) != len(events) {
		return ErrBlocked
	}
	return nil
}
