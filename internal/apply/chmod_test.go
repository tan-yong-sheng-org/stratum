package apply

import (
	"os"
	"strings"
	"testing"
)

// The origin's file API uploads content but not mode, so a pushed script
// lands non-executable. The kit invokes entry scripts through bash, but a
// script that execs a sibling directly needs that sibling executable.
func TestChmodExecutablesCommandMarksShellScripts(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) os.DirEntry {
		p := dir + "/" + name
		if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		e, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range e {
			if entry.Name() == name {
				return entry
			}
		}
		t.Fatalf("entry %q not found", name)
		return nil
	}

	entries := []os.DirEntry{write("install.sh"), write("update.sh")}
	cmd := chmodExecutablesCommand("/tmp/run/components/codex", entries)
	if !strings.Contains(cmd, "chmod +x") {
		t.Errorf("command is not a chmod: %q", cmd)
	}
	for _, want := range []string{"/tmp/run/components/codex/install.sh", "/tmp/run/components/codex/update.sh"} {
		if !strings.Contains(cmd, want) {
			t.Errorf("command does not chmod %q: %q", want, cmd)
		}
	}
}

func TestChmodExecutablesCommandSkipsNonScripts(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/config.toml", []byte("x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cmd := chmodExecutablesCommand("/tmp/run/components/pi", entries); cmd != "" {
		t.Errorf("command = %q, want empty for a component with no scripts", cmd)
	}
}
