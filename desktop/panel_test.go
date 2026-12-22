//go:build windows

package desktop

import "testing"

// TestWindowSize keeps the whole window on a screen of 1920 x 1080.
func TestWindowSize(t *testing.T) {
	area := rect{0, 0, 1920, 1008}
	for _, c := range []struct {
		scale float64
		w, h  uint
	}{{1, 1040, 760}, {1.5, 1560, 907}, {1.75, 1728, 907}} {
		if w, h := windowSize(1040, 760, c.scale, area); w != c.w || h != c.h {
			t.Errorf("at %v it is %d x %d, want %d x %d", c.scale, w, h, c.w, c.h)
		}
	}
	if w, h := windowSize(1040, 760, 1.5, rect{}); w != 1560 || h != 1140 {
		t.Errorf("on an unknown screen it is %d x %d", w, h)
	}
}
