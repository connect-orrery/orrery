package update

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestProxyURL(t *testing.T) {
	for list, want := range map[string]string{
		"":                             "",
		" ; ":                          "",
		"127.0.0.1:7890":               "http://127.0.0.1:7890",
		"http://127.0.0.1:7890":        "http://127.0.0.1:7890",
		"http=a:80;HTTPS=b:81;ftp=c:9": "http://b:81",
		"http=a:80":                    "",
		"socks=127.0.0.1:1080":         "socks5://127.0.0.1:1080",
		"socks=a:1080 https=b:81":      "http://b:81",
		"first:80;second:80":           "http://first:80",
		"https=http://":                "",
	} {
		got := ""
		if u := proxyURL(list); u != nil {
			got = u.String()
		}
		if got != want {
			t.Errorf("%q became %q, want %q", list, got, want)
		}
	}
}

// TestProxied goes through a proxy as a browser does, and past one that is not
// there any more.
func TestProxied(t *testing.T) {
	site := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "a release") }))
	defer site.Close()
	var used atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		used.Add(1)
		if r.Method != http.MethodConnect || r.Host != site.Listener.Addr().String() {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		to, err := net.Dial("tcp", r.Host)
		if err != nil {
			t.Error(err)
			return
		}
		defer to.Close()
		w.WriteHeader(http.StatusOK)
		from, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer from.Close()
		go io.Copy(to, from)
		io.Copy(from, to)
	}))
	defer proxy.Close()
	gone := httptest.NewServer(nil)
	gone.Close()
	for name, c := range map[string]struct {
		list string
		uses int32
	}{
		"a proxy":              {strings.TrimPrefix(proxy.URL, "http://"), 1},
		"no proxy":             {"", 0},
		"a proxy that is gone": {strings.TrimPrefix(gone.URL, "http://"), 0},
	} {
		used.Store(0)
		direct := site.Client().Transport.(*http.Transport).Clone()
		client := &http.Client{Transport: newProxied(func(string) string { return c.list }, direct)}
		res, err := client.Get(site.URL)
		if err != nil {
			t.Errorf("with %s: %v", name, err)
			continue
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		client.CloseIdleConnections()
		if string(body) != "a release" || used.Load() != c.uses {
			t.Errorf("with %s the answer is %q and the proxy was used %d times", name, body, used.Load())
		}
	}
}
