package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/line"
	"github.com/connect-orrery/orrery/core/qr"
	"github.com/connect-orrery/orrery/core/state"
)

// Phones on the line open the panel over plain HTTP, because no certificate
// exists for its address. The line encrypts it. It takes two things to get in:
// the phone's key, which the line checks, and a cookie that the owner confirmed
// at the PC once.

const (
	pageCookie = "orrery"
	// pageCookieAge is as long as browsers keep a cookie at most.
	pageCookieAge = 400 * 24 * time.Hour
	// maxBrowsers is how many browsers of one phone stay confirmed. An icon on the
	// Home Screen counts as one of its own.
	maxBrowsers = 4
	// pageWait is how long a browser counts as waiting after it last asked, which
	// it does every few seconds.
	pageWait = 20 * time.Second
)

var (
	errPageLine    = errors.New("this phone has no key. Make a code for it first")
	errPageUntil   = errors.New("this device may only connect for a limited time, so it cannot open Orrery's page")
	errPageNumber  = errors.New("the phone shows another number now. Compare them again")
	errPageConfirm = errors.New("confirm this phone at the PC first")
	errPageOff     = errors.New("this phone may not open Orrery's page")
)

// pageAsks are the browsers that wait to be confirmed, one for each device.
type pageAsks struct {
	mu   sync.Mutex
	asks map[string]pageAsk
}

type pageAsk struct {
	number string
	// browser is the hash of its cookie.
	browser []byte
	at      time.Time
}

func (a *pageAsks) get(id string) (pageAsk, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ask, ok := a.asks[id]
	return ask, ok && time.Since(ask.at) < pageWait
}

// ask notes that the browser with this cookie waits. A browser without one that
// is waiting gets a new cookie, so that nobody else can know it.
func (a *pageAsks) ask(id, cookie string) (number, newCookie string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ask := a.asks[id]
	if cookie == "" || !bytes.Equal(ask.browser, browserID(cookie)) || time.Since(ask.at) >= pageWait {
		newCookie = rand.Text()
		ask = pageAsk{number: fmt.Sprintf("%04d", mathrand.IntN(10000)), browser: browserID(newCookie)}
	}
	ask.at = time.Now()
	if a.asks == nil {
		a.asks = map[string]pageAsk{}
	}
	a.asks[id] = ask
	return ask.number, newCookie
}

func (a *pageAsks) drop(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.asks, id)
}

func browserID(cookie string) []byte {
	sum := sha256.Sum256([]byte(cookie))
	return sum[:]
}

// LineHandler serves the panel and the API to the phones that the owner lets
// open them over the line.
func (s *Server) LineHandler() http.Handler {
	return checkHost([]string{line.Address.String()}, s.requireConfirmed(http.NewCrossOriginProtection().Handler(finish(s.phoneRoutes()))))
}

// pagePhone is the phone at an address in the line, if it may open the page now.
func pagePhone(st state.State, addr string) (state.Device, bool) {
	from, err := netip.ParseAddrPort(addr)
	if err != nil || st.Locked != nil {
		return state.Device{}, false
	}
	i := slices.IndexFunc(st.Devices, func(d state.Device) bool { return d.OpensPage() && d.Line.Address == from.Addr() })
	if i < 0 {
		return state.Device{}, false
	}
	return st.Devices[i], true
}

// requireConfirmed lets a browser that nobody confirmed see nothing but the
// empty page and the number to confirm it with.
func (s *Server) requireConfirmed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, ok := pagePhone(s.state(), r.RemoteAddr)
		if !ok {
			writeError(w, http.StatusForbidden, errPageOff)
			return
		}
		cookie := ""
		if c, err := r.Cookie(pageCookie); err == nil {
			cookie = c.Value
		}
		keep := func(cookie string) {
			http.SetCookie(w, &http.Cookie{Name: pageCookie, Value: cookie, Path: "/", MaxAge: int(pageCookieAge / time.Second), HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		browser := browserID(cookie)
		known := func(d state.Device) bool {
			return slices.ContainsFunc(d.Line.Browsers, func(b []byte) bool { return bytes.Equal(b, browser) })
		}
		page := r.Method == http.MethodGet && r.URL.Path == "/"
		switch {
		case cookie != "" && known(d):
			if page {
				keep(cookie) // for as long again
			}
			next.ServeHTTP(w, withVisitor(r, visitor{name: d.Name, line: true, still: func(context.Context) bool {
				d, ok := pagePhone(s.state(), r.RemoteAddr)
				return ok && known(d)
			}}))
		case page || r.Method == http.MethodGet && r.URL.Path == "/icon.png":
			next.ServeHTTP(w, r)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/status":
			number, fresh := s.pageAsks.ask(d.ID, cookie)
			if fresh != "" {
				keep(fresh)
			}
			writeJSON(w, http.StatusOK, map[string]string{"confirm": number})
		default:
			writeError(w, http.StatusUnauthorized, errPageConfirm)
		}
	})
}

// postPage lets a phone open the page over the line, or no longer.
func (s *Server) postPage(r *http.Request, req struct {
	On bool `json:"on"`
}) (any, error) {
	id := r.PathValue("id")
	err := s.editDevice(id, func(_ *state.State, d *state.Device) error {
		switch {
		case d.Line == nil:
			return errPageLine
		case req.On && d.Until != nil:
			return errPageUntil
		}
		d.Line.Page = req.On
		if !req.On {
			d.Line.Browsers = nil
		}
		return nil
	})
	if err != nil {
		return nil, fail(http.StatusConflict, err)
	}
	s.pageAsks.drop(id)
	if !req.On {
		s.Control.stop()
	}
	s.setLine() // a problem shows in the line's status
	url := "http://" + line.Address.String()
	code, err := qr.Encode(url)
	if err != nil {
		return nil, err
	}
	return map[string]any{"url": url, "qr": code.Rows()}, nil
}

// postPageConfirm lets the browser in that shows the number which the owner saw
// on the phone.
func (s *Server) postPageConfirm(r *http.Request, req struct {
	Number string `json:"number"`
}) (any, error) {
	id := r.PathValue("id")
	ask, ok := s.pageAsks.get(id)
	if !ok || ask.number != req.Number {
		return nil, fail(http.StatusConflict, errPageNumber)
	}
	err := s.editDevice(id, func(_ *state.State, d *state.Device) error {
		if !d.OpensPage() {
			return errPageOff
		}
		d.Line.Browsers = append(d.Line.Browsers, ask.browser)
		if over := len(d.Line.Browsers) - maxBrowsers; over > 0 {
			d.Line.Browsers = d.Line.Browsers[over:]
		}
		return nil
	})
	if err != nil {
		return nil, fail(http.StatusConflict, err)
	}
	s.pageAsks.drop(id)
	return done, nil
}

// serveLinePage serves the page to orrery-direct at the socket beside the one of
// the local API, until ctx is cancelled.
func (s *Server) serveLinePage(ctx context.Context, ln net.Listener, logger *log.Logger) {
	if err := Serve(ctx, lineListener{ln}, s.LineHandler()); err != nil {
		logger.Printf("the page for phones without Tailscale: %v", err)
	}
}

func linePageSocket(local string) string { return filepath.Join(filepath.Dir(local), "line.sock") }

// lineListener takes the connections that orrery-direct passes on. Each starts
// with the phone's IPv4 address in the line. Only this user's programs reach the
// socket, and those may use the local API anyway.
type lineListener struct{ net.Listener }

type lineConn struct {
	net.Conn
	from net.Addr
}

func (c lineConn) RemoteAddr() net.Addr { return c.from }

func (l lineListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		var from [4]byte
		c.SetReadDeadline(time.Now().Add(time.Second))
		if _, err := io.ReadFull(c, from[:]); err != nil {
			c.Close()
			continue
		}
		c.SetReadDeadline(time.Time{})
		return lineConn{c, net.TCPAddrFromAddrPort(netip.AddrPortFrom(netip.AddrFrom4(from), 0))}, nil
	}
}
