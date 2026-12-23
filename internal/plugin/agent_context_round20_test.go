package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Round 20 of the Kody review found that the round-19 receipt-key guard was
// lexical only: safe_rel rejects ".." and absolute keys, but a key can also
// escape through a SYMLINK that lives inside the agent's tree and points
// outside it. "escape/victim.txt", where "escape" is a link to the
// operator's home directory, resolves outside the tree while looking
// perfectly innocent, and the receipt supplies the digest that would defeat
// the ownership proof. Each test below plants exactly that shape and fails
// against the pre-fix implementation.

// plantDotfilesRecord writes one dotfiles record into the receipt for the
// fixture's agent, with the given provenance and digest.
func plantDotfilesRecord(t *testing.T, f *agentContextFixture, key, prov, digest string) {
	t.Helper()
	receiptPath := filepath.Join(f.state, "stratum", "agent-context", "receipt.json")
	var receipt map[string]any
	if err := json.Unmarshal([]byte(readFile(t, receiptPath)), &receipt); err != nil {
		t.Fatal(err)
	}
	entry, ok := receipt["pi"].(map[string]any)
	if !ok {
		t.Fatalf("the receipt has no pi entry: %v", receipt)
	}
	cat, ok := entry["dotfiles"].(map[string]any)
	if !ok {
		t.Fatalf("the receipt has no dotfiles entry: %v", entry)
	}
	cat[key] = map[string]any{"prov": prov, "sha": digest}
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, receiptPath, string(data)+"\n")
}

// linkOutsideTree points name inside dir at a directory outside the agent's
// tree, so a receipt key of name/leaf resolves outside the tree.
func linkOutsideTree(t *testing.T, dir, name, outside string) {
	t.Helper()
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, name)); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
}

// TestAgentContextUninstallRefusesSkillsKeyThroughSymlinkedParent is the
// skills half of the finding: the uninstall must not delete a file outside
// the agent's tree just because a receipt key reaches it through a link.
func TestAgentContextUninstallRefusesSkillsKeyThroughSymlinkedParent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	victim := filepath.Join(outside, "victim.txt")
	writeFixture(t, victim, "not ours\n")
	linkOutsideTree(t, f.skills, "escape", outside)
	plantReceiptKey(t, f, "skills", "escape/victim.txt", sha256Hex(t, victim))

	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := readFile(t, victim); got != "not ours\n" {
		t.Fatalf("a file outside the agent's tree was deleted or rewritten: %q", got)
	}
	// Nothing was touched, so the link is still there too.
	if _, err := os.Lstat(filepath.Join(f.skills, "escape")); err != nil {
		t.Fatalf("the symlink was removed: %v", err)
	}
}

// TestAgentContextUninstallRefusesDotfilesKeyThroughSymlinkedParent is the
// dotfiles half: the same guard applies to the dotfiles category, whose
// records carry a provenance and a digest.
func TestAgentContextUninstallRefusesDotfilesKeyThroughSymlinkedParent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	victim := filepath.Join(outside, "victim.txt")
	writeFixture(t, victim, "not ours\n")
	linkOutsideTree(t, f.dotfiles, "escape", outside)
	plantDotfilesRecord(t, f, "escape/victim.txt", "added", sha256Hex(t, victim))

	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := readFile(t, victim); got != "not ours\n" {
		t.Fatalf("a file outside the agent's tree was deleted or rewritten: %q", got)
	}
}

// TestAgentContextInstallRefusesRetiredSkillsKeyThroughSymlinkedParent
// covers the install-time retirement path for skills: a record the portable
// tree no longer ships is a candidate for removal, and a key that reaches
// outside the tree through a link must not be retired that way.
func TestAgentContextInstallRefusesRetiredSkillsKeyThroughSymlinkedParent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	victim := filepath.Join(outside, "victim.txt")
	writeFixture(t, victim, "not ours\n")
	linkOutsideTree(t, f.skills, "escape", outside)
	plantReceiptKey(t, f, "skills", "escape/victim.txt", sha256Hex(t, victim))

	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := readFile(t, victim); got != "not ours\n" {
		t.Fatalf("a file outside the agent's tree was deleted or rewritten: %q", got)
	}
}

// TestAgentContextInstallRefusesRetiredDotfilesKeyThroughSymlinkedParent is
// the dotfiles half of the install-time retirement path.
func TestAgentContextInstallRefusesRetiredDotfilesKeyThroughSymlinkedParent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	victim := filepath.Join(outside, "victim.txt")
	writeFixture(t, victim, "not ours\n")
	linkOutsideTree(t, f.dotfiles, "escape", outside)
	plantDotfilesRecord(t, f, "escape/victim.txt", "added", sha256Hex(t, victim))

	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := readFile(t, victim); got != "not ours\n" {
		t.Fatalf("a file outside the agent's tree was deleted or rewritten: %q", got)
	}
}

// TestAgentContextUninstallStillRemovesAFileBehindASymlinkedLeaf pins the
// other half of the rule. The guard judges the key's PARENT directory and
// the final component is deliberately exempt: a file we wrote can be
// replaced by the agent with a symlink into its own dotfiles repo, and the
// uninstall removes the target so our content is not orphaned there. That
// reviewed behaviour must survive the round-20 guard.
func TestAgentContextUninstallStillRemovesAFileBehindASymlinkedLeaf(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	repo := t.TempDir()
	repoFile := filepath.Join(repo, "extra.txt")
	installed := filepath.Join(f.dotfiles, "extra.txt")
	if _, err := os.Stat(installed); err != nil {
		t.Fatalf("the fixture has no extra.txt to replace: %v", err)
	}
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
		t.Fatal("the control-plane content survived in the agent's repo: the symlink target was not removed")
	}
}
