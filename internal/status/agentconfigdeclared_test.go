package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// TestAgentConfigDeclaredPathsKeepsTheManifestSpelling: the report has
// to name a path the way the manifest wrote it. "config.json" is what the
// operator declared; the canonical key is the probe's internal spelling.
//
// The canonical key still drives the probe and the hash map, so the
// declared spelling is a separate lookup, not a second path.
func TestAgentConfigDeclaredPathsKeepsTheManifestSpelling(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:     "~/.pi/agent",
		PortablePaths: []string{"config.json", "~/.pi/agent/skills"},
	}

	declared := agentConfigDeclaredPaths(agent)
	want := map[string]string{
		"$HOME/.pi/agent/config.json": "config.json",
		"$HOME/.pi/agent/skills":      "~/.pi/agent/skills",
	}
	if len(declared) != len(want) {
		t.Fatalf("declared = %v, want %v", declared, want)
	}
	for key, spelling := range want {
		if declared[key] != spelling {
			t.Errorf("declared[%q] = %q, want %q", key, declared[key], spelling)
		}
	}
}

// TestEvaluateAgentConfigReportsTheDeclaredSpelling: the finding's path is
// the manifest's spelling, while the hash map stays keyed by the canonical
// key. A finding that named the canonical key would report
// "$HOME/.pi/agent/config.json" for a path the manifest declared as
// "config.json".
func TestEvaluateAgentConfigReportsTheDeclaredSpelling(t *testing.T) {
	paths := []string{"$HOME/.pi/agent/config.json"}
	declared := map[string]string{"$HOME/.pi/agent/config.json": "config.json"}
	machines := []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"$HOME/.pi/agent/config.json": hash64("a")}},
		{Name: "b", Hashes: map[string]string{"$HOME/.pi/agent/config.json": hash64("b")}},
	}

	got := evaluateAgentConfig("pi", paths, declared, machines)
	if len(got) != 2 {
		t.Fatalf("findings = %d, want 2: %+v", len(got), got)
	}
	for _, f := range got {
		if f.Path != "config.json" {
			t.Errorf("%s path = %q, want %q", f.Machine, f.Path, "config.json")
		}
	}
}

// TestEvaluateAgentConfigFallsBackToTheKey: a path with no declared
// spelling still has to be named, or the finding would render an empty
// path.
func TestEvaluateAgentConfigFallsBackToTheKey(t *testing.T) {
	paths := []string{"config.json"}
	machines := []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"config.json": hash64("a")}},
	}

	got := evaluateAgentConfig("pi", paths, nil, machines)
	if len(got) != 1 {
		t.Fatalf("findings = %d, want 1: %+v", len(got), got)
	}
	if got[0].Path != "config.json" {
		t.Errorf("path = %q, want %q", got[0].Path, "config.json")
	}
}

// TestCheckAgentConfigDriftComparesTheHostAgainstTheFleet: a host filter
// narrows what is REPORTED, not what is COMPARED.
//
// The fleet reference is the majority across the fleet, so a host that has
// drifted must still be reported as drifted when only that host is
// selected. Comparing the host against itself would make every path on it
// a match, and its real drift would go unnoticed.
func TestCheckAgentConfigDriftComparesTheHostAgainstTheFleet(t *testing.T) {
	homeA := t.TempDir()
	homeB := t.TempDir()
	dirA := filepath.Join(homeA, ".pi", "agent")
	dirB := filepath.Join(homeB, ".pi", "agent")
	for _, dir := range []string{dirA, dirB} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The two machines disagree on config.json, so neither is the fleet
	// reference and both report drift.
	if err := os.WriteFile(filepath.Join(dirA, "config.json"), []byte("{\"a\":1}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirB, "config.json"), []byte("{\"b\":2}"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := agentDriftFixture(t, map[string]string{"a": homeA, "b": homeB})

	r, err := checkAgentConfigDrift(d, "a", nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, f := range r.Findings {
		if f.Machine != "a" {
			t.Errorf("the host filter let another machine through: %+v", f)
		}
		if f.Path == "config.json" {
			found = true
			if f.State != AgentConfigDrift {
				t.Errorf("config.json state = %s, want drift: a host compared "+
					"against itself would read as a match", f.State)
			}
		}
	}
	if !found {
		t.Fatalf("the selected host produced no config.json finding: %+v", r.Findings)
	}
}

// TestLiveReportsTheMatchingPathsToo: the live report says which
// portable paths MATCH, not only which ones failed.
//
// A report that only shows the failures cannot say what matched, so a
// fleet whose portable paths all agree still has a path-level result in
// its output.
func TestLiveReportsTheMatchingPathsToo(t *testing.T) {
	homeA := t.TempDir()
	homeB := t.TempDir()
	for _, home := range []string{homeA, homeB} {
		dir := filepath.Join(home, ".pi", "agent")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "skills"), []byte("hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d := agentDriftFixture(t, map[string]string{"a": homeA, "b": homeB})

	r, err := Live(d, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range r.Machines {
		var sawMatch bool
		for _, n := range m.Notes {
			if strings.Contains(n, "match") && strings.Contains(n, "config.json") {
				sawMatch = true
			}
		}
		if !sawMatch {
			t.Errorf("machine %s reported no matching path: %v", m.Name, m.Notes)
		}
	}
}

// TestLiveMarksADriftedMachineAsDrift: a machine whose portable config
// differs is not ok, and the row has to say so.
//
// A machine that is failing, blocked or missing is worse than drifting,
// so its state stands: the drift is added to the notes, not to the state.
func TestLiveMarksADriftedMachineAsDrift(t *testing.T) {
	homeA := t.TempDir()
	homeB := t.TempDir()
	homeC := t.TempDir()
	for _, home := range []string{homeA, homeB, homeC} {
		dir := filepath.Join(home, ".pi", "agent")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "skills"), []byte("hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Two machines agree on config.json, the third does not: the third is
	// the drifted one.
	if err := os.WriteFile(filepath.Join(homeA, ".pi", "agent", "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(homeB, ".pi", "agent", "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(homeC, ".pi", "agent", "config.json"), []byte("{\"x\":1}"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := agentDriftFixture(t, map[string]string{"a": homeA, "b": homeB, "c": homeC})

	r, err := Live(d, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range r.Machines {
		switch m.Name {
		case "c":
			if m.State != StateDrift {
				t.Errorf("machine c state = %q, want %q: a drifted portable path "+
					"must not read as ok", m.State, StateDrift)
			}
			// The row has to name the drifted path, not only the state:
			// the fixture has no lockfile, so the machine is already
			// drift through Unapplied, and a state check alone cannot
			// tell the two apart.
			var sawDrift bool
			for _, n := range m.Notes {
				if strings.Contains(n, "drift") && strings.Contains(n, "config.json") {
					sawDrift = true
				}
			}
			if !sawDrift {
				t.Errorf("machine c reported no drift for config.json: %v", m.Notes)
			}
		default:
			// a and b agree with the fleet: the notes must say the
			// path matched, so the report cannot pass by saying
			// nothing about the agent config.
			var sawMatch bool
			for _, n := range m.Notes {
				if strings.Contains(n, "match") && strings.Contains(n, "config.json") {
					sawMatch = true
				}
			}
			if !sawMatch {
				t.Errorf("machine %s reported no matching config.json: %v", m.Name, m.Notes)
			}
		}
	}
}
