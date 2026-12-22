//go:build windows

package desktop

import (
	"errors"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/connect-orrery/orrery/core/words"
)

// The sign is a small bar at the top of the screen. It says which phone
// controls this PC and has a button that stops it. It stays above other windows
// and never takes the keyboard from them, since the phone types there.

var gdi32 = syscall.NewLazyDLL("gdi32.dll")

// The colors are those of the dark theme, as Windows orders them.
const (
	signSurface = 0x2B201A
	signBorder  = 0x64BCEC
	signInk     = 0xF2F6F7
	signButton  = 0x64BCEC
	signOnBrass = 0x03151F
)

// signFaces are the fonts for languages that Segoe UI does not have, which
// Windows would otherwise piece together from several.
var signFaces = map[string]string{"zh": "Microsoft YaHei UI", "zh-tw": "Microsoft JhengHei UI", "ja": "Yu Gothic UI", "ko": "Malgun Gothic"}

type rect struct{ left, top, right, bottom int32 }

// sign is the bar on the screen. There is never more than one.
type sign struct {
	window       uintptr
	text, button string
	face         string // the name of the font
	font, bold   uintptr
	scale        float64
	press        rect // where the button is
	stop         func()
}

var (
	signMu   sync.Mutex // held while there is a sign
	current  *sign
	signKind = sync.OnceValue(registerSign)
)

// showSign puts the sign up in a language until hide is called. It calls stop
// when the owner chooses the button, or when the sign goes away by itself.
func showSign(language, who string, stop func()) (hide func(), err error) {
	ready := make(chan error)
	s := &sign{text: strings.Replace(words.Translate(language, "{name} is controlling this PC"), "{name}", who, 1),
		button: words.Translate(language, "Disconnect"), face: signFaces[language], stop: stop}
	if s.face == "" {
		s.face = "Segoe UI"
	}
	gone := make(chan struct{})
	go func() {
		// A window belongs to the thread that makes it.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(gone)
		signMu.Lock()
		defer signMu.Unlock()
		current = s
		if err := s.open(); err != nil {
			ready <- err
			return
		}
		ready <- nil
		s.run()
	}()
	if err := <-ready; err != nil {
		return nil, err
	}
	var hiding sync.Once
	hidden := make(chan struct{})
	go func() {
		<-gone
		select {
		case <-hidden:
		default:
			stop()
		}
	}()
	return func() {
		hiding.Do(func() {
			close(hidden)
			const wmClose = 0x0010
			user32.NewProc("PostMessageW").Call(s.window, wmClose, 0, 0)
			<-gone
		})
	}, nil
}

func (s *sign) open() error {
	kind := signKind()
	if kind == 0 {
		return errors.New("the sign could not be made")
	}
	title, _ := syscall.UTF16PtrFromString("Orrery: " + s.text)
	const (
		topmost, toolWindow, noActivate = 0x8, 0x80, 0x08000000
		popup                           = 0x80000000
	)
	s.window, _, _ = user32.NewProc("CreateWindowExW").Call(topmost|toolWindow|noActivate, kind, uintptr(unsafe.Pointer(title)), popup, 0, 0, 0, 0, 0, 0, 0, 0)
	if s.window == 0 {
		return errors.New("the sign could not be shown")
	}
	// Windows 10 does not know these and shows a plain bar.
	for attribute, value := range map[uintptr]uint32{33: 2 /* round corners */, 34: signBorder} {
		setFrame(s.window, attribute, value)
	}
	s.place()
	return nil
}

func (s *sign) run() {
	var message struct {
		window, id, w, l uintptr
		time             uint32
		x, y             int32
		_                uint32
	}
	for {
		if more, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0); int32(more) <= 0 {
			break
		}
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message)))
	}
	gdi32.NewProc("DeleteObject").Call(s.font)
	gdi32.NewProc("DeleteObject").Call(s.bold)
}

func (s *sign) px(v int32) int32 { return int32(float64(v)*s.scale + 0.5) }

// place fits the sign to its text at the top of the main screen. The screens
// and their scale change when a device starts or stops streaming.
func (s *sign) place() {
	dpi, _, _ := user32.NewProc("GetDpiForWindow").Call(s.window)
	s.scale = max(1, float64(dpi)/96)
	font := func(old uintptr, weight uintptr) uintptr {
		gdi32.NewProc("DeleteObject").Call(old)
		name, _ := syscall.UTF16PtrFromString(s.face)
		const clearType = 5
		f, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(-s.px(16)), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, clearType, 0, uintptr(unsafe.Pointer(name)))
		return f
	}
	s.font, s.bold = font(s.font, 400), font(s.bold, 600)

	dc, _, _ := user32.NewProc("GetDC").Call(s.window)
	text, button := s.width(dc, s.font, s.text), s.width(dc, s.bold, s.button)
	user32.NewProc("ReleaseDC").Call(s.window, dc)
	height := s.px(52)
	s.press = rect{left: s.px(18) + text + s.px(18), top: s.px(8), bottom: height - s.px(8)}
	s.press.right = s.press.left + button + s.px(32)
	width := s.press.right + s.px(8)

	screen, _, _ := user32.NewProc("GetSystemMetrics").Call(0)
	// A long name is cut, so that the button stays on the screen.
	if over := width - (int32(screen) - s.px(24)); over > 0 {
		s.press.left, s.press.right, width = s.press.left-over, s.press.right-over, width-over
	}
	const top, noActivate, show = ^uintptr(0), 0x10, 0x40 // above all windows
	user32.NewProc("SetWindowPos").Call(s.window, top, uintptr((int32(screen)-width)/2), uintptr(s.px(12)), uintptr(width), uintptr(height), noActivate|show)
	user32.NewProc("InvalidateRect").Call(s.window, 0, 1)
}

func (s *sign) width(dc, font uintptr, text string) int32 {
	gdi32.NewProc("SelectObject").Call(dc, font)
	t, _ := syscall.UTF16FromString(text)
	var size struct{ x, y int32 }
	gdi32.NewProc("GetTextExtentPoint32W").Call(dc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)-1), uintptr(unsafe.Pointer(&size)))
	return size.x
}

func (s *sign) paint() {
	var p struct {
		dc       uintptr
		erase    int32
		area     rect
		_, _     int32
		reserved [32]byte
	}
	dc, _, _ := user32.NewProc("BeginPaint").Call(s.window, uintptr(unsafe.Pointer(&p)))
	defer user32.NewProc("EndPaint").Call(s.window, uintptr(unsafe.Pointer(&p)))
	var all rect
	user32.NewProc("GetClientRect").Call(s.window, uintptr(unsafe.Pointer(&all)))

	brush, _, _ := gdi32.NewProc("CreateSolidBrush").Call(signSurface)
	user32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&all)), brush)
	gdi32.NewProc("DeleteObject").Call(brush)

	brush, _, _ = gdi32.NewProc("CreateSolidBrush").Call(signButton)
	const noPen = 8
	pen, _, _ := gdi32.NewProc("GetStockObject").Call(noPen)
	oldBrush, _, _ := gdi32.NewProc("SelectObject").Call(dc, brush)
	gdi32.NewProc("SelectObject").Call(dc, pen)
	round := uintptr(s.px(12))
	gdi32.NewProc("RoundRect").Call(dc, uintptr(s.press.left), uintptr(s.press.top), uintptr(s.press.right), uintptr(s.press.bottom), round, round)
	gdi32.NewProc("SelectObject").Call(dc, oldBrush)
	gdi32.NewProc("DeleteObject").Call(brush)

	const transparent = 1
	gdi32.NewProc("SetBkMode").Call(dc, transparent)
	s.write(dc, s.font, signInk, s.text, rect{left: s.px(18), right: s.press.left - s.px(8), bottom: all.bottom}, 0)
	const center = 1
	s.write(dc, s.bold, signOnBrass, s.button, s.press, center)
}

func (s *sign) write(dc, font, color uintptr, text string, where rect, align uintptr) {
	gdi32.NewProc("SelectObject").Call(dc, font)
	gdi32.NewProc("SetTextColor").Call(dc, color)
	t, _ := syscall.UTF16PtrFromString(text)
	const middle, oneLine, noPrefix, endEllipsis = 0x4, 0x20, 0x800, 0x8000
	user32.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(t)), ^uintptr(0), uintptr(unsafe.Pointer(&where)), align|middle|oneLine|noPrefix|endEllipsis)
}

// onButton reports whether a point in the window, as Windows passes it, is on
// the button.
func (s *sign) onButton(point uintptr) bool {
	x, y := int32(int16(point)), int32(int16(point>>16))
	return x >= s.press.left && x < s.press.right && y >= s.press.top && y < s.press.bottom
}

// registerSign tells Windows about the sign's kind of window and returns its
// name there.
func registerSign() uintptr {
	const (
		wmDestroy, wmPaint, wmSettings, wmDisplay   = 0x02, 0x0F, 0x1A, 0x7E
		wmNoActivate, wmMove, wmPressed, wmReleased = 0x21, 0x200, 0x201, 0x202
		wmDpi                                       = 0x2E0
	)
	pressed := false
	cursor := func(id uintptr) uintptr {
		c, _, _ := user32.NewProc("LoadCursorW").Call(0, id)
		return c
	}
	arrow, hand := cursor(32512), cursor(32649)
	handle := syscall.NewCallback(func(window, message, w, l uintptr) uintptr {
		s := current
		switch message {
		case wmPaint:
			s.paint()
			return 0
		case wmNoActivate:
			const noActivate = 3
			return noActivate
		case wmMove:
			shape := arrow
			if s.onButton(l) {
				shape = hand
			}
			user32.NewProc("SetCursor").Call(shape)
			return 0
		case wmPressed:
			pressed = s.onButton(l)
			return 0
		case wmReleased:
			if pressed && s.onButton(l) {
				go s.stop()
			}
			pressed = false
			return 0
		case wmDisplay, wmDpi, wmSettings:
			s.place()
			return 0
		case wmDestroy:
			user32.NewProc("PostQuitMessage").Call(0)
			return 0
		}
		r, _, _ := user32.NewProc("DefWindowProcW").Call(window, message, w, l)
		return r
	})
	name, _ := syscall.UTF16PtrFromString("OrrerySign")
	class := struct {
		size, style                        uint32
		handle                             uintptr
		_, _                               int32
		instance, icon, cursor, background uintptr
		menu, name                         *uint16
		smallIcon                          uintptr
	}{handle: handle, name: name}
	class.size = uint32(unsafe.Sizeof(class))
	atom, _, _ := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))
	return atom
}
