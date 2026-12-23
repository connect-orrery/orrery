package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/connect-orrery/orrery/core/words"
)

// TestSite builds every page, which fails when a translation is missing, and
// follows the links between the site's own files.
func TestSite(t *testing.T) {
	out := t.TempDir()
	if err := build(out, os.DirFS("..")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "install.md")); err != nil {
		t.Error("the guide for AIs is missing:", err)
	}
	shared := regexp.MustCompile(`property="og:image" content="` + regexp.QuoteMeta(address) + `([^"]+)"`)
	reference := regexp.MustCompile(`(?:href|src|srcset)="([^"#][^"]*)"`)
	for _, l := range words.Languages() {
		dir := filepath.Join(out, page{}.Path(l.Code))
		html, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		if m := shared.FindStringSubmatch(string(html)); m == nil {
			t.Errorf("%s has no picture for shared links", l.Code)
		} else if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(m[1]))); err != nil {
			t.Error(err)
		}
		for _, m := range reference.FindAllStringSubmatch(string(html), -1) {
			if strings.HasPrefix(m[1], "https://") {
				continue
			}
			file, _, _ := strings.Cut(m[1], "?")
			target := filepath.Join(dir, filepath.FromSlash(file))
			if strings.HasSuffix(file, "/") {
				target = filepath.Join(target, "index.html")
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s links to %s: %v", l.Code, m[1], err)
			}
		}
	}
}

// TestNoUnusedWords finds translations that no page shows any more.
func TestNoUnusedWords(t *testing.T) {
	var source []byte
	for _, name := range []string{"page.html", "shared.html", "pictures/screens.svg", "pictures/parts.svg"} {
		data, err := files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		source = append(source, data...)
	}
	for _, l := range words.Languages() {
		p, err := newPage(l)
		if err != nil {
			t.Fatal(err)
		}
		for text := range p.words {
			if !strings.Contains(string(source), `"`+text+`"`) {
				t.Errorf("words/%s.json: no page uses %q", l.Code, text)
			}
		}
	}
}

// TestPictures holds the README's diagrams to their sources.
func TestPictures(t *testing.T) {
	out := t.TempDir()
	if err := drawPictures(out); err != nil {
		t.Fatal(err)
	}
	for _, l := range words.Languages() {
		for _, name := range pictures {
			file := page{Language: l}.Localized(name) + ".svg"
			want, err := os.ReadFile(filepath.Join(out, file))
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join("..", "docs", "images", file))
			if err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != strings.ReplaceAll(string(want), "\r\n", "\n") {
				t.Errorf("docs/images/%s is not up to date. Run: go run ./site pictures", file)
			}
		}
	}
}

// TestFillPictures gives a language without pictures the English ones, and leaves
// the others alone.
func TestFillPictures(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "home.webp"), []byte("en"), 0o600)
	os.WriteFile(filepath.Join(dir, "home.de.webp"), []byte("de"), 0o600)
	if err := fillPictures(dir); err != nil {
		t.Fatal(err)
	}
	for code, want := range map[string]string{"de": "de", "fr": "en", "zh-tw": "en"} {
		if got, _ := os.ReadFile(filepath.Join(dir, "home."+code+".webp")); string(got) != want {
			t.Errorf("%s shows the picture %q", code, got)
		}
	}
}

// TestStyleVersion makes sure that every page asks for the style sheet it was
// made with.
func TestStyleVersion(t *testing.T) {
	out := t.TempDir()
	if err := build(out, os.DirFS("..")); err != nil {
		t.Fatal(err)
	}
	style, err := os.ReadFile(filepath.Join(out, "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf(`style.css?v=%x`, sha256.Sum256(style))[:len("style.css?v=")+8] + `"`
	err = filepath.WalkDir(out, func(name string, _ os.DirEntry, err error) error {
		if err != nil || filepath.Base(name) != "index.html" {
			return err
		}
		if html, err := os.ReadFile(name); err != nil || !strings.Contains(string(html), want) {
			t.Errorf("%s does not ask for %s: %v", name, want, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
