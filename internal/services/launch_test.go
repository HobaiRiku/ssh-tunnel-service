package services

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"ssh-tunnel-service/internal/config"
	"ssh-tunnel-service/internal/paths"
)

func TestRegistryRefusesDisallowedDefinitions(t *testing.T) {
	reg := newTestRegistry(t)
	add := config.Tunnel{Name: "x", Remote: "bastion", Direction: config.DirectionLocal, BindAddress: "127.0.0.1", BindPort: 1, TargetHost: "x", TargetPort: 2, SSHOptions: []string{"-F", "x"}}
	if err := reg.AddTunnel(add); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("AddTunnel = %v, want a refusal", err)
	}
	pg, _ := reg.GetTunnel("pg")
	pg.Tunnel.SSHOptions = []string{"-oLocalCommand=x"}
	if err := reg.UpdateTunnel("pg", pg.Tunnel); err == nil {
		t.Error("UpdateTunnel accepted a disallowed option")
	}
	if err := reg.AddRemote(config.Remote{Name: "r", Host: "h", Port: 22, User: "-x"}); err == nil {
		t.Error("AddRemote accepted a user starting with '-'")
	}
	if err := reg.UpdateRemote("bastion", config.Remote{Name: "bastion", Host: "-x", Port: 22, User: "u"}); err == nil {
		t.Error("UpdateRemote accepted a host starting with '-'")
	}

	pg.Tunnel.SSHOptions = []string{"-o", "ServerAliveInterval=30", "-o", "ServerAliveCountMax=3"}
	if err := reg.UpdateTunnel("pg", pg.Tunnel); err != nil {
		t.Errorf("UpdateTunnel with keepalive options: %v", err)
	}
}

// A config written by an older version may hold definitions that are no longer
// launched. They must fail on their own, with a reason, and stay repairable.
func TestDisallowedTunnelFailsAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake ssh shell script is POSIX-only")
	}
	home, binDir := t.TempDir(), t.TempDir()
	calls := filepath.Join(home, "calls")
	script := "#!/bin/sh\necho \"$@\" >> \"" + calls + "\"\ntrap 'exit 0' TERM\nwhile true; do sleep 0.05; done\n"
	if err := os.WriteFile(filepath.Join(binDir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	tunnel := func(name, remote string, auto bool, options ...string) config.Tunnel {
		return config.Tunnel{Name: name, Remote: remote, Direction: config.DirectionLocal, BindAddress: "127.0.0.1",
			BindPort: freePort(t), TargetHost: "db", TargetPort: 5432, AutoStart: auto, SSHOptions: options}
	}
	cfg := &config.Config{
		App: config.AppConfig{SSHHostKeyPolicy: config.SSHHostKeyPolicyInsecure},
		Remotes: []config.Remote{
			{Name: "ok", Host: "h", Port: 22, User: "u"},
			{Name: "odd", Host: "h", Port: 22, User: "-u"},
		},
		Tunnels: []config.Tunnel{
			tunnel("good", "ok", true, "-o", "ServerAliveInterval=30", "-o", "ServerAliveCountMax=3"),
			tunnel("refused-auto", "ok", true, "-o", "ProxyCommand=x"),
			tunnel("refused-manual", "ok", false, "-F", "x"),
			tunnel("odd-remote", "odd", true),
		},
	}
	rt := NewRuntime()
	reg := New(cfg, paths.Paths{Home: home}, rt)
	mgr := NewManager(context.Background(), reg, rt, discardLogger, false)
	reg.SetManager(mgr)
	defer mgr.Shutdown()
	mgr.AutoStart()

	status := func(name string) TunnelStatus {
		ts, err := reg.GetTunnel(name)
		if err != nil {
			t.Fatal(err)
		}
		return ts
	}
	if got := status("good"); got.State != StateRunning {
		t.Fatalf("good tunnel is %q (%s), want running", got.State, got.Error)
	}
	for _, name := range []string{"refused-auto", "refused-manual", "odd-remote"} {
		got := status(name)
		if got.State != StateError || got.ErrorKind != FailureNotAllowed || got.Error == "" {
			t.Errorf("%s = %q/%q/%q, want a not_allowed error", name, got.State, got.ErrorKind, got.Error)
		}
		if mgr.Start(name) == nil {
			t.Errorf("%s started", name)
		}
		if _, err := mgr.Command(name); err == nil {
			t.Errorf("%s has a command preview", name)
		}
	}
	waitFor(t, "ssh to be called", func() bool { _, err := os.Stat(calls); return err == nil })
	if data, _ := os.ReadFile(calls); strings.Count(string(data), "\n") != 1 {
		t.Errorf("ssh should have been called once, got:\n%s", data)
	}

	// Unrelated edits still persist while refused definitions are present.
	if err := reg.AddRemote(config.Remote{Name: "new", Host: "h", Port: 22, User: "u"}); err != nil {
		t.Errorf("AddRemote: %v", err)
	}
	// Editing the tunnel does not help while its remote is what is refused, and
	// neither does renaming it.
	edited := status("odd-remote").Tunnel
	edited.AutoStart, edited.Description = false, "edited"
	for _, name := range []string{"odd-remote", "odd-renamed", "odd-remote"} {
		old := edited.Name
		edited.Name = name
		if err := reg.UpdateTunnel(old, edited); err != nil {
			t.Fatal(err)
		}
		if got := status(name); got.State != StateError || got.ErrorKind != FailureNotAllowed || !strings.Contains(got.Error, "odd") {
			t.Errorf("edited %s = %q/%q/%q, want it to stay not_allowed", name, got.State, got.ErrorKind, got.Error)
		}
		if name != old && rt.LastFailure(old).Kind != "" {
			t.Errorf("failure still recorded under the old name %q", old)
		}
	}
	// Moving it to an acceptable remote does.
	edited.Remote = "ok"
	if err := reg.UpdateTunnel(edited.Name, edited); err != nil {
		t.Fatal(err)
	}
	if got := status("odd-remote"); got.State != StateStopped || got.ErrorKind != "" {
		t.Errorf("tunnel moved to another remote = %q/%q, want stopped", got.State, got.ErrorKind)
	}
	edited.Remote, edited.AutoStart = "odd", true
	if err := reg.UpdateTunnel(edited.Name, edited); err == nil {
		t.Error("auto_start tunnel on a refused remote started")
	}
	// Dropping the option, or correcting the remote, repairs the tunnel.
	fixed := status("refused-manual").Tunnel
	fixed.SSHOptions = nil
	if err := reg.UpdateTunnel(fixed.Name, fixed); err != nil {
		t.Fatal(err)
	}
	if got := status("refused-manual"); got.State != StateStopped || got.Error != "" {
		t.Errorf("repaired tunnel = %q (%s), want stopped", got.State, got.Error)
	}
	if err := reg.UpdateRemote("odd", config.Remote{Name: "odd", Host: "h", Port: 22, User: "u"}); err != nil {
		t.Fatal(err)
	}
	if got := status("odd-remote"); got.State != StateRunning {
		t.Errorf("tunnel of the repaired remote = %q (%s), want running", got.State, got.Error)
	}
}

// Between correcting a remote and starting its tunnels the definitions may have
// changed; only tunnels that still exist and still auto-start are launched.
func TestStartUnblockedChecksCurrentDefinition(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake ssh shell script is POSIX-only")
	}
	home, binDir := t.TempDir(), t.TempDir()
	script := "#!/bin/sh\ntrap 'exit 0' TERM\nwhile true; do sleep 0.05; done\n"
	if err := os.WriteFile(filepath.Join(binDir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	cfg := &config.Config{
		App:     config.AppConfig{SSHHostKeyPolicy: config.SSHHostKeyPolicyInsecure},
		Remotes: []config.Remote{{Name: "r", Host: "h", Port: 22, User: "u"}},
	}
	for _, name := range []string{"kept", "switched-off", "removed"} {
		cfg.Tunnels = append(cfg.Tunnels, config.Tunnel{Name: name, Remote: "r", Direction: config.DirectionLocal,
			BindAddress: "127.0.0.1", BindPort: freePort(t), TargetHost: "db", TargetPort: 5432, AutoStart: true})
	}
	rt := NewRuntime()
	reg := New(cfg, paths.Paths{Home: home}, rt)
	mgr := NewManager(context.Background(), reg, rt, discardLogger, false)
	reg.SetManager(mgr)
	defer mgr.Shutdown()

	snapshot := []string{"kept", "switched-off", "removed"}
	off := cfg.Tunnels[1]
	off.AutoStart = false
	if err := reg.UpdateTunnel(off.Name, off); err != nil {
		t.Fatal(err)
	}
	if err := reg.DeleteTunnel("removed"); err != nil {
		t.Fatal(err)
	}
	reg.startUnblocked(mgr, snapshot)

	for name, want := range map[string]TunnelState{"kept": StateRunning, "switched-off": StateStopped, "removed": StateStopped} {
		if state, _, _ := rt.Get(name); state != want {
			t.Errorf("%s is %q, want %q", name, state, want)
		}
	}
}
