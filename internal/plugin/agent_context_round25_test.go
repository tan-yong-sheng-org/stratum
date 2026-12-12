package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 25 of the Kody review found that the directory creation for a merged
// AGENTS.md ran outside the guarded block, so a destination whose parent
// cannot be created raised straight out of merge_agents_md and aborted the
// whole apply, leaving every later agent unconverged. The creation is now
// reported as "ioerror": warn, record kept, apply continues.

// plantUncreatableAgentsMd turns the agent's AGENTS.md into a link into a
// path whose parent component is an occupied regular file, so the target
// stays inside the agent's tree (the containment check passes) but its
// directory cannot be created.
//
// The setup lives here so the two tests that need it cannot drift apart
// when one of them is edited.
func plantUncreatableAgentsMd(t *testing.T, f *agentContextFixture) string {
	t.Helper()
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	// The first install must have left a regular file here: the fixture
	// asserts that, so a portable tree that stops shipping AGENTS.md fails
	// at the setup rather than at the behaviour the test names.
	info, err := os.Lstat(agentsMD)
	if err != nil {
		t.Fatalf("the install left no AGENTS.md: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("the install left a non-regular AGENTS.md: %v", info.Mode())
	}
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	// "sub" is a regular file, so "sub/AGENTS.md" has no creatable parent.
	if err := os.WriteFile(filepath.Join(f.dotfiles, "sub"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("sub", "AGENTS.md"), agentsMD); err != nil {
		t.Fatal(err)
	}
	return agentsMD
}

// TestAgentContextMergeReportsUncreatableAgentsMdDirectory covers it: the
// agent's AGENTS.md is a link into a path whose parent component is an
// occupied regular file, so the target stays inside the agent's tree (the
// containment check passes) but its directory cannot be created.
func TestAgentContextMergeReportsUncreatableAgentsMdDirectory(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	agentsMD := plantUncreatableAgentsMd(t, f)
	stdout, stderr, err := f.run(t, "install.sh", paths)
	if err != nil {
		t.Fatalf("second install aborted on an uncreatable AGENTS.md directory: %v\nstdout=%s\nstderr=%s", err, stdout, stderr)
	}
	// The message may go to either stream: what matters is that it was
	// reported, not which one carries it.
	if !strings.Contains(stdout+stderr, "cannot create the directory for the merged AGENTS.md") {
		t.Fatalf("the uncreatable directory was not reported: stdout=%s stderr=%s", stdout, stderr)
	}
	// Nothing was written through the link, and the operator's file is intact.
	if got := readFile(t, filepath.Join(f.dotfiles, "sub")); got != "mine\n" {
		t.Fatalf("the occupied parent file was modified: %q", got)
	}
	info, err := os.Lstat(agentsMD)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("AGENTS.md is no longer the operator's link: %v", err)
	}
	// The record is kept: the path may still hold our block.
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt dropped the record of a block that may still be there: %s", receipt)
	}
}
