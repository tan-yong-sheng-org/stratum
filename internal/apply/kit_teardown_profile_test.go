package apply

// Tests for the landing the teardown removes, and the ones it leaves.
//
// The teardown removes a landing in two parts: the file itself, and the
// line it put in the operator's .profile. The two parts can fail
// independently, and a failure in one must not orphan the other.
//
// The case this file covers is the one where the .profile held ONLY the
// canonical line. The rewrite is done with "grep -vxF", which selects
// every line EXCEPT the canonical one, and exits 1 when it selects
// nothing. That status 1 is not an error: it means the profile held
// nothing but the canonical line, so the correct rewrite is an EMPTY
// profile.
//
// Treating status 1 as an error deleted the empty temp file and left
// the canonical line in place. The teardown then removed the receipt, so
// the line in .profile survived with nothing pointing at it: an
// orphaned landing that no later teardown can find.
//
// The test therefore checks both halves: the canonical line is GONE, and
// the receipt is GONE. Checking only one of them passes against the
// broken behaviour.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// profileHasLine reports whether the .profile still holds the canonical
// kit line.
func profileHasLine(t *testing.T, home string) bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, ".profile"))
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == kitEnvProfileLine {
			return true
		}
	}
	return false
}

// TestTeardownRemovesTheCanonicalProfileLine is the regression guard for
// the orphaned landing.
//
// The profile holds ONLY the canonical line, so the rewrite selects
// nothing and the profile becomes empty. Both the line and the receipt
// must be gone afterwards.
func TestTeardownRemovesTheCanonicalProfileLine(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	// Replace the profile with one that holds ONLY the canonical line.
	prof := filepath.Join(home, ".profile")
	if err := os.WriteFile(prof, []byte(kitEnvProfileLine+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := runTeardown(t, home, sum, "")
	if err != nil {
		t.Fatalf("teardown: %v\n%s", err, out)
	}
	if profileHasLine(t, home) {
		t.Errorf("the canonical profile line must be removed\n%s", out)
	}
	if receiptExists(t, home) {
		t.Errorf("the receipt must be removed\n%s", out)
	}
}

// TestTeardownKeepsTheOtherProfileLines is the control for the test
// above.
//
// The profile holds other lines too, so the rewrite selects them and
// keeps them. A rewrite that emptied the profile would pass the test
// above while breaking the operator's own profile.
func TestTeardownKeepsTheOtherProfileLines(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	prof := filepath.Join(home, ".profile")
	if err := os.WriteFile(prof, []byte("# mine\nexport MINE=1\n"+kitEnvProfileLine+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := runTeardown(t, home, sum, "")
	if err != nil {
		t.Fatalf("teardown: %v\n%s", err, out)
	}
	if profileHasLine(t, home) {
		t.Errorf("the canonical profile line must be removed\n%s", out)
	}
	data, err := os.ReadFile(prof)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	if !strings.Contains(string(data), "export MINE=1") {
		t.Errorf("the operator's own profile lines must survive\n%s", out)
	}
}
