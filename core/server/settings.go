package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/update"
	"github.com/connect-orrery/orrery/core/words"
)

// Autostart reads and sets whether Orrery starts when the user signs in.
type Autostart interface {
	Enabled() bool
	SetEnabled(bool) error
}

// Settings are what the owner can change on the settings page.
type Settings struct {
	state.Settings
	Autostart bool `json:"autostart"`
	// Version is Orrery's own and cannot be set.
	Version string `json:"version,omitempty"`
}

func (s *Server) getSettings(*http.Request) (any, error) {
	out := Settings{Settings: s.state().Settings.WithDefaults(), Version: s.Version}
	if s.Autostart != nil {
		out.Autostart = s.Autostart.Enabled()
	}
	return out, nil
}

// postNews saves that the owner has seen the latest news.
func (s *Server) postNews(*http.Request) (any, error) {
	return s.changeState(func(st *state.State) error {
		st.News = update.Latest.Version
		return nil
	})
}

func (s *Server) postSettings(_ *http.Request, body json.RawMessage) (any, error) {
	return s.changeState(func(st *state.State) error {
		// What the request leaves out stays as it is.
		next := Settings{Settings: st.Settings.WithDefaults()}
		if s.Autostart != nil {
			next.Autostart = s.Autostart.Enabled()
		}
		before := next.Autostart
		if err := json.Unmarshal(body, &next); err != nil {
			return err
		}
		if next.Language != "auto" && !words.Known(next.Language) || !slices.Contains([]string{"auto", "light", "dark"}, next.Theme) {
			return errors.New("unknown language or theme")
		}
		if s.Autostart != nil && next.Autostart != before {
			if err := s.Autostart.SetEnabled(next.Autostart); err != nil {
				return err
			}
		}
		st.Settings = next.Settings
		return nil
	})
}
