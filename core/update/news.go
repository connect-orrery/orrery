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

// Latest is the newest news. Each line says in a few words what the owner
// notices, without technical details, which are in CHANGELOG.md.
var Latest = News{Version: "0.9.1", Groups: []NewsGroup{
	{"New", []string{
		"The PC's own screens stay on while you use another device. You can change that for each device.",
		"An iPhone with AmneziaWG can manage Orrery.",
	}},
	{"Safer", []string{
		"A lost device can reach less of your PC.",
		"If you lock Orrery at the PC, no phone can unlock it.",
	}},
	{"Fixed", []string{
		"Connecting again right after you left could fail.",
		"Some Android TVs were missing from the list.",
	}},
}}
