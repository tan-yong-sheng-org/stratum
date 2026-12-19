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
	shasum := f.writeTool(t, "shasum", "#!/bin/sh\nif [ \"$1\" = \"-a\" ]; then shift 2; fi\nexec "+shellEscape(realDigestToolPath(t))+" \"$@\"\n", 0o755)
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

// TestTheTrustRuleRefusesWhenTheCallerIdentityCannotBeDetermined: with
// no caller seam and no pinned id helper, the probe cannot tell who it
// is running as. A trust rule that cannot name its caller cannot decide
// whether the caller is the reference principal, so it refuses.
func TestTheTrustRuleRefusesWhenTheCallerIdentityCannotBeDetermined(t *testing.T) {
	f := newTrustFixture(t)
	oldRef := hashToolReferenceOwner
	oldCaller := hashToolCallerUID
	t.Cleanup(func() {
		hashToolReferenceOwner = oldRef
		hashToolCallerUID = oldCaller
	})
	hashToolReferenceOwner = "0"
	hashToolCallerUID = ""
	oldID := hashHelperTrustedID
	t.Cleanup(func() { hashHelperTrustedID = oldID })
	hashHelperTrustedID = []string{filepath.Join(f.home, "absent-id")}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with no caller identity, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "no trusted id helper found") {
		t.Fatalf("the refusal did not name the missing helper: %s", f.stderr.String())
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
// identity must not be treated as "not the reference principal". The
// probe runs with the caller seam empty and the id helper absent, so
// the caller cannot be determined; every path must report ERROR.
func TestTheTrustRuleIsNotSatisfiedByAnEmptyCaller(t *testing.T) {
	f := newTrustFixture(t)
	oldCaller := hashToolCallerUID
	oldID := hashHelperTrustedID
	t.Cleanup(func() {
		hashToolCallerUID = oldCaller
		hashHelperTrustedID = oldID
	})
	hashToolCallerUID = ""
	// An id helper that answers nothing: the caller seam is empty and
	// the pinned id cannot name a uid, so the caller identity is empty
	// and the guard must refuse.
	fakeID := f.writeTool(t, "id", "#!/bin/sh\nexit 0\n", 0o755)
	hashHelperTrustedID = []string{fakeID}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with an undeterminable caller, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "cannot determine the caller identity") {
		t.Fatalf("the refusal did not name the caller identity: %s", f.stderr.String())
	}
}

var _ = fmt.Sprintf
