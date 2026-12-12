package plugin

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// Round 25 of the Kody review found that the directory creation for a merged
// AGENTS.md ran outside the guarded block, so a destination whose parent
// cannot be created raised straight out of merge_agents_md and aborted the
// whole apply, leaving every later agent unconverged. The creation is now
// reported as "ioerror": warn, record kept, apply continues.
//
// These tests pin that convergence from two directions: the failing path is
// reported rather than raised, and the agents after it still converge.

// twoAgentPathsJSON names two agents: the first carries the uncreatable
// AGENTS.md path, the second is an ordinary agent that must still converge.
func twoAgentPathsJSON(t *testing.T, first, second *agentContextFixture) string {
	t.Helper()
	type entry struct {
		Name        string `json:"name"`
		CLI         string `json:"cli"`
		Isolated    bool   `json:"isolated"`
		SkillsDir   string `json:"skills_dir,omitempty"`
		DotfilesDir string `json:"dotfiles_dir,omitempty"`
	}
	entries := []entry{
		{Name: "pi", CLI: "pi", Isolated: false,
			SkillsDir: first.skills, DotfilesDir: first.dotfiles},
		{Name: "claude", CLI: "claude", Isolated: false,
			SkillsDir: second.skills, DotfilesDir: second.dotfiles},
	}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestAgentContextUncreatableAgentsMdDoesNotStopLaterAgents is the blast
// radius of the round-25 finding: the abort it caused left every LATER agent
// unconverged, so the failing path alone is not the whole defect. The first
// agent's AGENTS.md points at a directory that cannot be created; the second
// agent must still receive the managed block.
func TestAgentContextUncreatableAgentsMdDoesNotStopLaterAgents(t *testing.T) {
	first := newAgentContextFixture(t)
	second := newAgentContextFixture(t)
	// The first run installs the FIRST agent only. The later agent is
	// absent from it, so the block it carries afterwards can only have come
	// from the failing run: otherwise the assertion would pass on a file
	// the earlier run had already written, and would not show that the
	// failing agent did not stop the ones after it.
	if _, stderr, err := first.run(t, "install.sh", first.pathsJSON(t, false)); err != nil {
		t.Fatalf("install: %v\nstderr=%s", err, stderr)
	}
	// The later agent must start without the block, so that receiving it
	// later means convergence rather than retention.
	later := filepath.Join(second.dotfiles, "AGENTS.md")
	if strings.Contains(readFile(t, later), "<!-- stratum:agent-context -->") {
		t.Fatalf("the later agent already carries the managed block before the failing run: %q", readFile(t, later))
	}
	// The first agent's AGENTS.md becomes a link to a path whose parent
	// component is an occupied regular file: containment passes, but the
	// directory cannot be created.
	plantUncreatableAgentsMd(t, first)
	paths := twoAgentPathsJSON(t, first, second)
	stdout, stderr, err := first.run(t, "install.sh", paths)
	if err != nil {
		t.Fatalf("the uncreatable AGENTS.md aborted the whole apply: %v\nstdout=%s\nstderr=%s", err, stdout, stderr)
	}
	// The message may go to either stream: what matters is that it was
	// reported, not which one carries it.
	if !strings.Contains(stdout+stderr, "cannot create the directory for the merged AGENTS.md") {
		t.Fatalf("the uncreatable directory was not reported: stdout=%s stderr=%s", stdout, stderr)
	}
	// The later agent converged in this run: it carries the managed block.
	got := readFile(t, later)
	if !strings.Contains(got, "<!-- stratum:agent-context -->") {
		t.Fatalf("the later agent never received the managed block: %q", got)
	}
}
