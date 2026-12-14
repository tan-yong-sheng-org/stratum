package status

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The generated-script tests: what the remote probe actually runs, and
// what it prints.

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
	// The PROBE expression has to expand; the LABEL is a literal key and
	// must not. Check the probe argument on its own so the label, which
	// legitimately spells "$HOME" literally, is not mistaken for it.
	for _, p := range []string{"dotfiles", ".pi/agent/config.json"} {
		want := fmt.Sprintf(`"$HOME"'/%s'`, p)
		if !strings.Contains(script, want) {
			t.Errorf("probe path %q is not emitted with an expandable $HOME:\n%s", want, script)
		}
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
	// The label is the canonical key: one spelling for the probe, the
	// exclusion test and the hash map.
	for _, want := range []string{`'$HOME/.pi/agent/weird"name'`, `'$HOME/.pi/agent/cost$HOME'`} {
		if !strings.Contains(script, want) {
			t.Errorf("label %s is not the canonical key, single-quoted:\n%s", want, script)
		}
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

// loginShellEnv is the environment for running the probe the way the
// remote does, through `bash -lc`.
//
// HOME is set for the shell itself, and the stub directory is put on the
// PATH in the environment and again in ~/.profile. A login shell sources
// the profile files after its environment, and a Debian-style
// /etc/profile resets PATH; ~/.profile is what runs after it, so the stub
// is still ahead of the real tool whichever profile files exist.
func loginShellEnv(t *testing.T, home, binDir string) []string {
	t.Helper()
	if binDir != "" {
		profile := "export PATH=" + shellEscape(binDir) + ":$PATH\n"
		if err := os.WriteFile(filepath.Join(home, ".profile"), []byte(profile), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "PATH=") {
			continue
		}
		env = append(env, kv)
	}
	path := os.Getenv("PATH")
	if binDir != "" {
		path = binDir + string(os.PathListSeparator) + path
	}
	return append(env, "HOME="+home, "PATH="+path)
}

// TestAgentConfigHashScriptReportsADirectoryHashFailure: the directory
// branch is the one the shipped portable paths use (skills/, extensions/),
// and its pipeline's status used to be cut's, so a failing sha256sum still
// left the digest of empty input - a real, well-formed hash that compares
// equal across equally broken machines. The failure must reach ERROR, and
// the same tree must still hash for real when the digest tool works, so
// the assertion cannot be satisfied by a fixture that never hashes.
func TestAgentConfigHashScriptReportsADirectoryHashFailure(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, ".pi", "agent", "skills")
	if err := os.MkdirAll(filepath.Join(skills, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "sub", "a.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"skills"}}
	const key = "$HOME/.pi/agent/skills"
	run := func(env []string) string {
		t.Helper()
		cmd := exec.Command("bash", "-lc", agentConfigHashScript(agent))
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("script failed: %v\n%s", err, out)
		}
		return parseAgentConfigOutput(string(out))[key]
	}

	// The healthy control runs first, before any stub exists.
	if got := run(loginShellEnv(t, home, "")); got == agentConfigHashError || got == "" {
		t.Fatalf("a healthy directory hashed as %q", got)
	}

	binDir := filepath.Join(home, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The stub fails only when it is asked to hash a file, which is what
	// the find walk does. The digest of that walk's output takes no
	// arguments and still works, so the directory branch is left with a
	// well-formed digest of empty input unless the failure is caught -
	// the exact shape a partial read produces on a real machine.
	realDigest, err := exec.LookPath("sha256sum")
	if err != nil {
		t.Skipf("sha256sum is not available: %v", err)
	}
	stub := filepath.Join(binDir, "sha256sum")
	body := "#!/bin/sh\n" +
		"if [ \"$#\" -gt 0 ]; then echo 'sha256sum: cannot read' >&2; exit 1; fi\n" +
		"exec " + shellEscape(realDigest) + " \"$@\"\n"
	if err := os.WriteFile(stub, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	useTrustedHashTool(t, stub, filepath.Join(binDir, "shasum"))
	if got := run(loginShellEnv(t, home, binDir)); got != agentConfigHashError {
		t.Fatalf("directory with a failing digest = %q, want %s", got, agentConfigHashError)
	}
}

// TestAgentConfigHashScriptReportsHashFailure: a path that exists but
// cannot be hashed must print the ERROR sentinel, not an empty hash, so the
// parser can tell it apart from MISSING.
//
// The failure is injected with a sha256sum stub on the PATH rather than
// with a mode-000 file. A mode-000 file is unreadable for uid 1000 but
// perfectly readable for root, so a fixture built that way has to skip
// under root - and root is where the container runners are, which is
// exactly where the failure path most needs exercising.
func TestAgentConfigHashScriptReportsHashFailure(t *testing.T) {
	home := t.TempDir()
	agentDir := filepath.Join(home, ".pi", "agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Both paths are plain files with ordinary permissions, so the only
	// thing that can make them fail to hash is the stub.
	for _, name := range []string{"config.json", "skills"} {
		if err := os.WriteFile(filepath.Join(agentDir, name), []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A digest tool that always fails, ahead of the real one on the PATH.
	binDir := filepath.Join(home, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	stub := filepath.Join(binDir, "sha256sum")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho 'sha256sum: cannot read' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	useTrustedHashTool(t, stub, filepath.Join(binDir, "shasum"))

	agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"config.json", "skills"}}
	cmd := exec.Command("bash", "-lc", agentConfigHashScript(agent))
	cmd.Env = loginShellEnv(t, home, binDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script failed: %v\n%s", err, out)
	}
	got := parseAgentConfigOutput(string(out))
	for _, path := range []string{"$HOME/.pi/agent/config.json", "$HOME/.pi/agent/skills"} {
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
		const key = "$HOME/.pi/agent/skills"
		if got[key] == "" {
			t.Fatalf("skills not hashed for %s: %q", home, out)
		}
		return got[key]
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
//
// The test drives a REAL local origin adapter, so one machine is probed
// and hashed while the other is skipped. If the skip ever took the
// healthy machine with it, the healthy machine's hash would be missing
// and the test would fail: the comparison would find drift against the
// origin's own baseline.
func TestCheckAgentConfigDriftSkipsFailedMachine(t *testing.T) {
	home := t.TempDir()
	agentDir := filepath.Join(home, ".pi", "agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "local"

[machines.up]
origin = "work"
components = ["pi"]

[machines.down]
origin = "work"
components = ["pi"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
cli = "local"
verbs = ["exists"]
`)
	// The adapter runs the probe locally, in the home directory the
	// fixture prepared. A real hash comes back, so the healthy machine
	// is genuinely compared.
	write(t, filepath.Join(dir, "origins", "local", "origin.sh"), "#!/bin/sh\n"+
		"if [ \"$1\" = exec ]; then\n"+
		"  shift 3\n"+
		"  export HOME="+shellEscape(home)+"\n"+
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
portable_paths = ["config.json"]
`)
	// The origin lookup reads auth.json even when the origin needs no
	// credential, so the file has to exist.
	write(t, filepath.Join(dir, "auth.json"), `{"secrets":{},"origins":{}}`)

	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Only "up" is skipped as failed. "down" is healthy and must be
	// hashed, so the comparison has something to work with.
	r, err := checkAgentConfigDrift(d, "", map[string]bool{"down": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Problems) != 0 {
		t.Fatalf("skipped machines produced problems: %v", r.Problems)
	}
	// A match is not drift: the healthy machine was hashed and agreed
	// with the reference.
	if r.Drifted() {
		t.Fatalf("skipped machines produced drift: %+v", r.Findings)
	}
	// The healthy machine really was hashed: it produced a finding, so
	// the hash did not come back empty.
	found := false
	for _, f := range r.Findings {
		if f.Machine == "up" && f.Hash != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the healthy machine was not hashed: %+v", r.Findings)
	}
	// The skipped machine must contribute NOTHING. The adapter exports
	// the same home for every machine, so without the skip guard "down"
	// would hash to the identical digest: two matching findings, no
	// problems and no drift, and every check above would still pass. The
	// guard this test is named after is only covered by counting the
	// findings.
	if len(r.Findings) != 1 {
		t.Fatalf("expected one finding for the healthy machine only, got %d: %+v",
			len(r.Findings), r.Findings)
	}
	for _, f := range r.Findings {
		if f.Machine == "down" {
			t.Fatalf("the skipped machine contributed a finding: %+v", f)
		}
	}
}

// TestCheckAgentConfigDriftHashesTheHealthyMachine is the CONTROL for the
// skip test above: with no machine skipped, the healthy machine's file
// must actually be hashed and compared. Without it, a skip-everything
// bug would make the skip test pass while nothing was ever hashed.
func TestCheckAgentConfigDriftHashesTheHealthyMachine(t *testing.T) {
	home := t.TempDir()
	agentDir := filepath.Join(home, ".pi", "agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "local"

[machines.up]
origin = "work"
components = ["pi"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
cli = "local"
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.sh"), "#!/bin/sh\n"+
		"if [ \"$1\" = exec ]; then\n"+
		"  shift 3\n"+
		"  export HOME="+shellEscape(home)+"\n"+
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
portable_paths = ["config.json"]
`)
	// The origin lookup reads auth.json even when the origin needs no
	// credential, so the file has to exist.
	write(t, filepath.Join(dir, "auth.json"), `{"secrets":{},"origins":{}}`)

	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	r, err := checkAgentConfigDrift(d, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	// The machine was probed and hashed: no problems, and the file was
	// found (a missing file would have produced a finding).
	if len(r.Problems) != 0 {
		t.Fatalf("the healthy machine produced problems: %v", r.Problems)
	}
	if r.Drifted() {
		t.Fatalf("the healthy machine produced drift: %+v", r.Findings)
	}
	// The control: the healthy machine was hashed and the hash came
	// back. Without this, a skip-everything bug would make both tests
	// pass while nothing was ever hashed.
	if len(r.Findings) == 0 {
		t.Fatalf("the healthy machine produced no finding, so nothing was hashed: %+v", r)
	}
	for _, f := range r.Findings {
		if f.Machine != "up" || f.Hash == "" {
			t.Fatalf("the healthy machine was not hashed: %+v", r.Findings)
		}
	}
}

// agentDriftFixture builds a kit with one local origin whose adapter runs the
// probe in a given home directory, so the hash probe really runs and the
// comparison really compares.

// TestAgentConfigHashScriptFallsBackToShasum: the probe must not assume
// GNU coreutils. On a host without sha256sum (macOS, BSD, minimal
// images) the directory walk failed under pipefail and the file branch
// came back empty, so every portable path reported the ERROR sentinel
// and the machine was skipped from the drift comparison entirely - the
// fleet report then said nothing about it while looking healthy.
//
// The fallback is the one the repo's own installers use
// (config/components/magpie/install.sh): shasum -a 256.
func TestAgentConfigHashScriptFallsBackToShasum(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, ".pi", "agent", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"skills"}}
	script := agentConfigHashScript(agent)
	const key = "$HOME/.pi/agent/skills"
	run := func(env []string) string {
		t.Helper()
		cmd := exec.Command("bash", "-lc", script)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("script failed: %v\n%s", err, out)
		}
		return parseAgentConfigOutput(string(out))[key]
	}

	// The healthy control runs first, before any stub exists.
	healthy := run(loginShellEnv(t, home, ""))
	if healthy == agentConfigHashError || healthy == "" {
		t.Fatalf("a healthy directory hashed as %q", healthy)
	}

	realDigest, err := exec.LookPath("sha256sum")
	if err != nil {
		t.Skipf("sha256sum is not available: %v", err)
	}

	// A PATH that holds every tool the probe needs EXCEPT sha256sum.
	// The tools are symlinked into the stub directory so the probe
	// still finds them; sha256sum is deliberately absent, which is the
	// state of a host without GNU coreutils.
	binDir := filepath.Join(home, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"sh", "find", "sort", "cut"} {
		real, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not available: %v", tool, err)
		}
		if err := os.Symlink(real, filepath.Join(binDir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	// The shasum stand-in computes the same digest with the real
	// sha256sum, so its output is comparable with the healthy control.
	shasum := filepath.Join(binDir, "shasum")
	body := "#!/bin/sh\n" +
		"if [ \"$1\" = \"-a\" ]; then shift 2; fi\n" +
		"exec " + shellEscape(realDigest) + " \"$@\"\n"
	if err := os.WriteFile(shasum, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	// The probe runs a TRUSTED ABSOLUTE tool, so a host without
	// GNU coreutils is modelled by pointing the trusted sha256sum list
	// at a path that does not exist - the tool is genuinely absent, and
	// the probe has to fall through to the trusted shasum.
	//
	// The PATH is not what decides this any more: the stub directory is
	// still put on PATH so the probe finds sh, find, sort and cut.
	useTrustedHashTool(t, filepath.Join(binDir, "sha256sum-absent"), shasum)

	// The login shell sources the system profile, which resets PATH, so
	// the stub directory is put on PATH by the profile in the home
	// directory - the file that runs last.
	profile := "export PATH=" + shellEscape(binDir) + "\n"
	if err := os.WriteFile(filepath.Join(home, ".profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "PATH=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+home, "PATH="+binDir)

	got := run(env)
	if got == agentConfigHashError || got == "" {
		t.Fatalf("the probe reported %q with no sha256sum available, want a real digest", got)
	}
	if got != healthy {
		t.Fatalf("the fallback digest %q differs from the healthy control %q", got, healthy)
	}
}

// TestAgentConfigHashScriptIgnoresAPathShadowedHashTool: the digest
// tool must be found at a TRUSTED ABSOLUTE path, not by name.
//
// A name-resolved sha256sum is whatever the caller's PATH finds first.
// The PATH is not always the operator's: config/components/magpie/install.sh
// prepends $HOME/.local/bin, which the operator owns, and the probe runs
// as the invoking user. A tool found that way reports whatever it likes,
// so the digest it produces is the operator's, not the file's - a tampered
// file hashes to the value the operator chose, and the drift comparison
// compares that against the fleet's expected value and calls it drifted.
//
// The test puts a sha256sum on PATH that returns a fixed, wrong digest,
// and the probe must not use it: the digest has to be the real one,
// computed by the trusted tool.
func TestAgentConfigHashScriptIgnoresAPathShadowedHashTool(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, ".pi", "agent", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "hello\n"
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"skills"}}
	script := agentConfigHashScript(agent)
	const key = "$HOME/.pi/agent/skills"
	run := func(env []string) string {
		t.Helper()
		cmd := exec.Command("bash", "-lc", script)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("script failed: %v\n%s", err, out)
		}
		return parseAgentConfigOutput(string(out))[key]
	}

	// The healthy control runs first, before any stub exists.
	healthy := run(loginShellEnv(t, home, ""))
	if healthy == agentConfigHashError || healthy == "" {
		t.Fatalf("a healthy directory hashed as %q", healthy)
	}

	// The trusted tool is pinned to the real sha256sum, so this test
	// measures the SHADOWING and not where the host happens to keep
	// its digest tool.
	realDigest, err := exec.LookPath("sha256sum")
	if err != nil {
		t.Skipf("sha256sum is not available: %v", err)
	}
	useTrustedHashTool(t, realDigest, filepath.Join(home, "absent-shasum"))

	// The stub directory holds a sha256sum that always reports the
	// same wrong digest. It is FIRST on PATH, so a name-resolved lookup
	// finds it.
	binDir := filepath.Join(home, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"sh", "find", "sort", "cut"} {
		real, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not available: %v", tool, err)
		}
		if err := os.Symlink(real, filepath.Join(binDir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	const shadowDigest = "0000000000000000000000000000000000000000000000000000000000000000"
	// The stub behaves like sha256sum: with file arguments it reports
	// one line per file, and with none it READS ALL OF STDIN - which is
	// how the directory branch uses it. The stdin drain matters: a stub
	// that exits without reading leaves the writer with a SIGPIPE, and
	// the pipeline's own status is what the probe reads, so the
	// fixture would report a pipeline failure instead of the shadowed
	// digest it is meant to show.
	stub := "#!/bin/sh\n" +
		"if [ $# -gt 0 ]; then\n" +
		"  for f in \"$@\"; do echo " + shadowDigest + "  $f; done\n" +
		"else\n" +
		"  while IFS= read -r _line; do :; done\n" +
		"  echo " + shadowDigest + "  -\n" +
		"fi\n"
	if err := os.WriteFile(filepath.Join(binDir, "sha256sum"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	// A shasum stub too, so the fallback branch cannot be reached by
	// accident and reported as the shadowed value.
	shasumStub := "#!/bin/sh\n" +
		"if [ \"$1\" = \"-a\" ]; then shift 2; fi\n" +
		"if [ $# -gt 0 ]; then\n" +
		"  for f in \"$@\"; do echo " + shadowDigest + "  $f; done\n" +
		"else\n" +
		"  while IFS= read -r _line; do :; done\n" +
		"  echo " + shadowDigest + "  -\n" +
		"fi\n"
	if err := os.WriteFile(filepath.Join(binDir, "shasum"), []byte(shasumStub), 0o755); err != nil {
		t.Fatal(err)
	}

	// The login shell sources the system profile, which resets PATH, so
	// the stub directory is put on PATH by the profile in the home
	// directory - the file that runs last.
	profile := "export PATH=" + shellEscape(binDir) + "\n"
	if err := os.WriteFile(filepath.Join(home, ".profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "PATH=") {
			continue
		}
	}
	env = append(env, "HOME="+home, "PATH="+binDir)

	got := run(env)
	if got == shadowDigest {
		t.Fatalf("the probe used the sha256sum found on PATH: the digest %q is the shadowed one", got)
	}
	if got != healthy {
		t.Fatalf("the digest %q differs from the healthy control %q: the probe did not use the trusted tool", got, healthy)
	}
}

// useTrustedHashTool points the probe's trusted digest-tool list at a
// fixture, and restores the real lists when the test ends.
//
// The probe runs a TRUSTED ABSOLUTE tool, not the one PATH would name,
// so a fixture that injects a failure through PATH no longer reaches the
// stage it is meant to exercise. This helper replaces the tool the probe
// runs, which is the same stage from the other side: the script is built
// in this process, so the list it names is the list that runs.
func useTrustedHashTool(t *testing.T, sha256Path, shasumPath string) {
	t.Helper()
	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
	})
	hashToolTrustedSHA256 = []string{sha256Path}
	hashToolTrustedShasum = []string{shasumPath}
}

// TestAgentConfigHashScriptRefusesAUserWritableNameResolvedHashTool:
// the name-resolved fallback may only run a tool the invoking user
// CANNOT write.
//
// The trusted absolute list covers every host that keeps its digest tool
// in the usual place. A host that keeps it elsewhere reaches the
// name-resolved fallback, and there the PATH decides - and the PATH is
// not always the operator's: config/components/magpie/install.sh
// prepends $HOME/.local/bin, which the operator owns, and the probe
// runs as the invoking user. A tool the user can write reports whatever
// it likes, so the digest it produces is the user's, not the file's.
//
// The probe must refuse that tool rather than run it: a digest from an
// untrusted tool is worse than no digest, because no digest is the
// ERROR sentinel and the machine is reported as unhashable, while a
// wrong digest is a confident answer.
func TestAgentConfigHashScriptRefusesAUserWritableNameResolvedHashTool(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, ".pi", "agent", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	agent := &config.AgentContract{ConfigDir: "$HOME/.pi/agent", PortablePaths: []string{"skills"}}
	const key = "$HOME/.pi/agent/skills"
	run := func(env []string) string {
		t.Helper()
		cmd := exec.Command("bash", "-lc", agentConfigHashScript(agent))
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("script failed: %v\n%s", err, out)
		}
		return parseAgentConfigOutput(string(out))[key]
	}

	// The healthy control runs first, before any stub exists.
	healthy := run(loginShellEnv(t, home, ""))
	if healthy == agentConfigHashError || healthy == "" {
		t.Fatalf("a healthy directory hashed as %q", healthy)
	}

	// The host has no digest tool at a trusted path, so the probe has
	// to fall back to the name-resolved lookup.
	useTrustedHashTool(t, filepath.Join(home, "absent-sha256sum"), filepath.Join(home, "absent-shasum"))

	binDir := filepath.Join(home, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"sh", "find", "sort", "cut"} {
		real, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not available: %v", tool, err)
		}
		if err := os.Symlink(real, filepath.Join(binDir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	const shadowDigest = "0000000000000000000000000000000000000000000000000000000000000000"
	stub := "#!/bin/sh\n" +
		"if [ $# -gt 0 ]; then\n" +
		"  for f in \"$@\"; do echo " + shadowDigest + "  $f; done\n" +
		"else\n" +
		"  while IFS= read -r _line; do :; done\n" +
		"  echo " + shadowDigest + "  -\n" +
		"fi\n"
	for _, name := range []string{"sha256sum", "shasum"} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	profile := "export PATH=" + shellEscape(binDir) + "\n"
	if err := os.WriteFile(filepath.Join(home, ".profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "PATH=") {
			continue
		}
	}
	env = append(env, "HOME="+home, "PATH="+binDir)

	got := run(env)
	if got == shadowDigest {
		t.Fatalf("the probe ran the user-writable sha256sum found on PATH: the digest %q is the shadowed one", got)
	}
	if got == healthy {
		t.Fatalf("the probe reported the healthy digest %q, so it ran a tool it should have refused", got)
	}
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with only a user-writable digest tool, want %s", got, agentConfigHashError)
	}
}
