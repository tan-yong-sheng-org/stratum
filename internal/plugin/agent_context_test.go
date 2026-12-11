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
	t.Helper()
	type entry struct {
		Name        string `json:"name"`
		CLI         string `json:"cli"`
		Isolated    bool   `json:"isolated"`
		SkillsDir   string `json:"skills_dir,omitempty"`
		DotfilesDir string `json:"dotfiles_dir,omitempty"`
	}
	entries := []entry{{
		Name: "pi", CLI: "pi", Isolated: isolated,
		SkillsDir: f.skills, DotfilesDir: f.dotfiles,
	}}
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

func TestAgentContextInstallSkipsIsolatedHome(t *testing.T) {
	f := newAgentContextFixture(t)
	_, stderr, err := f.run(t, "install.sh", f.pathsJSON(t, true))
	if err != nil {
		t.Fatalf("install.sh failed: %v\nstderr=%s", err, stderr)
	}
	if _, err := os.Stat(filepath.Join(f.skills, "research", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("isolated home must not receive skills")
	}
	if _, err := os.Stat(filepath.Join(f.dotfiles, "extra.txt")); !os.IsNotExist(err) {
		t.Fatal("isolated home must not receive dotfiles")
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
