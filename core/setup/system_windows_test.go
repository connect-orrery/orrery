package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecReadsTheTextOfWindows(t *testing.T) {
	if err := (OS{}).Exec(t.Context(), "cmd", "/c", "echo Zugriff für ä& exit 1"); err == nil || !strings.Contains(err.Error(), "Zugriff für ä") {
		t.Errorf("the error says %q", err)
	}
}

func TestSetHidden(t *testing.T) {
	file := filepath.Join(t.TempDir(), "link")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, on := range []bool{true, false} {
		if err := (OS{}).SetHidden(file, on); err != nil || isHidden(file) != on {
			t.Errorf("SetHidden(%t): %t, %v", on, isHidden(file), err)
		}
	}
	if (OS{}).SetHidden(file+"s", true) == nil || isHidden(file+"s") {
		t.Error("hid a file that is not there")
	}
}
