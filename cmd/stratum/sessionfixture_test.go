package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// openSession records a session and returns its id and its holder token.
func openSession(t *testing.T) (string, string) {
	t.Helper()
	out := captureStdout(t, func() {
		if err := runSession([]string{"open", "--host", "testbox", "--kind", "terminal", "--name", "demo"}); err != nil {
			t.Fatalf("session open: %v", err)
		}
	})
	fields := strings.Fields(out)
	if len(fields) != 2 {
		t.Fatalf("session open printed %q, want the id and the holder token on two lines", out)
	}
	return fields[0], fields[1]
}

// configDir is the config directory the fixture points the CLI at.
func configDir() string {
	return os.Getenv("STRATUM_CONFIG_DIR")
}

// sessionFixture writes a config directory with one machine that runs on
// the operator's own machine, so a session can be driven end to end
// without a vendor.
//
// The local origin is the kit's own: the command runs here, so the test
// needs no account, no network and no machine.
func sessionFixture(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("STRATUM_CONFIG_DIR", dir)
	t.Setenv("STRATUM_KIT_DIR", dir)
	t.Setenv("STRATUM_USER_HOME", t.TempDir())

	writeFile(t, filepath.Join(dir, "config.toml"), strings.Join([]string{
		"[kit]",
		"version = 1",
		"default_runtime = \"bare\"",
		"",
		"[origins.here]",
		"type = \"local\"",
		"",
		"[machines.testbox]",
		"origin = \"here\"",
		"",
		"[secrets]",
		"",
	}, "\n"))
	writeFile(t, filepath.Join(dir, "auth.json"), "{}")
	copyTree(t, filepath.Join("..", "..", "config", "schema"), filepath.Join(dir, "schema"))
	copyTree(t, filepath.Join("..", "..", "config", "origins", "local"), filepath.Join(dir, "origins", "local"))
}

// copyTree copies a directory tree, file modes included: an origin
// script that loses its executable bit cannot be run.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
	if err != nil {
		t.Fatalf("copy %s: %v", src, err)
	}
}
