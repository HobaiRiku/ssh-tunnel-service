package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/websocket"

	"ssh-tunnel-service/internal/services"
	"ssh-tunnel-service/internal/web"
)

func TestUnknownHostIsRefusedEverywhere(t *testing.T) {
	router := NewRouter(Options{
		Context:      context.Background(),
		Runtime:      services.NewRuntime(),
		Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		APIToken:     "secret",
		Address:      "127.0.0.1:2222",
		AllowedHosts: []string{"nas.local"},
	})
	web.Mount(router, "secret")

	for _, path := range []string{"/", "/tunnels", "/index.html", "/api/health", "/api/bootstrap", "/api/traffic", "/api/nope"} {
		for host, allowed := range map[string]bool{
			"evil.example:2222": false, "127.0.0.1.evil.example": false,
			"127.0.0.1:2222": true, "localhost:2222": true, "[::1]:2222": true, "nas.local:2222": true,
		} {
			if path == "/api/bootstrap" && host == "nas.local:2222" {
				continue // a known name, but not a local one: see TestBootstrapRefusesProxiedRequests
			}
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Host = host
			req.RemoteAddr = "127.0.0.1:50000"
			req.Header.Set("Authorization", "Bearer secret")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if refused := rec.Code == http.StatusForbidden; refused == allowed {
				t.Errorf("GET %s with Host %s = %d, allowed want %v", path, host, rec.Code, allowed)
			}
			if !allowed && strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("GET %s with Host %s leaked the token", path, host)
			}
		}
	}
}

func TestStreamsCheckOrigin(t *testing.T) {
	logFile := filepath.Join(t.TempDir(), "log")
	if err := os.WriteFile(logFile, []byte("line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewRouter(Options{
		Context:  context.Background(),
		Runtime:  services.NewRuntime(),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		APIToken: "secret",
		LogFile:  logFile,
	}))
	defer srv.Close()

	for _, path := range []string{"/api/logs/stream", "/api/traffic/stream"} {
		for origin, allowed := range map[string]bool{
			"": true, srv.URL: true, "http://evil.example": false, "http://localhost:1": false,
		} {
			header := http.Header{"Authorization": {"Bearer secret"}}
			if origin != "" {
				header.Set("Origin", origin)
			}
			conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+path, header)
			if conn != nil {
				conn.Close()
			}
			if (err == nil) != allowed {
				t.Errorf("%s from origin %q: err=%v resp=%v, allowed want %v", path, origin, err, resp, allowed)
			}
		}
	}
}
