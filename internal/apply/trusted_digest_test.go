package apply

// Tests for the digest-tool trust rule.
//
// The rule decides, on the TARGET, whether the digest tool that tells the
// teardown whether machine.env still matches the receipt can be trusted.
//
// A candidate is trusted only when the object it resolves to is a regular
// file owned by the reference principal (the owner of "/" as seen at the
// target) with neither group-write nor other-write set, and the same holds
// for the link itself and for every directory the resolution passes
// through. Every helper is an absolute path. There is no PATH fallback.
//
// The mode-bit extraction is tested directly with synthetic mode strings,
// because a non-root test process cannot create root-owned files and so
// cannot isolate the mode checks from the owner check. The full owner/mode
// matrix is exercised in a container where the reference principal and the
// caller are different users.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runShellFunc runs a shell snippet and returns its output, failing the
// test on a non-zero exit.
func runShellFunc(t *testing.T, script string) string {
	t.Helper()
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("shell: %v\n%s", err, out)
	}
	return string(out)
}

// TestModeExtraction pins the bit positions. Group-write is position 6 and
// other-write is position 9 of the 10-character ls mode field, which is
// index 5 and index 8 once the type character is stripped.
//
// The group-only and other-only cases are the ones a `-perm -022` test
// would miss.
func TestModeExtraction(t *testing.T) {
	// The three helpers are pure functions of the mode string; the
	// generated rule defines them.
	rule := trustedDigestRule(nil)
	// Keep only the function definitions (everything up to stratum_digest).
	cut := strings.Index(rule, "stratum_digest() {")
	if cut < 0 {
		t.Fatal("rule has no stratum_digest function")
	}
	helpers := rule[:cut]
	cases := []struct {
		mode   string
		typeCh string
		groupW string
		otherW string
	}{
		{"drwxr-xr-x", "d", "-", "-"},
		{"drwxrwxr-x", "d", "w", "-"}, // 0775: group-write ONLY
		{"drwx----w-", "d", "-", "w"}, // 0702: other-write ONLY
		{"drwxrwxrwx", "d", "w", "w"}, // 0777
		{"-rwxr-xr-x", "-", "-", "-"},
		{"-rwxrwxr-x", "-", "w", "-"},
		{"-rwx----w-", "-", "-", "w"},
		{"lrwxrwxrwx", "l", "w", "w"}, // a symlink's own mode
	}
	for _, c := range cases {
		script := helpers +
			"printf '%s|%s|%s' \"$(stratum_type " + shellQuote(c.mode) + ")\" " +
			"\"$(stratum_group_write " + shellQuote(c.mode) + ")\" " +
			"\"$(stratum_other_write " + shellQuote(c.mode) + ")\"\n"
		got := runShellFunc(t, script)
		want := c.typeCh + "|" + c.groupW + "|" + c.otherW
		if got != want {
			t.Errorf("mode %q: got %q, want %q", c.mode, got, want)
		}
	}
}

// digestOf runs the trust rule over the given candidate list and returns
// whatever digest it produced and its exit status.
func digestOf(t *testing.T, candidates []string, file string) (string, string) {
	t.Helper()
	script := trustedDigestRule(candidates) +
		"stratum_digest " + shellQuote(file) + " 2>/dev/null; echo \"rc=$?\"\n"
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("rule: %v\n%s", err, out)
	}
	text := string(out)
	digest := ""
	rc := ""
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "rc=") {
			rc = strings.TrimPrefix(line, "rc=")
			continue
		}
		if digest == "" && len(line) == 64 && isSHA256(line) {
			digest = line
		}
	}
	return digest, rc
}

// makeTool writes a digest tool at path that reports the given digest for
// whatever file it is given.
func makeTool(t *testing.T, path, digest string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\nprintf '%s  %s\\n' " + digest + " \"$1\"\n"
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestRuleUsesTheRealSystemTool: on an ordinary machine the absolute
// candidate is trusted and the digest is the real one.
func TestRuleUsesTheRealSystemTool(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("hello\n"))
	want := hex.EncodeToString(sum[:])
	got, rc := digestOf(t, trustedDigestCandidates, file)
	if rc != "0" {
		t.Errorf("a clean system candidate should be used, rc=%s", rc)
	}
	if got != want {
		t.Errorf("digest = %q, want %q", got, want)
	}
}

// TestRuleRefusesACallerOwnedCandidate is the owner check. A tool the
// caller owns can be rewritten by the caller to report any digest, so it
// proves nothing about the file.
func TestRuleRefusesACallerOwnedCandidate(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; ownership cannot be distinguished")
	}
	dir := t.TempDir()
	tool := filepath.Join(dir, "sha256sum")
	want := strings.Repeat("a", 64)
	makeTool(t, tool, want)
	got, rc := digestOf(t, []string{tool}, "/etc/hostname")
	if rc == "0" {
		t.Errorf("a caller-owned candidate must be refused, but it produced %q", got)
	}
	if got != "" {
		t.Errorf("a refused candidate must produce no digest, got %q", got)
	}
}

// TestRuleRefusesACallerOwnedDirectory: a tool inside a directory the
// caller owns can be replaced by the caller at any time.
func TestRuleRefusesACallerOwnedDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; ownership cannot be distinguished")
	}
	dir := t.TempDir()
	tool := filepath.Join(dir, "sha256sum")
	makeTool(t, tool, strings.Repeat("a", 64))
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	got, rc := digestOf(t, []string{tool}, "/etc/hostname")
	if rc == "0" {
		t.Errorf("a candidate in a caller-owned directory must be refused, but it produced %q", got)
	}
}

// TestRuleFailsClosedWithNoCandidates: with no candidate at all the rule
// fails rather than reporting a digest.
func TestRuleFailsClosedWithNoCandidates(t *testing.T) {
	got, rc := digestOf(t, nil, "/etc/hostname")
	if rc == "0" {
		t.Errorf("with no candidate the rule must fail, but it produced %q", got)
	}
	if got != "" {
		t.Errorf("with no candidate the rule must print no digest, got %q", got)
	}
}

// TestRuleRefusesWhenTheCallerIsTheReferencePrincipal: a caller that owns
// the trusted tools can rewrite them, so their content proves nothing.
func TestRuleRefusesWhenTheCallerIsTheReferencePrincipal(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("this needs the caller to be the reference principal")
	}
	dir := t.TempDir()
	tool := filepath.Join(dir, "sha256sum")
	makeTool(t, tool, strings.Repeat("a", 64))
	got, rc := digestOf(t, []string{tool}, "/etc/hostname")
	if rc == "0" {
		t.Errorf("a root caller must be refused, but it produced %q", got)
	}
}

// TestRuleIgnoresPathForTheDecision plants a lying helper first on PATH. The
// rule must not consult PATH for anything the decision depends on.
func TestRuleIgnoresPathForTheDecision(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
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
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := trustedDigestRule(trustedDigestCandidates) +
		"stratum_digest " + shellQuote(file) + " 2>/dev/null; echo \"rc=$?\"\n"
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + planted + ":" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("rule: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "rc=0") {
		t.Errorf("a clean candidate must still be used with lying helpers on PATH\n%s", text)
	}
}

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
// teardown removes its temp file, so rm IS called. The planted rm records
// that it was called; the real rm is used instead, so it never is.
func TestTeardownUsesThePinnedRm(t *testing.T) {
	home, sum := writeHome(t, "export TOKEN=abc\n")
	// Remove machine.env so the teardown takes the "no machine.env"
	// branch, which is the one that cleans up the profile temp file.
	if err := os.Remove(filepath.Join(home, ".config", "stratum", "machine.env")); err != nil {
		t.Fatal(err)
	}
	// The profile holds only the canonical line, so grep -vxF selects
	// nothing and the teardown removes the temp file it wrote.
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
