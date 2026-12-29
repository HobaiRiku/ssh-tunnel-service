package web

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestShellCarriesTokenOnlyForLocalPeers(t *testing.T) {
	prev := uiFS
	defer func() { uiFS = prev }()
	uiFS = fstest.MapFS{"index.html": {Data: []byte("<html><head></head></html>")}}

	for addr, want := range map[string]bool{
		"127.0.0.1:1": true, "[::1]:1": true, "192.168.1.20:1": false, "203.0.113.9:1": false,
	} {
		for _, path := range []string{"/", "/tunnels", "/index.html"} {
			req := httptest.NewRequest("GET", path, nil)
			req.RemoteAddr = addr
			req.Header.Set("X-Forwarded-For", "127.0.0.1")
			rec := httptest.NewRecorder()
			handler("secret").ServeHTTP(rec, req)
			if got := strings.Contains(rec.Body.String(), "secret"); rec.Code != 200 || got != want {
				t.Errorf("GET %s from %s: code %d, token present %v, want %v", path, addr, rec.Code, got, want)
			}
		}
	}
}
