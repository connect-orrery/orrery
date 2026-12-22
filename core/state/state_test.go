package state

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Orrery", "state.json")

	s, err := Load(path)
	if err != nil || s.Engine != nil {
		t.Fatalf("missing file: state=%+v err=%v", s, err)
	}

	s.Engine = &Engine{Port: 47990, CertSHA256: "ab", Token: []byte{1, 2, 3}}
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != SchemaVersion || got.Engine == nil || got.Engine.Port != 47990 || string(got.Engine.Token) != "\x01\x02\x03" {
		t.Fatalf("unexpected state: %+v", got)
	}
}

// The service reads the file from several places while it saves.
func TestSaveWhileReading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	want := State{Locked: []string{"tv"}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var readers sync.WaitGroup
	for range 3 {
		readers.Go(func() {
			for {
				select {
				case <-done:
					return
				case <-time.After(200 * time.Microsecond):
				}
				if st, err := Load(path); err != nil || len(st.Locked) != 1 {
					t.Errorf("reading: %v, %v", st.Locked, err)
					return
				}
			}
		})
	}
	for range 300 {
		if err := Save(path, want); err != nil {
			t.Errorf("saving: %v", err)
			break
		}
	}
	close(done)
	readers.Wait()
}

func TestLoadRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"schemaVersion": 99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for a newer schema")
	}
}
