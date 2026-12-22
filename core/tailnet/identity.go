package tailnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrNotInstalled means the tailscale CLI was not found.
var ErrNotInstalled = errors.New("tailscale is not installed")

// Identity is who is behind a tailnet connection.
type Identity struct {
	LoginName string   `json:"loginName"`
	NodeName  string   `json:"nodeName"`
	Tags      []string `json:"tags,omitempty"`
}

// Whois identifies the tailnet node and user behind a remote address such as
// "100.64.0.2:51234". Tailscale guarantees the address cannot be spoofed
// inside the tailnet.
func Whois(ctx context.Context, remoteAddr string) (Identity, error) {
	out, err := run(ctx, "whois", "--json", remoteAddr)
	if err != nil {
		return Identity{}, err
	}
	return parseWhois(out)
}

func parseWhois(data []byte) (Identity, error) {
	var raw struct {
		Node *struct {
			Name string
			Tags []string
		}
		UserProfile struct{ LoginName string }
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Identity{}, fmt.Errorf("tailscale whois: %w", err)
	}
	if raw.Node == nil {
		return Identity{}, errors.New("tailscale whois: no node in response")
	}
	return Identity{LoginName: raw.UserProfile.LoginName, NodeName: raw.Node.Name, Tags: raw.Node.Tags}, nil
}

// Cert has Tailscale issue (or renew) the HTTPS certificate for this node's
// DNS name and returns the certificate and key file paths in dir. The tailnet
// must have HTTPS certificates enabled.
func Cert(ctx context.Context, dnsName, dir string) (certFile, keyFile string, err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	certFile = filepath.Join(dir, dnsName+".crt")
	keyFile = filepath.Join(dir, dnsName+".key")
	_, err = run(ctx, "cert", "--cert-file", certFile, "--key-file", keyFile, dnsName)
	return certFile, keyFile, err
}
