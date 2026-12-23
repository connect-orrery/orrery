// Package engine finds the streaming engine on this PC and talks to Vibepollo.
package engine

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DefaultPort is the GameStream HTTP port used when the engine config does
// not override it.
const DefaultPort = 47989

// ServerInfo is the public host description served at /serverinfo. Fields
// that only some engines report are pointers and stay nil when absent. Its
// state is left out: engines tell only paired clients whether they stream.
type ServerInfo struct {
	HostName                  string `xml:"hostname" json:"hostName"`
	AppVersion                string `xml:"appversion" json:"appVersion"`
	VirtualDisplayCapable     *bool  `xml:"VirtualDisplayCapable" json:"virtualDisplayCapable,omitempty"`
	VirtualDisplayDriverReady *bool  `xml:"VirtualDisplayDriverReady" json:"virtualDisplayDriverReady,omitempty"`
}

var client = &http.Client{Timeout: 3 * time.Second}

// Probe fetches /serverinfo from the engine on this machine.
func Probe(ctx context.Context, port int) (ServerInfo, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d/serverinfo", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ServerInfo{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return ServerInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ServerInfo{}, fmt.Errorf("serverinfo: HTTP %d", resp.StatusCode)
	}
	return parseServerInfo(io.LimitReader(resp.Body, 64<<10))
}

func parseServerInfo(r io.Reader) (ServerInfo, error) {
	var doc struct {
		StatusCode int `xml:"status_code,attr"`
		ServerInfo
	}
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return ServerInfo{}, fmt.Errorf("serverinfo: %w", err)
	}
	if doc.StatusCode != http.StatusOK {
		return ServerInfo{}, fmt.Errorf("serverinfo: status_code %d", doc.StatusCode)
	}
	return doc.ServerInfo, nil
}

// Config is the engine's sunshine.conf, reduced to the keys it sets.
type Config struct {
	Path string `json:"path"`
	// Text is what the file says, and Values the settings in it.
	Text   []byte            `json:"-"`
	Values map[string]string `json:"-"`
}

// Dir is the engine's folder.
func (c Config) Dir() string { return filepath.Dir(filepath.Dir(c.Path)) }

// Program is the engine's program file.
func (c Config) Program() string { return filepath.Join(c.Dir(), "sunshine.exe") }

// WebUIOrigin returns who may open the engine's admin page: "pc", "lan" or
// "wan". Engines take it for "lan" when the key is unset or says anything else.
func (c Config) WebUIOrigin() string {
	if v := c.Values["origin_web_ui_allowed"]; v == "pc" || v == "wan" {
		return v
	}
	return "lan"
}

// IPv6 reports whether the engine also listens on IPv6.
func (c Config) IPv6() bool { return c.Values["address_family"] == "both" }

// TrayIcon reports whether the engine shows an icon of its own beside the clock.
func (c Config) TrayIcon() bool {
	v := strings.ToLower(c.Values["system_tray"])
	return v == "" || slices.Contains([]string{"true", "yes", "enable", "enabled", "on"}, v) || strings.Contains(v, "1")
}

// Port returns the GameStream HTTP port.
func (c Config) Port() int {
	if p, err := strconv.Atoi(c.Values["port"]); err == nil && p > 0 && p < 65536 {
		return p
	}
	return DefaultPort
}

// ErrNoConfig means no engine config file was found in the known locations.
var ErrNoConfig = errors.New("engine config not found")

// ServiceNames are the Windows services Sunshine-family engines install.
var ServiceNames = []string{"VibepolloService", "ApolloService", "SunshineService"}

// FindConfig loads the config of the engine that Windows runs as a service, or
// of the first one installed in a known location.
func FindConfig() (Config, error) { return findConfig(configPaths(), true) }

// FindLeftover loads the first config in a known location, even if its engine is
// gone. Uninstalling an engine keeps its settings.
func FindLeftover() (Config, error) { return findConfig(configPaths(), false) }

func findConfig(paths []string, installed bool) (Config, error) {
	for _, p := range paths {
		if _, err := os.Stat(Config{Path: p}.Program()); installed && errors.Is(err, os.ErrNotExist) {
			continue
		}
		data, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return Config{Path: p, Text: data, Values: ParseConfig(string(data))}, err
	}
	return Config{}, ErrNoConfig
}

func configPaths() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	dirs := serviceDirs()
	for _, name := range []string{"Vibepollo", "Apollo", "Sunshine"} {
		dirs = append(dirs, filepath.Join(os.Getenv("ProgramFiles"), name))
	}
	var paths []string
	for _, dir := range dirs {
		paths = append(paths, filepath.Join(dir, "config", "sunshine.conf"))
	}
	return paths
}

// ParseConfig reads settings as the engine does: "#" starts a comment, a list may
// take several lines, and the first of two settings with the same name counts. A
// space after a value is part of it, so the engine does not take "pc " for "pc".
func ParseConfig(text string) map[string]string {
	values := map[string]string{}
	for lines := strings.Split(text, "\n"); len(lines) > 0; {
		n := SettingLines(lines)
		var setting []string
		for _, line := range lines[:n] {
			line, _, _ = strings.Cut(strings.TrimRight(line, "\r"), "#")
			setting = append(setting, line)
		}
		lines = lines[n:]
		key, value, _ := strings.Cut(strings.Join(setting, "\n"), "=")
		key, value = strings.TrimSpace(key), strings.TrimLeft(value, " \t")
		if _, known := values[key]; !known && key != "" && value != "" {
			values[key] = value
		}
	}
	return values
}

// SettingLines returns how many of lines belong to the setting in the first one.
func SettingLines(lines []string) int {
	first, _, _ := strings.Cut(lines[0], "#")
	if _, value, _ := strings.Cut(first, "="); !strings.HasPrefix(strings.TrimSpace(value), "[") {
		return 1
	}
	open := 0
	for i, line := range lines {
		if open += strings.Count(line, "[") - strings.Count(line, "]"); open <= 0 {
			return i + 1
		}
	}
	return 1 // the list has no end
}
