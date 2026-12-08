package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The origin's file API uploads content but not mode, so a pushed script
// lands non-executable. The kit invokes entry scripts through bash, but a
// script that execs a sibling directly needs that sibling executable.
func TestChmodExecutablesCommandMarksShellScripts(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) string {
		p := dir + "/" + name
		if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	files := []string{write("install.sh"), write("update.sh")}
	cmd := chmodExecutablesCommand("/tmp/run/components/codex", files, dir)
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
	p := dir + "/config.toml"
	if err := os.WriteFile(p, []byte("x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cmd := chmodExecutablesCommand("/tmp/run/components/pi", []string{p}, dir); cmd != "" {
		t.Errorf("command = %q, want empty for a component with no scripts", cmd)
	}
}

// A script in a subdirectory is pushed too, and it lands in that
// subdirectory on the host. Its executable bit has to be restored there as
// well, or a script that execs it fails on the host.
func TestChmodExecutablesCommandMarksScriptsInSubdirectories(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "scripts", "setup.sh")
	if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := chmodExecutablesCommand("/tmp/run/components/kit", []string{p}, dir)
	want := "/tmp/run/components/kit/scripts/setup.sh"
	if !strings.Contains(cmd, want) {
		t.Errorf("command does not chmod %q: %q", want, cmd)
	}
}

// The push must carry every file, including the ones in subdirectories. A
// manifest may name a script in a subdirectory, and that script runs from
// the component directory on the host.
func TestCollectFilesIncludesSubdirectoryFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	top := filepath.Join(dir, "install.sh")
	sub := filepath.Join(dir, "scripts", "setup.sh")
	for _, p := range []string{top, sub} {
		if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := collectFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{top: true, sub: true}
	if len(files) != len(want) {
		t.Fatalf("collectFiles returned %d files, want %d: %v", len(files), len(want), files)
	}
	for _, f := range files {
		if !want[f] {
			t.Errorf("unexpected file %q", f)
		}
	}
}
