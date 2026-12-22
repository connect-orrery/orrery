//go:build windows

package desktop

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/user"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/desktop/icon"
)

// Exit codes of the install window, which tell the installer how to go on.
const (
	installDone      = 0
	installCancelled = 2
	installAddDevice = 3
	installOpen      = 4
)

// runInstall shows the window that sets this PC up, which the installer opens
// with administrator rights. An update asks nothing. It returns one of the exit
// codes above.
func runInstall(scale float64, logger *log.Logger, update bool) (int, error) {
	if otherUser() {
		return 1, errOtherUser
	}
	config, confErr := engine.FindConfig()
	replace := setup.ToReplace(config)
	// One that was never finished starts over, and the owner decides about another
	// engine.
	update = update && setUpBefore() && replace == ""
	// The panel's browser data must not end up with files that only an
	// administrator can change.
	data, err := os.MkdirTemp("", "orrery-install-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(data)
	width, height := windowSize(920, 640, scale, workArea())
	w, err := openWebView(webview2.WebViewOptions{
		DataPath:  data,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Orrery",
			Width:  width,
			Height: height,
			Center: true,
			IconId: icon.Resource,
		},
	})
	if err != nil {
		return 1, err
	}
	defer w.Destroy()
	w.SetSize(int(width), int(height), webview2.HintFixed)
	center(uintptr(w.Window()))
	matchFrame(uintptr(w.Window()), "")

	var (
		work     sync.WaitGroup // the setup that runs
		language = ownerLanguage()
		code     = installCancelled
	)
	call := func(function string, args ...any) {
		var js []string
		for _, a := range args {
			b, _ := json.Marshal(a) // only text
			js = append(js, string(b))
		}
		w.Dispatch(func() { w.Eval(function + "(" + strings.Join(js, ", ") + ")") })
	}
	err = errors.Join(
		w.Bind("orreryLanguage", func(l string) { language = l }),
		w.Bind("orreryInstall", func(usage string) {
			code = installDone
			work.Go(func() {
				manual, err := setUp(usage, replace != "", func(step string) { call("orreryStep", step) })
				message := ""
				if err != nil {
					logger.Printf("setup: %v", err)
					message = err.Error()
				}
				call("orreryDone", message, manual)
			})
		}),
		w.Bind("orreryFinish", func(next string) {
			switch next {
			case "add":
				code = installAddDevice
			case "open":
				code = installOpen
			}
			w.Terminate()
		}))
	if err != nil {
		return 1, err
	}
	w.SetHtml(server.InstallPage(language, version, confErr == nil, replace, update))
	w.Run()
	// Closing the window does not stop what has begun, so that the engine is
	// not left half set up.
	work.Wait()
	if code != installCancelled && language != ownerLanguage() {
		if err := saveLanguage(language); err != nil {
			logger.Printf("saving the language: %v", err)
		}
	}
	return code, nil
}

var errOtherUser = errors.New("Orrery works for the Windows account that installs it, and yours is not an administrator. Sign in to Windows with an administrator account and run OrrerySetup there.")

// otherUser reports whether this program runs as somebody else than the user who
// is signed in, as when a user without administrator rights borrowed those of
// another account. Everything would then be saved for that account.
func otherUser() bool {
	me, err := user.Current()
	if err != nil {
		return false
	}
	const thisSession, userName = ^uintptr(0), 5 // WTS_CURRENT_SESSION, WTSUserName
	var text *uint16
	var size uint32
	wts := syscall.NewLazyDLL("wtsapi32.dll")
	ok, _, _ := wts.NewProc("WTSQuerySessionInformationW").Call(0, thisSession, userName, uintptr(unsafe.Pointer(&text)), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return false
	}
	defer wts.NewProc("WTSFreeMemory").Call(uintptr(unsafe.Pointer(text)))
	signedIn := windows.UTF16PtrToString(text)
	name := me.Username[strings.LastIndex(me.Username, "\\")+1:]
	return signedIn != "" && !strings.EqualFold(signedIn, name)
}

// setUpBefore reports whether setup was finished before.
func setUpBefore() bool {
	path, err := state.Path()
	if err != nil {
		return false
	}
	st, err := state.Load(path)
	return err == nil && st.Engine != nil && len(st.Engine.Token) > 0
}

// setUp runs orrery setup, reports its steps and returns the IDs of those left
// to the owner. replace means that Vibepollo may take the place of the engine.
func setUp(usage string, replace bool, report func(step string)) ([]string, error) {
	program, err := os.Executable()
	if err != nil {
		return nil, err
	}
	args := []string{"setup", "--yes", "--progress"}
	if usage != "" {
		args = append(args, "--for", usage)
	}
	if replace {
		args = append(args, "--replace-engine")
	}
	cmd := proc.Command(context.Background(), program, args...)
	var problems strings.Builder
	cmd.Stderr = &problems
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var manual []string
	for lines := bufio.NewScanner(out); lines.Scan(); {
		kind, id, _ := strings.Cut(lines.Text(), " ")
		switch kind {
		case "step":
			report(id)
		case "manual":
			manual = append(manual, id)
		}
	}
	if err := cmd.Wait(); err != nil {
		if text := strings.TrimSpace(problems.String()); text != "" {
			return nil, errors.New(strings.TrimPrefix(text, "orrery: "))
		}
		return nil, fmt.Errorf("orrery setup: %w", err)
	}
	return manual, nil
}

// ownerLanguage is the language the owner chose in Orrery before, or that of
// Windows.
func ownerLanguage() string {
	if path, err := state.Path(); err == nil {
		if st, err := state.Load(path); err == nil && st.Settings.Language != "" && st.Settings.Language != "auto" {
			return st.Settings.Language
		}
	}
	return systemLanguage()
}

func saveLanguage(language string) error {
	path, err := state.Path()
	if err != nil {
		return err
	}
	st, err := state.Load(path)
	if err != nil {
		return err
	}
	st.Settings.Language = language
	return state.Save(path, st)
}
