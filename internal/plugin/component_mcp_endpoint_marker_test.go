package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The marker is written through a temp file. The old code used a fixed
// "<marker>.tmp" name, so a symlink planted at that path would make the
// write - and the rename - act on the link's target outside the state
// directory. The marker now goes through mkstemp, whose name cannot be
// guessed; this pins that a symlink at the old predictable path is left
// alone.
func TestMCPMarkerWriteIgnoresPlantedTmpSymlink(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	markerDir := filepath.Join(f.dir, "state", "stratum", "t3-mcp-endpoint")
	if err := os.MkdirAll(markerDir, 0o755); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(f.dir, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(markerDir, "entries.tsv.tmp")); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "install", map[string]string{"ENDPOINT": "https://env.example.ts.net"}); err != nil {
		t.Fatalf("install failed: %v", err)
	}
	body, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "keep me\n" {
		t.Fatalf("the planted symlink was followed; victim now holds %q", body)
	}
	if _, err := os.Stat(filepath.Join(markerDir, "entries.tsv")); err != nil {
		t.Fatalf("the marker was not written: %v", err)
	}
}
