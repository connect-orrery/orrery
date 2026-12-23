package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// serve publishes files the way GitHub does.
func serve(t *testing.T, keys []ed25519.PublicKey, files map[string][]byte) Source {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return Source{URL: srv.URL, Keys: keys, Client: srv.Client()}
}

func TestNewer(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	spare, spareKey, _ := ed25519.GenerateKey(nil)
	keys := []ed25519.PublicKey{public, spare}
	descriptor, sig, err := Sign(Release{Version: "1.10.0", SHA256: "ab"}, private)
	if err != nil {
		t.Fatal(err)
	}
	_, spared, _ := Sign(Release{Version: "1.10.0", SHA256: "ab"}, spareKey)
	_, forged, _ := Sign(Release{Version: "1.10.0", SHA256: "ab"}, stranger)
	changed := []byte(strings.Replace(string(descriptor), "ab", "cd", 1))
	raw := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(private, descriptor)))
	for _, c := range []struct {
		name            string
		descriptor, sig []byte
		current, want   string
		err             error
	}{
		{"newer", descriptor, sig, "1.9.9", "1.10.0", nil},
		{"signed with the spare key", descriptor, spared, "1.9.9", "1.10.0", nil},
		{"same", descriptor, sig, "1.10.0", "", nil},
		{"older", descriptor, sig, "2.0.0", "", nil},
		{"a build without a version", descriptor, sig, "dev", "", nil},
		{"signed by someone else", descriptor, forged, "1.0.0", "", ErrNotGenuine},
		{"changed", changed, sig, "1.0.0", "", ErrNotGenuine},
		{"signed for another purpose", descriptor, raw, "1.0.0", "", ErrNotGenuine},
		{"no signature", descriptor, nil, "1.0.0", "", ErrNotGenuine},
		{"no release yet", nil, nil, "1.0.0", "", nil},
	} {
		files := map[string][]byte{}
		if c.descriptor != nil {
			files["/latest/download/"+ReleaseName] = c.descriptor
		}
		if c.sig != nil {
			files["/latest/download/"+SignatureName] = c.sig
		}
		r, err := serve(t, keys, files).Newer(t.Context(), c.current)
		got := ""
		if r != nil {
			got = r.Version
		}
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s: got %q, %v", c.name, got, err)
		}
	}
	gone := serve(t, keys, nil)
	gone.URL = "http://127.0.0.1:1"
	if _, err := gone.Newer(t.Context(), "1.0.0"); !errors.Is(err, ErrOffline) {
		t.Errorf("offline: %v", err)
	}
}

func TestDownload(t *testing.T) {
	setup := []byte("installer")
	sum := sha256.Sum256(setup)
	r := Release{Version: "1.2.3", SHA256: hex.EncodeToString(sum[:])}
	s := serve(t, nil, map[string][]byte{"/download/v1.2.3/" + InstallerName: setup})
	dir := filepath.Join(t.TempDir(), "update")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "left over"), nil, 0o600)
	path, err := s.Download(t.Context(), r, dir)
	if err != nil {
		t.Fatal(err)
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Errorf("the folder has %d files", len(files))
	}
	f, _ := os.Open(path)
	defer f.Close()
	if err := genuine(f, r.SHA256); err != nil {
		t.Error(err)
	}
	if err := genuine(strings.NewReader("other"), r.SHA256); !errors.Is(err, ErrNotGenuine) {
		t.Errorf("another file: %v", err)
	}
	if _, err := s.Download(t.Context(), Release{Version: "9.9.9"}, dir); err == nil {
		t.Error("a release that does not exist was downloaded")
	}
}

// TestInstallChecksFirst never gets as far as starting anything.
// TestDownloadSmall leaves the streaming engine out of an update, once releases
// say that they have a file for that.
func TestDownloadSmall(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	sum := sha256.Sum256([]byte("small"))
	descriptor, sig, err := Sign(Release{Version: "1.2.3", SHA256: "ab", Small: hex.EncodeToString(sum[:])}, private)
	if err != nil {
		t.Fatal(err)
	}
	s := serve(t, []ed25519.PublicKey{public}, map[string][]byte{"/latest/download/" + ReleaseName: descriptor,
		"/latest/download/" + SignatureName: sig, "/download/v1.2.3/" + SmallName: []byte("small")})
	r, err := s.Newer(t.Context(), "1.2.2")
	if err != nil {
		t.Fatal(err)
	}
	path, err := s.Download(t.Context(), *r, filepath.Join(t.TempDir(), "update"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := genuine(f, r.SHA256); err != nil {
		t.Error(err)
	}
}

func TestInstallChecksFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), InstallerName)
	os.WriteFile(path, []byte("not the installer"), 0o700)
	if err := Install(path, Release{Version: "1.2.3", SHA256: "00"}); !errors.Is(err, ErrNotGenuine) && !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("got %v", err)
	}
}

func TestExitError(t *testing.T) {
	for code, want := range map[int]error{0: nil, 1618: ErrBusy, 3010: ErrRestart} {
		if err := ExitError(code); err != want {
			t.Errorf("%d: %v", code, err)
		}
	}
	if err := ExitError(1603); err == nil || !strings.Contains(err.Error(), "1603") {
		t.Errorf("1603: %v", err)
	}
}

func TestReleaseKey(t *testing.T) {
	if _, ok := Official(); !ok && strings.TrimSpace(releaseKeys) != "" {
		t.Error("release.pub has something else than keys")
	}
}
