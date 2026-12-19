package status

import (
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
	// A second file, so the directory hash covers more than one entry
	// and a sorting step has something to sort. Without it, a sorting
	// step cannot be observed and a PATH-resolved sort would pass.
	if err := os.WriteFile(filepath.Join(skills, "b.md"), []byte("world\n"), 0o644); err != nil {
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
	// The identity rule is pinned for the fixture.
	//
	// In production the reference principal is the owner of / as the
	// target namespace sees it, and the caller is the probe's own uid.
	// Under a root test process those are the same, and the rule
	// refuses on purpose ("the caller owns the reference root"), so the
	// healthy control could never run. Under `unshare -r` the owner of /
	// is an unmapped uid, which does not match the caller either.
	//
	// The fixture therefore pins the CALLER to a literal that is
	// neither the reference principal nor the fixture's own owner, and
	// the REFERENCE to the production value (the owner of / as the
	// target namespace sees it). The reference is left alone on
	// purpose: the helpers on this host are owned by it, so a fixture
	// that pinned a different reference would refuse every helper.
	pinFixtureIdentities(t)
	// The healthy control runs before any stub exists, with the REAL
	// trusted tool.
	f.healthy = f.run(t)
	if f.healthy == agentConfigHashError || f.healthy == "" {
		t.Fatalf("a healthy directory hashed as %q", f.healthy)
	}
	return f
}

// pinFixtureIdentities pins the CALLER identity for the trust
// fixtures, and restores it when the test ends.
//
// The reference principal is left to the production rule, which derives
// it from the owner of / as the target namespace sees it. Pinning the
// caller is enough, and is necessary for two reasons:
//
// Under a root test process the caller IS the owner of /, and the rule
// refuses on purpose ("the caller owns the reference root") - the
// refusal is correct, because such a caller can replace any tool. The
// fixture is not that case: it is a normal unprivileged caller, so the
// fixture pins a caller that is not the reference.
//
// Under `unshare -r` the owner of / is an unmapped uid, so a caller
// derived from the process uid would not match the reference either.
func pinFixtureIdentities(t *testing.T) {
	t.Helper()
	oldCaller := hashToolCallerUID
	t.Cleanup(func() { hashToolCallerUID = oldCaller })
	hashToolCallerUID = fixtureCallerUID(t)
}

// fixtureCallerUID is an identity that is not the reference principal
// and not the owner of the fixture's files.
func fixtureCallerUID(t *testing.T) string {
	ref := lsNumericOwner(t, "/")
	caller := currentUID()
	if caller == ref {
		// The test process owns /, so the caller must be pinned to
		// some other uid for the rule to accept the fixture.
		return "4243"
	}
	return caller
}

// lsNumericOwner reads the numeric owner of a path the way the trust
// rule does, so the test and the rule agree on what the reference
// principal is. The ls it runs is the one the rule trusts, resolved
// from the same candidate list, not a hardcoded path.
func lsNumericOwner(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command(trustedHelperPath(t, hashHelperTrustedLS), "-dn", path).Output()
	if err != nil {
		t.Skipf("cannot read the owner of %s: %v", path, err)
	}
	fields := strings.Fields(string(out))
	if len(fields) < 3 {
		t.Skipf("unexpected ls output for %s: %q", path, out)
	}
	return fields[2]
}

// trustedHelperPath returns the first candidate that is an executable
// regular file, so a test runs the helper the rule would run.
func trustedHelperPath(t *testing.T, candidates []string) string {
	t.Helper()
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && st.Mode().Perm()&0o111 != 0 {
			return p
		}
	}
	t.Skipf("no trusted helper found in %v", candidates)
	return ""
}

// skipIfFixtureOwnedByReference skips a test whose refusal depends on
// the fixture NOT being owned by the reference principal. Under root
// (or a user namespace that maps the caller to the reference) every
// fixture file is reference-owned, so the owner check accepts them and
// the refusal the test wants cannot happen.
func skipIfFixtureOwnedByReference(t *testing.T) {
	t.Helper()
	if currentUID() == lsNumericOwner(t, "/") {
		t.Skip("the fixture files are owned by the reference principal under root")
	}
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
	src, err := os.ReadFile(realDigestToolPath(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, src, 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

// realDigestToolPath is the host's real SHA-256 tool.
//
// macOS ships shasum rather than sha256sum, and both compute the same
// digest, so a test that hardcoded /usr/bin/sha256sum could not run
// there at all. The path is resolved from the same trusted list the
// rule uses, so a test and the rule agree on what the real tool is.
func realDigestToolPath(t *testing.T) string {
	t.Helper()
	for _, p := range append(append([]string{}, hashToolTrustedSHA256...), hashToolTrustedShasum...) {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && st.Mode().Perm()&0o111 != 0 {
			return p
		}
	}
	t.Skip("no SHA-256 tool is available on this host")
	return ""
}

// TestTheTrustRuleRefusesAUserOwnedDigestTool: the production rule
// trusts the reference principal, so a tool the invoking user owns is
// refused. The probe must report the ERROR sentinel rather than the
// digest the user's tool would produce.
