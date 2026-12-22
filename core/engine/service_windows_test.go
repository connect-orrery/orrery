package engine

import "testing"

func TestServiceDir(t *testing.T) {
	for command, want := range map[string]string{
		`"C:\Program Files\Apollo\tools\sunshinesvc.exe" --service`: `C:\Program Files\Apollo`,
		`D:\My Apps\Sunshine\tools\SunshineSvc.EXE`:                 `D:\My Apps\Sunshine`,
		`sunshinesvc.exe`: "",
		"":                "",
	} {
		if got := serviceDir(command); got != want {
			t.Errorf("%s: got %q, want %q", command, got, want)
		}
	}
}
