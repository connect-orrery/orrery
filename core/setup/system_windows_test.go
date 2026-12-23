package setup

import (
	"strings"
	"testing"
)

func TestExecReadsTheTextOfWindows(t *testing.T) {
	if err := (OS{}).Exec(t.Context(), "cmd", "/c", "echo Zugriff für ä& exit 1"); err == nil || !strings.Contains(err.Error(), "Zugriff für ä") {
		t.Errorf("the error says %q", err)
	}
}
