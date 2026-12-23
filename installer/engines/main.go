// Engines tests new versions of the streaming engine and publishes the list of
// those that Orrery may update to.
//
//	go run ./installer/engines next <x.y.z>    says which versions to test with
//	                                           this version of Orrery
//	go run ./installer/engines check <engine>  tests one with dist/bin/orrery.exe
//	                                           on a PC that is thrown away after
//	go run ./installer/engines publish         adds $STABLE and $EARLY to the
//	                                           list and signs it with
//	                                           $ORRERY_ENGINES_KEY
//
//	go run ./installer/engines pinned          prints the address and the hash of
//	                                           the one that OrrerySetup brings
//
// An <engine> is described in JSON, as next prints it.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/setup"
	"github.com/connect-orrery/orrery/core/update"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "engines:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 2 && args[0] == "next":
		return next(ctx, args[1])
	case len(args) == 2 && args[0] == "check":
		var e setup.TestedEngine
		if err := json.Unmarshal([]byte(args[1]), &e); err != nil {
			return err
		}
		r, err := e.Release()
		if err != nil {
			return err
		}
		program, err := filepath.Abs(filepath.Join("dist", "bin", "orrery.exe"))
		if err != nil {
			return err
		}
		return check(ctx, program, r)
	case len(args) == 1 && args[0] == "publish":
		return publish(ctx)
	case len(args) == 1 && args[0] == "pinned":
		fmt.Println(setup.EngineRelease.URL, setup.EngineRelease.SHA256)
		return nil
	}
	return errors.New("usage: engines next <x.y.z> | check <engine> | publish | pinned")
}

// published returns the list as it is now.
func published(ctx context.Context) (setup.EngineList, error) {
	source, ok := setup.OfficialEngines()
	if !ok {
		return setup.EngineList{}, nil
	}
	return source.Read(ctx)
}

// next prints the versions to test, as lines that GitHub Actions takes for the
// outputs "stable" and "early".
func next(ctx context.Context, orrery string) error {
	list, err := published(ctx)
	if err != nil {
		return err
	}
	data, err := fetch(ctx, "https://api.github.com/repos/Nonary/Vibepollo/releases?per_page=100")
	if err != nil {
		return err
	}
	var releases []release
	if err := json.Unmarshal(data, &releases); err != nil {
		return err
	}
	stable, early := choose(releases, list, orrery, time.Now())
	for name, e := range map[string]*setup.TestedEngine{"stable": stable, "early": early} {
		if e == nil {
			continue
		}
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		fmt.Printf("%s=%s\n", name, line)
	}
	return nil
}

// release is a release of the engine on GitHub.
type release struct {
	Tag        string    `json:"tag_name"`
	Draft      bool      `json:"draft"`
	Prerelease bool      `json:"prerelease"`
	Published  time.Time `json:"published_at"`
	Assets     []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// settled is how long a release has to be out before everyone gets it. Others
// find in that time what a test does not.
const settled = 7 * 24 * time.Hour

// choose picks the newest version for everyone and the newest one at all, each
// only if it is newer than what the list has.
func choose(releases []release, list setup.EngineList, orrery string, now time.Time) (stable, early *setup.TestedEngine) {
	haveStable := list.Best(orrery, false).Version
	haveEarly := list.Best(orrery, true).Version
	for _, r := range releases {
		e := r.engine(orrery)
		if e == nil {
			continue
		}
		if update.Later(e.Version, haveEarly) {
			early, haveEarly = e, e.Version
		}
		if !r.Prerelease && now.Sub(r.Published) >= settled && update.Later(e.Version, haveStable) {
			stable, haveStable = e, e.Version
		}
	}
	// One test is enough for both.
	if stable != nil && early != nil && stable.Version == early.Version {
		early = nil
	}
	return stable, early
}

var installerName = regexp.MustCompile(`^VibepolloSetup.*\.exe$`)

func (r release) engine(orrery string) *setup.TestedEngine {
	if r.Draft {
		return nil
	}
	for _, a := range r.Assets {
		sha, ok := strings.CutPrefix(a.Digest, "sha256:")
		e := setup.TestedEngine{Version: r.Tag, File: a.Name, SHA256: sha, Orrery: orrery}
		if _, err := e.Release(); ok && err == nil && installerName.MatchString(a.Name) {
			return &e
		}
	}
	return nil
}

// publish writes the new list to dist. What passed its test is in $STABLE and
// $EARLY, and the rest of the list stays.
func publish(ctx context.Context) error {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("ORRERY_ENGINES_KEY")))
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("ORRERY_ENGINES_KEY is not a key")
	}
	key := ed25519.NewKeyFromSeed(seed)
	source, ok := setup.OfficialEngines()
	if !ok || !source.Key.Equal(key.Public()) {
		return errors.New("ORRERY_ENGINES_KEY is not the key this version of Orrery trusts")
	}
	list, err := source.Read(ctx)
	if err != nil {
		return err
	}
	for name, place := range map[string]**setup.TestedEngine{"STABLE": &list.Stable, "EARLY": &list.Early} {
		if text := os.Getenv(name); text != "" {
			e := new(setup.TestedEngine)
			if err := json.Unmarshal([]byte(text), e); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			*place = e
		}
	}
	signed, err := list.Sign(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("dist", setup.EngineListName), signed, 0o644)
}
