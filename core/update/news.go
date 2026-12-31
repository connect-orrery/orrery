package update

// News is what the owner reads once after an update. The page translates its
// texts.
type News struct {
	// Version is the release that brought it.
	Version string      `json:"version"`
	Groups  []NewsGroup `json:"groups"`
}

// NewsGroup is one kind of news, such as what was fixed.
type NewsGroup struct {
	Title string   `json:"title"`
	Lines []string `json:"lines"`
}

// Latest is the news of the release that CHANGELOG.md begins with. Each line says
// in a few words what the owner notices, without technical details, which are
// there.
var Latest = News{Version: "0.9.3", Groups: []NewsGroup{
	{"New", []string{"You can check for updates at any time."}},
	{"Fixed", []string{
		"An update from the phone could be reported as failed.",
		"Sometimes you could not see what an update had changed.",
	}},
}}
