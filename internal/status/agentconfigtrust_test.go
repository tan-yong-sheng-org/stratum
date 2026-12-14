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

// The trust rule for the digest tool.
//
// The rule exists because a digest tool the CALLER can replace decides
// what the drift report says. A tool that reports whatever it likes
// makes a tampered file hash to the value the attacker chose, and the
// comparison then calls a tampered file clean.
//
// So the tool is trusted by OWNERSHIP and CONTAINMENT:
//
//   - the resolved target is a regular file;
//   - the resolved target's owner and the path's own owner are the
//     reference principal (the owner of / as the target namespace sees
//     it), or a test's explicitly trusted extra owner;
//   - the tool is not group or other writable;
//   - the containing directories are owned by a trusted owner and not
//     group or other writable;
//   - the caller is not the reference principal;
//   - the checked path is the executed path.
//
// Every negative test below runs the HEALTHY control FIRST, before the
// fixture exists, so a passing negative test cannot be explained by a
// probe that never hashed anything. And every one of them asserts the
// ERROR sentinel, because a wrong digest is a confident answer and no
// digest is the honest one.

// trustFixture is a directory holding a digest-tool fixture and the
// tree the probe hashes.
type trustFixture struct {
	home    string
	binDir  string
	skills  string
	agent   *config.AgentContract
	envFn   func() []string
	stderr  *strings.Builder
	healthy string
}

const trustKey = "$HOME/.pi/agent/skills"

// newTrustFixture builds the fixture and runs the healthy control.
func newTrustFixture(t *testing.T) *trustFixture {
	t.Helper()
	home := t.TempDir()
	skills := filepath.Join(home, ".pi", "agent", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "a.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := &trustFixture{
		home:   home,
		binDir: filepath.Join(home, "fakebin"),
		skills: skills,
		agent: &config.AgentContract{
			ConfigDir:     "$HOME/.pi/agent",
			PortablePaths: []string{"skills"},
		},
	}
	if err := os.MkdirAll(f.binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The healthy control runs before any stub exists, with the REAL
	// trusted tool.
	f.healthy = f.run(t)
	if f.healthy == agentConfigHashError || f.healthy == "" {
		t.Fatalf("a healthy directory hashed as %q", f.healthy)
	}
	return f
}

// run executes the probe script the way the remote does and returns the
// digest it reported for the skills path, plus its stderr.
func (f *trustFixture) run(t *testing.T) string {
	t.Helper()
	var stderr strings.Builder
	cmd := exec.Command("bash", "-lc", agentConfigHashScript(f.agent))
	cmd.Env = loginShellEnv(t, f.home, "")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("the probe script failed: %v\n%s", err, stderr.String())
	}
	f.stderr = &stderr
	return parseAgentConfigOutput(string(out))[trustKey]
}

// runExpectingFailure runs the probe and returns the exit code and
// stderr, for the cases where the script itself refuses.
func (f *trustFixture) runExpectingFailure(t *testing.T) (int, string) {
	t.Helper()
	var stderr strings.Builder
	cmd := exec.Command("bash", "-lc", agentConfigHashScript(f.agent))
	cmd.Env = loginShellEnv(t, f.home, "")
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("the probe script failed: %v", err)
	}
	return code, stderr.String()
}

// writeTool writes a digest-tool fixture that succeeds.
func (f *trustFixture) writeTool(t *testing.T, name, body string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(f.binDir, name)
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
	return p
}

// realDigestTool copies the host's real digest tool into the fixture
// directory, so the fixture is a real tool that the rule can trust.
func realDigestTool(t *testing.T, dest string) string {
	t.Helper()
	real, err := exec.LookPath("sha256sum")
	if err != nil {
		t.Skipf("sha256sum is not available: %v", err)
	}
	src, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, src, 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

// TestTheTrustRuleRefusesAUserOwnedDigestTool: the production rule
// trusts the reference principal, so a tool the invoking user owns is
// refused. The probe must report the ERROR sentinel rather than the
// digest the user's tool would produce.
func TestTheTrustRuleRefusesAUserOwnedDigestTool(t *testing.T) {
	f := newTrustFixture(t)
	stub := f.writeTool(t, "sha256sum", "#!/bin/sh\nfor a in \"$@\"; do echo 0000000000000000000000000000000000000000000000000000000000000000  $a; done\n", 0o755)
	useTrustedHashToolOwned(t, stub, stub, false)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a user-owned digest tool, want %s", got, agentConfigHashError)
	}
}

// TestTheTrustRuleRefusesAGroupWritableDigestTool: a tool anyone in
// the group can replace is not trustworthy, whoever owns it.
func TestTheTrustRuleRefusesAGroupWritableDigestTool(t *testing.T) {
	f := newTrustFixture(t)
	stub := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, stub)
	if err := os.Chmod(stub, 0o755); err != nil {
		t.Fatal(err)
	}
	// The fixture's OWNER is trusted, so the refusal must come from the
	// write bit, not from the ownership check.
	useTrustedHashToolOwned(t, stub, stub, true)
	if err := os.Chmod(stub, 0o775); err != nil {
		t.Fatal(err)
	}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a group writable digest tool, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "group writable") {
		t.Fatalf("the refusal did not name the group write bit: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesAnOtherWritableDigestTool: the same for the
// other-write bit.
func TestTheTrustRuleRefusesAnOtherWritableDigestTool(t *testing.T) {
	f := newTrustFixture(t)
	stub := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, stub)
	useTrustedHashToolOwned(t, stub, stub, true)
	if err := os.Chmod(stub, 0o757); err != nil {
		t.Fatal(err)
	}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for an other writable digest tool, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "other writable") {
		t.Fatalf("the refusal did not name the other write bit: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesADigestToolInAWritableDirectory: a tool whose
// containing directory is writable can be swapped between the check and
// the exec, so the file's own mode says nothing.
func TestTheTrustRuleRefusesADigestToolInAWritableDirectory(t *testing.T) {
	f := newTrustFixture(t)
	// A directory that is group writable.
	dir := filepath.Join(f.home, "writable")
	if err := os.MkdirAll(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	stub := filepath.Join(dir, "sha256sum")
	realDigestTool(t, stub)
	useTrustedHashToolOwned(t, stub, stub, true)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a digest tool in a writable directory, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "directory is not trusted") {
		t.Fatalf("the refusal did not name the directory: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesACallerOwnedSymlinkToATrustedTool: the LINK's
// own owner matters. A link the caller owns can be pointed anywhere
// between the check and the exec, so the target being trusted is not
// enough.
func TestTheTrustRuleRefusesACallerOwnedSymlinkToATrustedTool(t *testing.T) {
	f := newTrustFixture(t)
	// The target is trusted: it is the host's real tool.
	link := filepath.Join(f.binDir, "sha256sum")
	if err := os.Symlink("/usr/bin/sha256sum", link); err != nil {
		t.Fatal(err)
	}
	// The link's owner is the caller, and the caller is NOT a trusted
	// owner in this test, so the link must be refused.
	useTrustedHashToolOwned(t, link, link, false)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a caller owned symlink, want %s", got, agentConfigHashError)
	}
}

// TestTheTrustRuleRefusesADigestToolOwnedByAnotherUnprivilegedUser: a
// tool owned by a different unprivileged user is not trustworthy,
// because that owner can chmod it.
func TestTheTrustRuleRefusesADigestToolOwnedByAnotherUnprivilegedUser(t *testing.T) {
	f := newTrustFixture(t)
	stub := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, stub)
	// The tool's owner is the test user, and the trusted set holds only
	// a DIFFERENT uid, so the owner check must refuse it.
	oldOwners := hashToolExtraOwners
	t.Cleanup(func() { hashToolExtraOwners = oldOwners })
	hashToolExtraOwners = []string{"4242"}
	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
	})
	hashToolTrustedSHA256 = []string{stub}
	hashToolTrustedShasum = []string{stub}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a tool owned by another user, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "owner is not the reference") {
		t.Fatalf("the refusal did not name the owner: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesWhenThePinnedIdIsMissing: without a trusted
// id there is no caller identity, and ${EUID} and ${UID} are
// inherited from the environment, so they can be spoofed. The rule must
// fail CLOSED.
func TestTheTrustRuleRefusesWhenThePinnedIdIsMissing(t *testing.T) {
	f := newTrustFixture(t)
	oldID := hashHelperTrustedID
	t.Cleanup(func() { hashHelperTrustedID = oldID })
	hashHelperTrustedID = []string{filepath.Join(f.home, "absent-id")}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with no pinned id, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "no trusted id helper found") {
		t.Fatalf("the refusal did not name the missing helper: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesWhenTheCallerIsTheReferencePrincipal: a probe
// that runs AS the reference principal is not an independent check, so
// it must refuse rather than report a digest.
func TestTheTrustRuleRefusesWhenTheCallerIsTheReferencePrincipal(t *testing.T) {
	f := newTrustFixture(t)
	oldCaller := hashToolCallerUID
	t.Cleanup(func() { hashToolCallerUID = oldCaller })
	hashToolCallerUID = "0"
	oldRef := hashToolReferenceOwner
	t.Cleanup(func() { hashToolReferenceOwner = oldRef })
	hashToolReferenceOwner = "0"

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a reference principal caller, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "caller owns the reference root") {
		t.Fatalf("the refusal did not name the caller: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRunsTheToolItChecked: the check and the exec must
// use the SAME path. A tool that is checked and then replaced is the
// forging bug.
func TestTheTrustRuleRunsTheToolItChecked(t *testing.T) {
	f := newTrustFixture(t)
	// The tool is a symlink to the real digest tool. The rule resolves
	// it and must execute the RESOLVED path.
	link := filepath.Join(f.binDir, "sha256sum")
	if err := os.Symlink("/usr/bin/sha256sum", link); err != nil {
		t.Fatal(err)
	}
	// The link's owner is the caller, so the caller must be a trusted
	// owner for this test - but the trusted owner is checked against
	// the link AND the resolved target.
	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	oldOwners := hashToolExtraOwners
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
		hashToolExtraOwners = oldOwners
	})
	hashToolTrustedSHA256 = []string{link}
	hashToolTrustedShasum = []string{link}
	hashToolExtraOwners = []string{currentUID()}

	got := f.run(t)
	if got != f.healthy {
		t.Fatalf("the probe reported %q through a symlink, want the healthy digest %q", got, f.healthy)
	}
}

// TestTheTrustRuleExecutesTheResolvedPath: the path that is CHECKED
// must be the path that RUNS. A tool that is checked through one path
// and executed through another is the forging bug: whoever can swap the
// link between the two steps chooses what runs.
//
// The fixture records the argv[0] it was started with, so the test can
// see which of the two paths was executed.
func TestTheTrustRuleExecutesTheResolvedPath(t *testing.T) {
	f := newTrustFixture(t)

	// The target: a real digest tool that records how it was started.
	realDir := filepath.Join(f.home, "real")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(f.home, "argv0")
	target := filepath.Join(realDir, "sha256sum")
	body := "#!/bin/sh\nprintf %s \"$0\" > " + shellEscape(marker) + "\nexec /usr/bin/sha256sum \"$@\"\n"
	if err := os.WriteFile(target, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(target, 0o755); err != nil {
		t.Fatal(err)
	}

	// The link the trusted list names.
	link := filepath.Join(f.binDir, "sha256sum")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	oldOwners := hashToolExtraOwners
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
		hashToolExtraOwners = oldOwners
	})
	hashToolTrustedSHA256 = []string{link}
	hashToolTrustedShasum = []string{link}
	hashToolExtraOwners = []string{currentUID()}

	got := f.run(t)
	if got != f.healthy {
		t.Fatalf("the probe reported %q through the symlink, want the healthy digest %q", got, f.healthy)
	}
	recorded, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("the tool did not run: %v", err)
	}
	ran := strings.TrimSpace(string(recorded))
	if ran == link {
		t.Fatalf("the probe EXECUTED the unchecked path %q", ran)
	}
	if ran != target {
		t.Fatalf("the probe executed %q, want the resolved path %q", ran, target)
	}
}

// TestTheTrustRuleRefusesAToolThatIsNotARegularFile: a directory or a
// device cannot be a digest tool.
func TestTheTrustRuleRefusesAToolThatIsNotARegularFile(t *testing.T) {
	f := newTrustFixture(t)
	dir := filepath.Join(f.home, "notafile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	useTrustedHashToolOwned(t, dir, dir, true)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a directory as the digest tool, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "not a regular file") {
		t.Fatalf("the refusal did not name the file type: %s", f.stderr.String())
	}
}

// TestTheTrustRuleFailsClosedWithoutATrustedTool: a host with no
// trusted digest tool gets the ERROR sentinel for every path, not a
// digest from somewhere else.
func TestTheTrustRuleFailsClosedWithoutATrustedTool(t *testing.T) {
	f := newTrustFixture(t)
	useTrustedHashToolOwned(t, filepath.Join(f.home, "absent-sha256sum"), filepath.Join(f.home, "absent-shasum"), true)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with no trusted tool, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "no trusted SHA-256 tool found") &&
		!strings.Contains(f.stderr.String(), "cannot resolve") {
		t.Fatalf("the refusal did not name the missing tool: %s", f.stderr.String())
	}
}

// TestTheTrustRuleUsesShasumWhenSHA256IsAbsent: the second trusted
// tool still runs, with its own argument.
func TestTheTrustRuleUsesShasumWhenSHA256IsAbsent(t *testing.T) {
	f := newTrustFixture(t)
	shasum := f.writeTool(t, "shasum", "#!/bin/sh\nif [ \"$1\" = \"-a\" ]; then shift 2; fi\nexec /usr/bin/sha256sum \"$@\"\n", 0o755)
	useTrustedHashToolOwned(t, filepath.Join(f.home, "absent-sha256sum"), shasum, true)

	got := f.run(t)
	if got != f.healthy {
		t.Fatalf("the probe reported %q through shasum, want the healthy digest %q", got, f.healthy)
	}
}

// TestTheTrustRuleIgnoresAPathShadowedDigestTool: the tool is found by
// an absolute trusted path, so a shadow on the PATH is never run. The
// PATH is not always the operator's: the installers prepend
// $HOME/.local/bin.
func TestTheTrustRuleIgnoresAPathShadowedDigestTool(t *testing.T) {
	f := newTrustFixture(t)
	const shadow = "1111111111111111111111111111111111111111111111111111111111111111"
	stub := "#!/bin/sh\nfor a in \"$@\"; do echo " + shadow + "  $a; done\n"
	shadowBin := filepath.Join(f.home, "shadow")
	if err := os.MkdirAll(shadowBin, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sha256sum", "shasum"} {
		if err := os.WriteFile(filepath.Join(shadowBin, name), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	profile := "export PATH=" + shellEscape(shadowBin) + ":$PATH\n"
	if err := os.WriteFile(filepath.Join(f.home, ".profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}
	// The trusted list still holds the real tool.
	cmd := exec.Command("bash", "-lc", agentConfigHashScript(f.agent))
	cmd.Env = loginShellEnv(t, f.home, shadowBin)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	got := parseAgentConfigOutput(string(out))[trustKey]
	if got == shadow {
		t.Fatalf("the probe ran the shadowed tool: %q", got)
	}
	if got != f.healthy {
		t.Fatalf("the probe reported %q, want the healthy digest %q", got, f.healthy)
	}
}

// TestTheTrustRuleRefusesAHelperThatIsNotTrusted: the helpers decide
// the trust question, so they are trusted by the same rule. A hijacked
// ls must not be able to say the tool is fine.
func TestTheTrustRuleRefusesAHelperThatIsNotTrusted(t *testing.T) {
	f := newTrustFixture(t)
	oldLS := hashHelperTrustedLS
	t.Cleanup(func() { hashHelperTrustedLS = oldLS })
	// A helper the CALLER owns is not trusted, so the setup must refuse
	// before it trusts anything.
	hijacked := f.writeTool(t, "ls", "#!/bin/sh\nexec /usr/bin/ls \"$@\"\n", 0o755)
	hashHelperTrustedLS = []string{hijacked}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with an untrusted helper, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "untrusted helper") {
		t.Fatalf("the refusal did not name the helper: %s", f.stderr.String())
	}
}

// TestTheTrustRuleIsCheckedOnceForTheWholeProbe: the setup runs once
// at the start of the script, so the tool is selected and proven once
// rather than once per path.
func TestTheTrustRuleIsCheckedOnceForTheWholeProbe(t *testing.T) {
	script := agentConfigHashScript(&config.AgentContract{
		ConfigDir:     "$HOME/.pi/agent",
		PortablePaths: []string{"skills", "extensions"},
	})
	if got := strings.Count(script, "__t_setup() {"); got != 1 {
		t.Fatalf("the setup appears %d times in the script, want 1", got)
	}
	if got := strings.Count(script, "if __t_setup; then __t_ok=1; fi"); got != 1 {
		t.Fatalf("the setup is invoked %d times in the script, want 1", got)
	}
	if !strings.Contains(script, `"$__t_run" $__t_arg`) {
		t.Fatalf("the paths do not use the resolved tool: %s", script)
	}
}

// TestTheTrustRuleKeepsTheScriptSingleQuoteFree: the snippet is
// embedded in a single quoted context, so a single quote in it would
// end the quoting.
func TestTheTrustRuleKeepsTheScriptSingleQuoteFree(t *testing.T) {
	snippet := hashToolSetup()
	if strings.Contains(snippet, "'") {
		t.Fatalf("the trust snippet contains a single quote:\n%s", snippet)
	}
	script := agentConfigHashScript(&config.AgentContract{
		ConfigDir:     "$HOME/.pi/agent",
		PortablePaths: []string{"skills"},
	})
	if !strings.Contains(script, snippet) {
		t.Fatalf("the script does not embed the trust snippet")
	}
}

// TestTheTrustRuleRefusesWhenTheReferenceOwnerCannotBeRead: a host
// with no readable reference principal has no reference, and the rule
// refuses.
func TestTheTrustRuleRefusesWhenTheReferenceOwnerCannotBeRead(t *testing.T) {
	f := newTrustFixture(t)
	oldRef := hashToolReferenceOwner
	oldCaller := hashToolCallerUID
	t.Cleanup(func() {
		hashToolReferenceOwner = oldRef
		hashToolCallerUID = oldCaller
	})
	// An empty reference makes the snippet read /, so the refusal has
	// to come from the caller side: bake a caller of "" so the pinned
	// id is used, and make the id helper absent.
	hashToolReferenceOwner = "0"
	hashToolCallerUID = ""
	oldID := hashHelperTrustedID
	t.Cleanup(func() { hashHelperTrustedID = oldID })
	hashHelperTrustedID = []string{filepath.Join(f.home, "absent-id")}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with no pinned id, want %s", got, agentConfigHashError)
	}
}

// TestTheTrustRuleReportsTheFailureReason: the rule writes WHY it
// refused to stderr, so an operator can tell a missing tool from an
// untrusted one.
func TestTheTrustRuleReportsTheFailureReason(t *testing.T) {
	f := newTrustFixture(t)
	useTrustedHashToolOwned(t, filepath.Join(f.home, "absent-sha256sum"), filepath.Join(f.home, "absent-shasum"), true)

	_, stderr := f.runExpectingFailure(t)
	if strings.TrimSpace(stderr) == "" {
		t.Fatalf("the refusal wrote nothing to stderr")
	}
	if !strings.Contains(stderr, "no trusted SHA-256 tool found") {
		t.Fatalf("the refusal did not name the reason: %s", stderr)
	}
}

// TestTheTrustRuleKeepsTheSentinelOutOfTheComparison: the ERROR
// sentinel must never become the fleet reference, so a machine whose
// tool was refused cannot define what "correct" is.
func TestTheTrustRuleKeepsTheSentinelOutOfTheComparison(t *testing.T) {
	hashes := []string{agentConfigHashError, hash64("b")}
	ref := agentConfigReference(hashes)
	if ref == agentConfigHashError {
		t.Fatalf("the reference took the ERROR sentinel: %q", ref)
	}
	if ref != hash64("b") {
		t.Fatalf("the reference is %q, want the healthy machine's hash", ref)
	}
}

// TestTheTrustRuleIsNotSatisfiedByAnEmptyCaller: an empty caller
// identity must not be treated as "not the reference principal".
func TestTheTrustRuleIsNotSatisfiedByAnEmptyCaller(t *testing.T) {
	script := agentConfigHashScript(&config.AgentContract{
		ConfigDir:     "$HOME/.pi/agent",
		PortablePaths: []string{"skills"},
	})
	if !strings.Contains(script, `if [ -z "$__t_caller" ]; then echo "cannot determine the caller identity" >&2; return 1; fi;`) {
		t.Fatalf("the setup does not fail closed on an empty caller identity:\n%s", script)
	}
}

var _ = fmt.Sprintf
