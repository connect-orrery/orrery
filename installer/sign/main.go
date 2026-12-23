// Sign makes the keys that Orrery trusts and signs releases.
//
//	go run ./installer/sign key release <file>  makes the key for releases
//	go run ./installer/sign key spare <file>    makes another one, for when the
//	                                            first is lost
//	go run ./installer/sign key engines <file>  makes the key for the list of
//	                                            tested engines
//	go run ./installer/sign release <x.y.z>     signs the installers in dist with
//	                                            $ORRERY_RELEASE_KEY
//
// Keep the files with the keys secret.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/connect-orrery/orrery/core/update"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sign:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "release" {
		return signRelease(args[1])
	}
	if len(args) == 3 && args[0] == "key" {
		switch args[1] {
		case "release":
			return makeKey(releasePublic, 0, args[2])
		case "spare":
			return makeKey(releasePublic, 1, args[2])
		case "engines":
			return makeKey(enginesPublic, 0, args[2])
		}
	}
	return errors.New("usage: sign key release|spare|engines <file> | sign release <x.y.z>")
}

// Where Orrery has the public halves of the keys.
var (
	releasePublic = filepath.Join("core", "update", "release.pub")
	enginesPublic = filepath.Join("core", "setup", "engines.pub")
)

// makeKey writes the secret half to file and adds the public one to those that
// Orrery has in public. There must be as many as before says. It replaces none,
// because installed copies only trust the keys they have.
func makeKey(public string, before int, file string) error {
	old, err := os.ReadFile(public)
	if err != nil {
		return err
	}
	if have := len(strings.Fields(string(old))); have != before {
		return fmt.Errorf("%s has %d keys, not %d", public, have, before)
	}
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(base64.StdEncoding.EncodeToString(key.Seed()))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	fmt.Println("The secret key is in", file)
	return os.WriteFile(public, append(old, base64.StdEncoding.EncodeToString(pub)+"\n"...), 0o644)
}

func signRelease(version string) error {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("ORRERY_RELEASE_KEY")))
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("ORRERY_RELEASE_KEY is not a release key")
	}
	key := ed25519.NewKeyFromSeed(seed)
	official, ok := update.Official()
	if !ok || !slices.ContainsFunc(official.Keys, func(k ed25519.PublicKey) bool { return k.Equal(key.Public()) }) {
		return errors.New("ORRERY_RELEASE_KEY is not a key this version of Orrery trusts")
	}
	r := update.Release{Version: version}
	for name, hash := range map[string]*string{update.InstallerName: &r.SHA256, update.SmallName: &r.Small} {
		installer, err := os.ReadFile(filepath.Join("dist", name))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(installer)
		*hash = hex.EncodeToString(sum[:])
	}
	descriptor, signature, err := update.Sign(r, key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join("dist", update.ReleaseName), descriptor, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("dist", update.SignatureName), signature, 0o644)
}
