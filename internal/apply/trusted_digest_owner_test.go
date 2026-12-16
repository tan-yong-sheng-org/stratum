package apply

// Tests for the OWNER checks the trust rule makes, driven on their own.
//
// The rule's verdicts are tested in trusted_digest_test.go. These tests
// cover the two owner checks themselves, because a verdict that goes
// through the WHOLE rule cannot say which check refused it.
//
// That matters for what the tests are worth. A caller-owned candidate is
// refused by the ancestor walk as well as by the owner check, so a test
// that runs the whole rule against a caller-owned candidate stays green
// when the owner check is deleted: the test is not testing the owner
// check at all.
//
// So the checks are called directly, with the reference principal pinned
// to uid 0 and the caller not being uid 0. Each test has a CONTROL: the
// same check on a reference-owned object must ACCEPT it. Without the
// control the test could pass because the check refuses everything.
//
// The checks read ownership from the FILESYSTEM, so these tests need a
// caller that is not uid 0 and a reference principal that is uid 0. A
// host where the test runs as root cannot tell the two apart, and the
// tests skip there.

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// ownerUID returns the owner uid of path, following symlinks.
func ownerUID(t *testing.T, path string) uint32 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Skip("cannot read the file owner on this platform")
	}
	return st.Uid
}

// trustedSystemTool returns a shipped digest candidate the rule would
// trust on this host: a regular file owned by the owner of "/" with no
// group- or other-write bit. The checks pin the reference principal to
// uid 0, so a host whose root is not uid 0 cannot run these tests.
//
// The tool is discovered from the shipped candidate list rather than
// hardcoded, so the tests do not depend on which digest tools a host
// ships or where they live.
func trustedSystemTool(t *testing.T) string {
	t.Helper()
	if ownerUID(t, "/") != 0 {
		t.Skip("the owner of / is not uid 0 here; the checks pin the reference principal to uid 0")
	}
	for _, c := range trustedDigestCandidates {
		info, err := os.Stat(c)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if ownerUID(t, c) != 0 {
			continue
		}
		if info.Mode().Perm()&0o022 != 0 {
			continue
		}
		return c
	}
	t.Skip("no trusted system digest candidate on this host")
	return ""
}

// ownerVerdict calls one of the rule's checks on a path and reports
// whether it accepted or refused it.
//
// The reference principal is pinned to uid 0, which is the owner of the
// system tools and of the root directories, so the checks read a real
// difference between a reference-owned and a caller-owned object.
func ownerVerdict(t *testing.T, check, path string) string {
	t.Helper()
	script := ruleHelpers(t) +
		"stratum_ref=0\n" +
		check + " " + shellQuote(path) + " && printf 'ACCEPTED' || printf 'REFUSED'\n"
	return runShellFunc(t, script)
}

// toolOwnerVerdict is the verdict of the tool owner check.
func toolOwnerVerdict(t *testing.T, path string) string {
	t.Helper()
	return ownerVerdict(t, "stratum_tool_ok", path)
}

// dirOwnerVerdict is the verdict of the directory owner check.
func dirOwnerVerdict(t *testing.T, path string) string {
	t.Helper()
	return ownerVerdict(t, "stratum_dir_ok", path)
}

// TestToolOwnerCheckIsDiscriminating proves the tool owner check reads
// the OWNER and not something else.
//
// The same check must refuse a caller-owned tool and accept a
// reference-owned one. If it refuses both, it is refusing everything,
// and the owner tests above prove nothing.
func TestToolOwnerCheckIsDiscriminating(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; ownership cannot be distinguished")
	}
	dir := trustedTestDir(t)
	tool := filepath.Join(dir, "sha256sum")
	makeTool(t, tool, strings.Repeat("a", 64))

	if got := toolOwnerVerdict(t, tool); got != "REFUSED" {
		t.Errorf("a caller-owned tool must be refused, got %q", got)
	}
	if got := toolOwnerVerdict(t, trustedSystemTool(t)); got != "ACCEPTED" {
		t.Errorf("a reference-owned tool must be accepted, got %q; the check refuses everything", got)
	}
}

// TestDirOwnerCheckIsDiscriminating proves the directory owner check
// reads the OWNER and not something else.
func TestDirOwnerCheckIsDiscriminating(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; ownership cannot be distinguished")
	}
	dir := trustedTestDir(t)
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := dirOwnerVerdict(t, dir); got != "REFUSED" {
		t.Errorf("a caller-owned directory must be refused, got %q", got)
	}
	// "/" is owned by the reference principal on every host and is never
	// group- or other-writable, so it is the portable control.
	if got := dirOwnerVerdict(t, "/"); got != "ACCEPTED" {
		t.Errorf("a reference-owned directory must be accepted, got %q; the check refuses everything", got)
	}
}
