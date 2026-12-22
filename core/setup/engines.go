package setup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/update"
)

// EngineSource is where Orrery finds the engine versions that passed its tests
// since it was built. They are in a list that is signed with a key of its own.
// The list can only name installers of Vibepollo's releases.
type EngineSource struct {
	URL    string
	Key    ed25519.PublicKey
	Client *http.Client
}

// EngineListName is the file with the list.
const EngineListName = "engines.signed"

const (
	engineListURL = "https://github.com/connect-orrery/orrery/releases/download/engines/" + EngineListName
	engineFiles   = "https://github.com/Nonary/Vibepollo/releases/download/"
	maxEngineList = 16 << 10
	// enginesPurpose keeps the signature from being good for anything else.
	enginesPurpose = "orrery engines\n"
)

// enginesKey is the public half of the key for the list, in base64. It is empty
// until there is one, and Orrery then only knows EngineRelease.
//
//go:embed engines.pub
var enginesKey string

// OfficialEngines is the source of Orrery's own list. It is not ok in a build
// without a key for it.
func OfficialEngines() (s EngineSource, ok bool) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(enginesKey))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return EngineSource{}, false
	}
	return EngineSource{URL: engineListURL, Key: key, Client: update.NewClient(time.Minute)}, true
}

// TestedEngine is an engine version that passed Orrery's tests.
type TestedEngine struct {
	Version string `json:"version"`
	// File is the installer's name among the files of that release.
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	// Orrery is the version of Orrery it was tested with. Older ones may not
	// work with it.
	Orrery string `json:"orrery"`
}

// EngineList holds the newest engine version for everyone and the newest one
// for those who want it early.
type EngineList struct {
	Stable *TestedEngine `json:"stable,omitempty"`
	Early  *TestedEngine `json:"early,omitempty"`
}

var (
	engineVersion = regexp.MustCompile(`^\d{1,9}\.\d{1,9}\.\d{1,9}$`)
	engineFile    = regexp.MustCompile(`^VibepolloSetup[A-Za-z0-9.-]*\.exe$`)
	engineHash    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Release returns what to download for e.
func (e TestedEngine) Release() (Release, error) {
	if !engineVersion.MatchString(e.Version) || !engineFile.MatchString(e.File) || !engineHash.MatchString(e.SHA256) || !engineVersion.MatchString(e.Orrery) {
		return Release{}, fmt.Errorf("%+v does not describe a release of %s", e, EngineName)
	}
	return Release{Version: e.Version, URL: engineFiles + e.Version + "/" + e.File, SHA256: e.SHA256}, nil
}

// Best returns the newest engine release for a version of Orrery. That is
// EngineRelease if the list has nothing newer.
func (l EngineList) Best(orrery string, early bool) Release {
	best := EngineRelease
	tested := []*TestedEngine{l.Stable}
	if early {
		tested = append(tested, l.Early)
	}
	for _, e := range tested {
		if e == nil || update.Later(e.Orrery, orrery) {
			continue
		}
		if r, err := e.Release(); err == nil && update.Later(r.Version, best.Version) {
			best = r
		}
	}
	return best
}

// Sign returns the list as Read takes it: the signature in base64 on a line of
// its own, then the list.
func (l EngineList) Sign(key ed25519.PrivateKey) ([]byte, error) {
	for _, e := range []*TestedEngine{l.Stable, l.Early} {
		if e != nil {
			if _, err := e.Release(); err != nil {
				return nil, err
			}
		}
	}
	list, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(key, append([]byte(enginesPurpose), list...))
	return append([]byte(base64.StdEncoding.EncodeToString(sig)+"\n"), list...), nil
}

// Read fetches the list. It is empty before the first one is published.
func (s EngineSource) Read(ctx context.Context) (EngineList, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return EngineList{}, err
	}
	res, err := s.Client.Do(req)
	if err != nil {
		return EngineList{}, update.ErrOffline
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return EngineList{}, nil
	}
	if res.StatusCode != http.StatusOK {
		return EngineList{}, update.ErrOffline
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxEngineList))
	if err != nil {
		return EngineList{}, update.ErrOffline
	}
	first, list, _ := bytes.Cut(data, []byte("\n"))
	sig, err := base64.StdEncoding.DecodeString(string(first))
	if err != nil || !ed25519.Verify(s.Key, append([]byte(enginesPurpose), list...), sig) {
		return EngineList{}, errEngineList
	}
	var l EngineList
	if err := json.Unmarshal(list, &l); err != nil {
		return EngineList{}, errEngineList
	}
	return l, nil
}

var errEngineList = errors.New("the list of tested engine versions is not genuine")
