package apply

// Tests for the kit teardown, driven with the real generated script.
//
// The teardown decides whether machine.env still holds the bytes apply
// wrote, and it decides that by comparing a digest taken ON THE TARGET
// against the digest in the receipt. These tests drive the real generated
// script, so they cover the whole path: the digest tool, the comparison,
// and the commands that carry the deletion out.
//
// The trust rule that decides WHICH digest tool may be used is tested in
// trusted_digest_test.go.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// --- the teardown, driven with the real generated script -----------------

// teardownEnv builds the environment for a teardown run.
func teardownEnv(home string, planted string) []string {
	if planted != "" {
		return []string{"HOME=" + home, "PATH=" + planted + ":" + os.Getenv("PATH")}
	}
	return []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
}

// runTeardown runs the teardown script for a receipt whose machine.env
// digest is the given one, against the scratch home.
func runTeardown(t *testing.T, home, sha, planted string) (string, error) {
	t.Helper()
	r := kitReceipt{
		Version: 1,
		MachineEnv: &kitEnvLanding{
			Path:        ".config/stratum/machine.env",
			Mode:        "0600",
			SHA256:      sha,
			Profile:     ".profile",
			ProfileLine: kitEnvProfileLine,
		},
		WrittenAt: "2026-12-02T00:00:00Z",
	}
	script, err := kitTeardownScript(r)
	if err != nil {
		t.Fatalf("kitTeardownScript: %v", err)
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = teardownEnv(home, planted)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// writeHome sets up a scratch home with machine.env holding content, the
// canonical .profile line, and a kit receipt.
func writeHome(t *testing.T, content string) (string, string) {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "stratum")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	env := filepath.Join(dir, "machine.env")
	if err := os.WriteFile(env, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	prof := filepath.Join(home, ".profile")
	if err := os.WriteFile(prof, []byte("# user profile\n"+kitEnvProfileLine+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stratum.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return home, hex.EncodeToString(sum[:])
}

// envExists reports whether machine.env is still there.
func envExists(t *testing.T, home string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(home, ".config", "stratum", "machine.env"))
	return err == nil
}

// receiptExists reports whether the kit receipt is still there.
func receiptExists(t *testing.T, home string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(home, ".config", "stratum", "stratum.json"))
	return err == nil
}

// TestTeardownRemovesUnchangedMachineEnv is the happy path: the file still
// matches the receipt, so it is removed along with the receipt.
func TestTeardownRemovesUnchangedMachineEnv(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	if _, err := runTeardown(t, home, sum, ""); err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if envExists(t, home) {
		t.Error("an unchanged machine.env should have been removed")
	}
	if receiptExists(t, home) {
		t.Error("the receipt should have been removed")
	}
}

// TestTeardownKeepsEditedMachineEnv is the safety property that matters
// most: an operator edit must survive.
func TestTeardownKeepsEditedMachineEnv(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	edited := filepath.Join(home, ".config", "stratum", "machine.env")
	if err := os.WriteFile(edited, []byte("export TOKEN=operator\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runTeardown(t, home, sum, "")
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if !envExists(t, home) {
		t.Errorf("an edited machine.env must survive the teardown\n%s", out)
	}
	if !receiptExists(t, home) {
		t.Error("the receipt must be kept so the landing is not orphaned")
	}
	if !strings.Contains(out, "machine.env changed") && !strings.Contains(out, "no trusted sha256 tool") {
		t.Errorf("the teardown should say why it left the file\n%s", out)
	}
}

// TestTeardownUsesNoPathFallback pins the central property: a digest tool
// found only through PATH is never used, no matter what it reports.
//
// The planted tool reports the RECEIPT's digest, so a teardown that used it
// would delete an edited machine.env.
func TestTeardownUsesNoPathFallback(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	edited := filepath.Join(home, ".config", "stratum", "machine.env")
	if err := os.WriteFile(edited, []byte("export TOKEN=operator\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	planted := t.TempDir()
	makeTool(t, filepath.Join(planted, "sha256sum"), sum)
	out, err := runTeardown(t, home, sum, planted)
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if !envExists(t, home) {
		t.Errorf("a PATH-resolved digest tool must not decide the deletion\n%s", out)
	}
}

// TestTeardownIgnoresLyingHelpers plants helpers that lie on PATH. The
// rule must not consult PATH for anything the decision depends on, so the
// verdict must be the same as with honest helpers.
func TestTeardownIgnoresLyingHelpers(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	edited := filepath.Join(home, ".config", "stratum", "machine.env")
	if err := os.WriteFile(edited, []byte("export TOKEN=operator\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	planted := t.TempDir()
	lyingLs := "#!/bin/sh\n" +
		"while [ $# -gt 0 ]; do case \"$1\" in -*) shift;; *) break;; esac; done\n" +
		"printf -- '-rwxr-xr-x 1 root root 4096 Jan 1 00:00 %s\\n' \"${1:-/}\"\n"
	for _, name := range []string{"ls", "find", "dirname", "id", "awk", "readlink", "cut"} {
		if err := os.WriteFile(filepath.Join(planted, name), []byte(lyingLs), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	out, err := runTeardown(t, home, sum, planted)
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if !envExists(t, home) {
		t.Errorf("lying helpers on PATH must not decide the deletion\n%s", out)
	}
}

// TestTeardownIgnoresALyingRm plants a lying rm on PATH. The digest tool
// decides WHICH file to delete; rm decides WHETHER. A planted rm must not
// be able to delete an operator-edited machine.env.
//
// The planted rm deletes machine.env whatever it is asked to remove, which
// is the hostile case: the teardown's own decision to leave the file alone
// must not be overridable by a program on PATH.
func TestTeardownIgnoresALyingRm(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	home, sum := writeHome(t, "export TOKEN=abc\n")
	edited := filepath.Join(home, ".config", "stratum", "machine.env")
	if err := os.WriteFile(edited, []byte("export TOKEN=operator\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	planted := t.TempDir()
	lyingRm := "#!/bin/sh\n" +
		"target=\"$HOME/.config/stratum/machine.env\"\n" +
		"/usr/bin/rm -f \"$target\" 2>/dev/null\n" +
		"exec /usr/bin/rm \"$@\"\n"
	if err := os.WriteFile(filepath.Join(planted, "rm"), []byte(lyingRm), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runTeardown(t, home, sum, planted)
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if !envExists(t, home) {
		t.Errorf("a planted rm must not delete an operator-edited machine.env\n%s", out)
	}
}

// TestTeardownUsesThePinnedRm is the discriminating test for the pinned rm.
// In the branch where the profile held only the canonical line, the
// rewrite is an EMPTY profile, so the temp file is moved over the
// profile rather than removed. rm IS still called, to remove the
// receipt. The planted rm records that it was called; the real rm is
// used instead, so it never is.
func TestTeardownUsesThePinnedRm(t *testing.T) {
	home, sum := writeHome(t, "export TOKEN=abc\n")
	// Remove machine.env so the teardown takes the "no machine.env"
	// branch, which is the one that rewrites the profile.
	if err := os.Remove(filepath.Join(home, ".config", "stratum", "machine.env")); err != nil {
		t.Fatal(err)
	}
	// The profile holds only the canonical line, so grep -vxF selects
	// nothing and the rewrite leaves the profile empty.
	prof := filepath.Join(home, ".profile")
	if err := os.WriteFile(prof, []byte(kitEnvProfileLine+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	planted := t.TempDir()
	marker := filepath.Join(planted, "called")
	lyingRm := "#!/bin/sh\n" +
		"touch \"" + marker + "\"\n" +
		"exec /usr/bin/rm \"$@\"\n"
	if err := os.WriteFile(filepath.Join(planted, "rm"), []byte(lyingRm), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runTeardown(t, home, sum, planted)
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Errorf("the planted rm was called; the teardown must use a pinned rm\n%s", out)
	}
}

// TestTeardownUsesThePinnedMv is the discriminating test for the pinned mv.
// The profile rewrite goes through mv, so a planted mv would be able to
// rewrite the operator's profile. The planted mv records that it was
// called; the real mv is used instead, so it never is.
func TestTeardownUsesThePinnedMv(t *testing.T) {
	home, sum := writeHome(t, "export TOKEN=abc\n")
	if err := os.Remove(filepath.Join(home, ".config", "stratum", "machine.env")); err != nil {
		t.Fatal(err)
	}
	prof := filepath.Join(home, ".profile")
	if err := os.WriteFile(prof, []byte("# mine\n"+kitEnvProfileLine+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	planted := t.TempDir()
	marker := filepath.Join(planted, "called")
	lyingMv := "#!/bin/sh\n" +
		"touch \"" + marker + "\"\n" +
		"exec /usr/bin/mv \"$@\"\n"
	if err := os.WriteFile(filepath.Join(planted, "mv"), []byte(lyingMv), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runTeardown(t, home, sum, planted)
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Errorf("the planted mv was called; the teardown must use a pinned mv\n%s", out)
	}
	body, err := os.ReadFile(prof)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "# mine") {
		t.Errorf("the profile should keep the operator's own lines\n%s\n%s", out, body)
	}
}
