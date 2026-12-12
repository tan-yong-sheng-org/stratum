package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 24 of the Kody review raised, against the round-21 code, that a
// retired managed-block record is kept when AGENTS.md is not a regular
// file, so the receipt depends on whether apply or uninstall ran last.
// The current code splits "notafile" out of "skipped", so the record is
// retired on the install path and on the retirement path alike. These
// tests pin that convergence from both directions.

// TestAgentContextRetiresBlockRecordWhenAgentsMdBecomesDirectory covers the
// retirement path: the portable tree stops shipping AGENTS.md, so the
// managed block is retired upstream, and the agent has meanwhile replaced
// AGENTS.md with a directory. A directory cannot hold the block, so the
// record must go - not stay, and not depend on which verb ran last.
func TestAgentContextRetiresBlockRecordWhenAgentsMdBecomesDirectory(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The agent replaces AGENTS.md with a directory.
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(agentsMD, 0o755); err != nil {
		t.Fatal(err)
	}
	// The control plane stops shipping AGENTS.md: the block is retired
	// upstream, so this apply walks the retirement path.
	portable := filepath.Join(f.comp, "portable", "dotfiles", "AGENTS.md")
	if err := os.Remove(portable); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v\nstderr=%s", err, stderr)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt kept a record for a directory that cannot hold the block: %s", receipt)
	}
}

// TestAgentContextReceiptConvergesForDirectoryAgentsMd covers the same
// convergence from the uninstall side: the uninstall must drop the record
// too, so the receipt does not depend on which verb ran last.
func TestAgentContextReceiptConvergesForDirectoryAgentsMd(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(agentsMD, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v\nstderr=%s", err, stderr)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the uninstall kept a record for a directory that cannot hold the block: %s", receipt)
	}
}

// TestAgentContextKeepsBlockRecordBehindOutsideTreeLink is the other half:
// a regular file behind a link that leaves the agent's tree MAY still hold
// the block, so its record must stay. This is the case the split must not
// swallow.
func TestAgentContextKeepsBlockRecordBehindOutsideTreeLink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	// Install normally first, so a managed-block record exists.
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	outside := filepath.Join(t.TempDir(), "outside-AGENTS.md")
	blockOnly := "<!-- stratum:agent-context -->\n# Shared\n<!-- stratum:agent-context:end -->\n"
	if err := os.WriteFile(outside, []byte(blockOnly), 0o644); err != nil {
		t.Fatal(err)
	}
	// The agent then replaces AGENTS.md with a link that leaves the tree.
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, agentsMD); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	// The control plane stops shipping AGENTS.md, so the retirement path
	// runs and meets a regular file behind an outside-tree link.
	portable := filepath.Join(f.comp, "portable", "dotfiles", "AGENTS.md")
	if err := os.Remove(portable); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The file outside the tree is untouched.
	if got := readFile(t, outside); got != blockOnly {
		t.Fatalf("the operator's file changed:\nbefore=%q\nafter=%q", blockOnly, got)
	}
	// The record stays: the block may still be there.
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt dropped the record of a block that may still be there: %s", receipt)
	}
}
