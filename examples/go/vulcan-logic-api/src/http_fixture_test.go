package src

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
)

// The SDKs use DefaultTransport when no client is supplied. Serialize this
// fixture and reject every non-loopback destination except the redirected AI API.
var transportMu sync.Mutex

type guardedTransport struct {
	base    http.RoundTripper
	aiURL   *url.URL
	aiCalls atomic.Int64
}

func guardHTTP(t *testing.T, aiURL string) *guardedTransport {
	t.Helper()
	transportMu.Lock()
	original := http.DefaultTransport
	guard := &guardedTransport{base: original}
	if aiURL != "" {
		var err error
		guard.aiURL, err = url.Parse(aiURL)
		if err != nil {
			t.Fatal(err)
		}
	}
	http.DefaultTransport = guard
	t.Cleanup(func() {
		http.DefaultTransport = original
		transportMu.Unlock()
	})
	return guard
}

func (g *guardedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Hostname() == "generativelanguage.googleapis.com" {
		g.aiCalls.Add(1)
		if g.aiURL == nil {
			return nil, fmt.Errorf("unexpected AI request")
		}
		req = req.Clone(req.Context())
		u := *req.URL
		u.Scheme, u.Host = g.aiURL.Scheme, g.aiURL.Host
		req.URL = &u
		req.Host = u.Host
	}
	ip := net.ParseIP(req.URL.Hostname())
	if ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf("non-loopback HTTP request blocked: %s", req.URL.Hostname())
	}
	return g.base.RoundTrip(req)
}
