package status

import (
	"os"
	"os/exec"
	"path/filepath"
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
		{Name: "has", Hashes: map[string]string{"config.json": hash64("a")}},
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

	first := evaluateAgentConfig("pi", paths, machines())
	for i := 0; i < 200; i++ {
		got := evaluateAgentConfig("pi", paths, machines())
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

	got := evaluateAgentConfig("pi", paths, machines)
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
	want := []string{"AGENTS.md"}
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

// TestAgentConfigHashScriptExpandsHome: shellEscape would single-quote
// $HOME and every tilde path would read as missing. The script must emit
// the variable unquoted and quote only the remainder.
func TestAgentConfigHashScriptExpandsHome(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:     "~/.pi/agent",
		PortablePaths: []string{"~/dotfiles", "config.json"},
	}

	script := agentConfigHashScript(agent)
	if !strings.Contains(script, `"$HOME"'/dotfiles'`) {
		t.Errorf("tilde path is not emitted with an expandable $HOME:\n%s", script)
	}
	if strings.Contains(script, `'$HOME/`) {
		t.Errorf("$HOME is inside single quotes and will not expand:\n%s", script)
	}
}

// TestRemotePathExpr covers the forms a declared path can take.
func TestRemotePathExpr(t *testing.T) {
	cases := map[string]string{
		"~":            `"$HOME"`,
		"~/dotfiles":   `"$HOME"'/dotfiles'`,
		"$HOME/skills": `"$HOME"'/skills'`,
		"/etc/stratum": `'/etc/stratum'`,
		"a b/c'd":      `'a b/c'\''d'`,
	}
	for in, want := range cases {
		if got := remotePathExpr(in); got != want {
			t.Errorf("remotePathExpr(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestAgentConfigHashScriptHashesDirectoriesRelative: hashing absolute
// paths makes the same content under two home directories look like drift.
func TestAgentConfigHashScriptHashesDirectoriesRelative(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:     "~/.pi/agent",
		PortablePaths: []string{"skills"},
	}

	script := agentConfigHashScript(agent)
	if !strings.Contains(script, "find . -type f") {
		t.Errorf("directory is not hashed relative to itself:\n%s", script)
	}
}

// TestAgentConfigHashScriptEscapesLabel: the declared path is printed as
// the output label, so it must be quoted. A path with a quote or a dollar
// sign must not be able to break out and run as shell.
func TestAgentConfigHashScriptEscapesLabel(t *testing.T) {
	agent := &config.AgentContract{
		ConfigDir:     "~/.pi/agent",
		PortablePaths: []string{"weird\"name", "cost$HOME"},
	}

	script := agentConfigHashScript(agent)
	if strings.Contains(script, `printf '%s\t%s\n' weird`) {
		t.Errorf("label is interpolated unquoted:\n%s", script)
	}
	if !strings.Contains(script, `'weird"name'`) || !strings.Contains(script, `'cost$HOME'`) {
		t.Errorf("labels are not single-quoted:\n%s", script)
	}
}

// TestParseAgentConfigOutput keeps a missing path as an empty hash, keeps
// a failed hash as the ERROR sentinel, and drops anything that is not a
// sha256 digest, so a stray line cannot become a finding's hash.
func TestParseAgentConfigOutput(t *testing.T) {
	out := strings.Join([]string{
		"config.json\t" + hash64("a"),
		"skills\tMISSING",
		"broken\tERROR",
		"noise\tnot-a-hash",
		"short\tabc123",
		"",
	}, "\n")

	got := parseAgentConfigOutput(out)
	if got["config.json"] != hash64("a") {
		t.Errorf("config.json = %q, want %q", got["config.json"], hash64("a"))
	}
	hash, ok := got["skills"]
	if !ok {
		t.Fatal("missing path was dropped from the parsed output")
	}
	if hash != "" {
		t.Errorf("skills hash = %q, want empty", hash)
	}
	if got["broken"] != agentConfigHashError {
		t.Errorf("broken = %q, want %q", got["broken"], agentConfigHashError)
	}
	if _, ok := got["noise"]; ok {
		t.Error("non-hash line was kept")
	}
	if _, ok := got["short"]; ok {
		t.Error("short hash was kept")
	}
}

// TestAgentConfigHashFailures names exactly the paths the script reported
// as ERROR, so agentConfigHashes can turn them into a problem.
func TestAgentConfigHashFailures(t *testing.T) {
	hashes := map[string]string{
		"config.json": agentConfigHashError,
		"skills":      hash64("a"),
		"AGENTS.md":   "",
	}
	got := agentConfigHashFailures(hashes)
	want := []string{"config.json"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("failures = %v, want %v", got, want)
	}
}

// TestAgentConfigHashScriptReportsHashFailure: a path that exists but
// cannot be read must print the ERROR sentinel, not an empty hash, so the
// parser can tell it apart from MISSING.
func TestAgentConfigHashScriptReportsHashFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read mode-000 files")
	}
	home := t.TempDir()
	agentDir := filepath.Join(home, ".pi", "agent")
	skillsDir := filepath.Join(agentDir, "skills")
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(agentDir, "config.json")
	if err := os.WriteFile(configPath, []byte("{}"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(skillsDir, 0o000); err != nil {
		t.Fatal(err)
	}
	defer func() {
		os.Chmod(configPath, 0o644)
		os.Chmod(skillsDir, 0o755)
	}()

	agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"config.json", "skills"}}
	script := agentConfigHashScript(agent)
	cmd := exec.Command("bash", "-lc", "HOME="+shellEscape(home)+"; "+script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script failed: %v\n%s", err, out)
	}
	got := parseAgentConfigOutput(string(out))
	for _, path := range []string{"config.json", "skills"} {
		if got[path] != agentConfigHashError {
			t.Fatalf("%s = %q, want %s (output %q)", path, got[path], agentConfigHashError, out)
		}
	}
}

// TestAgentConfigHashScriptIsLocationIndependent is the proof the review
// asked for: a directory's hash must depend on its contents, not on where
// the directory lives. Two identical trees under different homes must hash
// the same, and changing one file must change the hash.
func TestAgentConfigHashScriptIsLocationIndependent(t *testing.T) {
	hashFor := func(home string) string {
		t.Helper()
		agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"skills"}}
		script := agentConfigHashScript(agent)
		cmd := exec.Command("bash", "-lc", "HOME="+shellEscape(home)+"; "+script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("script failed for %s: %v\n%s", home, err, out)
		}
		got := parseAgentConfigOutput(string(out))
		if got["skills"] == "" {
			t.Fatalf("skills not hashed for %s: %q", home, out)
		}
		return got["skills"]
	}

	homeA := t.TempDir()
	homeB := t.TempDir()
	for _, home := range []string{homeA, homeB} {
		dir := filepath.Join(home, ".pi", "agent", "skills")
		if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "sub", "a.md"), []byte("hello\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	a, b := hashFor(homeA), hashFor(homeB)
	if a != b {
		t.Fatalf("identical trees hashed differently: %s vs %s", a, b)
	}

	if err := os.WriteFile(filepath.Join(homeB, ".pi", "agent", "skills", "sub", "a.md"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c := hashFor(homeB); c == a {
		t.Fatalf("changing a file did not change the hash: %s", c)
	}
}

// TestCheckAgentConfigDriftSkipsFailedMachine: a machine whose live probe
// already failed is left out of the comparison rather than hashed again.
// It must contribute no findings (not even missing) and no problems - the
// live report already says the machine is unreachable.
func TestCheckAgentConfigDriftSkipsFailedMachine(t *testing.T) {
	origin := "ssh"
	d := &config.Doc{
		Config: &config.Config{
			Machines: map[string]config.Machine{
				"down": {Origin: &origin, Components: []string{"pi"}},
				"up":   {Origin: &origin, Components: []string{"pi"}},
			},
		},
		Components: map[string]*config.Component{
			"pi": {Name: "pi", Agent: &config.AgentContract{
				ConfigDir:     "~/.pi/agent",
				PortablePaths: []string{"config.json"},
			}},
		},
	}

	r, err := checkAgentConfigDrift(d, "", map[string]bool{"down": true, "up": true})
	if err != nil {
		t.Fatal(err)
	}
	if r.Has() || len(r.Problems) != 0 {
		t.Fatalf("skipped machines produced findings/problems: %+v", r)
	}
}
