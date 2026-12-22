package server

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ErrAlreadyRunning means another Orrery service owns the local socket.
var ErrAlreadyRunning = errors.New("the Orrery service is already running")

// SocketPath is the local socket in the user's home directory, which other
// users cannot open. It is not in the application data directory because
// Windows gives packaged apps, and the AI clients among them, their own view of
// that one, through which sockets cannot be reached.
func SocketPath() (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".orrery", "orrery.sock"), nil
}

// ListenLocal opens the local socket at path, replacing a stale socket file
// left by a service that is no longer running.
func ListenLocal(path string) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
		c.Close()
		return nil, ErrAlreadyRunning
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return net.Listen("unix", path)
}

// LocalClient returns an HTTP client that reaches the service through the
// local socket at path. Requests should use the base URL "http://orrery".
func LocalClient(path string, timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", path)
			},
		},
	}
}

// Call asks this user's running service. body and result are JSON; body may be nil,
// and so may a result that nobody needs.
func Call(ctx context.Context, method, path string, body, result any) error {
	sock, err := SocketPath()
	if err != nil {
		return err
	}
	var data []byte
	if body != nil {
		if data, err = json.Marshal(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://orrery"+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	resp, err := LocalClient(sock, time.Minute).Do(req)
	if err != nil {
		return errors.New("the Orrery service is not running. Open Orrery from the Start menu, then try again")
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		var problem struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&problem)
		return errors.New(cmp.Or(problem.Error, fmt.Sprintf("the Orrery service answered HTTP %d", resp.StatusCode)))
	}
	if result == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

// CertFiles serves a certificate from files that are renewed in place,
// reloading them when they change.
type CertFiles struct {
	CertFile, KeyFile string

	mu      sync.Mutex
	modTime time.Time
	cert    *tls.Certificate
}

// GetCertificate implements tls.Config.GetCertificate.
func (c *CertFiles) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	info, err := os.Stat(c.CertFile)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cert == nil || info.ModTime().After(c.modTime) {
		cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
		if err != nil {
			return nil, err
		}
		c.cert, c.modTime = &cert, info.ModTime()
	}
	return c.cert, nil
}
