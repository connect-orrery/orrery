package words

import (
	"os"
	"strings"
	"testing"
)

// TestInstallerHasEveryLanguage keeps the uninstaller in step with the
// languages here.
func TestInstallerHasEveryLanguage(t *testing.T) {
	script, err := os.ReadFile("../../installer/orrery.iss")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range Languages() {
		// Inno Setup allows no hyphen in a name.
		name := strings.ReplaceAll(l.Code, "-", "_")
		if !strings.Contains(string(script), `Name: "`+name+`"; MessagesFile:`) {
			t.Errorf("installer/orrery.iss has no entry for %q", l.Code)
		}
		// Without it Inno Setup says that everything is removed, which is not so.
		if !strings.Contains(string(script), "\n"+name+".ConfirmUninstall=") {
			t.Errorf("installer/orrery.iss has no ConfirmUninstall for %q", l.Code)
		}
		for _, id := range []string{"EngineToo", "EngineAbout", "EngineRemove", "EngineKeep", "EngineStays"} {
			if !strings.Contains(string(script), "\n"+name+"."+id+"=") {
				t.Errorf("installer/orrery.iss has no %s for %q", id, l.Code)
			}
		}
	}
}
