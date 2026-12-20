package update

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// TestCleanEnvironment keeps out what a program of the user's could set to get
// code into programs with administrator rights.
func TestCleanEnvironment(t *testing.T) {
	before := os.Environ()
	t.Cleanup(func() {
		os.Clearenv()
		for _, v := range before {
			if name, value, _ := strings.Cut(v, "="); name != "" {
				os.Setenv(name, value)
			}
		}
	})
	profile, temp := os.Getenv("USERPROFILE"), t.TempDir()
	for _, name := range []string{"COR_PROFILER", "COR_ENABLE_PROFILING", "HTTPS_PROXY", "GODEBUG"} {
		os.Setenv(name, "evil")
	}
	os.Setenv("windir", `C:\evil`)
	if err := cleanEnvironment(temp); err != nil {
		t.Fatal(err)
	}
	if i := slices.IndexFunc(os.Environ(), func(v string) bool { return strings.Contains(v, "evil") }); i >= 0 {
		t.Errorf("%s is still there", os.Environ()[i])
	}
	if os.Getenv("SystemRoot") == "" || !strings.EqualFold(os.Getenv("USERPROFILE"), profile) || os.Getenv("TEMP") != temp {
		t.Errorf("SystemRoot %q, USERPROFILE %q, TEMP %q", os.Getenv("SystemRoot"), os.Getenv("USERPROFILE"), os.Getenv("TEMP"))
	}
}

func TestInstalled(t *testing.T) {
	if dir, err := installed(); err == nil {
		t.Errorf("a test counts as installed in %s", dir)
	}
}
