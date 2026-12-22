package adb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/connect-orrery/orrery/core/state"
)

// TestLostKey makes a new key when the saved one cannot be read any more.
func TestLostKey(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	first, err := loadKey()
	if err != nil {
		t.Fatal(err)
	}
	if again, err := loadKey(); err != nil || !again.Equal(first) {
		t.Fatalf("the key was not kept: %v", err)
	}
	path, err := state.Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), state.TVKeyFile), []byte("not a key"), 0o600); err != nil {
		t.Fatal(err)
	}
	next, err := loadKey()
	if err != nil || next.Equal(first) {
		t.Fatalf("no new key: %v", err)
	}
	if again, err := loadKey(); err != nil || !again.Equal(next) {
		t.Errorf("the new key was not kept: %v", err)
	}
}
