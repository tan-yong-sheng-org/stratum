package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 22 of the Kody review asked whether merge_agents_md's two guards
// are order-dependent. They were: the containment check ran first, so a
// path that is BOTH outside the agent's tree and not a regular file was
// reported "skipped" and kept its receipt record, even though a directory
// cannot hold the managed block. The notafile check now runs first, so the
// record is dropped for that path too. This test pins that order.

// TestAgentContextInstallDropsRecordForOutsideDirectoryNamedAgentsMd plants
// AGENTS.md as a symlink to a directory outside the agent's tree and fails
// against the pre-fix implementation, which kept the record.
func TestAgentContextInstallDropsRecordForOutsideDirectoryNamedAgentsMd(t *testing.T) {
	f := newAgentContextFixture(t)
	// First install writes the block and records it.
	if _, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("first install: %v\nstderr=%s", err, stderr)
	}
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	// The link leaves the tree and points at a directory, so the path is
	// both outside the tree and not a regular file.
	outside := filepath.Join(t.TempDir(), "outside-dir")
	linkOutsideTree(t, f.dotfiles, "AGENTS.md", outside)
	out, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	if err != nil {
		t.Fatalf("second install: %v\nstderr=%s", err, stderr)
	}
	// The directory is never written through.
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatalf("the outside directory is gone: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("the outside directory was written to: %v", entries)
	}
	// The refusal is reported as a non-regular file, not as outside-tree.
	if !strings.Contains(out, "not a regular file") {
		t.Fatalf("the refusal was not reported as notafile: %s", out)
	}
	// Nothing is claimed for a path that cannot hold the block.
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt still claims a directory as a file it wrote: %s", receipt)
	}
}
