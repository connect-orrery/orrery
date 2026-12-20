//go:build windows

// Package desktop is Orrery's desktop app: a tray icon that runs the background
// service, the panel window opened from it, and the window that sets this PC up.
package desktop

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/update"
	"github.com/connect-orrery/orrery/core/words"
)

// version is Orrery's own.
var version string

// Run shows what the first argument names and returns the process's exit code.
// Without one it opens the panel, with the tray icon if that is missing;
// "background" only shows the icon, and "add" opens the panel to add a device.
// "install" sets this PC up, and "panel" is the panel window itself. "update" is
// for the task that updates Orrery from a phone, and "reopen" for the installer.
func Run(v string, args []string) int {
	version = v
	arg := func(i int) string {
		if i < len(args) {
			return args[i]
		}
		return ""
	}
	var err error
	// These have administrator rights, so they stay away from the owner's files.
	switch arg(0) {
	case update.UnattendedCommand:
		err = update.RunUnattended(v)
	case "reopen":
		err = reopen(arg(1))
	default:
		return show(arg)
	}
	if err != nil {
		return 1
	}
	return 0
}

// show shows what Run was asked for.
func show(arg func(int) string) (code int) {
	logger := openLog()
	scale := enableHighDPI()
	var err error
	switch arg(0) {
	case "panel":
		err = runPanel(scale, arg(1))
	case "install":
		code, err = runInstall(scale, logger, arg(1) == "update")
	default:
		runTray(logger, arg(0))
	}
	if err != nil {
		logger.Print(err)
		missing := errors.Is(err, errNoWebView)
		ok := messageBox("Orrery", words.Translate(systemLanguage(), err.Error()), missing)
		if missing && ok {
			// Explorer opens the browser as the owner, even when this program
			// has administrator rights.
			proc.Command(context.Background(), "explorer.exe", webViewDownload).Run()
		}
		code = 1
	}
	return code
}

// openLog writes to a log file, since the app has no console.
func openLog() *log.Logger {
	dir, err := os.UserCacheDir()
	if err == nil {
		dir = filepath.Join(dir, "Orrery")
		err = os.MkdirAll(dir, 0o700)
	}
	if err != nil {
		return log.New(os.Stderr, "orrery: ", log.LstdFlags)
	}
	path := filepath.Join(dir, "orrery-desktop.log")
	const enough = 1 << 20
	if info, err := os.Stat(path); err == nil && info.Size() > enough {
		os.Rename(path, path+".old") // fails while another window writes to it
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return log.New(os.Stderr, "orrery: ", log.LstdFlags)
	}
	return log.New(f, "orrery: ", log.LstdFlags)
}
