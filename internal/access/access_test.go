package access

import (
	"net/http/httptest"
	"testing"
)

func TestHostAllowed(t *testing.T) {
	p := NewPolicy("mybox:2222", []string{"tunnels.example.com", "NAS.local:8443"})
	for host, want := range map[string]bool{
		"":                         true,
		"localhost:2222":           true,
		"LOCALHOST":                true,
		"localhost.:2222":          true,
		"127.0.0.1:2222":           true,
		"[::1]:2222":               true,
		"[fe80::1%25en0]:2222":     true,
		"192.168.1.20:2222":        true,
		"mybox:2222":               true,
		"tunnels.example.com":      true,
		"nas.local":                true,
		"evil.example":             false,
		"evil.example:2222":        false,
		"localhost.evil.example":   false,
		"127.0.0.1.evil.example":   false,
		"sub.tunnels.example.com":  false,
		"localhost@evil.example":   false,
		"evil.example:80:80":       false,
		"127.0.0.1:2222@evil.test": false,
	} {
		if got := p.HostAllowed(host); got != want {
			t.Errorf("HostAllowed(%q) = %v, want %v", host, got, want)
		}
	}
	// A wildcard listen address adds no name.
	if NewPolicy(":2222", nil).HostAllowed("evil.example") {
		t.Error("wildcard listen must not admit arbitrary names")
	}
}

func TestOriginAllowed(t *testing.T) {
	p := NewPolicy("127.0.0.1:2222", []string{"tunnels.example.com"})
	for _, tc := range []struct {
		host, origin string
		want         bool
	}{
		{"127.0.0.1:2222", "", true},
		{"127.0.0.1:2222", "http://127.0.0.1:2222", true},
		{"localhost:2222", "http://localhost:2222", true},
		{"127.0.0.1:2222", "https://tunnels.example.com", true},
		{"localhost:2222", "http://localhost:9999", false},
		{"127.0.0.1:2222", "http://evil.example", false},
		{"127.0.0.1:2222", "null", false},
		{"127.0.0.1:2222", "http://127.0.0.1:2222.evil.example", false},
	} {
		r := httptest.NewRequest("GET", "/api/logs/stream", nil)
		r.Host = tc.host
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if got := p.OriginAllowed(r); got != tc.want {
			t.Errorf("OriginAllowed(host %q, origin %q) = %v, want %v", tc.host, tc.origin, got, tc.want)
		}
	}
}

func TestIsLoopbackPeer(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:1": true, "[::1]:1": true, "[::ffff:127.0.0.1]:1": true,
		"192.168.1.5:1": false, "[fe80::1%en0]:1": false, "": false,
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		if got := IsLoopbackPeer(r); got != want {
			t.Errorf("IsLoopbackPeer(%q) = %v, want %v", addr, got, want)
		}
	}
}
