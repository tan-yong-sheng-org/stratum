package status

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// TestAgentConfigDriftEmpty verifies that an agent with no portable paths
// produces no findings.
func TestAgentConfigDriftEmpty(t *testing.T) {
	d := &config.Doc{
		Config: &config.Config{
			Machines: map[string]config.Machine{},
		},
		Components: map[string]*config.Component{},
	}
	r, err := CheckAgentConfigDrift(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Has() {
		t.Errorf("expected no findings, got %d", len(r.Findings))
	}
}

// TestAgentConfigDriftLines verifies the report renders every state.
func TestAgentConfigDriftLines(t *testing.T) {
	r := &AgentConfigReport{
		Findings: []AgentConfigFinding{
			{Machine: "box", Agent: "pi", Path: "config.json", Hash: "abc", Reference: "abc", State: AgentConfigMatch},
			{Machine: "box2", Agent: "pi", Path: "config.json", Hash: "def", Reference: "abc", State: AgentConfigDrift},
			{Machine: "box3", Agent: "pi", Path: "skills", State: AgentConfigMissing},
		},
	}
	lines := r.Lines()
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"match", "DRIFT", "MISSING", "!= abc"} {
		if !strings.Contains(joined, want) {
			t.Errorf("lines missing %q:\n%s", want, joined)
		}
	}
}

// TestEvaluateAgentConfigStates covers the three verdicts the issue asks
// for: a matching path, a changed path, and a path the machine does not
// have, which must be reported distinctly from a mismatch.
func TestEvaluateAgentConfigStates(t *testing.T) {
	paths := []string{"config.json", "skills"}
	machines := []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"config.json": "h1", "skills": "s1"}},
		{Name: "b", Hashes: map[string]string{"config.json": "h1", "skills": "s2"}},
		{Name: "c", Hashes: map[string]string{"config.json": "h1"}}, // skills missing
	}

	got := evaluateAgentConfig("pi", paths, machines)

	state := func(machine, path string) AgentConfigState {
		t.Helper()
		for _, f := range got {
			if f.Machine == machine && f.Path == path {
				return f.State
			}
		}
		t.Fatalf("no finding for %s %s", machine, path)
		return ""
	}

	if s := state("a", "config.json"); s != AgentConfigMatch {
		t.Errorf("a/config.json = %s, want match", s)
	}
	if s := state("b", "skills"); s != AgentConfigDrift {
		t.Errorf("b/skills = %s, want drift", s)
	}
	if s := state("c", "skills"); s != AgentConfigMissing {
		t.Errorf("c/skills = %s, want missing", s)
	}

	// The missing path must carry no hash, so a renderer cannot mistake it
	// for a mismatch.
	for _, f := range got {
		if f.Machine == "c" && f.Path == "skills" && f.Hash != "" {
			t.Errorf("missing path reported with hash %q", f.Hash)
		}
	}
}

// TestEvaluateAgentConfigMissingIsAFinding is the acceptance case that
// matters most: a path absent on a machine produces a finding, not silence.
func TestEvaluateAgentConfigMissingIsAFinding(t *testing.T) {
	paths := []string{"config.json"}
	machines := []agentConfigMachine{
		{Name: "has", Hashes: map[string]string{"config.json": "h1"}},
		{Name: "lacks", Hashes: map[string]string{}},
	}

	got := evaluateAgentConfig("pi", paths, machines)
	if len(got) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(got))
	}

	var missing *AgentConfigFinding
	for i := range got {
		if got[i].Machine == "lacks" {
			missing = &got[i]
		}
	}
	if missing == nil {
		t.Fatal("no finding for the machine missing the path")
	}
	if missing.State != AgentConfigMissing {
		t.Errorf("state = %s, want missing", missing.State)
	}
	if missing.Reference != "h1" {
		t.Errorf("reference = %q, want h1", missing.Reference)
	}
}

// TestEvaluateAgentConfigNoMajority: two machines that disagree have no
// fleet source, so both report drift and no reference is invented. The
// verdict must not depend on map iteration order.
func TestEvaluateAgentConfigNoMajority(t *testing.T) {
	paths := []string{"config.json"}

	first := evaluateAgentConfig("pi", paths, []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"config.json": "h1"}},
		{Name: "b", Hashes: map[string]string{"config.json": "h2"}},
	})

	// Run it many times: a reference picked by map order would flip.
	for i := 0; i < 200; i++ {
		got := evaluateAgentConfig("pi", paths, []agentConfigMachine{
			{Name: "a", Hashes: map[string]string{"config.json": "h1"}},
			{Name: "b", Hashes: map[string]string{"config.json": "h2"}},
		})
		if got[0].Reference != first[0].Reference || got[1].Reference != first[1].Reference {
			t.Fatalf("reference changed between runs: %q then %q", first[0].Reference, got[0].Reference)
		}
	}

	for _, f := range first {
		if f.State != AgentConfigDrift {
			t.Errorf("%s state = %s, want drift", f.Machine, f.State)
		}
		if f.Reference != "" {
			t.Errorf("%s reference = %q, want empty (no majority)", f.Machine, f.Reference)
		}
	}
}

// TestEvaluateAgentConfigMajority picks the hash most machines agree on.
func TestEvaluateAgentConfigMajority(t *testing.T) {
	paths := []string{"config.json"}
	machines := []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"config.json": "h1"}},
		{Name: "b", Hashes: map[string]string{"config.json": "h1"}},
		{Name: "c", Hashes: map[string]string{"config.json": "h2"}},
	}

	got := evaluateAgentConfig("pi", paths, machines)
	for _, f := range got {
		if f.Reference != "h1" {
			t.Fatalf("%s reference = %q, want h1", f.Machine, f.Reference)
		}
	}
	if got[2].State != AgentConfigDrift || got[0].State != AgentConfigMatch {
		t.Errorf("states = %s/%s/%s, want match/match/drift", got[0].State, got[1].State, got[2].State)
	}
}

// TestAgentConfigPortablePathsExcludesMachineLocal: a path listed in both
// portable_paths and machine_local_paths must not be checked. The
// exclusion is explicit, not a side effect of being omitted.
func TestAgentConfigPortablePathsExcludesMachineLocal(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:         "~/.pi/agent",
		PortablePaths:     []string{"config.json", "skills/", "sessions/"},
		MachineLocalPaths: []string{"sessions", "projects/"},
	}

	got := agentConfigPortablePaths(agent)
	want := []string{"config.json", "skills/"}
	if len(got) != len(want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("paths = %v, want %v", got, want)
		}
	}
}

// TestAgentConfigHashScriptOmitsMachineLocalPaths checks the generated
// script never hashes a path the contract calls machine-local.
func TestAgentConfigHashScriptOmitsMachineLocalPaths(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:         "~/.pi/agent",
		PortablePaths:     []string{"config.json", "sessions/"},
		MachineLocalPaths: []string{"sessions/"},
	}

	script := agentConfigHashScript(agent)
	if strings.Contains(script, "sessions") {
		t.Errorf("script hashes a machine-local path:\n%s", script)
	}
	if !strings.Contains(script, "config.json") {
		t.Errorf("script does not hash the portable path:\n%s", script)
	}
}

// TestParseAgentConfigOutput keeps a missing path as an empty hash so the
// comparison can report it.
func TestParseAgentConfigOutput(t *testing.T) {
	out := "config.json\tabc123\nskills\tMISSING\n\n"
	got := parseAgentConfigOutput(out)

	if got["config.json"] != "abc123" {
		t.Errorf("config.json = %q, want abc123", got["config.json"])
	}
	hash, ok := got["skills"]
	if !ok {
		t.Fatal("missing path was dropped from the parsed output")
	}
	if hash != "" {
		t.Errorf("skills hash = %q, want empty", hash)
	}
}
