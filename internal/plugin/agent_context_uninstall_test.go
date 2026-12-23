// agent-context uninstall and manifest tests.
//
// These cover the ownership side of the component: what the uninstall
// removes, what it deliberately leaves behind, and what the manifest
// declares. The install side lives in agent_context_test.go.

package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestAgentContextUninstallKeepsReceiptForMalformedBlock(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The AGENTS.md block becomes malformed: it still carries our marker,
	// so the uninstall must leave the file alone. But the record of it
	// must stay too, and the skills of that agent must still go - they
	// are ours, and their only ownership proof is the receipt.
	writeFixture(t, filepath.Join(f.dotfiles, "AGENTS.md"), "# Mine\n<!-- stratum:agent-context -->\nkeep me\n")
	out, _, err := f.run(t, "uninstall.sh", paths)
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if !strings.Contains(out, "malformed") {
		t.Fatalf("the uninstall must report the malformed block: %s", out)
	}
	if _, err := os.Stat(filepath.Join(f.skills, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("the control-plane skills survived the uninstall")
	}
	receipt := filepath.Join(f.state, "stratum", "agent-context", "receipt.json")
	body := readFile(t, receipt)
	if !strings.Contains(body, "AGENTS.md") {
		t.Fatalf("the receipt lost the record of the block it could not strip: %s", body)
	}
}

func TestAgentContextUninstallRemovesAddedDotfiles(t *testing.T) {
	f := newAgentContextFixture(t)
	if _, _, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("install: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	// The files the control plane wrote must not survive its uninstall.
	if _, err := os.Stat(filepath.Join(f.dotfiles, "extra.txt")); !os.IsNotExist(err) {
		t.Fatal("an added dotfile survived the uninstall")
	}
	// A foreign file is not ours to remove.
	if readFile(t, filepath.Join(f.dotfiles, "foreign.txt")) != "mine\n" {
		t.Fatal("a foreign dotfile was removed by the uninstall")
	}
}

func TestAgentContextUninstallKeepsReceiptForEditedDotfile(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The agent edits the file, so the uninstall cannot prove it is ours:
	// the file stays and the receipt entry must survive with it.
	writeFixture(t, filepath.Join(f.dotfiles, "extra.txt"), "mine\n")
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if readFile(t, filepath.Join(f.dotfiles, "extra.txt")) != "mine\n" {
		t.Fatal("an edited dotfile was removed by the uninstall")
	}
	receipt := filepath.Join(f.state, "stratum", "agent-context", "receipt.json")
	if !strings.Contains(readFile(t, receipt), "extra.txt") {
		t.Fatal("the receipt lost the record of a dotfile that could not be removed")
	}
}

func TestAgentContextUninstallLeavesAgentsMdSymlinkOutsideAlone(t *testing.T) {
	f := newAgentContextFixture(t)
	// AGENTS.md is a per-file symlink whose target sits outside the agent's
	// dotfiles tree. The install guard refuses to write through such a link,
	// so the component never claims the file; the uninstall must not strip
	// through it either. Rewriting the target would edit a file the agent
	// does not own, and a target holding only the block would be deleted
	// outright. Both runs leave the link and its target untouched.
	real := filepath.Join(f.home, "repo", "AGENTS.md")
	writeFixture(t, real, "intro\n<!-- stratum:agent-context -->\n# Shared\nBe concise.\n<!-- stratum:agent-context:end -->\noutro\n")
	before := readFile(t, real)
	link := filepath.Join(f.dotfiles, "AGENTS.md")
	os.Remove(link)
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("install: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := readFile(t, real); got != before {
		t.Fatalf("the operator's file was rewritten through the symlink:\nbefore=%q\nafter=%q", before, got)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("the symlink was removed: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced by a regular file")
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("a file outside the tree was claimed: %s", receipt)
	}
}

func TestAgentContextManifestDeclaresPerMachineKeys(t *testing.T) {
	// A machine may narrow the wildcard or switch a category off through
	// [machines.<name>.overrides.agent-context]. Without the per_machine
	// list such an override fails validation and the whole machine config
	// stops applying.
	raw, err := os.ReadFile(filepath.Join("..", "..", "config", "components", "agent-context", "component.toml"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest struct {
		PerMachine []string `toml:"per_machine"`
		Config     struct {
			Agents   []string `toml:"agents"`
			Skills   bool     `toml:"skills"`
			Dotfiles bool     `toml:"dotfiles"`
		} `toml:"config"`
	}
	if err := toml.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	for _, key := range []string{"agents", "skills", "dotfiles"} {
		if !containsStr(manifest.PerMachine, key) {
			t.Fatalf("%q is a declared config key but is not per_machine: %v", key, manifest.PerMachine)
		}
	}
}

func containsStr(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func TestAgentContextUninstallKeepsReceiptOfAbsentAgents(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// Uninstall with no agent targeted at all: the receipt must survive, so
	// a later uninstall can still prove ownership of the files.
	if _, _, err := f.run(t, "uninstall.sh", "[]"); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	receipt := filepath.Join(f.state, "stratum", "agent-context", "receipt.json")
	if _, err := os.Stat(receipt); err != nil {
		t.Fatalf("receipt lost for an absent agent: %v", err)
	}
	if readFile(t, receipt) == "{}" {
		t.Fatal("receipt was wiped for an agent that was not processed")
	}
}

func TestAgentContextUninstallRemovesOnlyControlPlaneContent(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// Foreign skill added after install must survive uninstall.
	writeFixture(t, filepath.Join(f.skills, "agent-own", "SKILL.md"), "# agent-own\n")

	_, stderr, err := f.run(t, "uninstall.sh", paths)
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\nstderr=%s", err, stderr)
	}

	// Managed block removed, foreign AGENTS.md content remains.
	agents := readFile(t, filepath.Join(f.dotfiles, "AGENTS.md"))
	if strings.Contains(agents, "stratum:agent-context") {
		t.Fatalf("managed block not removed:\n%s", agents)
	}
	if !strings.Contains(agents, "Do my own thing.") {
		t.Fatalf("foreign AGENTS.md content lost:\n%s", agents)
	}

	// Control-plane skills removed, foreign + agent-own skills remain.
	if _, err := os.Stat(filepath.Join(f.skills, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("control-plane research skill not removed")
	}
	if readFile(t, filepath.Join(f.skills, "foreign", "SKILL.md")) != "# foreign\n" {
		t.Fatal("foreign skill removed by uninstall")
	}
	if readFile(t, filepath.Join(f.skills, "agent-own", "SKILL.md")) != "# agent-own\n" {
		t.Fatal("agent-own skill removed by uninstall")
	}
}

func TestAgentContextUninstallRemovesAGENTSFileThatHeldOnlyTheBlock(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The agent's AGENTS.md held only our block, so stripping it must remove
	// the file rather than leave an empty one behind.
	writeFixture(t, filepath.Join(f.dotfiles, "AGENTS.md"),
		"<!-- stratum:agent-context -->\n# Shared\nBe concise.\n<!-- stratum:agent-context:end -->\n")
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatal("the AGENTS.md that held only our block was left behind")
	}
}

func TestAgentContextUninstallKeepsReceiptOfUnremovedSkill(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The agent edits a control-plane skill: its hash no longer matches the
	// receipt, so the uninstall must leave the file. The record of it must
	// stay too, or a later uninstall cannot prove ownership and the file
	// is orphaned.
	writeFixture(t, filepath.Join(f.skills, "research", "SKILL.md"), "# mine now\n")
	if _, _, err := f.run(t, "uninstall.sh", paths); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if readFile(t, filepath.Join(f.skills, "research", "SKILL.md")) != "# mine now\n" {
		t.Fatal("the edited skill was removed")
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "research/SKILL.md") {
		t.Fatalf("the receipt lost the record of the skill that stayed on disk: %s", receipt)
	}
}

func TestAgentContextUninstallRemovesSymlinkTargetAndLink(t *testing.T) {
	f := newAgentContextFixture(t)
	// A dotfiles-managed AGENTS.md that is a symlink to another file INSIDE
	// the agent's dotfiles tree, and whose target holds only our block. The
	// uninstall removes the TARGET (that is where the block is) and the LINK
	// with it: remove has link semantics, so removing the path alone would
	// leave a dangling link behind, and a dangling link resolves outside the
	// target - the next install's AGENTS.md guard would refuse it, so the
	// file could never converge again. This is the same rule remove_owned
	// applies to skills and dotfiles. A link whose target sits OUTSIDE the
	// tree is a different case: see
	// TestAgentContextUninstallLeavesAgentsMdSymlinkOutsideAlone.
	real := filepath.Join(f.dotfiles, "shared", "AGENTS.md")
	writeFixture(t, real, "<!-- stratum:agent-context -->\n# Shared\nBe concise.\n<!-- stratum:agent-context:end -->\n")
	link := filepath.Join(f.dotfiles, "AGENTS.md")
	os.Remove(link)
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, _, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("install: %v", err)
	}
	if _, _, err := f.run(t, "uninstall.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if _, err := os.Lstat(real); !os.IsNotExist(err) {
		t.Fatal("the resolved target still holds the managed block")
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal("a dangling symlink was left behind in the agent's tree")
	}
	// The next install must converge the managed block again, not skip it.
	if _, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("second install: %v\nstderr=%s", err, stderr)
	}
	if !strings.Contains(readFile(t, filepath.Join(f.dotfiles, "AGENTS.md")), "stratum:agent-context") {
		t.Fatal("the managed block was not re-converged after the uninstall")
	}
}

func TestAgentContextUninstallDropsRecordsOfFilesGoneFromDisk(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	if err := os.Remove(filepath.Join(f.skills, "research", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.dotfiles, "extra.txt")); err != nil {
		t.Fatal(err)
	}
	_, stderr, err := f.run(t, "uninstall.sh", paths)
	if err != nil {
		t.Fatalf("uninstall failed: %v\nstderr=%s", err, stderr)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "research/SKILL.md") {
		t.Fatalf("the receipt kept the record of a skill that is gone: %s", receipt)
	}
	if strings.Contains(receipt, "extra.txt") {
		t.Fatalf("the receipt kept the record of a dotfile that is gone: %s", receipt)
	}
}

func TestAgentContextUninstallKeepsRecordsOfUnprocessedCategories(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The agent no longer carries a skills or a dotfiles directory - its
	// CLI was renamed or its contract edited. The uninstall cannot process
	// those categories, so their records must survive: the files are still
	// on the old path, and the managed-block record is the only proof that
	// the block in that AGENTS.md is ours.
	if _, _, err := f.run(t, "uninstall.sh", f.pathsJSONWithoutDirs(t)); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "research/SKILL.md") {
		t.Fatalf("the receipt dropped the record of an unprocessed skills category: %s", receipt)
	}
	if !strings.Contains(receipt, "AGENTS.md") {
		t.Fatalf("the receipt dropped the record of the unprocessed managed block: %s", receipt)
	}
	if !strings.Contains(receipt, "extra.txt") {
		t.Fatalf("the receipt dropped the record of an unprocessed dotfiles category: %s", receipt)
	}
	// The files themselves are still there: the uninstall could not prove
	// anything about them.
	if _, err := os.Stat(filepath.Join(f.skills, "research", "SKILL.md")); err != nil {
		t.Fatal("the skill was removed although its category was not processed")
	}
}
