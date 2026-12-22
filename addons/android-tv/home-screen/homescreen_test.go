package homescreen

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/connect-orrery/orrery/addons/android-tv/tv"
	"github.com/connect-orrery/orrery/addons/android-tv/tv/tvtest"
)

const (
	maker = "com.example.home"
	calm  = "com.example.calm"
)

// fakeTV answers the shell commands the add-on sends.
type fakeTV struct {
	home, front string
	off         map[string]bool
	// insists means that the TV opens its own home screen while that is on, and
	// refuses that it accepts no other one.
	insists, refuses bool
	asks             bool
}

func (f *fakeTV) shell(_ context.Context, command string) (string, error) {
	word := command[strings.LastIndex(command, " ")+1:]
	switch {
	case strings.HasPrefix(command, "cmd package query-activities"):
		out := "2 activities found:\n  priority=-1000\n  com.android.tv.settings/.system.FallbackHome\r\n"
		for _, name := range []string{calm, maker} {
			if !f.off[name] {
				out += "  priority=0\n    " + name + "/.Main\r\n"
			}
		}
		return out, nil
	case strings.HasPrefix(command, "cmd package resolve-activity"):
		if f.asks {
			return "priority=0\nandroid/com.android.internal.app.ResolverActivity\n", nil
		}
		return "priority=0\n" + f.home + "/.Main\r\n", nil
	case strings.HasPrefix(command, "cmd package set-home-activity"):
		if !f.refuses && !f.off[tv.App(word)] {
			f.home, f.asks = tv.App(word), false
		}
		return "Success\n", nil
	case strings.HasPrefix(command, "input keyevent"):
		if f.front = f.home; f.insists && !f.off[maker] {
			f.front = maker
		}
		return "", nil
	case command == "dumpsys activity activities":
		return "  topResumedActivity=ActivityRecord{1a2b u0 " + f.front + "/.Main t7}\n", nil
	case strings.HasPrefix(command, "pm list packages"):
		if word == "-d" {
			return "package:" + strings.Join(slices.Sorted(maps.Keys(f.off)), "\npackage:"), nil
		}
		return "package:" + maker + "\r\npackage:" + calm + "\r\npackage:" + googleSetup + "\n", nil
	case strings.HasPrefix(command, "pm disable-user"):
		f.off[word] = true
		return "new state: disabled-user", nil
	case strings.HasPrefix(command, "pm enable"):
		delete(f.off, word)
		return "new state: enabled", nil
	case strings.HasPrefix(command, "am start"):
		return "Starting: Intent", nil
	}
	return "", fmt.Errorf("unexpected command %q", command)
}

func newTV(t *testing.T, f *fakeTV) *tv.TV {
	pause = 0
	f.home, f.front, f.off = maker, maker, map[string]bool{}
	return &tv.TV{Shell: f.shell, Journal: filepath.Join(t.TempDir(), "tv.json"), Progress: func(string) {}}
}

func TestChangeAndUndo(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		tv  fakeTV
		off int
	}{
		"easy":      {fakeTV{}, 0},
		"undecided": {fakeTV{asks: true}, 0},
		"insists":   {fakeTV{insists: true}, 2},
	} {
		f := &c.tv
		d := newTV(t, f)
		if _, err := change(d, ctx, args{App: calm}); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if f.front != calm || len(f.off) != c.off {
			t.Errorf("%s: shows %s, off: %v", name, f.front, f.off)
		}
		got, err := look(d, ctx, args{})
		if text, _ := json.Marshal(got); err != nil || !strings.Contains(string(text), `"home":"`+maker+`"`) {
			t.Errorf("%s: look: %s, %v", name, text, err)
		}
		if name == "easy" {
			f.off[maker] = true // by another add-on
			if _, err := undo(d, ctx, args{}); err != nil || f.home != maker || len(f.off) != 0 {
				t.Errorf("undo with the old home screen off: %v, home %s, off %v", err, f.home, f.off)
			}
			if _, err := change(d, ctx, args{App: calm}); err != nil {
				t.Error(err)
			}
		} else {
			f.home, f.front = maker, maker // as after a restart
		}
		if _, err := insist(d, ctx, args{}); err != nil || f.front != calm || len(f.off) != 2 {
			t.Errorf("%s: after insisting: %v, shows %s, off %v", name, err, f.front, f.off)
		}
		if _, err := undo(d, ctx, args{}); err != nil || f.home != maker || len(f.off) != 0 {
			t.Errorf("%s: after undo: %v, home %s, off %v", name, err, f.home, f.off)
		}
		if _, err := undo(d, ctx, args{}); err == nil {
			t.Errorf("%s: undid it twice", name)
		}
	}
}

func TestChangePutsBack(t *testing.T) {
	f := &fakeTV{refuses: true}
	d := newTV(t, f)
	_, err := change(d, context.Background(), args{App: calm})
	if err == nil || !strings.Contains(err.Error(), "put back") || f.front != maker || len(f.off) != 0 {
		t.Errorf("got %v, shows %s, off %v", err, f.front, f.off)
	}
	for name, do := range map[string]func(*tv.TV, context.Context, args) (any, error){"undo": undo, "insist": insist} {
		if _, err := do(d, context.Background(), args{}); err == nil {
			t.Errorf("%s found something to do", name)
		}
	}
}

func TestRefusals(t *testing.T) {
	f := &fakeTV{}
	d := newTV(t, f)
	ctx := context.Background()
	for _, app := range []string{"", maker, "com.example.unknown", "com.android.tv.settings", calm + "; reboot"} {
		if _, err := change(d, ctx, args{App: app}); err == nil {
			t.Errorf("switched to %q", app)
		}
	}
	for _, app := range []string{"", "x", "com.example.a'; reboot; '", "com.example.a&b"} {
		if _, err := store(d, ctx, args{App: app}); err == nil {
			t.Errorf("opened the store for %q", app)
		}
	}
	if f.home != maker || len(f.off) != 0 {
		t.Errorf("the TV changed: %+v", f)
	}
}

// TestOnDevice needs a TV with a second home screen, whose name it takes from
// the first one that is not in use.
func TestOnDevice(t *testing.T) {
	d := tvtest.Connect(t)
	ctx := context.Background()
	homes, err := d.Homes(ctx)
	if err != nil || len(homes) < 2 {
		t.Fatalf("home screens: %v, %v", homes, err)
	}
	before, err := d.Home(ctx)
	if err != nil {
		t.Fatal(err)
	}
	other := tv.App(homes[slices.IndexFunc(homes, func(h string) bool { return h != before && strings.Contains(h, "example") })])
	for _, goOn := range []bool{false, true} {
		out, err := change(d, ctx, args{App: other})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("switched: %v", out)
		if goOn {
			if out, err = insist(d, ctx, args{}); err != nil {
				t.Fatal(err)
			}
			t.Logf("insisted: %v", out)
		}
		if out, err := undo(d, ctx, args{}); err != nil {
			t.Fatal(err)
		} else {
			t.Logf("undone: %v", out)
		}
		if now, _ := d.Home(ctx); before != "" && now != before {
			t.Fatalf("the home screen is %s instead of %s", now, before)
		}
	}
}
