package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The end-to-end drift tests: they drive a REAL local origin adapter, so
// the hash probe really runs and the comparison really compares. A test
// that only exercises the pure functions cannot show that a machine was
// actually hashed.

func agentDriftFixture(t *testing.T, homes map[string]string) *config.Doc {
	t.Helper()
	dir := t.TempDir()

	var machines strings.Builder
	machines.WriteString("\n[origins.work]\ntype = \"local\"\n")
	for name, home := range homes {
		machines.WriteString("\n[machines." + name + "]\norigin = \"work\"\ncomponents = [\"pi\"]\n")
		write(t, filepath.Join(dir, "origins", "local", "homes", name), home)
	}
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"
`+machines.String())

	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
cli = "local"
verbs = ["exists"]
`)
	// The adapter picks the home directory per machine and runs the probe
	// there, so each machine hashes its own tree.
	write(t, filepath.Join(dir, "origins", "local", "origin.sh"), "#!/bin/sh\n"+
		"if [ \"$1\" = exec ]; then\n"+
		"  machine=\"$2\"\n"+
		"  shift 3\n"+
		"  export HOME=\"$(cat \"$(dirname \"$0\")/homes/$machine\")\"\n"+
		"  exec \"$@\"\n"+
		"fi\n"+
		"exit 0\n")
	if err := os.Chmod(filepath.Join(dir, "origins", "local", "origin.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"

[agent]
config_dir = "~/.pi/agent"
portable_paths = ["config.json", "skills"]
`)
	write(t, filepath.Join(dir, "auth.json"), `{"secrets":{},"origins":{}}`)

	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestAgentConfigHashesKeepsTheOtherPathsOnAFailure: one unhashable path
// must not discard the hashes of the paths that DID hash. The failed path
// is reported as a problem, and the other path is still compared.
func TestAgentConfigHashesKeepsTheOtherPathsOnAFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read mode-000 directories")
	}
	home := t.TempDir()
	agentDir := filepath.Join(home, ".pi", "agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// config.json hashes fine; skills is a directory that cannot be read.
	if err := os.WriteFile(filepath.Join(agentDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	skills := filepath.Join(agentDir, "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte("hi\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(skills, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(skills, 0o755)

	d := agentDriftFixture(t, map[string]string{"up": home})
	m := d.Config.Machines["up"]

	hashes, err := agentConfigHashes(d, "up", m, d.Components["pi"].Agent)
	if err == nil {
		t.Fatalf("a failed hash must be reported as a problem")
	}
	// The path that hashed is still there.
	if hashes["$HOME/.pi/agent/config.json"] == "" {
		t.Fatalf("the hash that succeeded was discarded: %v", hashes)
	}
}

// TestCheckAgentConfigDriftStillComparesThePathsThatHashed: with one
// machine whose skills directory cannot be read, the machine is not
// dropped: config.json is still hashed and still compared. If the failing
// path discarded the rest, the fleet would read as clean.
func TestCheckAgentConfigDriftStillComparesThePathsThatHashed(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read mode-000 directories")
	}
	homeA := t.TempDir()
	homeB := t.TempDir()
	for _, home := range []string{homeA, homeB} {
		agentDir := filepath.Join(home, ".pi", "agent")
		if err := os.MkdirAll(agentDir, 0o755); err != nil {
			t.Fatal(err)
		}
		// Same content on both machines, so config.json MATCHES.
		if err := os.WriteFile(filepath.Join(agentDir, "config.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// One machine has an unreadable skills directory.
	skills := filepath.Join(homeA, ".pi", "agent", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte("hi\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(skills, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(skills, 0o755)

	d := agentDriftFixture(t, map[string]string{"a": homeA, "b": homeB})

	r, err := checkAgentConfigDrift(d, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	// The failure is reported.
	if len(r.Problems) == 0 {
		t.Fatalf("the unhashable path was not reported: %+v", r)
	}
	// The path that hashed is still compared: there is a finding for it.
	//
	// The finding must belong to machine "a", the machine whose hash
	// failed. Machine "b" alone satisfies a path-only check, so a check
	// that does not name the machine passes even when the failing
	// machine was dropped wholesale - which is the regression this test
	// exists to catch.
	found := false
	for _, f := range r.Findings {
		if f.Machine == "a" && f.Path == "$HOME/.pi/agent/config.json" && f.Hash != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the failing machine's hashed path was not compared: %+v", r.Findings)
	}
}

// TestCheckAgentConfigDriftFindsDriftOnAHashedPath: two machines whose
// config.json differ must be reported as drift. The probe has to resolve
// the relative declaration against the config dir; probing the raw
// declaration would find no file and report MISSING instead, and a fleet
// that genuinely differs would look like a fleet of missing files.
func TestCheckAgentConfigDriftFindsDriftOnAHashedPath(t *testing.T) {
	homeA := t.TempDir()
	homeB := t.TempDir()
	for home, body := range map[string]string{homeA: "{\"a\":1}", homeB: "{\"b\":2}"} {
		agentDir := filepath.Join(home, ".pi", "agent")
		if err := os.MkdirAll(agentDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(agentDir, "config.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	d := agentDriftFixture(t, map[string]string{"a": homeA, "b": homeB})

	r, err := checkAgentConfigDrift(d, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Drifted() {
		t.Fatalf("the differing files were not reported as drift: %+v", r.Findings)
	}
	// It is a real hash comparison, not two missing files.
	//
	// Neither machine in this fixture has a skills directory, so the two
	// skills MISSING findings alone would make r.Drifted() true. The
	// count and the per-finding assertions below are what prove the
	// hashed config.json was actually compared: a regression that stops
	// comparing hashed content - agentConfigHashes dropping every digest,
	// or a machine leaving the group - leaves both of them green.
	if len(r.Findings) != 4 {
		t.Fatalf("findings = %d, want 4: %+v", len(r.Findings), r.Findings)
	}
	configFindings := 0
	for _, f := range r.Findings {
		if f.Path != "$HOME/.pi/agent/config.json" {
			continue
		}
		configFindings++
		if f.State != AgentConfigDrift {
			t.Fatalf("config.json = %q, want %q: %+v", f.State, AgentConfigDrift, r.Findings)
		}
		// Two machines that differ have no majority, so there is no fleet
		// source to converge on.
		if f.Reference != "" {
			t.Fatalf("config.json reference = %q, want none: %+v", f.Reference, r.Findings)
		}
		if f.Hash == "" {
			t.Fatalf("config.json has no hash, so it was not compared: %+v", r.Findings)
		}
	}
	if configFindings != 2 {
		t.Fatalf("config.json findings = %d, want 2: %+v", configFindings, r.Findings)
	}
}

// TestCheckAgentConfigDriftTheFailedPathNeverBecomesTheReference: the
// end-to-end guard for the ERROR sentinel. One machine's config.json
// cannot be hashed, the other two agree on a digest. The sentinel must
// not reach the comparison, or it can be voted as the fleet reference:
// the failed path would then be reported as a "match" carrying "ERROR"
// in the hash column, and the machines that did hash would be reported
// as drift against the sentinel.
//
// This runs the real probe through a real origin adapter, so the
// sentinel is produced by the script rather than injected.
func TestCheckAgentConfigDriftTheFailedPathNeverBecomesTheReference(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read mode-000 directories")
	}
	homeA := t.TempDir()
	homeB := t.TempDir()
	homeC := t.TempDir()

	// B and C agree; A's skills directory cannot be read.
	for _, home := range []string{homeA, homeB, homeC} {
		agentDir := filepath.Join(home, ".pi", "agent")
		if err := os.MkdirAll(agentDir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, home := range []string{homeB, homeC} {
		agentDir := filepath.Join(home, ".pi", "agent")
		if err := os.WriteFile(filepath.Join(agentDir, "config.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A has config.json too, but its skills directory is unreadable.
	if err := os.WriteFile(filepath.Join(homeA, ".pi", "agent", "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	skills := filepath.Join(homeA, ".pi", "agent", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte("hi\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(skills, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(skills, 0o755)

	d := agentDriftFixture(t, map[string]string{"a": homeA, "b": homeB, "c": homeC})

	r, err := checkAgentConfigDrift(d, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	// The failure is reported as a problem.
	if len(r.Problems) == 0 {
		t.Fatalf("the unhashable path was not reported: %+v", r)
	}
	// No finding may carry the sentinel, in any column.
	for _, f := range r.Findings {
		if f.Hash == agentConfigHashError {
			t.Errorf("%s reported the ERROR sentinel as its hash: %+v", f.Machine, f)
		}
		if f.Reference == agentConfigHashError {
			t.Errorf("%s took the ERROR sentinel as the fleet reference: %+v", f.Machine, f)
		}
	}
	// The failed machine's config.json hashed fine, so it IS compared. But
	// the failed SKILLS path must not appear as a finding at all: it was
	// present, so it is not missing, and nothing was compared, so it is
	// not drift.
	for _, f := range r.Findings {
		if f.Path == "$HOME/.pi/agent/skills" && f.Machine == "a" {
			t.Errorf("the failed path produced a finding: %+v", f)
		}
	}
	// The other two machines genuinely have no skills directory, so their
	// MISSING findings are correct and stay.
	missing := 0
	for _, f := range r.Findings {
		if f.Path == "$HOME/.pi/agent/skills" && f.State == AgentConfigMissing {
			missing++
		}
	}
	if missing != 2 {
		t.Errorf("expected two missing findings for the machines without a skills "+
			"directory, got %d: %+v", missing, r.Findings)
	}
	// No machine may report drift against a sentinel, and the three
	// machines that hashed config.json must all agree.
	for _, f := range r.Findings {
		if f.Path == "$HOME/.pi/agent/config.json" && f.State != AgentConfigMatch {
			t.Errorf("%s reported %s for config.json: %+v", f.Machine, f.State, f)
		}
	}
}
