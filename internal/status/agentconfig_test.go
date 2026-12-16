package status

import (
	"slices"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// hash64 returns a sha256-shaped digest for tests, so the parser's
// validation accepts it.
func hash64(c string) string { return strings.Repeat(c, 64) }

// TestAgentConfigDriftEmpty is a real fixture: one machine with an origin
// and one component whose agent declares no portable paths. The agent must
// contribute no findings and no problems, and nothing may be probed.
func TestAgentConfigDriftEmpty(t *testing.T) {
	origin := "ssh"
	d := &config.Doc{
		Config: &config.Config{
			Machines: map[string]config.Machine{
				"box": {Origin: &origin, Components: []string{"pi"}},
			},
		},
		Components: map[string]*config.Component{
			"pi": {Name: "pi", Agent: &config.AgentContract{ConfigDir: "~/.pi/agent"}},
		},
	}

	r, err := CheckAgentConfigDrift(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Has() {
		t.Errorf("expected no findings, got %d", len(r.Findings))
	}
	if len(r.Problems) != 0 {
		t.Errorf("agent without portable paths produced problems: %v", r.Problems)
	}
}

// TestAgentConfigDriftLines verifies each state renders its own way and
// names the machine, so two machines cannot render the same line. Fields are
// compared, not substrings: a renderer that dropped a column or merged two
// machines would still pass a contains check.
func TestAgentConfigDriftLines(t *testing.T) {
	r := &AgentConfigReport{
		Findings: []AgentConfigFinding{
			{Machine: "box", Agent: "pi", Path: "config.json", Hash: hash64("a"), Reference: hash64("a"), State: AgentConfigMatch},
			{Machine: "box2", Agent: "pi", Path: "config.json", Hash: hash64("b"), Reference: hash64("a"), State: AgentConfigDrift},
			{Machine: "box3", Agent: "pi", Path: "skills", State: AgentConfigMissing},
			{Machine: "box4", Agent: "pi", Path: "config.json", Hash: hash64("c"), State: AgentConfigDrift},
		},
		Problems: []string{"box5: agent pi config not hashed: exit 1"},
	}

	lines := r.Lines()
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d:\n%s", len(lines), strings.Join(lines, "\n"))
	}

	want := [][]string{
		{"box", "pi", "config.json", "match", hash64("a")},
		{"box2", "pi", "config.json", "DRIFT", hash64("b"), "!=", hash64("a")},
		{"box3", "pi", "skills", "MISSING", "-"},
		{"box4", "pi", "config.json", "DRIFT", hash64("c"), "(no", "fleet", "majority)"},
		{"box5:", "agent", "pi", "config", "not", "hashed:", "exit", "1"},
	}
	for i, fields := range want {
		if got := strings.Fields(lines[i]); !slices.Equal(got, fields) {
			t.Errorf("line %d = %v, want %v", i, got, fields)
		}
	}
}

// TestEvaluateAgentConfigStates covers the three verdicts the issue asks
// for: a matching path, a changed path, and a path the machine does not
// have, which must be reported distinctly from a mismatch.
func TestEvaluateAgentConfigStates(t *testing.T) {
	paths := []string{"config.json", "skills"}
	machines := []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"config.json": hash64("a"), "skills": hash64("s")}},
		{Name: "b", Hashes: map[string]string{"config.json": hash64("a"), "skills": hash64("t")}},
		{Name: "c", Hashes: map[string]string{"config.json": hash64("a")}}, // skills missing
	}

	got := evaluateAgentConfig("pi", paths, nil, machines)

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
		{Name: "has", Hashes: map[string]string{"config.json": hash64("a")}},
		{Name: "lacks", Hashes: map[string]string{}},
	}

	got := evaluateAgentConfig("pi", paths, nil, machines)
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
	if missing.Reference != hash64("a") {
		t.Errorf("reference = %q, want %q", missing.Reference, hash64("a"))
	}
}

// TestEvaluateAgentConfigNoMajority: two machines that disagree have no
// fleet source, so both report drift and no reference is invented. The
// verdict must not depend on map iteration order.
func TestEvaluateAgentConfigNoMajority(t *testing.T) {
	paths := []string{"config.json"}
	machines := func() []agentConfigMachine {
		return []agentConfigMachine{
			{Name: "a", Hashes: map[string]string{"config.json": hash64("a")}},
			{Name: "b", Hashes: map[string]string{"config.json": hash64("b")}},
		}
	}

	first := evaluateAgentConfig("pi", paths, nil, machines())
	for i := 0; i < 200; i++ {
		got := evaluateAgentConfig("pi", paths, nil, machines())
		for j := range got {
			if got[j].Reference != first[j].Reference || got[j].State != first[j].State {
				t.Fatalf("verdict changed between runs: %+v then %+v", first[j], got[j])
			}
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
		{Name: "a", Hashes: map[string]string{"config.json": hash64("a")}},
		{Name: "b", Hashes: map[string]string{"config.json": hash64("a")}},
		{Name: "c", Hashes: map[string]string{"config.json": hash64("b")}},
	}

	got := evaluateAgentConfig("pi", paths, nil, machines)
	for _, f := range got {
		if f.Reference != hash64("a") {
			t.Fatalf("%s reference = %q, want %q", f.Machine, f.Reference, hash64("a"))
		}
	}
	if got[0].State != AgentConfigMatch || got[2].State != AgentConfigDrift {
		t.Errorf("states = %s/%s/%s, want match/match/drift",
			got[0].State, got[1].State, got[2].State)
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
	// The returned paths are canonical: the same spelling the dedup key
	// uses, so the probe and the exclusion test agree on one path.
	want := []string{"$HOME/.pi/agent/config.json", "$HOME/.pi/agent/skills"}
	if len(got) != len(want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("paths = %v, want %v", got, want)
		}
	}
}

// TestAgentConfigPortablePathsResolvesSpellings: the machine-local
// exclusion must hold however each list spells the same file - relative
// against config_dir, or ~/$HOME - and an empty declaration must never
// reach the probe, where it would hash the whole config dir.
func TestAgentConfigPortablePathsResolvesSpellings(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:         "~/.pi/agent",
		PortablePaths:     []string{"", "  ", "config.json", "skills/", "AGENTS.md"},
		MachineLocalPaths: []string{"", "~/.pi/agent/config.json", "$HOME/.pi/agent/skills", "sessions/"},
	}

	got := agentConfigPortablePaths(agent)
	want := []string{"$HOME/.pi/agent/AGENTS.md"}
	if len(got) != len(want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("paths = %v, want %v", got, want)
		}
	}
}

// TestAgentConfigPortablePathsProbeWhatTheyResolve: the path that comes
// back must be the one the remote probe runs against, and the hashes must
// be keyed by it. The exclusion test canonicalizes a spelling, so the
// probe has to use the same spelling: probing the raw declaration would
// run the target's "[ -f ]" test against a path the target cannot
// resolve, and report MISSING for a file that is there.
func TestAgentConfigPortablePathsProbeWhatTheyResolve(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:     "~/.pi/agent",
		PortablePaths: []string{"config.json", "~/.pi/agent/skills", "  config.json  "},
	}

	got := agentConfigPortablePaths(agent)
	// The untrimmed spelling resolves to the same path as the trimmed
	// one, so it is the same key - but it must not be a second entry.
	want := []string{"$HOME/.pi/agent/config.json", "$HOME/.pi/agent/skills"}
	if len(got) != len(want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("paths = %v, want %v", got, want)
		}
	}

	// The script must probe the canonical path, not re-resolve it.
	script := agentConfigHashScript(agent)
	if strings.Contains(script, "'~/.pi/agent/~/.pi/agent") {
		t.Errorf("the path was resolved twice:\n%s", script)
	}
	if !strings.Contains(script, `"$HOME"'/.pi/agent/config.json'`) {
		t.Errorf("the resolved path is not what gets probed:\n%s", script)
	}
}

// TestEvaluateAgentConfigIgnoresTheHashErrorSentinel: the ERROR sentinel
// is how a hash failure is detected, not a content hash. If it voted in
// the reference it could become the fleet reference, and a probe failure
// would be reported as a clean match (or as drift against the sentinel)
// instead of a problem.
func TestEvaluateAgentConfigIgnoresTheHashErrorSentinel(t *testing.T) {
	paths := []string{"config.json"}

	// One machine failed to hash the path. The other two agree. The
	// sentinel must not become the reference.
	machines := []agentConfigMachine{
		{Name: "failed", Hashes: map[string]string{"config.json": agentConfigHashError},
			Unhashed: map[string]bool{"config.json": true}},
		{Name: "a", Hashes: map[string]string{"config.json": hash64("a")}},
		{Name: "b", Hashes: map[string]string{"config.json": hash64("a")}},
	}

	got := evaluateAgentConfig("pi", paths, nil, machines)
	for _, f := range got {
		if f.Reference == agentConfigHashError {
			t.Fatalf("%s took the ERROR sentinel as the fleet reference", f.Machine)
		}
		if f.Hash == agentConfigHashError {
			t.Fatalf("%s reported the ERROR sentinel as a digest", f.Machine)
		}
	}
	// The failed machine contributes no finding: nothing was compared for
	// it, so it is neither a match nor drift nor missing.
	for _, f := range got {
		if f.Machine == "failed" {
			t.Fatalf("the failed machine produced a finding: %+v", f)
		}
	}
	if len(got) != 2 {
		t.Fatalf("expected two findings for the machines that hashed, got %d: %+v",
			len(got), got)
	}
	for _, f := range got {
		if f.State != AgentConfigMatch {
			t.Errorf("%s state = %s, want match (the two healthy machines agree)", f.Machine, f.State)
		}
		if f.Reference != hash64("a") {
			t.Errorf("%s reference = %q, want %q", f.Machine, f.Reference, hash64("a"))
		}
	}
}

// TestEvaluateAgentConfigTheSentinelNeverBecomesTheReference: when the
// sentinel is in the majority, the reference must still be a real digest
// or empty. A fleet must never converge on a probe failure.
func TestEvaluateAgentConfigTheSentinelNeverBecomesTheReference(t *testing.T) {
	paths := []string{"config.json"}
	// Every machine failed to hash the path, so there is no digest at all
	// and no fleet source.
	machines := []agentConfigMachine{
		{Name: "a", Hashes: map[string]string{"config.json": agentConfigHashError},
			Unhashed: map[string]bool{"config.json": true}},
		{Name: "b", Hashes: map[string]string{"config.json": agentConfigHashError},
			Unhashed: map[string]bool{"config.json": true}},
	}

	got := evaluateAgentConfig("pi", paths, nil, machines)
	if len(got) != 0 {
		t.Fatalf("expected no findings when nothing could be hashed, got %+v", got)
	}

	// And the reference function itself refuses the sentinel outright.
	if ref := agentConfigReference([]string{agentConfigHashError, agentConfigHashError}); ref != "" {
		t.Fatalf("agentConfigReference returned %q for a sentinel-only vote, want empty", ref)
	}
	// A sentinel beside one real digest must not outvote it. The
	// sentinel does not count at all, so the one real digest IS the
	// strict majority of the digests that were actually computed.
	ref := agentConfigReference([]string{agentConfigHashError, agentConfigHashError, hash64("a")})
	if ref != hash64("a") {
		t.Fatalf("agentConfigReference returned %q, want %q (the only real digest)",
			ref, hash64("a"))
	}

	// And a sentinel beside two DISAGREEING digests must not break the
	// tie by voting.
	ref = agentConfigReference([]string{agentConfigHashError, hash64("a"), hash64("b")})
	if ref != "" {
		t.Fatalf("agentConfigReference returned %q, want empty (the two digests "+
			"disagree and the sentinel does not vote)", ref)
	}
}
