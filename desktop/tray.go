//go:build windows

package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/systray"

	"github.com/connect-orrery/orrery/addons"
	"github.com/connect-orrery/orrery/core/input"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/words"
	"github.com/connect-orrery/orrery/desktop/icon"
)

// runTray runs the background service and the tray icon until the user quits. It
// also opens the panel, unless opening is "background". If the icon is there
// already, it does only that.
func runTray(logger *log.Logger, opening string) {
	if _, first := claim("OrreryTray"); !first {
		openPanel(logger, opening)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		program, err := os.Executable()
		installed, addonErr := addons.Installed(program)
		err = errors.Join(err, addonErr)
		if err != nil {
			logger.Printf("add-ons are unavailable: %v", err)
		}
		autostart := setup.Autostart{Sys: setup.OS{}, App: filepath.Join(filepath.Dir(program), "orrery-desktop.exe")}
		err = server.RunHost(ctx, logger, version, autostart, &server.Addons{Program: program, Installed: installed, CheckAddress: addons.CheckAddress, CheckDevice: addons.CheckDevice}, &server.Control{
			Input: &input.PC{}, Ready: input.Ready,
			Show: func(who string, stop func()) (func(), error) { return showSign(ownerLanguage(), who, stop) },
		})
		if errors.Is(err, server.ErrAlreadyRunning) {
			logger.Print("another Orrery service is running; the tray shows its state")
		} else if err != nil {
			logger.Printf("service stopped: %v", err)
		}
	}()
	systray.Run(func() { onTrayReady(ctx, logger, opening) }, cancel)
}

func onTrayReady(ctx context.Context, logger *log.Logger, opening string) {
	systray.SetIcon(icon.Ready())
	systray.SetTooltip("Orrery")
	status := systray.AddMenuItem("", "")
	status.Disable()
	open := systray.AddMenuItem("", "")
	settings := systray.AddMenuItem("", "")
	lock := systray.AddMenuItem("", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("", "")

	systray.SetOnTapped(func() { openPanel(logger, "") })

	show := func(st trayStatus) {
		set := func(item *systray.MenuItem, title, tooltip string) {
			item.SetTitle(words.Translate(st.language, title))
			item.SetTooltip(words.Translate(st.language, tooltip))
		}
		set(status, st.title, "")
		set(open, "Open Orrery", "Open the Orrery panel")
		set(settings, "Settings", "Language, appearance and startup")
		if st.locked {
			set(lock, "Unlock", "")
		} else {
			set(lock, "Lock now", "Block every paired device and end its session")
		}
		set(quit, "Quit Orrery", "Stop the Orrery service and remove this icon")
		systray.SetIcon(st.icon)
		systray.SetTooltip("Orrery: " + words.Translate(st.language, st.title))
	}
	show(trayStatus{title: "Starting…", icon: icon.Ready(), language: systemLanguage()})
	openPanel(logger, opening)

	go func() {
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			st := trayState(ctx)
			show(st)
			select {
			case <-ctx.Done():
				return
			case <-open.ClickedCh:
				openPanel(logger, "")
			case <-settings.ClickedCh:
				openPanel(logger, "settings")
			case <-lock.ClickedCh:
				path := "/v1/lock"
				if st.locked {
					path = "/v1/unlock"
				}
				problems, err := post(ctx, path)
				if err != nil {
					logger.Printf("%s: %v", path, err)
					openPanel(logger, "") // which shows how things stand
				} else if len(problems) > 0 {
					// A device that was not blocked can still connect.
					go messageBox("Orrery", words.Translate(st.language, "Not everything worked")+"\n\n"+strings.Join(problems, "\n"), false)
				}
			case <-quit.ClickedCh:
				systray.Quit()
				return
			case <-tick.C:
			}
		}
	}()
}

// trayStatus is what the tray shows. Its title is in English.
type trayStatus struct {
	title    string
	icon     []byte
	locked   bool
	language string
}

// trayState summarizes the host's state for the tray menu and icon.
func trayState(ctx context.Context) trayStatus {
	st := trayStatus{title: "Orrery service unavailable", icon: icon.Attention(), language: systemLanguage()}
	resp, err := local(ctx, http.MethodGet, "/v1/status")
	if err != nil {
		return st
	}
	defer resp.Body.Close()
	var status struct {
		Locked    bool           `json:"locked"`
		Waiting   int            `json:"waiting"`
		Streaming bool           `json:"streaming"`
		Engine    *struct{}      `json:"engine"`
		Settings  state.Settings `json:"settings"`
	}
	if json.NewDecoder(resp.Body).Decode(&status) != nil {
		return st
	}
	if status.Settings.Language != "auto" && status.Settings.Language != "" {
		st.language = status.Settings.Language
	}
	st.locked = status.Locked
	switch {
	case status.Waiting > 0:
		st.title = "A change is waiting for your approval"
	case status.Locked:
		st.title, st.icon = "Locked: paired devices are blocked", icon.Locked()
	case status.Engine == nil:
		st.title = "Streaming engine not running"
	case status.Streaming:
		st.title, st.icon = "Streaming", icon.Streaming()
	default:
		st.title, st.icon = "Ready", icon.Ready()
	}
	return st
}

// systemLanguage is the language Windows is shown in, or English when Orrery
// does not have it.
func systemLanguage() string {
	var name [85]uint16 // LOCALE_NAME_MAX_LENGTH
	language, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	syscall.NewLazyDLL("kernel32.dll").NewProc("LCIDToLocaleName").Call(language, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0)
	return words.Match(syscall.UTF16ToString(name[:]))
}

// local sends a request to the service's local API.
func local(ctx context.Context, method, path string) (*http.Response, error) {
	sock, err := server.SocketPath()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://orrery"+path, nil)
	if err != nil {
		return nil, err
	}
	return server.LocalClient(sock, 20*time.Second).Do(req)
}

// post asks the service for a change and returns the parts that did not work.
func post(ctx context.Context, path string) ([]string, error) {
	resp, err := local(ctx, http.MethodPost, path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var done struct {
		Problems []string `json:"problems"`
	}
	err = json.NewDecoder(resp.Body).Decode(&done)
	return done.Problems, err
}

// command is a command of this program. It opens windows of its own but no
// console.
func command(exe string, args ...string) *exec.Cmd {
	const createNoWindow = 0x08000000
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return cmd
}

// openPanel shows the panel on a page, or as it is when page is empty. It does
// nothing when page is "background".
func openPanel(logger *log.Logger, page string) {
	if page == "background" || page == "" && raisePanel() {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		logger.Print(err)
		return
	}
	cmd := command(exe, "desktop", "panel", page)
	if err := cmd.Start(); err != nil {
		logger.Printf("opening the panel: %v", err)
		return
	}
	go cmd.Wait()
}
