package services

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// sshPathValue formats a path as the value of an ssh option that accepts a list
// of paths, such as UserKnownHostsFile. ssh splits such a value at whitespace
// even when it arrives as a single argument, so the path needs quotes of its own.
func sshPathValue(path string) string {
	if !strings.ContainsAny(path, " \t") {
		return path
	}
	return `"` + path + `"`
}

// knownHostsImportNote marks a known_hosts file that took over the entries of
// misplacedKnownHosts. It keeps the import from running again, which would bring
// back entries that were removed since.
const knownHostsImportNote = "# ssh-tunnel-service: imported from "

// knownHostsImportLimit is far beyond any real known_hosts file.
const knownHostsImportLimit = 4 << 20

// misplacedKnownHosts returns the file ssh used instead of path before the path
// was quoted: everything up to the first whitespace, e.g. "/Library/Application"
// for the macOS system data directory. It is empty for unaffected paths.
func misplacedKnownHosts(path string) string {
	i := strings.IndexAny(path, " \t")
	if i <= 0 || !filepath.IsAbs(path[:i]) {
		return ""
	}
	return path[:i]
}

// importMisplacedKnownHosts copies the entries ssh saved in the misplaced file
// into path, so that servers trusted before keep being checked against the same
// keys. The old file is left alone. path must exist.
func importMisplacedKnownHosts(path string, logger *slog.Logger) error {
	old := misplacedKnownHosts(path)
	if old == "" {
		return nil
	}
	// It is an arbitrary path, so take nothing but known_hosts lines from it.
	info, err := os.Lstat(old)
	if err != nil || !info.Mode().IsRegular() || info.Size() > knownHostsImportLimit {
		return nil
	}
	oldData, err := os.ReadFile(old)
	if err != nil {
		if os.IsPermission(err) {
			return nil // ssh, running as the same user, could not read it either
		}
		return fmt.Errorf("read previous known_hosts %s: %w", old, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read known_hosts: %w", err)
	}
	current := string(data)
	if strings.Contains(current, knownHostsImportNote) {
		return nil
	}

	// Entries already in the managed file were put there on purpose; they win.
	present := map[string]bool{}
	for _, line := range strings.Split(current, "\n") {
		if hosts, ok := knownHostsEntry(line); ok {
			present[hosts] = true
		}
	}
	var entries []string
	for _, line := range strings.Split(string(oldData), "\n") {
		if hosts, ok := knownHostsEntry(line); ok && !present[hosts] {
			entries = append(entries, strings.TrimSpace(line))
		}
	}
	if len(entries) == 0 {
		return nil
	}

	addition := knownHostsImportNote + old + "\n" + strings.Join(entries, "\n") + "\n"
	if current != "" && !strings.HasSuffix(current, "\n") {
		addition = "\n" + addition
	}
	if err := appendFile(path, addition); err != nil {
		return fmt.Errorf("import previous known_hosts: %w", err)
	}
	logger.Info("known_hosts entries imported", "from", old, "to", path, "count", len(entries))
	return nil
}

// knownHostsEntry reports whether line is a known_hosts entry and returns its
// host field, together with the marker (@revoked, @cert-authority) if any.
func knownHostsEntry(line string) (string, bool) {
	fields := strings.Fields(line)
	hosts := ""
	if len(fields) > 0 && (fields[0] == "@revoked" || fields[0] == "@cert-authority") {
		hosts, fields = fields[0]+" ", fields[1:]
	}
	if len(fields) < 3 || strings.HasPrefix(fields[0], "#") {
		return "", false
	}
	for _, prefix := range []string{"ssh-", "ecdsa-", "sk-"} {
		if strings.HasPrefix(fields[1], prefix) {
			return hosts + fields[0], true
		}
	}
	return "", false
}

func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, text)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
