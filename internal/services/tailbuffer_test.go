package services

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"ssh-tunnel-service/internal/config"
	"ssh-tunnel-service/internal/paths"
)

func TestTailBufferKeepsTheEnd(t *testing.T) {
	for _, tc := range []struct {
		name   string
		writes []string
		want   string
	}{
		{"short", []string{"ab", "cd\n"}, "abcd\n"},
		{"exactly full", []string{"12345678", "90"}, "1234567890"},
		{"cut at a line", []string{"first\n", "second\n", "3\n"}, "second\n3\n"},
		{"cut keeps whole lines", []string{"xxxxxxxx\n", "ab\n", "cd\n"}, "ab\ncd\n"},
		{"one oversized write", []string{"0123456789abcdef"}, "6789abcdef"},
		{"oversized after content", []string{"zz", "0123456\n890123"}, "890123"},
	} {
		b := newTailBuffer(10)
		for _, w := range tc.writes {
			if n, err := b.Write([]byte(w)); n != len(w) || err != nil {
				t.Errorf("%s: Write = %d, %v", tc.name, n, err)
			}
		}
		if got := b.String(); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestTailBufferConcurrentUse(t *testing.T) {
	b := newTailBuffer(1 << 10)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 500 {
				_, _ = b.Write([]byte("debug1: a line\n"))
				if len(b.String()) > 1<<10 {
					t.Error("buffer grew past its limit")
				}
			}
		}()
	}
	wg.Wait()
	if cap(b.buf) > 4<<10 {
		t.Errorf("backing array grew to %d bytes", cap(b.buf))
	}
}

// The failure is classified from the end of the output, however much came first.
func TestVerboseOutputIsStillClassified(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake ssh shell script is POSIX-only")
	}
	home, binDir := t.TempDir(), t.TempDir()
	script := `#!/bin/sh
awk 'BEGIN { for (i = 0; i < 20000; i++) print "debug1: channel " i ": open confirm" }' >&2
echo "u@h: Permission denied (publickey)." >&2
exit 255
`
	if err := os.WriteFile(filepath.Join(binDir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	cfg := &config.Config{
		App:     config.AppConfig{SSHHostKeyPolicy: config.SSHHostKeyPolicyInsecure},
		Remotes: []config.Remote{{Name: "r", Host: "h", Port: 22, User: "u"}},
		Tunnels: []config.Tunnel{{Name: "t", Remote: "r", Direction: config.DirectionLocal, BindAddress: "127.0.0.1",
			BindPort: freePort(t), TargetHost: "db", TargetPort: 5432, SSHOptions: []string{"-v"}}},
	}
	rt := NewRuntime()
	reg := New(cfg, paths.Paths{Home: home}, rt)
	mgr := NewManager(context.Background(), reg, rt, discardLogger, false)
	reg.SetManager(mgr)
	defer mgr.Shutdown()
	if err := mgr.Start("t"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the tunnel to fail", func() bool { return rt.LastFailure("t").Message != "" })
	if f := rt.LastFailure("t"); f.Kind != FailureAuth || strings.Contains(f.Message, "debug1") {
		t.Errorf("failure = %+v, want %s", f, FailureAuth)
	}
}
