package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 23 of the Kody review found that save_receipt still wrote through
// a PREDICTABLE temp path ("receipt.json.tmp") with open(), which follows
// a symlink sitting there. The state directory sits in the user's own home
// and the agent runs as that same user, so a planted link at that path
// would make the receipt write land on a file outside it - the operator's
// .bashrc, say - and then os.replace would rename the link over the
// receipt. Each test below plants that link and fails against the pre-fix
// implementation.

// TestAgentContextInstallIgnoresPlantedReceiptTempSymlink plants
// receipt.json.tmp as a link to a file outside the state directory and
// fails against the pre-fix implementation, which wrote through it.
func TestAgentContextInstallIgnoresPlantedReceiptTempSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	outside := filepath.Join(t.TempDir(), "victim.txt")
	if err := os.WriteFile(outside, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := filepath.Join(f.state, "stratum", "agent-context")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(stateDir, "receipt.json.tmp")
	if err := os.Symlink(outside, planted); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The file outside the state directory is untouched.
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original\n" {
		t.Fatalf("the file outside the state directory was overwritten: %q", got)
	}
	// The receipt itself is a real file, not the planted link.
	receiptPath := filepath.Join(stateDir, "receipt.json")
	info, err := os.Lstat(receiptPath)
	if err != nil {
		t.Fatalf("the receipt is missing: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("the receipt is not a regular file: %v", info.Mode())
	}
	// The receipt still holds the records of the run.
	body := readFile(t, receiptPath)
	if !strings.Contains(body, "research/SKILL.md") {
		t.Fatalf("the receipt lost the records of the run: %s", body)
	}
	// The planted link is still a link.
	linfo, err := os.Lstat(planted)
	if err != nil {
		t.Fatalf("the planted link was removed: %v", err)
	}
	if linfo.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the planted link was replaced by a regular file")
	}
}

// TestAgentContextUninstallIgnoresPlantedReceiptTempSymlink covers the
// uninstall path, which writes the receipt too.
func TestAgentContextUninstallIgnoresPlantedReceiptTempSymlink(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, stderr, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	outside := filepath.Join(t.TempDir(), "victim.txt")
	if err := os.WriteFile(outside, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := filepath.Join(f.state, "stratum", "agent-context")
	planted := filepath.Join(stateDir, "receipt.json.tmp")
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
		t.Fatalf("the file outside the state directory was overwritten: %q", got)
	}
}

// TestAgentContextMergeFailureIsReportedNotTraced covers the residual
// finding: an OSError at the read or the write escaped as a traceback. A
// path the component cannot handle should be reported with a message the
// operator can act on, and the apply should carry on rather than abort
// and leave every later agent unconverged.
func TestAgentContextMergeFailureIsReportedNotTraced(t *testing.T) {
	f := newAgentContextFixture(t)
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	// A directory where the file is expected: the read fails with
	// IsADirectoryError, which is an OSError.
	if err := os.Mkdir(agentsMD, 0o755); err != nil {
		t.Fatal(err)
	}
	// The merge path reaches the read only for a path that is a regular
	// file, so the failing read is driven through a FIFO-like path is not
	// possible here. Instead the write is made to fail: the parent
	// directory is read-only, so the temp file cannot be created.
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(agentsMD)
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Skipf("cannot make the directory read-only: %v", err)
	}
	defer func() {
		_ = os.Chmod(parent, 0o755)
	}()
	out, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	// The apply does not abort with a traceback.
	if strings.Contains(stderr, "Traceback") {
		t.Fatalf("the failure escaped as a traceback:\n%s", stderr)
	}
	// The rest of the tree still converged: one unwritable path must not
	// leave every later agent unconverged.
	if got := readFile(t, filepath.Join(f.skills, "research", "SKILL.md")); got != "# research\n" {
		t.Fatalf("the skills tree did not converge: %q", got)
	}
	if err != nil {
		t.Fatalf("the install aborted: %v\nstdout=%s\nstderr=%s", err, out, stderr)
	}
}
