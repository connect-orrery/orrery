//go:build windows

package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows/registry"

	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/desktop/icon"
)

// panelTitle is the panel window's title.
const panelTitle = "Orrery"

var errNoWebView = errors.New("Orrery needs Microsoft Edge WebView2, which is missing on this PC. Choose OK to download it from Microsoft. Install it, then try again.")

// webViewDownload is Microsoft's installer for what errNoWebView asks for.
const webViewDownload = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

// openWebView opens a window. It looks for WebView2 first, because the library
// leaves an empty window behind when it is missing.
func openWebView(options webview2.WebViewOptions) (webview2.WebView, error) {
	if version, err := webviewloader.GetInstalledVersion(); err != nil || version == "" {
		return nil, errNoWebView
	}
	w := webview2.NewWithOptions(options)
	if w == nil {
		return nil, errNoWebView
	}
	return w, nil
}

// runPanel shows the panel window on one of its pages. The page reaches the
// service only through the bound orreryStart function, which forwards to the
// local socket, so no port is opened on this machine.
func runPanel(scale float64, page string) error {
	// The claim belongs to the thread that makes it.
	runtime.LockOSThread()
	if !claimPanel(page) {
		return nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	sock, err := server.SocketPath()
	if err != nil {
		return err
	}
	width, height := windowSize(1040, 760, scale, workArea())
	w, err := openWebView(webview2.WebViewOptions{
		DataPath:  filepath.Join(cache, "Orrery", "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  panelTitle,
			Width:  width,
			Height: height,
			Center: true,
			IconId: icon.Resource,
		},
	})
	if err != nil {
		return err
	}
	defer w.Destroy()

	api := &localAPI{client: server.LocalClient(sock, 30*time.Second)}
	// Bound functions run on the window's UI thread, so each request runs in
	// the background and its result is delivered to window.orreryDone.
	start := func(id int, method, path, body string) {
		go func() {
			res, err := api.call(method, path, body)
			ok, value := err == nil, any(res)
			if err != nil {
				value = err.Error()
			}
			payload, err := json.Marshal(value)
			if err != nil {
				ok, payload = false, []byte(`"invalid response"`)
			}
			w.Dispatch(func() {
				w.Eval(fmt.Sprintf("window.orreryDone(%d, %t, %s)", id, ok, payload))
			})
		}()
	}
	if err := w.Bind("orreryStart", start); err != nil {
		return err
	}
	// The page names one of the guide's links; it cannot open other addresses.
	if err := w.Bind("orreryOpen", func(name string) {
		if url, ok := server.Links[name]; ok {
			openInBrowser(url)
		}
	}); err != nil {
		return err
	}
	load := func(page string) {
		var st state.State
		if path, err := state.Path(); err == nil {
			st, _ = state.Load(path)
		}
		matchFrame(uintptr(w.Window()), st.Settings.Theme)
		w.SetHtml(server.PanelPage(st.Settings, page))
	}
	// Bound functions must return before the page they were called from goes.
	if err := w.Bind("orreryReload", func() { go w.Dispatch(func() { load("settings") }) }); err != nil {
		return err
	}
	load(page)
	w.Run()
	return nil
}

// enableHighDPI makes the process render at the monitor's native resolution
// instead of being bitmap-scaled by Windows, and returns the system scale
// factor for sizing the window.
func enableHighDPI() float64 {
	const perMonitorAwareV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	user32.NewProc("SetProcessDpiAwarenessContext").Call(perMonitorAwareV2)
	if dpi, _, _ := user32.NewProc("GetDpiForSystem").Call(); dpi > 0 {
		return float64(dpi) / 96
	}
	return 1
}

// setFrame sets how Windows draws a window's frame. It does nothing where Windows
// does not know attribute.
func setFrame(window, attribute uintptr, value uint32) {
	syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(window, attribute, uintptr(unsafe.Pointer(&value)), 4)
}

// matchFrame gives a window's title bar the color that the page below it has at
// its upper edge in a theme, which is "light", "dark" or that of the system.
// Windows 10 only knows light and dark.
func matchFrame(window uintptr, theme string) {
	// Windows orders colors as blue, green, red.
	dark, bar, text := uint32(0), uint32(0xF0E2D2), uint32(0x1D1816)
	if theme == "dark" || theme != "light" && systemIsDark() {
		dark, bar, text = 1, 0x57381F, 0xF2F6F7
	}
	const darkMode, captionColor, textColor = 20, 35, 36
	setFrame(window, darkMode, dark)
	setFrame(window, captionColor, bar)
	setFrame(window, textColor, text)
}

// systemIsDark reports whether apps are dark in the Windows settings.
func systemIsDark() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	light, _, err := key.GetIntegerValue("AppsUseLightTheme")
	return err == nil && light == 0
}

// workArea is the main screen without the taskbar. It is empty if Windows does
// not say.
func workArea() (area rect) {
	const getWorkArea = 0x0030
	user32.NewProc("SystemParametersInfoW").Call(getWorkArea, 0, uintptr(unsafe.Pointer(&area)), 0)
	return area
}

// center moves a window to the middle of the work area.
func center(window uintptr) {
	area := workArea()
	var at rect
	if ok, _, _ := user32.NewProc("GetWindowRect").Call(window, uintptr(unsafe.Pointer(&at))); ok == 0 || area == (rect{}) {
		return
	}
	x := area.left + (area.right-area.left-(at.right-at.left))/2
	y := area.top + (area.bottom-area.top-(at.bottom-at.top))/2
	const noSize, noZOrder, noActivate = 0x1, 0x4, 0x10
	user32.NewProc("SetWindowPos").Call(window, 0, uintptr(x), uintptr(max(y, area.top)), 0, 0, noSize|noZOrder|noActivate)
}

// windowSize is how large a window can be that should have a size at a scale. It
// leaves some room for the frame, whose title bar must stay in reach.
func windowSize(width, height, scale float64, area rect) (w, h uint) {
	const room = 0.9
	w, h = uint(width*scale), uint(height*scale)
	if area == (rect{}) {
		return w, h
	}
	return min(w, uint(room*float64(area.right-area.left))), min(h, uint(room*float64(area.bottom-area.top)))
}

func openInBrowser(url string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(url)
	const swShowNormal = 1
	syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, swShowNormal)
}

// messageBox shows a message in front of other windows and reports whether the
// owner chose OK. With ask they can also choose Cancel.
func messageBox(title, text string, ask bool) bool {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	const (
		mbOKCancel      = 0x1
		mbIconError     = 0x10
		mbSetForeground = 0x10000
		mbTopmost       = 0x40000
		idOK            = 1
	)
	flags := uintptr(mbIconError | mbSetForeground | mbTopmost)
	if ask {
		flags |= mbOKCancel
	}
	choice, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags)
	return choice == idOK
}
