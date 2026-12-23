package status

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Tests for the two trust-rule findings and for the checks that had no
// test of their own.
//
// Every negative test here runs the HEALTHY control FIRST, through the
// same fixture, so a passing refusal cannot be explained by a probe that
// never hashed anything.

// TestTheTrustRuleIgnoresAPathShadowedFindOrSort: the directory-hash
// pipeline used to call find and sort by NAME, through PATH. A
// user-writable find or sort on PATH can emit constant output, which
// makes every directory hash identical and hides real drift.
//
// The shadow is a find that finds nothing and a sort that sorts
// nothing, so if PATH were used the directory hash would be the digest
// of empty input rather than the digest of the real directory.
func TestTheTrustRuleIgnoresAPathShadowedFindOrSort(t *testing.T) {
	f := newTrustFixture(t)

	shadowBin := filepath.Join(f.home, "shadow")
	if err := os.MkdirAll(shadowBin, 0o755); err != nil {
		t.Fatal(err)
	}
	// A find that finds no files at all, and a sort that emits a
	// constant line instead of sorting.
	//
	// The shadow sort must CHANGE the output, not merely pass it
	// through: a pass-through sort is indistinguishable from the real
	// sort for a tree whose files already happen to be in order, so a
	// pass-through shadow would let a PATH-resolved sort through
	// unnoticed.
	if err := os.WriteFile(filepath.Join(shadowBin, "find"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shadowBin, "sort"), []byte("#!/bin/sh\nprintf 'shadowed\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	profile := "export PATH=" + shellEscape(shadowBin) + ":$PATH\n"
	if err := os.WriteFile(filepath.Join(f.home, ".profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", "-lc", agentConfigHashScript(f.agent))
	cmd.Env = loginShellEnv(t, f.home, shadowBin)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	got := parseAgentConfigOutput(string(out))[trustKey]
	if got != f.healthy {
		t.Fatalf("the probe reported %q, want the healthy digest %q; a shadowed find or sort was used", got, f.healthy)
	}
}

// TestTheTrustRuleFailsClosedWithoutATrustedFindOrSort: find and sort
// are part of the directory-hash pipeline, so they carry the same trust
// as the digest tool. Without a trusted find or sort the rule must fail
// CLOSED, not fall back to a PATH lookup.
//
// A PATH fallback is the failure this guards: a user-writable find
// emits constant output, every directory hash becomes the digest of
// that constant, and the drift check reports "no drift" for every
// directory on the box.
func TestTheTrustRuleFailsClosedWithoutATrustedFindOrSort(t *testing.T) {
	for _, tc := range []struct {
		name    string
		set     func(t *testing.T, value []string)
		wantMsg string
	}{
		{
			name: "find",
			set: func(t *testing.T, value []string) {
				old := hashHelperTrustedFind
				t.Cleanup(func() { hashHelperTrustedFind = old })
				hashHelperTrustedFind = value
			},
			wantMsg: "no trusted find helper found",
		},
		{
			name: "sort",
			set: func(t *testing.T, value []string) {
				old := hashHelperTrustedSort
				t.Cleanup(func() { hashHelperTrustedSort = old })
				hashHelperTrustedSort = value
			},
			wantMsg: "no trusted sort helper found",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTrustFixture(t)
			tc.set(t, []string{filepath.Join(f.home, "absent-"+tc.name)})

			got := f.run(t)
			if got != agentConfigHashError {
				t.Fatalf("the probe reported %q with no trusted %s, want %s", got, tc.name, agentConfigHashError)
			}
			if !strings.Contains(f.stderr.String(), tc.wantMsg) {
				t.Fatalf("the refusal did not name the missing helper: %s", f.stderr.String())
			}
		})
	}
}

// TestTheTrustRuleDoesNotLetAwkDecideItsOwnTrust: the trust rule used
// to parse the ls output with the very awk it was validating. An awk
// that reports owner 0 for everything would decide that every helper is
// trusted, and would then be the tool that runs.
//
// The test installs an awk that claims every file is owned by the
// reference principal and is not writable by anyone. If the rule still
// used awk to parse ls, that fake awk would make the checks pass.
func TestTheTrustRuleDoesNotLetAwkDecideItsOwnTrust(t *testing.T) {
	f := newTrustFixture(t)

	shadowBin := filepath.Join(f.home, "shadow")
	if err := os.MkdirAll(shadowBin, 0o755); err != nil {
		t.Fatal(err)
	}
	// A fake awk that prints a mode and an owner of 0 for everything.
	fake := "#!/bin/sh\ncase \"$1\" in\n" +
		"  -v) printf %s \"$2\"; printf %s \"\\n\";;\n" +
		"  *) printf %s \"-rwxr-xr-x 1 0 0 1 Jan 1 00:00 x\"; printf %s \"\\n\";;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(shadowBin, "awk"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	profile := "export PATH=" + shellEscape(shadowBin) + ":$PATH\n"
	if err := os.WriteFile(filepath.Join(f.home, ".profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}

	// The healthy control, run WITH the shadow on PATH: the fake awk
	// must not change the digest the probe reports. The rule parses ls
	// with shell builtins, so awk is never consulted for a trust
	// decision.
	got := f.runWithShadow(t, shadowBin)
	if got != f.healthy {
		t.Fatalf("the probe reported %q with a fake awk on PATH, want the healthy digest %q", got, f.healthy)
	}

	// The refusal case: an untrusted tool must still be refused with
	// the fake awk present. The fake awk would have claimed the stub
	// was owned by the reference principal and not writable, so a
	// refusal proves the rule did not consult it.
	stub := f.writeTool(t, "sha256sum", "#!/bin/sh\nfor a in \"$@\"; do echo 0000000000000000000000000000000000000000000000000000000000000000  $a; done\n", 0o755)
	useTrustedHashToolOwned(t, stub, stub, false)

	got = f.runWithShadow(t, shadowBin)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q, want %s; a fake awk decided the trust question", got, agentConfigHashError)
	}
}

// TestTheTrustRuleRefusesADigestToolInAnUntrustedLinkDirectory: the
// rule checked the link's own owner and the resolved file's owner, but
// a link whose DIRECTORY is writable can be replaced between the check
// and the exec. The directory check must refuse.
func TestTheTrustRuleRefusesADigestToolInAnUntrustedLinkDirectory(t *testing.T) {
	f := newTrustFixture(t)

	// A directory whose owner IS a trusted owner but which is group
	// writable, holding a link to the real trusted tool. The tool
	// itself is trusted by owner, so only the containment check can
	// refuse it: a writable directory lets its owner replace the link
	// between the check and the exec.
	loose := filepath.Join(f.home, "loose")
	if err := os.MkdirAll(loose, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(loose, "sha256sum")
	if err := os.Symlink(realDigestToolPath(t), link); err != nil {
		t.Fatal(err)
	}
	// The link's OWNER is the caller, and the caller IS a trusted owner
	// here, so the link owner check passes. The directory's owner is the
	// caller too - also trusted - so the directory owner check passes
	// as well. The directory check is what must refuse, and it refuses
	// because the directory is group writable.
	oldOwners := hashToolExtraOwners
	t.Cleanup(func() { hashToolExtraOwners = oldOwners })
	hashToolExtraOwners = []string{currentUID()}
	if err := os.Chmod(loose, 0o775); err != nil {
		t.Fatal(err)
	}
	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
	})
	hashToolTrustedSHA256 = []string{link}
	hashToolTrustedShasum = []string{link}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a link in a writable directory, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "link directory is not trusted") {
		t.Fatalf("the refusal did not name the link directory: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesADigestToolThatIsNotExecutable: a trusted file
// that cannot be executed cannot be the tool, and the rule must say so
// rather than running it and reporting a failure.
func TestTheTrustRuleRefusesADigestToolThatIsNotExecutable(t *testing.T) {
	f := newTrustFixture(t)

	// The real tool's bytes, but not executable.
	stub := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, stub)
	if err := os.Chmod(stub, 0o644); err != nil {
		t.Fatal(err)
	}
	useTrustedHashToolOwned(t, stub, stub, true)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a tool that is not executable, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "not executable") {
		t.Fatalf("the refusal did not name the executable check: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesADigestToolOwnedByAnotherOwner: the resolved
// file's owner must be a trusted owner. A tool owned by a DIFFERENT
// unprivileged user can be chmod-ed by that owner, so it is not
// trusted even when its directory is fine.
func TestTheTrustRuleRefusesADigestToolOwnedByAnotherOwner(t *testing.T) {
	f := newTrustFixture(t)
	skipIfFixtureOwnedByReference(t)

	stub := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, stub)
	// The file is owned by the test user; the trusted set holds only a
	// different uid.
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
		t.Fatalf("the probe reported %q for an untrusted owner, want %s", got, agentConfigHashError)
	}
}

// TestTheTrustRuleRefusesALinkOwnedByAnotherOwner: the link's own
// owner must be trusted too. A link the caller owns can be repointed
// at any file at any time.
func TestTheTrustRuleRefusesALinkOwnedByAnotherOwner(t *testing.T) {
	f := newTrustFixture(t)
	skipIfFixtureOwnedByReference(t)

	link := filepath.Join(f.binDir, "sha256sum")
	if err := os.Symlink(realDigestToolPath(t), link); err != nil {
		t.Fatal(err)
	}
	// The LINK's owner is the caller, and the caller is NOT a trusted
	// owner in this test. The link sits in a directory the caller owns
	// and that is not writable by group or other, so the directory
	// check passes; the link owner check is what must refuse.
	//
	// The reference owner is left at the production value, because the
	// helpers on this host are owned by it. Only the extra owner set is
	// narrowed, and it excludes the caller, so the link's owner (the
	// caller) is not a trusted owner.
	oldOwners := hashToolExtraOwners
	t.Cleanup(func() { hashToolExtraOwners = oldOwners })
	hashToolExtraOwners = nil
	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
	})
	hashToolTrustedSHA256 = []string{link}
	hashToolTrustedShasum = []string{link}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a caller owned link, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "link owner is not the reference") {
		t.Fatalf("the refusal did not name the link owner: %s", f.stderr.String())
	}
}

// runWithShadow runs the probe with a PATH that starts at shadowBin.
func (f *trustFixture) runWithShadow(t *testing.T, shadowBin string) string {
	t.Helper()
	var stderr strings.Builder
	cmd := exec.Command("bash", "-lc", agentConfigHashScript(f.agent))
	cmd.Env = loginShellEnv(t, f.home, shadowBin)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("the probe script failed: %v\n%s", err, stderr.String())
	}
	f.stderr = &stderr
	return parseAgentConfigOutput(string(out))[trustKey]
}

// unused keeps the config import meaningful if the file is trimmed.
var _ = config.AgentContract{}
