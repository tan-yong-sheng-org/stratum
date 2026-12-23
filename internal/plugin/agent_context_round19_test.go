package plugin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Round 19 of the Kody review found three defects in the agent-context
// component. Each test below fails against the pre-fix implementation and
// passes after the fix.

// TestAgentContextInstallKeepsRecordOfRetiredSkillEditedByAgent covers the
// retirement path for skills: a skill retired upstream and then edited by
// the agent must keep its ownership record. Dropping the record would
// orphan the file - no later uninstall could hash-match it - and the agent
// would keep loading a stale retired skill.
func TestAgentContextInstallKeepsRecordOfRetiredSkillEditedByAgent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The portable tree loses a skill, and the agent then edits its copy.
	retired := filepath.Join(f.comp, "portable", "skills", "research", "SKILL.md")
	if err := os.Remove(retired); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(f.skills, "research", "SKILL.md")
	writeFixture(t, edited, "# research, edited by the agent\n")
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	// The agent's edit is not ours to remove.
	if got := readFile(t, edited); got != "# research, edited by the agent\n" {
		t.Fatalf("the agent's edited skill was removed: %q", got)
	}
	// The record must survive: it is the only proof of what we wrote.
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "research/SKILL.md") {
		t.Fatalf("the edited retired skill lost its ownership record: %s", receipt)
	}
}

// TestAgentContextUninstallKeepsRecordOfRetiredSkillEditedByAgent is the
// other half of the same defect: the uninstall must still be able to
// hash-match the file, so its record must survive the retirement too.
func TestAgentContextUninstallKeepsRecordOfRetiredSkillEditedByAgent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	retired := filepath.Join(f.comp, "portable", "skills", "research", "SKILL.md")
	if err := os.Remove(retired); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(f.skills, "research", "SKILL.md")
	writeFixture(t, edited, "# research, edited by the agent\n")
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := readFile(t, edited); got != "# research, edited by the agent\n" {
		t.Fatalf("the agent's edited skill was removed by the uninstall: %q", got)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "research/SKILL.md") {
		t.Fatalf("the edited retired skill lost its ownership record: %s", receipt)
	}
}

// TestAgentContextInstallCreatesDanglingAgentsMDSymlinkInsideTree covers a
// dotfiles-managed AGENTS.md that links to a file the control plane has not
// shipped yet. The link's target is inside the agent's own tree, so the
// block must be written there - refusing it would leave the agent without
// the managed block on every apply.
func TestAgentContextInstallCreatesDanglingAgentsMDSymlinkInsideTree(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	agentsMD := filepath.Join(f.dotfiles, "AGENTS.md")
	if err := os.Remove(agentsMD); err != nil {
		t.Fatal(err)
	}
	// The target lies inside the dotfiles tree and does not exist yet.
	target := filepath.Join(f.dotfiles, "shared", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, agentsMD); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	out, stderr, err := f.run(t, "install.sh", paths)
	if err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	if strings.Contains(out, "resolves outside the target") {
		t.Fatalf("the link inside the tree was wrongly reported as outside it: %s", out)
	}
	got := readFile(t, target)
	if !strings.Contains(got, "stratum:agent-context") {
		t.Fatalf("the managed block was not written to the link's target inside the tree: %q", got)
	}
	// The link itself must still be a link: writing through it must not
	// replace it with a regular file.
	info, err := os.Lstat(agentsMD)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced by a regular file")
	}
}

// TestAgentContextUninstallRefusesReceiptKeyOutsideTree covers the receipt
// path traversal. The receipt is plain JSON in the user's own state
// directory, so a planted key must never be joined onto a destination:
// os.path.join drops the destination for an absolute key, and ".." escapes
// for a relative one. The planted key also carries the hash of the file it
// wants deleted, which would defeat the ownership proof.
func TestAgentContextUninstallRefusesReceiptKeyOutsideTree(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// A file outside the skills tree: one level up from it, so "../victim.txt"
	// escapes the tree that os.path.join would build.
	outside := filepath.Join(f.home, "victim.txt")
	writeFixture(t, outside, "not ours\n")
	digest := sha256Hex(t, outside)
	plantReceiptKey(t, f, "skills", "../victim.txt", digest)

	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("a file outside the agent's tree was deleted: %v", err)
	}
	if got := readFile(t, outside); got != "not ours\n" {
		t.Fatalf("the file outside the agent's tree was rewritten: %q", got)
	}
}

// TestAgentContextUninstallRefusesAbsoluteReceiptKey covers the other half
// of the traversal: os.path.join drops the destination entirely when the
// key is absolute.
func TestAgentContextUninstallRefusesAbsoluteReceiptKey(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "victim.txt")
	writeFixture(t, outside, "not ours\n")
	digest := sha256Hex(t, outside)
	plantReceiptKey(t, f, "skills", outside, digest)

	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("a file outside the agent's tree was deleted: %v", err)
	}
}

// TestAgentContextInstallRefusesReceiptKeyOutsideTree is the install-side
// half of the same defect: the retirement loop joins the receipt's key
// onto the skills dir too.
func TestAgentContextInstallRefusesReceiptKeyOutsideTree(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	outside := filepath.Join(f.home, "victim.txt")
	writeFixture(t, outside, "not ours\n")
	digest := sha256Hex(t, outside)
	plantReceiptKey(t, f, "skills", "../victim.txt", digest)

	// The portable tree loses a skill, so the retirement loop runs.
	retired := filepath.Join(f.comp, "portable", "skills", "research", "SKILL.md")
	if err := os.Remove(retired); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("a file outside the agent's tree was deleted: %v", err)
	}
}

// plantReceiptKey writes a record into the receipt for one agent, under the
// given category, with the given key and digest.
func plantReceiptKey(t *testing.T, f *agentContextFixture, category, key, digest string) {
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
	cat, ok := entry[category].(map[string]any)
	if !ok {
		t.Fatalf("the receipt has no %s entry: %v", category, entry)
	}
	cat[key] = digest
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, receiptPath, string(data)+"\n")
}

// sha256Hex returns the hex sha256 of a file, the same digest the receipt
// records for a file the control plane wrote.
func sha256Hex(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
