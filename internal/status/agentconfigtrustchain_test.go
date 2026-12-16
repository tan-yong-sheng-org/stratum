package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The adversarial cases for the two containment rules the trust rule
// gained: every ancestor of the tool is a trust boundary, and no
// metadata helper may certify itself.
//
// Every test here runs the HEALTHY control first, so a refusal cannot
// be explained by a probe that never hashed anything, and every
// refusal is the ERROR sentinel, because a wrong digest is a confident
// answer and no digest is the honest one.

// TestTheTrustRuleRefusesADigestToolUnderAGroupWritableAncestor: the
// immediate parent of the tool is checked, but so is every directory
// above it. A group writable ancestor lets its owner replace the tool
// between the check and the exec.
func TestTheTrustRuleRefusesADigestToolUnderAGroupWritableAncestor(t *testing.T) {
	f := newTrustFixture(t)
	sub := filepath.Join(f.binDir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(sub, "sha256sum")
	realDigestTool(t, tool)
	// The tool and its immediate parent are fine: the tool is owned by
	// the fixture owner and is not writable by group or other. The
	// refusal must come from the ancestor ABOVE the immediate parent.
	if err := os.Chmod(f.binDir, 0o775); err != nil {
		t.Fatal(err)
	}
	useTrustedHashTool(t, tool, tool)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a tool under a group writable ancestor, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "ancestor") {
		t.Fatalf("the refusal did not name the ancestor: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesADigestToolUnderAnOtherWritableAncestor: the
// same for the other-write bit.
func TestTheTrustRuleRefusesADigestToolUnderAnOtherWritableAncestor(t *testing.T) {
	f := newTrustFixture(t)
	sub := filepath.Join(f.binDir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(sub, "sha256sum")
	realDigestTool(t, tool)
	if err := os.Chmod(f.binDir, 0o757); err != nil {
		t.Fatal(err)
	}
	useTrustedHashTool(t, tool, tool)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a tool under an other writable ancestor, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "ancestor") {
		t.Fatalf("the refusal did not name the ancestor: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesADigestToolUnderASymlinkedUntrustedAncestor:
// the walk is lexical, so a symlinked ancestor is checked as a symlink
// and the real directory it points at is checked through the resolved
// path's own chain. A world writable real directory is refused.
func TestTheTrustRuleRefusesADigestToolUnderASymlinkedUntrustedAncestor(t *testing.T) {
	f := newTrustFixture(t)
	real := filepath.Join(f.home, "real-dir")
	inner := filepath.Join(real, "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(inner, "sha256sum")
	realDigestTool(t, tool)
	link := filepath.Join(f.home, "link-dir")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	// The real directory the link points at is world writable, so the
	// owner of the link can replace the tool under it. The tool's own
	// immediate parent is clean, so the refusal must come from the
	// ancestor in the resolved chain.
	if err := os.Chmod(real, 0o777); err != nil {
		t.Fatal(err)
	}
	useTrustedHashTool(t, filepath.Join(link, "inner", "sha256sum"), filepath.Join(link, "inner", "sha256sum"))

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q for a tool under an untrusted symlinked ancestor, want %s", got, agentConfigHashError)
	}
	if !strings.Contains(f.stderr.String(), "ancestor") {
		t.Fatalf("the refusal did not name the ancestor: %s", f.stderr.String())
	}
}

// TestTheTrustRuleRefusesWhenTheLSHelperForgesMetadata: the selected
// ls is what establishes the reference owner, so a compromised ls can
// report a chosen owner for every path and certify itself. The rule
// therefore confirms every owner and mode reading with independent
// primitives, and a forged reading is refused.
func TestTheTrustRuleRefusesWhenTheLSHelperForgesMetadata(t *testing.T) {
	f := newTrustFixture(t)
	// The forged ls reports the reference principal (the owner of /) as
	// the owner of everything it is asked about, and a clean mode.
	hijacked := f.writeTool(t, "ls", "#!/bin/sh\nprintf 'drwxr-xr-x 1 0 0 4096 Jan 1 00:00 %s\\n' \"$2\"\n", 0o755)
	oldLS := hashHelperTrustedLS
	t.Cleanup(func() { hashHelperTrustedLS = oldLS })
	hashHelperTrustedLS = []string{hijacked}
	// The digest tool is a real tool owned by the fixture owner, so the
	// refusal cannot be explained by the tool itself.
	tool := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, tool)
	useTrustedHashToolOwned(t, tool, tool, true)

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with a forged ls, want %s", got, agentConfigHashError)
	}
	if got == f.healthy {
		t.Fatalf("the forged ls produced the healthy digest %q", got)
	}
}

// TestTheTrustRuleRefusesWhenTheLSHelperForgesTheToolOwner: the
// narrower case. The forged ls reports the reference principal as the
// owner of a tool the caller owns. The independent read disagrees, so
// the tool is refused.
func TestTheTrustRuleRefusesWhenTheLSHelperForgesTheToolOwner(t *testing.T) {
	f := newTrustFixture(t)
	tool := filepath.Join(f.binDir, "sha256sum")
	realDigestTool(t, tool)
	useTrustedHashToolOwned(t, tool, tool, true)

	// The ls helper is replaced by one that reports the owner of / for
	// every path. It is trusted by the rule's own ownership check, so
	// only the independent read can catch it.
	hijacked := f.writeTool(t, "ls", "#!/bin/sh\nprintf 'drwxr-xr-x 1 0 0 4096 Jan 1 00:00 %s\\n' \"$2\"\n", 0o755)
	oldLS := hashHelperTrustedLS
	t.Cleanup(func() { hashHelperTrustedLS = oldLS })
	hashHelperTrustedLS = []string{hijacked}

	got := f.run(t)
	if got != agentConfigHashError {
		t.Fatalf("the probe reported %q with a forged ls, want %s", got, agentConfigHashError)
	}
}
