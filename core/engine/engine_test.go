package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const vibepolloServerInfo = `<?xml version="1.0" encoding="utf-8"?>
<root status_code="200"><hostname>GAMING-PC</hostname><HostPlatform>windows</HostPlatform><appversion>7.1.431.-1</appversion><HttpsPort>47984</HttpsPort><ExternalPort>47989</ExternalPort><VirtualDisplayCapable>true</VirtualDisplayCapable><VirtualDisplayDriverReady>true</VirtualDisplayDriverReady><PairStatus>0</PairStatus><currentgame>0</currentgame><state>SUNSHINE_SERVER_FREE</state></root>`

const sunshineServerInfo = `<?xml version="1.0" encoding="utf-8"?>
<root status_code="200"><hostname>GAMING-PC</hostname><appversion>7.1.431.-1</appversion><state>SUNSHINE_SERVER_BUSY</state></root>`

func TestParseServerInfo(t *testing.T) {
	s, err := parseServerInfo(strings.NewReader(vibepolloServerInfo))
	if err != nil {
		t.Fatal(err)
	}
	if s.HostName != "GAMING-PC" || s.AppVersion != "7.1.431.-1" {
		t.Fatalf("unexpected info: %+v", s)
	}
	if s.VirtualDisplayDriverReady == nil || !*s.VirtualDisplayDriverReady {
		t.Fatal("expected the virtual display driver to be reported ready")
	}
}

func TestParseServerInfoWithoutOptionalFields(t *testing.T) {
	s, err := parseServerInfo(strings.NewReader(sunshineServerInfo))
	if err != nil {
		t.Fatal(err)
	}
	if s.HostName != "GAMING-PC" || s.VirtualDisplayDriverReady != nil {
		t.Fatalf("unexpected info: %+v", s)
	}
}

func TestParseServerInfoRejectsErrorStatus(t *testing.T) {
	_, err := parseServerInfo(strings.NewReader(`<root status_code="401"></root>`))
	if err == nil {
		t.Fatal("expected an error for a non-200 status_code")
	}
}

func TestParseConfig(t *testing.T) {
	values := ParseConfig("# comment\n\nlocale = zh\nport =\r\nport=48989\r\n#port = 1\nport = 2\norigin_web_ui_allowed = pc\nmalformed line\n" +
		"list = [ # two\n  [1, 2],\n  [3]\n]\nafter = x\nendless = [1\nlast = y")
	c := Config{Values: values}
	if c.WebUIOrigin() != "pc" || c.Port() != 48989 || values["locale"] != "zh" || values["after"] != "x" || values["last"] != "y" {
		t.Fatalf("unexpected config: %v", values)
	}
	c = Config{Values: ParseConfig("origin_web_ui_allowed = pc # only here\nport = 48989 \n")}
	if c.WebUIOrigin() != "lan" || c.Port() != DefaultPort {
		t.Errorf("took settings that the engine does not take: %q", c.Values)
	}
	if got := strings.Join(strings.Fields(values["list"]), ""); got != "[[1,2],[3]]" {
		t.Errorf("a list over several lines became %q", got)
	}
}

func TestConfigDefaults(t *testing.T) {
	c := Config{Values: map[string]string{"port": "not-a-number"}}
	if c.WebUIOrigin() != "lan" || c.Port() != DefaultPort {
		t.Fatalf("unexpected defaults: origin=%s port=%d", c.WebUIOrigin(), c.Port())
	}
}

func TestTrayIcon(t *testing.T) {
	for value, want := range map[string]bool{"": true, "Enabled": true, "1": true, "disabled": false, "off": false} {
		if got := (Config{Values: map[string]string{"system_tray": value}}).TrayIcon(); got != want {
			t.Errorf("system_tray = %s: %t", value, got)
		}
	}
}

// TestFindConfigAfterUninstall passes over the settings of an engine that is gone.
func TestFindConfigAfterUninstall(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for _, name := range []string{"Old", "New"} {
		path := filepath.Join(dir, name, "config", "sunshine.conf")
		os.MkdirAll(filepath.Dir(path), 0o700)
		os.WriteFile(path, []byte("port = 1\n"), 0o600)
		paths = append(paths, path)
	}
	if c, err := findConfig(paths, true); !errors.Is(err, ErrNoConfig) {
		t.Errorf("found %s without an engine: %v", c.Path, err)
	}
	os.WriteFile(filepath.Join(dir, "New", "sunshine.exe"), nil, 0o600)
	if c, err := findConfig(paths, true); err != nil || c.Path != paths[1] {
		t.Errorf("found %s, %v; want the installed one", c.Path, err)
	}
	if c, err := findConfig(paths, false); err != nil || c.Path != paths[0] {
		t.Errorf("found %s, %v; want the first", c.Path, err)
	}
}
