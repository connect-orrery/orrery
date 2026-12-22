package systemdebloat

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/connect-orrery/orrery/addons/android-tv/tv"
	"github.com/connect-orrery/orrery/addons/android-tv/tv/tvtest"
)

// fakeTV answers the shell commands the add-on sends.
type fakeTV struct {
	installed map[string]bool
	off       map[string]bool
	// breaks is an app whose absence leaves the TV without a home screen.
	breaks string
	// stuck is an app the TV refuses to turn off.
	stuck string
}

func (f *fakeTV) shell(_ context.Context, command string) (string, error) {
	list := func(m map[string]bool) (string, error) {
		var b strings.Builder
		for _, name := range slices.Sorted(maps.Keys(m)) {
			fmt.Fprintf(&b, "package:%s\r\n", name)
		}
		return b.String(), nil
	}
	word := command[strings.LastIndex(command, " ")+1:]
	switch {
	case strings.HasPrefix(command, "cmd package resolve-activity"):
		if f.off[f.breaks] {
			return "No activity found\n", nil
		}
		return "priority=0\ncom.example.home/.Main\r\n", nil
	case command == "settings get secure default_input_method":
		return "com.example.keyboard/.Ime\n", nil
	case command == "dumpsys tv_input":
		return "inputMap: com.example.hdmi/.HdmiService/HW1\n", nil
	case command == "pm list packages ":
		return list(f.installed)
	case command == "pm list packages -d":
		return list(f.off)
	case strings.HasPrefix(command, "pm disable-user --user 0 "):
		if word == f.stuck {
			return "", errors.New("exit status 255")
		}
		f.off[word] = true
		return "Package " + word + " new state: disabled-user", nil
	case strings.HasPrefix(command, "pm enable --user 0 "):
		if !f.installed[word] {
			return "", errors.New("exit status 255")
		}
		delete(f.off, word)
		return "Package " + word + " new state: enabled", nil
	}
	return "", fmt.Errorf("unexpected command %q", command)
}

func newTV(t *testing.T) (*tv.TV, *fakeTV) {
	f := &fakeTV{installed: map[string]bool{}, off: map[string]bool{"com.example.already": true}}
	for _, p := range []string{"com.example.home", "com.example.keyboard", "com.example.hdmi", "com.example.already",
		"com.example.ads", "com.example.shop", "com.example.core", "com.limelight", "com.android.systemui"} {
		f.installed[p] = true
	}
	return &tv.TV{Shell: f.shell, Journal: filepath.Join(t.TempDir(), "tv.json"), Progress: func(string) {}}, f
}

func (f *fakeTV) offNames() string { return strings.Join(slices.Sorted(maps.Keys(f.off)), " ") }

func TestDisableAndRestore(t *testing.T) {
	d, f := newTV(t)
	ctx := context.Background()
	if _, err := disable(d, ctx, args{[]string{"com.example.ads", "com.example.shop", "com.example.already"}}); err != nil {
		t.Fatal(err)
	}
	if got := f.offNames(); got != "com.example.ads com.example.already com.example.shop" {
		t.Fatalf("off: %s", got)
	}
	if _, err := restore(d, ctx, args{[]string{"com.example.already"}}); err == nil {
		t.Fatal("restored an app the owner had turned off")
	}
	if _, err := restore(d, ctx, args{[]string{"com.example.ads"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := disable(d, ctx, args{[]string{"com.example.ads"}}); err != nil {
		t.Fatal(err)
	}
	delete(f.installed, "com.example.shop") // the owner uninstalled it
	delete(f.off, "com.example.shop")
	if out, err := restore(d, ctx, args{nil}); err != nil || !strings.Contains(fmt.Sprint(out), "gone:[com.example.shop]") {
		t.Fatalf("restoring all: %v, %v", out, err)
	}
	if got := f.offNames(); got != "com.example.already" {
		t.Fatalf("off after restoring all: %s", got)
	}
	var left []journalEntry
	if err := d.Load(&left); err != nil || len(left) != 0 {
		t.Fatalf("journal still holds %v", left)
	}
}

func TestDisableRefuses(t *testing.T) {
	for name, packages := range map[string][]string{
		"nothing":           {},
		"too many":          make([]string, maxBatch+1),
		"shell text":        {"com.example.ads; reboot"},
		"protected":         {"com.example.ads", "com.android.systemui"},
		"protected prefix":  {"com.android.providers.settings"},
		"Moonlight":         {"com.limelight"},
		"home screen":       {"com.example.home"},
		"keyboard":          {"com.example.keyboard"},
		"TV input":          {"com.example.hdmi"},
		"not on the device": {"com.example.unknown"},
	} {
		d, f := newTV(t)
		if _, err := disable(d, context.Background(), args{packages}); err == nil {
			t.Errorf("%s: allowed", name)
		}
		if got := f.offNames(); got != "com.example.already" {
			t.Errorf("%s: changed the TV: %s", name, got)
		}
	}
}

func TestDisableUndoesABadBatch(t *testing.T) {
	for name, setup := range map[string]func(*fakeTV){
		"home screen gone": func(f *fakeTV) { f.breaks = "com.example.core" },
		"refused":          func(f *fakeTV) { f.stuck = "com.example.core" },
	} {
		d, f := newTV(t)
		setup(f)
		_, err := disable(d, context.Background(), args{[]string{"com.example.ads", "com.example.core"}})
		if err == nil || !strings.Contains(err.Error(), "turned back on") {
			t.Errorf("%s: got %v", name, err)
		}
		if got := f.offNames(); got != "com.example.already" {
			t.Errorf("%s: left off: %s", name, got)
		}
	}
}

func TestProtectedVendorParts(t *testing.T) {
	for _, name := range []string{"com.maker.system.server", "com.maker.tvinput", "com.maker.settings", "com.maker.bt_rcu_service",
		"com.maker.providers.config", "com.maker.device.update", "com.maker.tv", "com.maker.ota", "com.maker.audio.service"} {
		if !isProtected(name) {
			t.Errorf("%s is not protected", name)
		}
	}
	for _, name := range []string{"com.maker.shop", "com.maker.gallery", "com.streaming.tv.app", "com.maker.rotation"} {
		if isProtected(name) {
			t.Errorf("%s is protected", name)
		}
	}
}

// TestOnDevice turns off an app that a new TV does not need, and turns it on
// again.
func TestOnDevice(t *testing.T) {
	d := tvtest.Connect(t)
	ctx := context.Background()
	all, err := d.Packages(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	var app string
	for _, name := range []string{"com.google.android.youtube.tv", "com.google.android.katniss", "com.google.android.tts", "com.android.dreams.basic"} {
		if all[name] {
			app = name
			break
		}
	}
	if app == "" {
		t.Fatal("no app to try with")
	}
	if out, err := disable(d, ctx, args{[]string{app}}); err != nil {
		t.Fatal(err)
	} else {
		t.Logf("%+v", out)
	}
	if off, _ := d.Packages(ctx, "-d"); !off[app] {
		t.Errorf("%s is still on", app)
	}
	if _, err := restore(d, ctx, args{}); err != nil {
		t.Fatal(err)
	}
	if off, _ := d.Packages(ctx, "-d"); off[app] {
		t.Errorf("%s is still off", app)
	}
}
