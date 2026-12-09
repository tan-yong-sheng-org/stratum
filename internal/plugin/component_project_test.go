package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component's project.sh decides whether a declared workspace
// root becomes a project on the server. There is no `t3 project list`,
// so idempotency rides on upstream's "already exists" error - a second
// deploy must converge, not fail. These tests run the real script
// against a fake t3 CLI so the contract is enforced by the script
// itself.

// projectScript returns the path of the t3 component's project script.
func projectScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/t3/project.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 project script is not present: %v", err)
	}
	return script
}

// projectFixture is a fake t3 CLI plus a workspace dir, ready for
// project.sh to run against. The shim's `project add` exit code and
// output come from FAKE_ADD_RC / FAKE_ADD_OUT env vars, and every call
// is appended to args.log.
type projectFixture struct {
	dir     string
	script  string
	ws      string
	argsLog string
}

func newProjectFixture(t *testing.T) *projectFixture {
	t.Helper()
	f := &projectFixture{dir: t.TempDir(), script: projectScript(t)}
	f.ws = filepath.Join(f.dir, "workspace")
	if err := os.MkdirAll(f.ws, 0o755); err != nil {
		t.Fatal(err)
	}
	f.argsLog = filepath.Join(f.dir, "args.log")
	shim := filepath.Join(f.dir, "t3")
	body := `#!/usr/bin/env bash
if [ "$1" = "project" ] && [ "$2" = "add" ]; then
  printf '%s\n' "$*" >> "` + f.argsLog + `"
  printf '%s\n' "${FAKE_ADD_OUT:-added}"
  exit "${FAKE_ADD_RC:-0}"
fi
exit 2
`
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return f
}

// run executes project.sh with the given env on top of the fixture's
// fake t3 and returns stdout, stderr and the exit code.
func (f *projectFixture) run(t *testing.T, extraEnv map[string]string) (string, string, int) {
	t.Helper()
	// The env is built as one map and rendered once: a duplicated
	// variable would let the last copy win, and the fixture's PATH (the
	// fake t3) must not be lost to a caller's own PATH.
	env := map[string]string{
		"PATH": f.dir + ":" + os.Getenv("PATH"),
		"HOME": f.dir,
	}
	for k, v := range extraEnv {
		env[k] = v
	}
	if p, ok := extraEnv["PATH"]; ok {
		// The caller's PATH is a PREFIX of shims, not a whole PATH: the
		// fake t3 has to come before the host's own PATH, or the real
		// t3 on the machine would be found instead of the shim.
		env["PATH"] = p + ":" + f.dir + ":" + os.Getenv("PATH")
	}
	cmd := exec.Command("bash", f.script)
	// The PATH of the base environment is dropped: a duplicated
	// variable would let the first copy win, and the real t3 on the
	// host would be found instead of the fixture's shim.
	cmd.Env = nil
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "PATH=") {
			continue
		}
		cmd.Env = append(cmd.Env, e)
	}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run project.sh: %v", err)
		}
		code = exitErr.ExitCode()
	}
	return stdout.String(), stderr.String(), code
}

// addedArgs returns the args the shim recorded for `project add`, or ""
// when t3 was never called.
func (f *projectFixture) addedArgs(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.argsLog)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func TestProjectScriptNoDeclarationDoesNothing(t *testing.T) {
	f := newProjectFixture(t)
	stdout, _, code := f.run(t, nil)
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(stdout, "no project_path declared") {
		t.Fatalf("stdout = %q, want the no-declaration note", stdout)
	}
	if got := f.addedArgs(t); got != "" {
		t.Fatalf("t3 was called with %q, want no call", got)
	}
}

func TestProjectScriptAddsTheDeclaredPath(t *testing.T) {
	f := newProjectFixture(t)
	stdout, _, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": f.ws,
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(stdout, "project registered: "+f.ws) {
		t.Fatalf("stdout = %q, want the registered note", stdout)
	}
	if got := f.addedArgs(t); got != "project add "+f.ws {
		t.Fatalf("t3 args = %q, want %q", got, "project add "+f.ws)
	}
}

func TestProjectScriptTreatsAlreadyExistsAsSuccess(t *testing.T) {
	// The second deploy: upstream refuses the duplicate, and that refusal
	// is the desired end state - the project is registered.
	f := newProjectFixture(t)
	stdout, _, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": f.ws,
		"FAKE_ADD_RC":                    "1",
		"FAKE_ADD_OUT":                   "An active project already exists for '" + f.ws + "'.",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0 - already-exists must converge", code)
	}
	if !strings.Contains(stdout, "already registered") {
		t.Fatalf("stdout = %q, want the already-registered note", stdout)
	}
}

func TestProjectScriptFailsOnARealAddFailure(t *testing.T) {
	f := newProjectFixture(t)
	_, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": f.ws,
		"FAKE_ADD_RC":                    "1",
		"FAKE_ADD_OUT":                   "ServerOwnsDatabaseError: the database is locked",
	})
	if code == 0 {
		t.Fatal("exit = 0, want non-zero on a real add failure")
	}
	if !strings.Contains(stderr, "t3 project add failed") {
		t.Fatalf("stderr = %q, want the failure message", stderr)
	}
}

func TestProjectScriptFailsWhenThePathIsMissing(t *testing.T) {
	f := newProjectFixture(t)
	missing := filepath.Join(f.dir, "no-such-dir")
	_, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": missing,
	})
	if code == 0 {
		t.Fatal("exit = 0, want non-zero for a missing project path")
	}
	if !strings.Contains(stderr, "does not exist") {
		t.Fatalf("stderr = %q, want the missing-path message", stderr)
	}
	if got := f.addedArgs(t); got != "" {
		t.Fatalf("t3 was called with %q, want no call for a missing path", got)
	}
}

func TestProjectScriptPassesTitleAndTracks(t *testing.T) {
	f := newProjectFixture(t)
	trackA := filepath.Join(f.dir, "extra-a")
	trackB := filepath.Join(f.dir, "extra b") // a space, to prove paths survive
	for _, d := range []string{trackA, trackB} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_, _, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH":   f.ws,
		"STRATUM_COMPONENT_PROJECT_TITLE":  "My Project",
		"STRATUM_COMPONENT_PROJECT_TRACKS": trackA + "," + trackB,
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	// The shim logs "$*", which collapses the quoted args; compare on the
	// pieces that matter instead of exact spacing.
	got := f.addedArgs(t)
	for _, piece := range []string{"project add " + f.ws, "--title My Project", "--track " + trackA, "--track " + trackB} {
		if !strings.Contains(got, piece) {
			t.Fatalf("t3 args = %q, want it to contain %q", got, piece)
		}
	}
}

func TestProjectScriptFailsOnAMissingTrack(t *testing.T) {
	f := newProjectFixture(t)
	_, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH":   f.ws,
		"STRATUM_COMPONENT_PROJECT_TRACKS": filepath.Join(f.dir, "no-such-track"),
	})
	if code == 0 {
		t.Fatal("exit = 0, want non-zero for a missing track")
	}
	if !strings.Contains(stderr, "does not exist") {
		t.Fatalf("stderr = %q, want the missing-track message", stderr)
	}
	if got := f.addedArgs(t); got != "" {
		t.Fatalf("t3 was called with %q, want no call for a missing track", got)
	}
}

func TestProjectScriptExpandsTildeInPath(t *testing.T) {
	// HOME is the fixture dir, so ~/workspace is the workspace.
	f := newProjectFixture(t)
	_, _, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": "~/workspace",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	// The script expands ~ before calling t3, so the arg is absolute.
	if got := f.addedArgs(t); got != "project add "+f.ws {
		t.Fatalf("t3 args = %q, want the expanded path %q", got, f.ws)
	}
}

// An "already exists" that names a DIFFERENT path means the server still
// serves the old project. Reporting success there would hide a
// declaration that did not take effect, so the message has to name the
// declared path.
func TestProjectScriptFailsWhenAlreadyExistsNamesAnotherPath(t *testing.T) {
	f := newProjectFixture(t)
	other := filepath.Join(f.dir, "other-workspace")
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": f.ws,
		"FAKE_ADD_RC":                    "1",
		"FAKE_ADD_OUT":                   "An active project already exists for '" + other + "'.",
	})
	if code == 0 {
		t.Fatalf("exit = 0, want a failure; stdout = %q", stdout)
	}
	if !strings.Contains(stderr, "t3 project add failed") {
		t.Fatalf("stderr = %q, want the add failure", stderr)
	}
	if strings.Contains(stdout, "already registered") {
		t.Fatalf("stdout = %q, want no success note", stdout)
	}
}

// An "already exists" that names the declared path IS the desired end
// state, so it succeeds.
func TestProjectScriptAcceptsAlreadyExistsForTheDeclaredPath(t *testing.T) {
	f := newProjectFixture(t)
	stdout, _, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": f.ws,
		"FAKE_ADD_RC":                    "1",
		"FAKE_ADD_OUT":                   "An active project already exists for '" + f.ws + "'.",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q", code, stdout)
	}
	if !strings.Contains(stdout, "project already registered: "+f.ws) {
		t.Fatalf("stdout = %q, want the already-registered note", stdout)
	}
}

// Upstream does not apply a new title or a new track to a project that
// is already registered. The script cannot make that happen, so it has
// to say that the declarations were not applied instead of letting the
// operator believe they are.
func TestProjectScriptWarnsThatTracksWereNotApplied(t *testing.T) {
	f := newProjectFixture(t)
	track := filepath.Join(f.dir, "shared")
	if err := os.MkdirAll(track, 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH":   f.ws,
		"STRATUM_COMPONENT_PROJECT_TRACKS": track,
		"FAKE_ADD_RC":                      "1",
		"FAKE_ADD_OUT":                     "An active project already exists for '" + f.ws + "'.",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q", code, stdout)
	}
	if !strings.Contains(stderr, "NOT applied") {
		t.Fatalf("stderr = %q, want the warning that the tracks were not applied", stderr)
	}
}

// A bare ~ is the home directory. Upstream expands it, so the existence
// check has to as well or a valid declaration is rejected.
func TestProjectScriptExpandsABareTilde(t *testing.T) {
	f := newProjectFixture(t)
	stdout, _, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": "~",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q", code, stdout)
	}
	if got := f.addedArgs(t); got != "project add "+f.dir {
		t.Fatalf("t3 args = %q, want %q", got, "project add "+f.dir)
	}
}

// A space after the comma belongs to the separator, not to the path.
// Without a trim the tilde is no longer at the start of the value, so
// the expansion is skipped and a path that exists is rejected.
func TestProjectScriptTrimsSpaceAfterTheComma(t *testing.T) {
	f := newProjectFixture(t)
	track := filepath.Join(f.dir, "shared")
	if err := os.MkdirAll(track, 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH":   f.ws,
		"STRATUM_COMPONENT_PROJECT_TRACKS": track + ", " + track,
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q stderr = %q", code, stdout, stderr)
	}
}

// Upstream reports the project's RESOLVED root. A declaration with a
// trailing slash, or a $HOME that is a symlink, produces a different
// string than upstream echoes, so the comparison has to be against a
// resolved path too - otherwise a converged host fails the install.
func TestProjectScriptMatchesAResolvedPath(t *testing.T) {
	f := newProjectFixture(t)
	// The declared path has a trailing slash; upstream echoes the
	// resolved root without one.
	declared := f.ws + "/"
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": declared,
		"FAKE_ADD_RC":                    "1",
		"FAKE_ADD_OUT":                   "An active project already exists for '" + f.ws + "'.",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q stderr = %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "project already registered") {
		t.Fatalf("stdout = %q, want the already-registered note", stdout)
	}
}

// The path is resolved the way upstream resolves it: symlinks followed,
// trailing slashes gone. The fixture's workspace is a plain directory,
// so the symlink is what makes the two forms differ.
func TestProjectScriptResolvesASymlinkedRoot(t *testing.T) {
	f := newProjectFixture(t)
	// A link that points at the workspace.
	link := filepath.Join(f.dir, "ws-link")
	if err := os.Symlink(f.ws, link); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": link,
		"FAKE_ADD_RC":                    "1",
		// Upstream echoes the RESOLVED root, not the path that was
		// declared.
		"FAKE_ADD_OUT": "An active project already exists for '" + f.ws + "'.",
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q stderr = %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "project already registered") {
		t.Fatalf("stdout = %q, want the already-registered note", stdout)
	}
}

// A path that does not exist yet still resolves through its parent, so
// the first add of a new project is not refused by the resolution.
func TestProjectScriptResolvesAPathThatDoesNotExistYet(t *testing.T) {
	f := newProjectFixture(t)
	// A directory under the workspace that is not there yet.
	child := filepath.Join(f.ws, "new-project")
	// The script must still report the missing directory the way the
	// operator expects: by name, and as a failure.
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": child,
	})
	if code == 0 {
		t.Fatalf("exit = 0, want a failure; stdout = %q stderr = %q", stdout, stderr)
	}
	if !strings.Contains(stderr, child) {
		t.Fatalf("stderr = %q, want the missing path %q", stderr, child)
	}
}

// A host without a working realpath - macOS did not ship one for a
// long time - must still resolve the declared path to the same root
// upstream reports, or the already-exists match misses and a converged
// host fails the install.
func TestProjectScriptResolvesWithoutRealpath(t *testing.T) {
	f := newProjectFixture(t)
	// A link that points at the workspace.
	link := filepath.Join(f.dir, "ws-link")
	if err := os.Symlink(f.ws, link); err != nil {
		t.Fatal(err)
	}
	// A realpath that always fails, in a directory that comes first on
	// the PATH.
	shimDir := filepath.Join(f.dir, "no-realpath")
	if err := os.MkdirAll(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(shimDir, "realpath")
	if err := os.WriteFile(broken, []byte("#!/usr/bin/env bash\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": link,
		"FAKE_ADD_RC":                    "1",
		"FAKE_ADD_OUT":                   "An active project already exists for '" + f.ws + "'.",
		"PATH":                           shimDir,
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q stderr = %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "project already registered") {
		t.Fatalf("stdout = %q, want the already-registered note", stdout)
	}
}

// The path resolution must not lean on the GNU-only "--" operand
// separator of dirname/basename: strict BSD userland treats it as an
// operand, and a path may start with a dash. The script uses shell
// expansion instead, so no external tool decides the split.
//
// The shims are broken together with realpath: without a realpath, a
// script that split the path with dirname/basename would produce an
// empty parent and an empty tail, and the project path would collapse
// to "/" - a project registered at the root instead of the declared
// one. The declared path must still reach t3.
func TestProjectScriptResolvesWithoutDirnameOrBasename(t *testing.T) {
	f := newProjectFixture(t)
	// A shim directory whose realpath, dirname and basename all fail.
	shimDir := filepath.Join(f.dir, "no-dirname")
	if err := os.MkdirAll(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"realpath", "dirname", "basename"} {
		broken := filepath.Join(shimDir, tool)
		if err := os.WriteFile(broken, []byte("#!/usr/bin/env bash\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	stdout, stderr, code := f.run(t, map[string]string{
		"STRATUM_COMPONENT_PROJECT_PATH": f.ws,
		"PATH":                           shimDir,
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout = %q stderr = %q", code, stdout, stderr)
	}
	// The declared path must reach t3 unchanged.
	if got := f.addedArgs(t); !strings.Contains(got, f.ws) {
		t.Fatalf("t3 was called with %q, want the declared path %q", got, f.ws)
	}
}
