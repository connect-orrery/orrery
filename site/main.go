// Command site writes Orrery's website into a folder, dist/site unless another
// is given: one page for each language. With "pictures" it draws the README's
// diagrams into docs/images instead. Run it from the repository's root.
package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/connect-orrery/orrery/core/words"
)

const (
	address    = "https://connect-orrery.github.io/orrery/"
	repository = "https://github.com/connect-orrery/orrery"
)

//go:embed page.html questions.html shared.html style.css install.md google*.html images words pictures questions
var files embed.FS

// page is what the template knows about one language's page.
type page struct {
	Language words.Language
	// At is where the page is within its language: nothing for the first page.
	At string
	// Root leads from the page to the start of the site.
	Root  string
	words map[string]string
}

func newPage(l words.Language) (page, error) {
	p := page{Language: l}
	if l.Code == words.English {
		return p, nil
	}
	p.Root = "../"
	data, err := files.ReadFile("words/" + l.Code + ".json")
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(data, &p.words)
}

// T translates text. The app's own texts are the same here as there.
func (p page) T(text string) (string, error) {
	if p.Language.Code == words.English {
		return text, nil
	}
	for _, known := range []map[string]string{p.words, words.All[p.Language.Code]} {
		if known[text] != "" {
			return known[text], nil
		}
	}
	return "", fmt.Errorf("words/%s.json has no %q", p.Language.Code, text)
}

// Sentences translates text and splits it into its sentences, so that a headline
// can give each a line of its own.
func (p page) Sentences(text string) ([]string, error) {
	text, err := p.T(text)
	return strings.SplitAfter(text, ". "), err
}

var bracketed = regexp.MustCompile(`\[(.+?)\]`)

// Link translates text and turns each of its parts in brackets into a link to a
// place in the repository, in the order of to.
func (p page) Link(text string, to ...string) (template.HTML, error) {
	text, err := p.T(text)
	if err != nil {
		return "", err
	}
	if n := len(bracketed.FindAllString(text, -1)); n != len(to) {
		return "", fmt.Errorf("%s: %q has %d parts in brackets, not %d", p.Language.Code, text, n, len(to))
	}
	return template.HTML(bracketed.ReplaceAllStringFunc(template.HTMLEscapeString(text), func(part string) string {
		link := `<a href="` + template.HTMLEscapeString(repository+"/"+to[0]) + `">` + part[1:len(part)-1] + "</a>"
		to = to[1:]
		return link
	})), nil
}

// Picture draws a diagram with its texts in the page's language. The page's
// style sheet colours it.
func (p page) Picture(name string) (template.HTML, error) {
	t, err := template.New(name+".svg").ParseFS(files, "pictures/"+name+".svg")
	if err != nil {
		return "", err
	}
	var svg strings.Builder
	err = t.Execute(&svg, p)
	return template.HTML(svg.String()), err
}

// pictures are the diagrams, which the README shows too.
var pictures = []string{"screens", "parts"}

// standalone is a diagram as a file of its own, with its colours in it.
func (p page) standalone(name string) ([]byte, error) {
	svg, err := p.Picture(name)
	if err != nil {
		return nil, err
	}
	style, err := files.ReadFile("pictures/pictures.css")
	if err != nil {
		return nil, err
	}
	glass, err := files.ReadFile("pictures/glass.svg")
	if err != nil {
		return nil, err
	}
	head, body, ok := strings.Cut(string(svg), ">")
	if !ok {
		return nil, fmt.Errorf("pictures/%s.svg is empty", name)
	}
	return []byte(head + ">\n<style>\n" + string(style) + "</style>\n" + string(glass) + body), nil
}

// drawPictures writes the README's diagrams.
func drawPictures(out string) error {
	for _, l := range words.Languages() {
		p, err := newPage(l)
		if err != nil {
			return err
		}
		for _, name := range pictures {
			svg, err := p.standalone(name)
			if err != nil {
				return err
			}
			if err := write(out, p.Localized(name)+".svg", svg); err != nil {
				return err
			}
		}
	}
	return nil
}

// Localized is the name of a picture in the page's language, without its ending.
func (p page) Localized(name string) string {
	if p.Language.Code == words.English {
		return name
	}
	return name + "." + p.Language.Code
}

// Screenshot leads to a picture of the app in the page's language.
func (p page) Screenshot(name string) string {
	return p.Root + "images/" + p.Localized(name) + ".webp"
}

// StyleVersion changes with the style sheet. Browsers keep files for a while, and
// a new address keeps them from showing a new page with an old style sheet.
func (page) StyleVersion() (string, error) {
	data, err := files.ReadFile("style.css")
	return fmt.Sprintf("%x", sha256.Sum256(data))[:8], err
}

// questionsAt is where the questions and answers are within a language.
const questionsAt = "questions/"

// Home leads to the first page of the page's language.
func (p page) Home() string {
	if p.At == "" {
		return ""
	}
	return "../"
}

// QuestionsLink leads to the questions, which are in English where the page's
// language does not have them.
func (p page) QuestionsLink() string {
	switch {
	case p.At != "":
		return "./"
	case hasQuestions(p.Language.Code):
		return questionsAt
	}
	return p.Root + questionsAt
}

func (page) HasQuestions(code string) bool { return hasQuestions(code) }

// Same leads to this page in another language, or to the first page there.
func (p page) Same(code string) string {
	at := p.At
	if at != "" && !hasQuestions(code) {
		at = ""
	}
	if to := p.Root + p.Path(code) + at; to != "" {
		return to
	}
	return "./"
}

// Data describes Orrery to search engines, in the words of schema.org.
func (p page) Data() (map[string]any, error) {
	about, err := p.T("Orrery streams your PC to your TV, tablet, laptop and phone, live. The game you paused, the draft you left open, the chat with your AI: switch screens and carry on.")
	return map[string]any{
		"@context": "https://schema.org", "@type": "SoftwareApplication", "name": "Orrery", "description": about,
		"operatingSystem": "Windows 10, Windows 11", "applicationCategory": "MultimediaApplication", "isAccessibleForFree": true,
		"url": address, "downloadUrl": repository + "/releases/latest", "license": "https://www.apache.org/licenses/LICENSE-2.0",
		"offers": map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
	}, err
}

func (page) Languages() []words.Language { return words.Languages() }
func (page) Repository() string          { return repository }
func (page) Address() string             { return address }

// Path is where a language's page is, from the start of the site.
func (page) Path(code string) string {
	if code == words.English {
		return ""
	}
	return code + "/"
}

// Tag is a language's code as browsers and search engines write it.
func (page) Tag(code string) string {
	switch code {
	case "zh":
		return "zh-Hans"
	case "zh-tw":
		return "zh-Hant"
	}
	return code
}

func main() {
	log.SetFlags(0)
	if len(os.Args) == 2 && os.Args[1] == "pictures" {
		if err := drawPictures(filepath.Join("docs", "images")); err != nil {
			log.Fatal(err)
		}
		return
	}
	out := filepath.Join("dist", "site")
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := build(out, os.DirFS(".")); err != nil {
		log.Fatal(err)
	}
}

// build writes the site into out. The pictures it shares with the README come
// from repo.
func build(out string, repo fs.FS) error {
	first, err := template.ParseFS(files, "page.html", "shared.html")
	if err != nil {
		return err
	}
	asked, err := template.ParseFS(files, "questions.html", "shared.html")
	if err != nil {
		return err
	}
	var addresses []string
	for _, l := range words.Languages() {
		p, err := newPage(l)
		if err != nil {
			return err
		}
		pages := map[string]*template.Template{"": first}
		if hasQuestions(l.Code) {
			pages[questionsAt] = asked
		}
		root := p.Root
		for at, t := range pages {
			p.At, p.Root = at, root
			if at != "" {
				p.Root += "../"
			}
			var html strings.Builder
			if err := t.Execute(&html, p); err != nil {
				return err
			}
			if err := write(out, p.Path(l.Code)+at+"index.html", []byte(html.String())); err != nil {
				return err
			}
			addresses = append(addresses, address+p.Path(l.Code)+at)
		}
	}
	slices.Sort(addresses)
	if err := write(out, "sitemap.txt", []byte(strings.Join(addresses, "\n")+"\n")); err != nil {
		return err
	}
	copies := []struct {
		from fs.FS
		glob string
		to   string
	}{
		{files, "style.css", ""}, {files, "install.md", ""}, {files, "google*.html", ""}, {files, "images/*", "images"},
		{repo, "docs/images/*", "images"}, {repo, "core/server/icon.png", "images"}, {repo, "core/server/sky-dark.webp", "images"},
	}
	for _, c := range copies {
		names, err := fs.Glob(c.from, c.glob)
		if err != nil || len(names) == 0 {
			return fmt.Errorf("no files match %s: %w", c.glob, err)
		}
		for _, name := range names {
			data, err := fs.ReadFile(c.from, name)
			if err != nil {
				return err
			}
			if err := write(out, path.Join(c.to, path.Base(name)), data); err != nil {
				return err
			}
		}
	}
	return fillPictures(filepath.Join(out, "images"))
}

// fillPictures gives every language the English picture where it has none of its
// own yet.
func fillPictures(dir string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		name, ending, _ := strings.Cut(f.Name(), ".")
		if ending != "webp" && ending != "jpg" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return err
		}
		for _, l := range words.Languages() {
			own := (page{Language: l}).Localized(name) + "." + ending
			if _, err := os.Stat(filepath.Join(dir, own)); err == nil {
				continue
			}
			if err := write(dir, own, data); err != nil {
				return err
			}
		}
	}
	return nil
}

func write(out, name string, data []byte) error {
	file := filepath.Join(out, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}
