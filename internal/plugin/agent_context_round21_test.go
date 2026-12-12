package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 21 of the Kody review found two defects in the agent-context
// component. Each test below fails against the pre-fix implementation and
// passes after the fix.

// TestAgentContextInstallSurvivesDirectoryNamedAgentsMd covers the merge
// path: a directory named AGENTS.md raised IsADirectoryError inside
// merge_agents_md and aborted the whole apply, so every agent after the
// one with the directory stayed unconverged while the run reported
// success.
func TestAgentContextInstallSurvivesDirectoryNamedAgentsMd(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	// AGENTS.md is a directory: it is not a file we ever wrote, so it must
	// be left alone rather than opened.
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(agentsMD, 0o755); err != nil {
		t.Fatal(err)
	}
	out, stderr, err := f.run(t, "install.sh", paths)
	if err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The directory survives: it was never ours.
	info, err := os.Lstat(agentsMD)
	if err != nil {
		t.Fatalf("the directory was removed: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("AGENTS.md is no longer the directory it was")
	}
	// The apply did not abort: the rest of the tree still converged.
	if got := readFile(t, filepath.Join(f.dotfiles, "extra.txt")); got != "extra\n" {
		t.Fatalf("the rest of the dotfiles tree did not converge: %q", got)
	}
	if got := readFile(t, filepath.Join(f.skills, "research", "SKILL.md")); got != "# research\n" {
		t.Fatalf("the skills tree did not converge: %q", got)
	}
	if !strings.Contains(out, "not a regular file") {
		t.Fatalf("the refusal was not reported: %s", out)
	}
	// Nothing is claimed for a path that is not a file.
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt claims a directory as a file it wrote: %s", receipt)
	}
}

// TestAgentContextInstallConvergesThroughInTreeDanglingSymlink covers the
// copy path: a destination that is a dangling symlink whose target lies
// inside the agent's own tree was skipped on every apply, so the file never
// converged while "stratum apply" reported success.
func TestAgentContextInstallConvergesThroughInTreeDanglingSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	// The destination is a dangling link to a file inside the tree: the
	// target does not exist yet, and creating it is what every other
	// destination does.
	link := filepath.Join(f.dotfiles, "extra.txt")
	target := filepath.Join(f.dotfiles, "sub", "extra.txt")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The target holds our content: the copy followed the in-tree link.
	if got := readFile(t, target); got != "extra\n" {
		t.Fatalf("the file did not converge through the in-tree link: %q", got)
	}
	// The link is still a link: writing through it must not replace it.
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced by a regular file")
	}
}

// TestAgentContextInstallStillRefusesDanglingSymlinkOutsideTree pins the
// other half of the copy rule: a dangling link whose target lies OUTSIDE
// the agent's tree is still refused, because the copy would create the
// file outside the tree.
func TestAgentContextInstallStillRefusesDanglingSymlinkOutsideTree(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	link := filepath.Join(f.dotfiles, "extra.txt")
	outside := filepath.Join(t.TempDir(), "landed.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatal("the component wrote through a dangling symlink and created a file outside the agent's tree")
	}
}
