package services

import (
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ssh-tunnel-service/internal/config"
)

func TestSSHHostKeyArgsQuotePathWithSpaces(t *testing.T) {
	path := "/Library/Application Support/ssh-tunnel-service/known_hosts"
	for _, policy := range []config.SSHHostKeyPolicy{config.SSHHostKeyPolicyAcceptNew, config.SSHHostKeyPolicyStrict} {
		args := sshHostKeyArgs(config.AppConfig{SSHHostKeyPolicy: policy, SSHKnownHosts: path})
		if got, want := args[len(args)-1], `UserKnownHostsFile="`+path+`"`; got != want {
			t.Errorf("%s: got %s, want %s", policy, got, want)
		}

		ssh, err := exec.LookPath("ssh")
		if err != nil {
			continue
		}
		out, err := exec.Command(ssh, append(append([]string{"-G", "-F", os.DevNull}, args...), "example.invalid")...).CombinedOutput()
		if err != nil {
			t.Logf("ssh -G unavailable: %v: %s", err, out)
			continue
		}
		// ssh -G prints a list of files unquoted, so the single path and the split
		// one look alike; a doubled space survives only when it was not split.
		spaced := strings.Replace(path, " ", "  ", 1)
		args = sshHostKeyArgs(config.AppConfig{SSHHostKeyPolicy: policy, SSHKnownHosts: spaced})
		out, _ = exec.Command(ssh, append(append([]string{"-G", "-F", os.DevNull}, args...), "example.invalid")...).CombinedOutput()
		if !strings.Contains(string(out), "userknownhostsfile "+spaced) {
			t.Errorf("%s: ssh split the path:\n%s", policy, out)
		}
	}
}

func TestImportMisplacedKnownHosts(t *testing.T) {
	const (
		a       = "a.example ssh-ed25519 AAAAold"
		b       = "[b.example]:2222 ecdsa-sha2-nistp256 AAAAb"
		revoked = "@revoked c.example ssh-rsa AAAAc"
	)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	setup := func(t *testing.T, old, current string) (string, string) {
		t.Helper()
		root := t.TempDir()
		if strings.ContainsAny(root, " \t") {
			t.Skip("temp dir contains whitespace")
		}
		oldPath := filepath.Join(root, "Application")
		path := filepath.Join(root, "Application Support", "known_hosts")
		if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		for p, text := range map[string]string{oldPath: old, path: current} {
			if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return oldPath, path
	}
	run := func(t *testing.T, path string) string {
		t.Helper()
		if err := importMisplacedKnownHosts(path, logger); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	t.Run("copies entries once", func(t *testing.T) {
		old := a + "\n# note\nnot a host entry\n" + b + "\r\n" + revoked + "\n"
		oldPath, path := setup(t, old, "")
		note := knownHostsImportNote + oldPath + "\n"
		if got, want := run(t, path), note+a+"\n"+b+"\n"+revoked+"\n"; got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
		if data, _ := os.ReadFile(oldPath); string(data) != old {
			t.Error("the old file was changed")
		}
		// An entry removed later must stay removed.
		if err := os.WriteFile(path, []byte(note), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := run(t, path); got != note {
			t.Errorf("removed entries came back:\n%s", got)
		}
	})

	t.Run("keeps existing entries", func(t *testing.T) {
		current := "a.example ssh-ed25519 AAAAnew" // no trailing newline
		oldPath, path := setup(t, a+"\n"+b+"\n", current)
		if got, want := run(t, path), current+"\n"+knownHostsImportNote+oldPath+"\n"+b+"\n"; got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("ignores unrelated files", func(t *testing.T) {
		_, path := setup(t, "just some text in a file\n", "")
		if got := run(t, path); got != "" {
			t.Errorf("got %q, want nothing", got)
		}
	})

	t.Run("ignores a missing file or directory", func(t *testing.T) {
		oldPath, path := setup(t, "", "")
		if err := os.Remove(oldPath); err != nil {
			t.Fatal(err)
		}
		if got := run(t, path); got != "" {
			t.Errorf("missing: got %q", got)
		}
		if err := os.Mkdir(oldPath, 0o700); err != nil {
			t.Fatal(err)
		}
		if got := run(t, path); got != "" {
			t.Errorf("directory: got %q", got)
		}
	})
}

func TestMisplacedKnownHosts(t *testing.T) {
	if got := misplacedKnownHosts("/etc/ssh-tunnel-service/known_hosts"); got != "" {
		t.Errorf("unaffected path: got %q", got)
	}
	if got := misplacedKnownHosts("relative dir/known_hosts"); got != "" {
		t.Errorf("relative path: got %q", got)
	}
}
