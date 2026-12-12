package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 22 of the Kody review found a security defect in write_atomic: the
// temp file it wrote through had a PREDICTABLE name (dst + ".agent-context.tmp"),
// and open(tmp, "w") follows a symlink already sitting there. An agent that
// planted a link at that path made the write, the mode copy and the rename
// all act on the link's target, which can sit outside the agent's tree - the
// component promises never to touch a file outside it.

// TestAgentContextInstallIgnoresPlantedTempSymlink plants a symlink at the
// old predictable temp path pointing at a file outside the agent's tree and
// fails against the pre-fix implementation, which wrote through it.
func TestAgentContextInstallIgnoresPlantedTempSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	outside := filepath.Join(t.TempDir(), "victim.txt")
	if err := os.WriteFile(outside, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The planted link sits exactly where the old implementation wrote.
	planted := filepath.Join(f.dotfiles, "AGENTS.md.agent-context.tmp")
	if err := os.Symlink(outside, planted); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The file outside the agent's tree is untouched.
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original\n" {
		t.Fatalf("the file outside the agent's tree was overwritten: %q", got)
	}
	// The link was not renamed over AGENTS.md either: the merge still wrote
	// a real AGENTS.md holding our block.
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	info, err := os.Lstat(agentsMD)
	if err != nil {
		t.Fatalf("AGENTS.md is gone: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("AGENTS.md is not a regular file: %v", info.Mode())
	}
	body := readFile(t, agentsMD)
	if !strings.Contains(body, "<!-- stratum:agent-context -->") {
		t.Fatalf("the managed block is missing from AGENTS.md: %q", body)
	}
	// The planted link is still a link, not our file.
	linfo, err := os.Lstat(planted)
	if err != nil {
		t.Fatalf("the planted link was removed: %v", err)
	}
	if linfo.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the planted link was replaced by a regular file")
	}
}

// TestAgentContextUninstallIgnoresPlantedTempSymlink covers the uninstall
// path: strip_block rewrites a file that held foreign content around our
// block, and it goes through the same write_atomic.
func TestAgentContextUninstallIgnoresPlantedTempSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	outside := filepath.Join(t.TempDir(), "victim.txt")
	if err := os.WriteFile(outside, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(f.dotfiles, "AGENTS.md.agent-context.tmp")
	if err := os.Symlink(outside, planted); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v\nstderr=%s", err, stderr)
	}
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original\n" {
		t.Fatalf("the file outside the agent's tree was overwritten: %q", got)
	}
}
