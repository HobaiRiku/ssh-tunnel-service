package web

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestShellCarriesTokenOnlyForLocalRequests(t *testing.T) {
	prev := uiFS
	defer func() { uiFS = prev }()
	uiFS = fstest.MapFS{"index.html": {Data: []byte("<html><head></head></html>")}}

	for _, tc := range []struct {
		peer, host, forwardedFor string
		want                     bool
	}{
		{"127.0.0.1:1", "localhost:2222", "", true},
		{"[::1]:1", "[::1]:2222", "", true},
		{"192.168.1.20:1", "localhost:2222", "", false},
		{"203.0.113.9:1", "localhost:2222", "127.0.0.1", false},
		{"127.0.0.1:1", "localhost:2222", "203.0.113.9", false},
		{"127.0.0.1:1", "tunnels.example.com", "", false},
	} {
		for _, path := range []string{"/", "/tunnels", "/index.html"} {
			req := httptest.NewRequest("GET", path, nil)
			req.RemoteAddr, req.Host = tc.peer, tc.host
			if tc.forwardedFor != "" {
				req.Header.Set("X-Forwarded-For", tc.forwardedFor)
			}
			rec := httptest.NewRecorder()
			handler("secret").ServeHTTP(rec, req)
			if got := strings.Contains(rec.Body.String(), "secret"); rec.Code != 200 || got != tc.want {
				t.Errorf("GET %s %+v: code %d, token present %v", path, tc, rec.Code, got)
			}
		}
	}
}
