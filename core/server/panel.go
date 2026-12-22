package server

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/words"
)

// The panel's parts.
var (
	//go:embed panel.html
	panelHTML string
	//go:embed tokens.css
	tokensCSS string
	//go:embed panel.css
	panelCSS string
	//go:embed panel.js
	panelJS string
	//go:embed install.html
	installHTML string
	//go:embed install.css
	installCSS string
	//go:embed install.js
	installJS string
	//go:embed worker.js
	workerJS string
	//go:embed icon.png
	iconPNG []byte
	//go:embed sky-dark.webp
	skyDark []byte
	//go:embed sky-light.webp
	skyLight []byte
)

// baseCSS is what all pages start with: the colors, the fonts and the sky.
var baseCSS = strings.NewReplacer(
	"/*SKY-DARK*/", base64.StdEncoding.EncodeToString(skyDark),
	"/*SKY-LIGHT*/", base64.StdEncoding.EncodeToString(skyLight),
).Replace(tokensCSS)

// panelTemplate is the panel before PanelPage adds the owner's settings.
var panelTemplate = strings.NewReplacer(
	"/*STYLE*/", baseCSS+panelCSS,
	"/*ICON*/", base64.StdEncoding.EncodeToString(iconPNG),
	"/*SCRIPT*/", panelJS,
).Replace(panelHTML)

// PanelPage is the owner panel as the owner set it up, a self-contained page.
// Inside the desktop app it reaches the API through the app's
// window.orreryStart bridge; served over the tailnet it uses same-origin
// requests. It starts on page: "settings", "add" to add a device, or the list
// of devices.
func PanelPage(settings state.Settings, page string) string {
	return withSetup(panelTemplate, map[string]any{"settings": settings.WithDefaults(), "page": page})
}

// InstallPage is the window that sets this PC up. engine says that the PC
// already has a streaming engine, and replace names it if Vibepollo has to take
// its place; update starts at once and asks nothing. The program around it
// provides window.orreryInstall, orreryLanguage and orreryFinish, and calls
// orreryStep and orreryDone.
func InstallPage(language, version string, engine bool, replace string, update bool) string {
	page := strings.NewReplacer("/*ICON*/", base64.StdEncoding.EncodeToString(iconPNG), "/*STYLE*/", baseCSS+installCSS, "/*SCRIPT*/", installJS).Replace(installHTML)
	return withSetup(page, map[string]any{"language": language, "version": version, "engine": engine, "replace": replace, "update": update})
}

// withSetup fills in what a page's script starts with, and the languages.
func withSetup(page string, setup map[string]any) string {
	setup["languages"], setup["words"] = words.Languages(), words.All
	data, err := json.Marshal(setup)
	if err != nil {
		panic(err) // it holds only text
	}
	return strings.Replace(page, "/*SETUP*/", string(data), 1)
}

const panelCSP = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; worker-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func (s *Server) getPanel(w http.ResponseWriter, _ *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", panelCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	io.WriteString(w, PanelPage(s.state().Settings, ""))
}

// getWorker serves what lets a phone open the panel while this PC does not
// answer.
func getWorker(w http.ResponseWriter, _ *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	io.WriteString(w, workerJS)
}

// getIcon serves the icon browsers and phone home screens show for the panel.
func getIcon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Write(iconPNG)
}
