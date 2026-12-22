package update

import (
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// NewClient returns a client for what Orrery gets from GitHub. Like a browser it
// goes through the proxy that Windows is set to, and it goes past one that does
// not work.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: newProxied(systemProxy, http.DefaultTransport.(*http.Transport))}
}

// proxied sends requests through a proxy, or directly if there is none or it
// fails. The requests must not have a body.
type proxied struct {
	proxy           func(address string) string
	through, direct *http.Transport
}

// newProxied asks proxy which way leads to an address.
func newProxied(proxy func(address string) string, direct *http.Transport) proxied {
	through := direct.Clone()
	through.Proxy = func(r *http.Request) (*url.URL, error) { return proxyURL(proxy(r.URL.String())), nil }
	return proxied{proxy: proxy, through: through, direct: direct}
}

func (p proxied) RoundTrip(r *http.Request) (*http.Response, error) {
	if proxyURL(p.proxy(r.URL.String())) != nil {
		if res, err := p.through.RoundTrip(r); err == nil || r.Context().Err() != nil {
			return res, err
		}
	}
	return p.direct.RoundTrip(r)
}

// proxyURL returns the proxy for HTTPS from a list as Windows has it, such as
// "127.0.0.1:8080" or "http=a:80;https=b:81;socks=c:82", or nil.
func proxyURL(list string) *url.URL {
	found := map[string]string{}
	for entry := range strings.FieldsFuncSeq(list, func(r rune) bool { return r == ';' || unicode.IsSpace(r) }) {
		kind, address, ok := strings.Cut(entry, "=")
		if !ok {
			kind, address = "https", entry // it is for everything
		}
		if kind = strings.ToLower(kind); found[kind] == "" {
			found[kind] = address
		}
	}
	address, scheme := found["https"], "http"
	if address == "" {
		address, scheme = found["socks"], "socks5"
	}
	if address == "" {
		return nil
	}
	if !strings.Contains(address, "://") {
		address = scheme + "://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return nil
	}
	return u
}
