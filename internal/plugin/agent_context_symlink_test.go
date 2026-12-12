// agent-context symlink tests.
//
// A dotfiles tree is normally a repo the operator symlinks into, and the
// agent's own directories may be symlinks too. These cover both: the
// component must follow a link to the file it manages, and it must judge
// the isolation of a directory by where that directory resolves to.

package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentContextInstallSkipsSymlinkedDirInsideIsolatedHome(t *testing.T) {
	f := newAgentContextFixture(t)
	// The skills dir is a symlink that points INSIDE the isolated home. The
	// path itself does not look isolated, but where it resolves to does, so
	// nothing may be written there: the agent never reads it.
	inside := filepath.Join(f.home, "client", "skills")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	// The fixture already made f.skills a real directory: replace it with
	// the symlink, or the link cannot be created.
	if err := os.RemoveAll(f.skills); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(inside, f.skills); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	_, stderr, err := f.run(t, "install.sh", f.pathsJSONWithHome(t, true, filepath.Join(f.home, "client")))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Stat(filepath.Join(inside, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("a skills dir whose symlink resolves inside the isolated home must not receive skills")
	}
}

func TestAgentContextInstallDoesNotWriteThroughDestinationSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	// The agent's skills tree already holds a symlink where the component
	// wants to write. Following it would overwrite the operator's own file,
	// which is not ours to touch.
	target := filepath.Join(t.TempDir(), "research", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, target, "the operator's own skill\n")
	linkDir := filepath.Join(f.skills, "research")
	if err := os.MkdirAll(filepath.Dir(linkDir), 0o755); err != nil {
		t.Fatal(err)
	}
	// f.skills/research is a real directory from the fixture install path;
	// clear it so the symlink can take its place.
	if err := os.RemoveAll(linkDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(linkDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(target), linkDir); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	stdout, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	_ = stdout
	got := readFile(t, target)
	if got != "the operator's own skill\n" {
		t.Fatalf("the component wrote through the symlink and overwrote the operator's file: %q", got)
	}
}

func TestAgentContextUninstallRemovesDotfileSymlinkTarget(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// Replace a control-plane dotfile with a symlink into the operator's
	// dotfiles repo, carrying the same content. Uninstall must remove the
	// file that actually holds our content - the target - not just the
	// link, or the content is orphaned in the repo.
	repo := t.TempDir()
	repoFile := filepath.Join(repo, "extra.txt")
	installed := filepath.Join(f.dotfiles, "extra.txt")
	content := readFile(t, installed)
	writeFixture(t, repoFile, content)
	if err := os.Remove(installed); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repoFile, installed); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Lstat(repoFile); !os.IsNotExist(err) {
		t.Fatal("the control-plane content survived in the operator's repo: the symlink target was not removed")
	}
}

func TestAgentContextUninstallRemovesSkillSymlinkTarget(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// A control-plane skill the agent replaced with a symlink into its own
	// dotfiles repo. Uninstall must remove the file that holds our content
	// - the target - not just the link, or the content is orphaned with its
	// record dropped.
	repo := t.TempDir()
	repoFile := filepath.Join(repo, "SKILL.md")
	installed := filepath.Join(f.skills, "research", "SKILL.md")
	writeFixture(t, repoFile, readFile(t, installed))
	if err := os.Remove(installed); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repoFile, installed); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Lstat(repoFile); !os.IsNotExist(err) {
		t.Fatal("the control-plane skill content survived in the agent's repo: the symlink target was not removed")
	}
}

func TestAgentContextInstallDoesNotWriteThroughDotfileSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	// The agent's dotfiles tree holds a symlink where the component wants
	// to write. The target is the operator's own file: it must not be
	// overwritten with control-plane content.
	target := filepath.Join(t.TempDir(), "extra.txt")
	writeFixture(t, target, "the operator's own file\n")
	link := filepath.Join(f.dotfiles, "extra.txt")
	if _, err := os.Lstat(link); err == nil {
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if got := readFile(t, target); got != "the operator's own file\n" {
		t.Fatalf("the component wrote through the symlink and overwrote the operator's file: %q", got)
	}
}

func TestAgentContextInstallDoesNotWriteThroughDanglingSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	// A dangling symlink at the target: copy2 would create the file at
	// whatever the link points at, outside the agent's dotfiles tree.
	link := filepath.Join(f.dotfiles, "extra.txt")
	if _, err := os.Lstat(link); err == nil {
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "landed.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatal("the component wrote through a dangling symlink and created a file outside the agent's tree")
	}
}

func TestAgentContextInstallRetiresDotfileRemovedUpstream(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	installed := filepath.Join(f.dotfiles, "extra.txt")
	if _, err := os.Stat(installed); err != nil {
		t.Fatalf("the dotfile was not installed: %v", err)
	}
	// The dotfile is retired from the portable tree upstream. Its copy in
	// the agent's tree must go too, and its ownership record with it.
	if err := os.Remove(filepath.Join(f.comp, "portable", "dotfiles", "extra.txt")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Fatal("the retired dotfile is still in the agent's tree")
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "extra.txt") {
		t.Fatalf("the receipt still holds the record of the retired dotfile: %s", receipt)
	}
}

func TestAgentContextUninstallLeavesNoDanglingSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// A control-plane skill the agent replaced with a symlink into its own
	// repo. Uninstall removes the target - that is where our content is -
	// and the link with it: a dangling link left behind would be judged as
	// resolving outside the target by the next install, so the skill could
	// never be converged again.
	repo := t.TempDir()
	repoFile := filepath.Join(repo, "SKILL.md")
	installed := filepath.Join(f.skills, "research", "SKILL.md")
	writeFixture(t, repoFile, readFile(t, installed))
	if err := os.Remove(installed); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repoFile, installed); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Lstat(installed); !os.IsNotExist(err) {
		t.Fatal("a dangling symlink was left behind in the agent's tree")
	}
	// The next install must converge the skill again, not skip it.
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Stat(installed); err != nil {
		t.Fatalf("the skill was not re-converged after the uninstall: %v", err)
	}
}

func TestAgentContextInstallDoesNotRetireSkippedSkill(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The agent's skills tree holds a symlink where the component wants to
	// write, so the copy refuses to write through it. The refusal must not
	// be mistaken for an upstream retirement: the file is still ours and
	// still on disk, and retiring it would delete through the very link
	// the copy refused to follow.
	repo := t.TempDir()
	repoFile := filepath.Join(repo, "SKILL.md")
	installed := filepath.Join(f.skills, "research", "SKILL.md")
	writeFixture(t, repoFile, readFile(t, installed))
	if err := os.Remove(installed); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repoFile, installed); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	// A second install sees the destination resolving outside the target
	// and skips it. The file must survive.
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Lstat(repoFile); err != nil {
		t.Fatalf("the file the copy refused to write through was deleted anyway: %v", err)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "research/SKILL.md") {
		t.Fatalf("the receipt lost the record of the skipped skill: %s", receipt)
	}
}

func TestAgentContextInstallStripsRetiredManagedBlock(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if !strings.Contains(readFile(t, agentsMD), "stratum:agent-context") {
		t.Fatal("the managed block was not installed")
	}
	// The managed block is retired upstream: the portable AGENTS.md is gone.
	// The block must be stripped from the agent's copy - the agent must not
	// keep instructions the control plane no longer ships - and its record
	// goes with it.
	if err := os.Remove(filepath.Join(f.comp, "portable", "dotfiles", "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := readFile(t, agentsMD); strings.Contains(got, "stratum:agent-context") {
		t.Fatalf("the retired managed block is still in the agent's AGENTS.md: %q", got)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "managed-block") {
		t.Fatalf("the receipt still holds the record of the retired managed block: %s", receipt)
	}
	// A marker-less AGENTS.md is not a block the control plane owns. When the
	// block has already been stripped - by hand, or by an earlier run - the
	// record must still retire, or the agent's receipt would stay alive for
	// ever on a file the component no longer touches.
	writeFixture(t, agentsMD, "# the operator's own rules\n")
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("third install: %v", err)
	}
	receipt = readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "managed-block") {
		t.Fatalf("the receipt still holds the record of a block that is not in the file: %s", receipt)
	}
}

func TestAgentContextInstallRetiresBlockRecordWhenMarkersAreGone(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	// The block is retired upstream while the agent's copy has already lost
	// its markers - stripped by hand, or by an earlier run. There is nothing
	// left to strip, but the record must still go, or the receipt would keep
	// an agent alive for ever on a file the component no longer touches.
	if err := os.Remove(filepath.Join(f.comp, "portable", "dotfiles", "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, agentsMD, "# the operator's own rules\n")
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "managed-block") {
		t.Fatalf("the receipt still holds the record of a block that is not in the file: %s", receipt)
	}
}

func TestAgentContextInstallDoesNotWriteAgentsMDThroughSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// A dotfiles tree is normally a repo the operator symlinks into, and a
	// single file inside it can be a link too. Writing the managed block
	// through such a link would put our markers in a file outside the
	// agent's own tree - and the uninstall would then strip them from the
	// operator's file.
	outside := filepath.Join(t.TempDir(), "AGENTS.md")
	writeFixture(t, outside, "# the operator's own rules\n")
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, agentsMD); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	out, stderr, err := f.run(t, "install.sh", paths)
	if err != nil {
		t.Fatalf("second install: %v\nstderr=%s", err, stderr)
	}
	if got := readFile(t, outside); strings.Contains(got, "stratum:agent-context") {
		t.Fatalf("the managed block was written through the symlink: %q", got)
	}
	if !strings.Contains(out, "AGENTS.md resolves outside the target") {
		t.Fatalf("the refusal was not reported: %s", out)
	}
}

func TestAgentContextInstallDoesNotCreateAgentsMDThroughDanglingSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	// A dangling link is reported as absent by os.path.exists, so without
	// the guard the block would be written at whatever path the link names.
	outside := filepath.Join(t.TempDir(), "nested", "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, agentsMD); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatal("the managed block was created through a dangling symlink")
	}
}

func TestAgentContextUninstallKeepsRecordedBlockBehindOutsideSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The dotfiles tree is normally a repo the operator symlinks into, and a
	// single file inside it can be a link too. Here the block was installed
	// while AGENTS.md was a regular file, and the operator then replaced it
	// with a link to a file OUTSIDE the agent's tree that holds only our
	// block. The uninstall must not follow that link: rewriting the target
	// would edit a file the agent does not own, and a target holding only
	// the block would be deleted outright. The block stays where it is, the
	// record is kept, and the next install keeps declining to write through
	// the link rather than claiming it.
	outside := filepath.Join(t.TempDir(), "AGENTS.md")
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	installed := readFile(t, agentsMD)
	begin := strings.Index(installed, "<!-- stratum:agent-context -->")
	endMark := "<!-- stratum:agent-context:end -->"
	end := strings.Index(installed, endMark)
	if begin < 0 || end < 0 {
		t.Fatal("the installed AGENTS.md carries no managed block")
	}
	blockOnly := installed[begin:end+len(endMark)] + "\n"
	writeFixture(t, outside, blockOnly)
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, agentsMD); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := readFile(t, outside); got != blockOnly {
		t.Fatalf("the operator's file was rewritten through the symlink:\nbefore=%q\nafter=%q", blockOnly, got)
	}
	info, err := os.Lstat(agentsMD)
	if err != nil {
		t.Fatalf("the symlink was removed: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced by a regular file")
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt lost the record of a block that is still on disk: %s", receipt)
	}
	// A later install must keep declining the link, not delete the file.
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := readFile(t, outside); got != blockOnly {
		t.Fatalf("the operator's file changed on the second install:\nbefore=%q\nafter=%q", blockOnly, got)
	}
}

func TestAgentContextUninstallSurvivesDirectoryNamedAgentsMd(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// AGENTS.md became a directory. strip_block must not raise on it: an
	// exception there aborts the whole uninstall, so the agent's skills and
	// the other agents' files would be left behind. A directory is not a
	// file that can hold the block, so the record goes, exactly as it does
	// for a path that is missing altogether.
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(agentsMD, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	info, err := os.Lstat(agentsMD)
	if err != nil {
		t.Fatalf("the directory was removed: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("AGENTS.md is no longer the directory it was")
	}
	// The skills the uninstall owns are still removed: one bad path must not
	// stop the rest of the agent's cleanup.
	if _, err := os.Lstat(filepath.Join(f.skills, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("the uninstall stopped at AGENTS.md and left the skills behind")
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt claims a directory as a file it wrote: %s", receipt)
	}
}

func TestAgentContextInstallDoesNotStripRetiredBlockThroughOutsideSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if !strings.Contains(readFile(t, agentsMD), "stratum:agent-context") {
		t.Fatal("the managed block was not installed")
	}
	// The block was installed while AGENTS.md was a regular file, and the
	// operator then replaced it with a link to a file outside the agent's
	// tree. The block is retired upstream, so the retirement path would
	// strip it - but following the link would rewrite, or delete, a file the
	// agent does not own. The record is kept instead, so a later run can
	// still see the block is there.
	outside := filepath.Join(t.TempDir(), "AGENTS.md")
	writeFixture(t, outside, readFile(t, agentsMD))
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, agentsMD); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if err := os.Remove(filepath.Join(f.comp, "portable", "dotfiles", "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := readFile(t, outside); !strings.Contains(got, "stratum:agent-context") {
		t.Fatalf("the operator's file lost the block it still holds: %q", got)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "managed-block") {
		t.Fatalf("the receipt dropped a record whose block is still on disk: %s", receipt)
	}
}

func TestAgentContextFollowsWholeDotfilesDirSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	// The operator's normal layout: the dotfiles directory itself is a
	// symlink into their repo, so AGENTS.md is a regular file inside it.
	// Containment is judged against the RESOLVED dotfiles root, so this
	// file is inside the tree and the block is written and stripped
	// normally - the link is the directory's, not the file's.
	repo := filepath.Join(f.home, "repo")
	writeFixture(t, filepath.Join(repo, "AGENTS.md"), "# My agents\nDo my own thing.\n")
	writeFixture(t, filepath.Join(repo, "notes.txt"), "mine\n")
	if err := os.RemoveAll(f.dotfiles); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repo, f.dotfiles); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	agentsMD := filepath.Join(repo, "AGENTS.md")
	if !strings.Contains(readFile(t, agentsMD), "stratum:agent-context") {
		t.Fatal("the managed block was not merged into the operator's AGENTS.md")
	}
	if !strings.Contains(readFile(t, agentsMD), "Do my own thing.") {
		t.Fatal("the operator's own text was not preserved")
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	got := readFile(t, agentsMD)
	if strings.Contains(got, "stratum:agent-context") {
		t.Fatalf("the managed block survived the uninstall: %q", got)
	}
	if !strings.Contains(got, "Do my own thing.") {
		t.Fatalf("the operator's own text was removed: %q", got)
	}
	// The directory link itself is the operator's and must survive.
	info, err := os.Lstat(f.dotfiles)
	if err != nil {
		t.Fatalf("the dotfiles symlink was removed: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the dotfiles symlink was replaced by a directory")
	}
}
