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
