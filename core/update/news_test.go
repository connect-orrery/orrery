package update

import (
	"os"
	"regexp"
	"testing"

	"github.com/connect-orrery/orrery/core/words"
)

// TestNews wants news for every release but those that only fix something, and all
// of it in every language.
func TestNews(t *testing.T) {
	changes, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	release := regexp.MustCompile(`(?m)^## (\d+\.\d+)\.\d+`).FindSubmatch(changes)
	if release == nil {
		t.Fatal("CHANGELOG.md has no release")
	}
	if first := string(release[1]) + ".0"; Later(first, Latest.Version) {
		t.Errorf("the latest news are of %s, but CHANGELOG.md has %s", Latest.Version, first)
	}
	for _, group := range Latest.Groups {
		for _, text := range append(group.Lines, group.Title) {
			for code, known := range words.All {
				if known[text] == "" {
					t.Errorf("%s: not translated: %q", code, text)
				}
			}
		}
	}
}
