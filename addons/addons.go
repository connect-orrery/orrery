// Package addons lists the add-ons that ship with Orrery. They are compiled
// into the orrery program, which runs each as a separate process.
package addons

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	deviceinsight "github.com/connect-orrery/orrery/addons/android-tv/device-insight"
	homescreen "github.com/connect-orrery/orrery/addons/android-tv/home-screen"
	systemdebloat "github.com/connect-orrery/orrery/addons/android-tv/system-debloat"
	"github.com/connect-orrery/orrery/addons/android-tv/tv"
	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/drivers/adb"
	"github.com/connect-orrery/orrery/sdk"
)

// addon is an add-on's manifest, guide and commands.
type addon struct {
	manifest []byte
	guide    string
	handlers map[string]sdk.Handler
}

var all = []addon{
	{deviceinsight.Manifest, "", deviceinsight.Handlers},
	{systemdebloat.Manifest, systemdebloat.Guide, systemdebloat.Handlers},
	{homescreen.Manifest, homescreen.Guide, homescreen.Handlers},
}

// Installed lists the add-ons for the host to run with the orrery program at
// exe.
func Installed(exe string) ([]addonhost.Addon, error) {
	var out []addonhost.Addon
	for _, a := range all {
		m, err := addonhost.ParseManifest(a.manifest)
		if err != nil {
			return nil, err
		}
		out = append(out, addonhost.Addon{Manifest: m, Guide: a.guide, Exec: []string{exe, "addon", "exec", m.ID}})
	}
	return out, nil
}

// Exec is the add-on side: it serves one request to the add-on named id.
func Exec(ctx context.Context, id string, in io.Reader, out io.Writer) error {
	for _, a := range all {
		if m, err := addonhost.ParseManifest(a.manifest); err == nil && m.ID == id {
			return sdk.Serve(ctx, a.handlers, in, out)
		}
	}
	return fmt.Errorf("there is no add-on %q", id)
}

// CheckDevice connects to a device and leaves again, to show that add-ons can
// reach it. It reports through progress when the device is asking its owner. The
// identity is the same for this device at any address, and empty if the device
// does not say who it is.
func CheckDevice(ctx context.Context, kind, address string, progress func(string)) (identity string, err error) {
	if kind != "android-tv" {
		return "", fmt.Errorf("unknown device kind %q", kind)
	}
	d, err := adb.Connect(ctx, address, func() { progress("Accept the debugging prompt on the TV") })
	if err != nil {
		return "", err
	}
	defer d.Close()
	serial, err := tv.Serial(ctx, d.Shell)
	if err != nil || serial == "" {
		return "", err
	}
	// The serial number itself is nobody else's business.
	sum := sha256.Sum256([]byte(serial))
	return hex.EncodeToString(sum[:8]), nil
}

// CheckAddress checks and completes the address of a kind of device.
func CheckAddress(kind, address string) (string, error) {
	if kind == "android-tv" {
		return adb.ParseAddress(address)
	}
	return "", fmt.Errorf("unknown device kind %q", kind)
}
