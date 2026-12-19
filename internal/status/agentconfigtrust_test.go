package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheTrustRuleRefusesAUserOwnedDigestTool(t *testing.T) {
	f := newTrustFixture(t)
	skipIfFixtureOwnedByReference(t)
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

// TestTheTrustRuleRefusesADigestToolInAnOtherWritableDirectory: the
// group-writable case above covers one of the two directory write bits.
// The other-writable bit is a separate check, and it has to hold on
// its own: "other" is the world, and the world can replace a tool.
func TestTheTrustRuleRefusesADigestToolInAnOtherWritableDirectory(t *testing.T) {
	f := newTrustFixture(t)
	// A directory that is writable by others but NOT by the group, so
	// only the other-writable check can refuse it.
	dir := filepath.Join(f.home, "worldwritable")
	if err := os.MkdirAll(dir, 0o757); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o757); err != nil {
		t.Fatal(err)
	}
	stub := filepath.Join(dir, "sha256sum")
	realDigestTool(t, stub)
	useTrustedHashToolOwned(t, stub, stub, true)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a digest tool in an other-writable directory, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "directory is not trusted") {
		t.Fatalf("the refusal did not name the directory: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesADigestToolWhoseResolvedFileIsNotOwned: the
// rule checks the owner of the RESOLVED path and the owner of the path
// it was given. A path whose own owner is trusted can still resolve to
// a file another user owns, and that other user can rewrite it.
func TestTheTrustRuleRefusesADigestToolWhoseResolvedFileIsNotOwned(t *testing.T) {
	f := newTrustFixture(t)

	// A directory owned by the caller, holding a link to a file the
	// caller does NOT own: the host's real digest tool.
	dir := filepath.Join(f.home, "resolved")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "sha256sum")
	if err := os.Symlink(realDigestToolPath(t), link); err != nil {
		t.Fatal(err)
	}
	// The LINK is owned by the caller, and the caller is trusted. The
	// TARGET is owned by the reference principal of the real host, so
	// the reference owner is pinned to a DIFFERENT uid here. That way
	// the resolved file's owner is not a trusted owner, and the
	// resolved file's owner check is what must refuse.
	oldOwners := hashToolExtraOwners
	t.Cleanup(func() { hashToolExtraOwners = oldOwners })
	hashToolExtraOwners = []string{currentUID()}
	oldRef := hashToolReferenceOwner
	t.Cleanup(func() { hashToolReferenceOwner = oldRef })
	hashToolReferenceOwner = "4242"
	oldSHA, oldShasum := hashToolTrustedSHA256, hashToolTrustedShasum
	t.Cleanup(func() {
		hashToolTrustedSHA256 = oldSHA
		hashToolTrustedShasum = oldShasum
	})
	hashToolTrustedSHA256 = []string{link}
	hashToolTrustedShasum = []string{link}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a tool whose resolved file is not owned, want %s", got, agentConfigHashError)
	}
	// The message must be the RESOLVED file's owner, not the link's.
	// "the owner is not the reference" is a substring of "the link
	// owner is not the reference", so an assertion on the loose form
	// cannot tell the two checks apart, and the resolved-file check
	// could be dropped without any test noticing.
	if !strings.Contains(f.stderr.String(), "the owner is not the reference") {
		t.Fatalf("the refusal did not name the resolved file's owner: %s", f.stderr.String())
	}
	if strings.Contains(f.stderr.String(), "link owner is not the reference") {
		t.Fatalf("the refusal named the link owner, not the resolved file's owner: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesACallerOwnedSymlinkToATrustedTool: the LINK's
// own owner matters. A link the caller owns can be pointed anywhere
// between the check and the exec, so the target being trusted is not
// enough.
func TestTheTrustRuleRefusesACallerOwnedSymlinkToATrustedTool(t *testing.T) {
	f := newTrustFixture(t)
	skipIfFixtureOwnedByReference(t)
	// The target is trusted: it is the host's real tool.
	link := filepath.Join(f.binDir, "sha256sum")
	if err := os.Symlink(realDigestToolPath(t), link); err != nil {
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
	skipIfFixtureOwnedByReference(t)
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
	// The message must name the RESOLVED file's owner. The loose form
	// "owner is not the reference" is a substring of the link owner's
	// message, so it cannot tell the two checks apart.
	if !strings.Contains(f.stderr.String(), "the owner is not the reference") {
		t.Fatalf("the refusal did not name the resolved file's owner: %s", f.stderr.String())
	}
	if strings.Contains(f.stderr.String(), "link owner is not the reference") {
		t.Fatalf("the refusal named the link owner, not the resolved file's owner: %s", f.stderr.String())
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
	if err := os.Symlink(realDigestToolPath(t), link); err != nil {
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
	body := "#!/bin/sh\nprintf %s \"$0\" > " + shellEscape(marker) + "\nexec " + shellEscape(realDigestToolPath(t)) + " \"$@\"\n"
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
