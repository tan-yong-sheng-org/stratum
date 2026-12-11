package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// agent-context's agent_context.py converges the portable tree into each
// targeted agent's skills_dir and dotfiles_dir, preserving foreign content.
// These tests run the real install.sh/uninstall.sh against fixture portable
// content and fixture agent homes, so the contract - copy never mirror-delete,
// AGENTS.md merges by marked block only, isolated homes are skipped, and
// uninstall removes only what the control plane wrote - is enforced by the
// script itself.

// agentContextComponent returns a temp copy of the component with fixture
// portable content, so tests never write into the kit's own tree.
func agentContextComponent(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "config", "components", "agent-context")
	dst := filepath.Join(t.TempDir(), "agent-context")
	if err := copyDir(src, dst); err != nil {
		t.Fatalf("copy component: %v", err)
	}
	// Fixture portable tree.
	writeFixture(t, filepath.Join(dst, "portable", "skills", "research", "SKILL.md"), "# research\n")
	writeFixture(t, filepath.Join(dst, "portable", "skills", "shared", "SKILL.md"), "# shared\n")
	writeFixture(t, filepath.Join(dst, "portable", "dotfiles", "AGENTS.md"),
		"intro\n<!-- stratum:agent-context -->\n# Shared\nBe concise.\n<!-- stratum:agent-context:end -->\noutro\n")
	writeFixture(t, filepath.Join(dst, "portable", "dotfiles", "extra.txt"), "extra\n")
	return dst
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// agentContextFixture is one agent home plus the env the script needs.
type agentContextFixture struct {
	comp     string
	home     string
	skills   string
	dotfiles string
	state    string
}

func newAgentContextFixture(t *testing.T) *agentContextFixture {
	t.Helper()
	comp := agentContextComponent(t)
	home := t.TempDir()
	f := &agentContextFixture{
		comp:     comp,
		home:     home,
		skills:   filepath.Join(home, "skills"),
		dotfiles: filepath.Join(home, "dotfiles"),
		state:    filepath.Join(t.TempDir(), "state"),
	}
	// Foreign content the control plane must preserve.
	writeFixture(t, filepath.Join(f.skills, "foreign", "SKILL.md"), "# foreign\n")
	writeFixture(t, filepath.Join(f.dotfiles, "AGENTS.md"), "# My agents\nDo my own thing.\n")
	writeFixture(t, filepath.Join(f.dotfiles, "foreign.txt"), "mine\n")
	return f
}

func (f *agentContextFixture) pathsJSON(t *testing.T, isolated bool) string {
	return f.pathsJSONWithHome(t, isolated, "")
}

// pathsJSONWithHome sets the isolated client home, so a test can put the
// agent's directories inside it (invisible to the agent) or outside it.
func (f *agentContextFixture) pathsJSONWithHome(t *testing.T, isolated bool, home string) string {
	t.Helper()
	type entry struct {
		Name        string `json:"name"`
		CLI         string `json:"cli"`
		Isolated    bool   `json:"isolated"`
		ClientHome  string `json:"client_home,omitempty"`
		SkillsDir   string `json:"skills_dir,omitempty"`
		DotfilesDir string `json:"dotfiles_dir,omitempty"`
	}
	entries := []entry{{
		Name: "pi", CLI: "pi", Isolated: isolated, ClientHome: home,
		SkillsDir: f.skills, DotfilesDir: f.dotfiles,
	}}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// pathsJSONWithoutDirs names an agent that carries neither a skills nor a
// dotfiles directory, so the uninstall cannot process those categories.
func (f *agentContextFixture) pathsJSONWithoutDirs(t *testing.T) string {
	t.Helper()
	type entry struct {
		Name string `json:"name"`
		CLI  string `json:"cli"`
	}
	entries := []entry{{Name: "pi", CLI: "pi"}}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (f *agentContextFixture) run(t *testing.T, script, pathsJSON string) (string, string, error) {
	t.Helper()
	cmd := exec.Command("bash", filepath.Join(f.comp, script))
	cmd.Dir = f.comp
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_AGENT_PATHS="+pathsJSON,
		"STRATUM_COMPONENT_SKILLS=true",
		"STRATUM_COMPONENT_DOTFILES=true",
		"XDG_STATE_HOME="+f.state,
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func TestAgentContextInstallConvergesAndPreservesForeign(t *testing.T) {
	f := newAgentContextFixture(t)
	out, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	_ = out

	// Skills copied, foreign skill preserved.
	if readFile(t, filepath.Join(f.skills, "research", "SKILL.md")) != "# research\n" {
		t.Fatal("research skill not copied")
	}
	if readFile(t, filepath.Join(f.skills, "foreign", "SKILL.md")) != "# foreign\n" {
		t.Fatal("foreign skill was not preserved")
	}

	// AGENTS.md merged: managed block present, foreign content preserved.
	agents := readFile(t, filepath.Join(f.dotfiles, "AGENTS.md"))
	if !strings.Contains(agents, "<!-- stratum:agent-context -->") || !strings.Contains(agents, "Be concise.") {
		t.Fatalf("managed block missing:\n%s", agents)
	}
	if !strings.Contains(agents, "Do my own thing.") {
		t.Fatalf("foreign AGENTS.md content lost:\n%s", agents)
	}

	// Non-AGENTS dotfile added (was absent), foreign file preserved.
	if readFile(t, filepath.Join(f.dotfiles, "extra.txt")) != "extra\n" {
		t.Fatal("extra.txt not added")
	}
	if readFile(t, filepath.Join(f.dotfiles, "foreign.txt")) != "mine\n" {
		t.Fatal("foreign.txt not preserved")
	}
}

func TestAgentContextInstallRefreshesAddedDotfiles(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The upstream copy changes. The file the control plane wrote is ours
	// to refresh, so the agent must see the new content.
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", "extra.txt"), "extra v2\n")
	out, _, err := f.run(t, "install.sh", paths)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if readFile(t, filepath.Join(f.dotfiles, "extra.txt")) != "extra v2\n" {
		t.Fatalf("the added dotfile was not refreshed:\n%s", readFile(t, filepath.Join(f.dotfiles, "extra.txt")))
	}
	if !strings.Contains(out, "refreshed") {
		t.Fatalf("the install must report the refresh: %s", out)
	}
}

func TestAgentContextInstallKeepsEditedDotfiles(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The agent edits the file the control plane wrote. It is the agent's
	// now: the upstream change must not overwrite it.
	writeFixture(t, filepath.Join(f.dotfiles, "extra.txt"), "mine\n")
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", "extra.txt"), "extra v2\n")
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	if readFile(t, filepath.Join(f.dotfiles, "extra.txt")) != "mine\n" {
		t.Fatal("an edited dotfile was overwritten by the control plane")
	}
}

func TestAgentContextInstallSkipsIsolatedHome(t *testing.T) {
	f := newAgentContextFixture(t)
	// The agent's directories live INSIDE its isolated home, so nothing
	// written there is visible to the agent.
	_, stderr, err := f.run(t, "install.sh", f.pathsJSONWithHome(t, true, f.home))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Stat(filepath.Join(f.skills, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("a skills dir inside the isolated home must not receive skills")
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "extra.txt")); !os.IsNotExist(err) {
		t.Fatal("a dotfiles dir inside the isolated home must not receive dotfiles")
	}
}

func TestAgentContextInstallConvergesOutsideIsolatedHome(t *testing.T) {
	f := newAgentContextFixture(t)
	// The agent is isolated, but its skills_dir lives OUTSIDE the isolated
	// home, so the agent does read it and must receive the shared context.
	home := filepath.Join(f.home, "client")
	_, stderr, err := f.run(t, "install.sh", f.pathsJSONWithHome(t, true, home))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if readFile(t, filepath.Join(f.skills, "research", "SKILL.md")) != "# research\n" {
		t.Fatal("a skills dir outside the isolated home must receive skills")
	}
	if readFile(t, filepath.Join(f.dotfiles, "extra.txt")) != "extra\n" {
		t.Fatal("a dotfiles dir outside the isolated home must receive dotfiles")
	}
}

func TestAgentContextInstallConvergesHiddenAndNestedDotfiles(t *testing.T) {
	f := newAgentContextFixture(t)
	// A dotfiles tree is mostly hidden files, and it normally has
	// subdirectories. Both must converge.
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", ".editorconfig"), "root = true\n")
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", "config", "nvim", "init.lua"), "-- nvim\n")
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	if readFile(t, filepath.Join(f.dotfiles, ".editorconfig")) != "root = true\n" {
		t.Fatal("a hidden portable dotfile was not converged")
	}
	if readFile(t, filepath.Join(f.dotfiles, "config", "nvim", "init.lua")) != "-- nvim\n" {
		t.Fatal("a nested portable dotfile was not converged")
	}
}

func TestAgentContextInstallRefusesMalformedDestinationBlock(t *testing.T) {
	f := newAgentContextFixture(t)
	// A destination AGENTS.md with only one marker must not be spliced: the
	// foreign lines around the orphan marker would be deleted.
	writeFixture(t, filepath.Join(f.dotfiles, "AGENTS.md"), "# Mine\n<!-- stratum:agent-context -->\nkeep me\n")
	_, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	if err == nil {
		t.Fatal("a malformed destination block must fail the install")
	}
	if !strings.Contains(stderr, "malformed") {
		t.Fatalf("stderr should name the malformed block: %s", stderr)
	}
	if readFile(t, filepath.Join(f.dotfiles, "AGENTS.md")) != "# Mine\n<!-- stratum:agent-context -->\nkeep me\n" {
		t.Fatal("the destination file was modified")
	}
}

func TestAgentContextInstallKeepsSkillsWhenSourceUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		// As root the chmod below does not block reads, so the walk would
		// succeed and the test would pass without the guard running.
		t.Skip("chmod cannot make a tree unreadable for root")
	}
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The portable skills tree becomes unreadable: a missing file is NOT a
	// retired one, so the converged skills must stay.
	skills_dir := filepath.Join(f.comp, "portable", "skills")
	if err := os.Chmod(skills_dir, 0o000); err != nil {
		t.Skipf("cannot make the tree unreadable: %v", err)
	}
	defer os.Chmod(skills_dir, 0o755)
	out, _, _ := f.run(t, "install.sh", paths)
	if !strings.Contains(out, "unreadable") {
		t.Fatalf("the install must report the unreadable tree: %s", out)
	}
	if readFile(t, filepath.Join(f.skills, "research", "SKILL.md")) != "# research\n" {
		t.Fatal("skills were removed even though the source tree was unreadable")
	}
}

func TestAgentContextInstallKeepsSkillsWhenSourceTreeIsEmpty(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The kit ships no portable skill at all (only the placeholder). That
	// is indistinguishable from "everything was retired upstream", so the
	// retirement is skipped and the converged skills survive.
	os.Remove(filepath.Join(f.comp, "portable", "skills", "research", "SKILL.md"))
	os.Remove(filepath.Join(f.comp, "portable", "skills", "shared", "SKILL.md"))
	out, _, _ := f.run(t, "install.sh", paths)
	if !strings.Contains(out, "tree is empty") {
		t.Fatalf("the install must report the empty tree: %s", out)
	}
	if readFile(t, filepath.Join(f.skills, "research", "SKILL.md")) != "# research\n" {
		t.Fatal("skills were removed even though the source tree was empty")
	}
}

func TestAgentContextInstallRefusesDuplicatedDestinationBlock(t *testing.T) {
	f := newAgentContextFixture(t)
	// Two managed blocks in one file: the second copy would survive every
	// apply as foreign content, so the block is not single and the file is
	// not ours to rewrite.
	writeFixture(t, filepath.Join(f.dotfiles, "AGENTS.md"),
		"<!-- stratum:agent-context -->\na\n<!-- stratum:agent-context:end -->\n<!-- stratum:agent-context -->\nb\n<!-- stratum:agent-context:end -->\n")
	_, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	if err == nil {
		t.Fatal("a duplicated destination block must fail the install")
	}
	if !strings.Contains(stderr, "malformed") {
		t.Fatalf("stderr should name the malformed block: %s", stderr)
	}
}

func TestAgentContextInstallRemovesRetiredSkills(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// The portable tree loses a skill: the old copy must go, or the agent
	// keeps loading a skill the control plane no longer ships.
	retired := filepath.Join(f.comp, "portable", "skills", "research", "SKILL.md")
	if err := os.Remove(retired); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if _, err := os.Stat(filepath.Join(f.skills, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("a retired portable skill was left behind")
	}
	if readFile(t, filepath.Join(f.skills, "shared", "SKILL.md")) != "# shared\n" {
		t.Fatal("a still-shipped skill was removed")
	}
}

func TestAgentContextInstallIsIdempotent(t *testing.T) {
	f := newAgentContextFixture(t)
	if _, _, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("first install: %v", err)
	}
	if _, _, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err != nil {
		t.Fatalf("second install: %v", err)
	}
	agents := readFile(t, filepath.Join(f.dotfiles, "AGENTS.md"))
	if strings.Count(agents, "<!-- stratum:agent-context -->") != 1 {
		t.Fatalf("managed block duplicated after re-install:\n%s", agents)
	}
}

func TestAgentContextInstallIsIdempotentWithUnmarkedPortableFile(t *testing.T) {
	f := newAgentContextFixture(t)
	// A portable AGENTS.md without the managed markers must not make the
	// agent's AGENTS.md grow by one copy on every apply.
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", "AGENTS.md"), "# Plain portable\n")
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	first := readFile(t, filepath.Join(f.dotfiles, "AGENTS.md"))
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	second := readFile(t, filepath.Join(f.dotfiles, "AGENTS.md"))
	if first != second {
		t.Fatalf("AGENTS.md changed on re-install:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	if strings.Count(second, "# Plain portable") != 1 {
		t.Fatalf("portable content duplicated:\n%s", second)
	}
}

func TestAgentContextEmptyPortableDotfilesKeepsOwnershipRecords(t *testing.T) {
	f := newAgentContextFixture(t)
	paths := f.pathsJSON(t, false)
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("install: %v", err)
	}
	// A kit revision whose portable dotfiles tree holds only the .gitkeep
	// placeholder must not drop the ownership records of files it wrote
	// earlier: a missing file is not a retired file, and dropping the
	// record would make the next readable run classify the file as foreign.
	if err := os.RemoveAll(filepath.Join(f.comp, "portable", "dotfiles")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(f.comp, "portable", "dotfiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", ".gitkeep"), "")
	if _, _, err := f.run(t, "install.sh", paths); err != nil {
		t.Fatalf("second install: %v", err)
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, "extra.txt") {
		t.Fatalf("the empty portable tree dropped the ownership record of a file it wrote: %s", receipt)
	}
}

func TestAgentContextNonFileDotfileTargetDoesNotAbortConvergence(t *testing.T) {
	f := newAgentContextFixture(t)
	// A directory where the control plane wants to write a dotfile is never
	// overwritten, and it cannot be hashed, so it must not abort the
	// convergence of the rest of the tree.
	if err := os.MkdirAll(filepath.Join(f.dotfiles, "extra.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, false))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if !strings.Contains(out, "not a file") {
		t.Fatalf("the install must report the non-file target: %s", out)
	}
	if info, statErr := os.Stat(filepath.Join(f.dotfiles, "extra.txt")); statErr != nil || !info.IsDir() {
		t.Fatal("the non-file target was replaced")
	}
	// The rest of the tree still converged.
	if readFile(t, filepath.Join(f.dotfiles, "foreign.txt")) != "mine\n" {
		t.Fatal("the foreign dotfile was not preserved")
	}
	// Nothing was written at the non-file target, so nothing is recorded
	// for it: the entry would keep the agent's receipt alive forever.
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if strings.Contains(receipt, "extra.txt") {
		t.Fatalf("the non-file target was recorded as owned: %s", receipt)
	}
}

func TestAgentContextMalformedDestinationBlockKeepsCopiedDotfilesRecorded(t *testing.T) {
	f := newAgentContextFixture(t)
	// The agent's AGENTS.md holds a half-marked block: the merge must fail
	// loudly. The dotfiles copied before AGENTS.md in the walk must still be
	// recorded, or the abort orphans them: the next apply would classify
	// them as foreign and uninstall could not prove ownership.
	writeFixture(t, filepath.Join(f.dotfiles, "AGENTS.md"), "# Mine\n<!-- stratum:agent-context -->\nkeep me\n")
	// ".editorconfig" sorts before "AGENTS.md" in the walk.
	writeFixture(t, filepath.Join(f.comp, "portable", "dotfiles", ".editorconfig"), "root = true\n")
	if _, _, err := f.run(t, "install.sh", f.pathsJSON(t, false)); err == nil {
		t.Fatal("the install must fail on a malformed managed block")
	}
	receipt := readFile(t, filepath.Join(f.state, "stratum", "agent-context", "receipt.json"))
	if !strings.Contains(receipt, ".editorconfig") {
		t.Fatalf("the abort left the already-copied dotfile unrecorded: %s", receipt)
	}
}
