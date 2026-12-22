package setup

import (
	"strings"
	"testing"
)

func TestConfSet(t *testing.T) {
	in := []byte("locale = zh\r\norigin_web_ui_allowed = lan\r\n# keep me\r\n")
	out := string(confSet(in, "origin_web_ui_allowed", "pc"))
	if out != "locale = zh\r\norigin_web_ui_allowed = pc\r\n# keep me\r\n" {
		t.Fatalf("replace: %q", out)
	}
	out = string(confSet([]byte("locale = zh\n"), "origin_web_ui_allowed", "pc"))
	if out != "locale = zh\norigin_web_ui_allowed = pc\n" {
		t.Fatalf("append: %q", out)
	}
	out = string(confSet([]byte("a = 1\nb = 2\n"), "a", ""))
	if out != "b = 2\n" {
		t.Fatalf("remove: %q", out)
	}
	list := "sizes = [\n  1x1,\n  2x2\n]\n"
	out = string(confSet([]byte(list+"cmd = [\n  {}\n]\nb = 2\n"), "cmd", "[]"))
	if out != list+"cmd = []\nb = 2\n" {
		t.Fatalf("a list over several lines: %q", out)
	}
}

func TestHookMergeKeepsUserCommands(t *testing.T) {
	exe := `C:\Program Files\Orrery\orrery.exe`
	in := []byte("global_prep_cmd = [\n  {\"do\":\"user.exe start\",\"undo\":\"user.exe stop\",\"elevated\":true} # mine\n]\n")
	if hasHook(in, exe) {
		t.Fatal("hook reported before it was added")
	}
	out, err := withHook(in, exe)
	if err != nil {
		t.Fatal(err)
	}
	if !hasHook(out, exe) || !strings.Contains(string(out), "user.exe start") {
		t.Fatalf("after add: %s", out)
	}
	again, err := withHook(out, `D:\new\orrery.exe`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(again), "hook session-start") != 1 || !hasHook(again, `D:\new\orrery.exe`) {
		t.Fatalf("re-adding must replace the old hook: %s", again)
	}
	removed, err := withoutHook(again)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(removed), "orrery") || !strings.Contains(string(removed), "user.exe start") {
		t.Fatalf("after remove: %s", removed)
	}
	empty, err := withoutHook(out[:0])
	if err != nil || len(empty) != 0 {
		t.Fatalf("remove from empty: %q %v", empty, err)
	}
}

func TestHookMergeRejectsBrokenValue(t *testing.T) {
	if _, err := withHook([]byte("global_prep_cmd = [not json\n"), "orrery.exe"); err == nil {
		t.Fatal("expected an error for an unreadable global_prep_cmd")
	}
}
