package addons

import (
	"slices"
	"testing"

	"github.com/connect-orrery/orrery/core/addonhost"
	"github.com/connect-orrery/orrery/core/words"
)

func TestAddonsAreTranslated(t *testing.T) {
	installed, err := Installed("orrery")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range installed {
		texts := []string{a.Manifest.Name, a.Manifest.Description, a.Manifest.Prompt}
		for _, c := range a.Manifest.Commands {
			texts = append(texts, c.Title)
		}
		for _, text := range texts {
			for _, l := range words.Languages() {
				if text != "" && l.Code != "en" && words.Translate(l.Code, text) == text {
					t.Errorf("%s: not translated: %q", l.Code, text)
				}
			}
		}
	}
}

func TestAddonsMatchTheirManifests(t *testing.T) {
	installed, err := Installed("orrery")
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range installed {
		id := a.Manifest.ID
		if (a.Manifest.Guide != "") != (a.Guide != "") {
			t.Errorf("%s: its guide and its manifest disagree", id)
		}
		if len(a.Manifest.Commands) != len(all[i].handlers) {
			t.Errorf("%s declares %d commands and handles %d", id, len(a.Manifest.Commands), len(all[i].handlers))
		}
		for _, used := range a.Manifest.Uses {
			if !slices.ContainsFunc(installed, func(o addonhost.Addon) bool { return o.Manifest.ID == used }) {
				t.Errorf("%s uses %s, which does not exist", id, used)
			}
		}
		for name := range a.Manifest.Commands {
			if all[i].handlers[name] == nil {
				t.Errorf("%s does not handle %q", id, name)
			}
		}
	}
}
