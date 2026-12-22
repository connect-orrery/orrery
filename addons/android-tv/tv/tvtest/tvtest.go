// Package tvtest runs tests of add-ons on a real or emulated TV.
package tvtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/connect-orrery/orrery/addons/android-tv/tv"
)

// Connect returns the TV that the environment variable ORRERY_TEST_TV names, as
// "adb devices" does. Without one it skips the test. The test may change the TV.
func Connect(t *testing.T) *tv.TV {
	t.Helper()
	serial := os.Getenv("ORRERY_TEST_TV")
	if serial == "" {
		t.Skip("ORRERY_TEST_TV names no TV")
	}
	return &tv.TV{
		Shell: func(ctx context.Context, command string) (string, error) {
			out, err := exec.CommandContext(ctx, "adb", "-s", serial, "shell", command).CombinedOutput()
			t.Logf("%s\n%s", command, out[:min(len(out), 600)])
			return string(out), err
		},
		Progress: func(text string) { t.Log(text) },
		Journal:  filepath.Join(t.TempDir(), "tv.json"),
	}
}
