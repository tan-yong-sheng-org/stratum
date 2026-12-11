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
