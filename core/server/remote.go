package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// RemoteState says whether tailnet devices can open the panel and, when they
// cannot, what is missing.
type RemoteState string

const (
	RemoteOff         RemoteState = "off"
	RemoteNoTailscale RemoteState = "no-tailscale"
	RemoteSignedOut   RemoteState = "signed-out"
	RemoteNoHTTPS     RemoteState = "no-https"
	RemoteStarting    RemoteState = "starting"
	RemoteReady       RemoteState = "ready"
	RemoteError       RemoteState = "error"
)

// RemoteStatus describes the panel that tailnet devices open.
type RemoteStatus struct {
	State RemoteState `json:"state"`
	URL   string      `json:"url,omitempty"`
	Error string      `json:"error,omitempty"`
}

// remoteState is RemoteStarting once nothing is missing.
func remoteState(usage state.Usage, ts tailnet.Status, tsErr error) RemoteState {
	switch {
	case usage == state.UsageHome:
		return RemoteOff
	case !ts.Installed:
		return RemoteNoTailscale
	case tsErr != nil || !ts.Running():
		return RemoteSignedOut
	case !ts.HTTPS:
		return RemoteNoHTTPS
	default:
		return RemoteStarting
	}
}

const (
	remotePoll       = 15 * time.Second
	remoteRetryAfter = 5 * time.Minute
	certRenewEvery   = 24 * time.Hour
)

// remotePanel keeps the tailnet listener matching the host: it starts once
// Tailscale is ready and stops when the owner turns use away from home off.
type remotePanel struct {
	srv    *Server
	logger *log.Logger
	wake   chan struct{}

	mu     sync.Mutex
	ts     tailnet.Status
	status RemoteStatus
}

func newRemotePanel(logger *log.Logger) *remotePanel {
	return &remotePanel{logger: logger, wake: make(chan struct{}, 1), status: RemoteStatus{State: RemoteStarting}}
}

// Status returns the panel's current state.
func (p *remotePanel) Status() RemoteStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

// Wake makes the panel check the host again now.
func (p *remotePanel) Wake() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *remotePanel) tailnet() tailnet.Status {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ts
}

func (p *remotePanel) set(s RemoteStatus) {
	p.mu.Lock()
	changed := p.status != s
	p.status = s
	p.mu.Unlock()
	if changed {
		p.logger.Printf("tailnet panel: %s %s", s.State, s.URL+s.Error)
	}
}

// remoteListener is a running tailnet listener.
type remoteListener struct {
	// at is the place on the tailnet where it listens.
	at   string
	url  string
	stop context.CancelFunc
	done chan struct{}
}

func (p *remotePanel) run(ctx context.Context) {
	tick := time.NewTicker(remotePoll)
	defer tick.Stop()
	var current *remoteListener
	var retryAt time.Time
	for {
		ts, tsErr := tailnet.Query(ctx)
		need := remoteState(usage(), ts, tsErr)
		if tsErr == nil {
			p.mu.Lock()
			p.ts = ts
			p.mu.Unlock()
		}
		if current != nil && (current.ended() || need == RemoteOff || need == RemoteStarting && current.at != place(ts)) {
			current.stop()
			<-current.done
			current = nil
		}
		switch {
		case need != RemoteStarting:
			p.set(RemoteStatus{State: need})
			retryAt = time.Time{}
		case current != nil:
			p.set(RemoteStatus{State: RemoteReady, URL: current.url})
		case !time.Now().Before(retryAt):
			p.set(RemoteStatus{State: RemoteStarting})
			l, err := p.listen(ctx, ts)
			if err != nil {
				p.set(RemoteStatus{State: RemoteError, Error: err.Error()})
				retryAt = time.Now().Add(remoteRetryAfter)
				break
			}
			current = l
			p.set(RemoteStatus{State: RemoteReady, URL: l.url})
		}
		select {
		case <-ctx.Done():
			if current != nil {
				current.stop()
				<-current.done
			}
			return
		case <-p.wake:
			retryAt = time.Time{}
		case <-tick.C:
		}
	}
}

func (l *remoteListener) ended() bool {
	select {
	case <-l.done:
		return true
	default:
		return false
	}
}

// panelURL is the panel's address on port, leaving out the HTTPS default.
func panelURL(dns string, port int) string {
	if port == 443 {
		return "https://" + dns
	}
	return fmt.Sprintf("https://%s:%d", dns, port)
}

// place is where peers find this host: another name or address needs another
// listener.
func place(ts tailnet.Status) string {
	ip, _ := ts.IPv4()
	return dnsName(ts) + " " + ip
}

func dnsName(ts tailnet.Status) string {
	return strings.ToLower(strings.TrimSuffix(ts.DNSName, "."))
}

// listenPanel opens the first free panel port on ip.
func listenPanel(ip string) (net.Listener, int, error) {
	var errs []error
	for _, port := range tailnet.PanelPorts {
		ln, err := net.Listen("tcp", net.JoinHostPort(ip, fmt.Sprint(port)))
		if err == nil {
			return ln, port, nil
		}
		errs = append(errs, err)
	}
	return nil, 0, errors.Join(errs...)
}

// listen gets this node's certificate and serves the panel on its tailnet
// address only.
func (p *remotePanel) listen(ctx context.Context, ts tailnet.Status) (*remoteListener, error) {
	ip, ok := ts.IPv4()
	dns := dnsName(ts)
	if !ok || dns == "" {
		return nil, errors.New("this host has no tailnet address or DNS name")
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cacheDir, "Orrery", "tls")
	certCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	certFile, keyFile, err := tailnet.Cert(certCtx, dns, dir)
	if err != nil {
		return nil, err
	}
	tcp, port, err := listenPanel(ip)
	if err != nil {
		return nil, err
	}
	certs := &CertFiles{CertFile: certFile, KeyFile: keyFile}
	ln := tls.NewListener(tcp, &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: certs.GetCertificate})
	hosts := []string{dns, net.JoinHostPort(dns, fmt.Sprint(port))}

	ctx, stop := context.WithCancel(ctx)
	l := &remoteListener{at: place(ts), url: panelURL(dns, port), stop: stop, done: make(chan struct{})}
	go renewCert(ctx, dns, dir, p.logger)
	go func() {
		defer close(l.done)
		if err := Serve(ctx, ln, p.srv.RemoteHandler(hosts)); err != nil {
			p.logger.Printf("tailnet panel stopped: %v", err)
		}
	}()
	// The redirect is a convenience: the panel works without it when another
	// program has the port.
	if plain, err := net.Listen("tcp", net.JoinHostPort(ip, fmt.Sprint(tailnet.RedirectPort))); err == nil {
		go Serve(ctx, plain, redirectTo(l.url))
	}
	return l, nil
}

// redirectTo sends every request to url, whatever host or path it names.
func redirectTo(url string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, url, http.StatusFound)
	})
}

func renewCert(ctx context.Context, dns, dir string, logger *log.Logger) {
	t := time.NewTicker(certRenewEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, _, err := tailnet.Cert(ctx, dns, dir); err != nil {
				logger.Printf("renewing the tailnet certificate: %v", err)
			}
		}
	}
}
