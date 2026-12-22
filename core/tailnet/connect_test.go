package tailnet

import (
	"slices"
	"strings"
	"testing"
)

func TestReadSignIn(t *testing.T) {
	for _, c := range []struct{ name, out, want string }{
		{"signed out", "{\n  \"BackendState\": \"NeedsLogin\"\n}\n{\n  \"AuthURL\": \"https://login.tailscale.com/a/1\",\n  \"QR\": \"data:\"\n}\n{\"BackendState\":\"Running\"}", "https://login.tailscale.com/a/1"},
		{"signed in", "{\"BackendState\":\"Running\"}", ""},
		{"not JSON", "Success.", ""},
	} {
		answer := make(chan string, 1)
		readSignIn(strings.NewReader(c.out), answer)
		got := ""
		select {
		case got = <-answer:
		default:
		}
		if got != c.want {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
}

func TestEverySetting(t *testing.T) {
	const refusal = `tailscale up: Error: changing settings via 'tailscale up' requires mentioning all
non-default flags. To proceed, either re-run your command with --reset or
use the command below to explicitly mention the current value of
all non-default settings:

	tailscale up --json --unattended `
	for problem, want := range map[string][]string{
		refusal + "--accept-dns=false --exit-node=100.64.0.9": {"up", "--json", "--unattended", "--accept-dns=false", "--exit-node=100.64.0.9"},
		refusal + "--hostname='my pc'":                         nil,
		"tailscale up: exit status 1":                          nil,
	} {
		if got := everySetting(problem); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", problem, got, want)
		}
	}
}

func TestCheckSignIn(t *testing.T) {
	if err := checkSignIn("https://login.tailscale.com/a/1b2c"); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "http://login.tailscale.com/a/1", "https://login.tailscale.com.example/a", "https://example/@login.tailscale.com", "file:///C:/x", "https://login.tailscale.com:8443/a"} {
		if checkSignIn(bad) == nil {
			t.Errorf("%q passed", bad)
		}
	}
}
