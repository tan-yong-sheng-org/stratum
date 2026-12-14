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

// TestRuleRefusesACallerOwnedAncestor is the ancestor-chain check.
//
// The rule used to check only the candidate's OWN directory, and it read
// that directory with a DEREFERENCING read. So a candidate reached
// through a symlinked ancestor - attacker/bin -> /usr/bin, with the
// candidate at attacker/bin/sha256sum - was checked against /usr/bin and
// the caller-owned directory holding the link was never looked at.
//
// The kernel resolves the path lexically at exec time, so the caller who
// owns that directory can repoint the link between the check and the
// exec, and the exec runs a different program than the one inspected.
//
// This is a rule-contract violation as much as a hole: the rule says
// every directory the resolution passes through is checked, and a
// symlinked ancestor is one.
//
// The candidate lives under a directory that is NOT under /tmp, because
// /tmp is world-writable and the ancestor walk refuses it, which would
// make the test pass for the wrong reason.
func TestRuleRefusesACallerOwnedAncestor(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; ownership cannot be distinguished")
	}
	dir := trustedTestDir(t)
	owned := filepath.Join(dir, "owned")
	if err := os.Mkdir(owned, 0o755); err != nil {
		t.Fatal(err)
	}
	// "bin" -> /usr/bin, so the candidate resolves to the real system
	// tool and every check on the target itself passes.
	bin := filepath.Join(owned, "bin")
	if err := os.Symlink("/usr/bin", bin); err != nil {
		t.Fatal(err)
	}
	cand := filepath.Join(bin, "sha256sum")
	got, rc := digestOf(t, []string{cand}, "/etc/hostname")
	if rc == "0" {
		t.Errorf("a candidate under a caller-owned ancestor must be refused, but it produced %q", got)
	}
	if got != "" {
		t.Errorf("a refused candidate must produce no digest, got %q", got)
	}
}

// TestRuleRefusesAWorldWritableAncestor: the same shape, with the
// ancestor writable by everyone rather than owned by the caller.
func TestRuleRefusesAWorldWritableAncestor(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; ownership cannot be distinguished")
	}
	dir := trustedTestDir(t)
	anc := filepath.Join(dir, "anc")
	if err := os.Mkdir(anc, 0o777); err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(anc, "inner")); err != nil {
		t.Fatal(err)
	}
	cand := filepath.Join(anc, "inner", "sha256sum")
	got, rc := digestOf(t, []string{cand}, "/etc/hostname")
	if rc == "0" {
		t.Errorf("a candidate under a world-writable ancestor must be refused, but it produced %q", got)
	}
}

// trustedTestDir returns a directory whose ANCESTORS are all trusted, so a
// test can isolate one specific check.
//
// t.TempDir() is not usable for this: it lands under /tmp, which is
// world-writable, and the ancestor walk refuses it - so every candidate
// there would be refused regardless of the check under test, and the test
// would pass for the wrong reason.
func trustedTestDir(t *testing.T) string {
	t.Helper()
	base := os.Getenv("STRATUM_TRUSTED_TEST_BASE")
	if base == "" {
		base = os.Getenv("HOME")
	}
	if base == "" {
		t.Skip("no trusted base directory for the test")
	}
	dir, err := os.MkdirTemp(base, "stratum-trust-")
	if err != nil {
		t.Skipf("cannot create a test directory under %s: %v", base, err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

// TestComponentCheckReadsTheLinkAndNotItsTarget is the discriminating test
// for the ancestor walk.
//
// The walk must inspect each path component LEXICALLY, without
// dereferencing it. A dereferencing read describes the component's TARGET
// and never the component itself, so a symlink the caller owns would be
// described by whatever it points at, and would go unchecked.
//
// The test pins the reference principal to uid 0 and uses a symlink the
// CALLER owns that points at a root-owned directory (/usr/bin). Then:
//
//   - a lexical read sees the LINK: type l, owner = the caller, who is not
//     uid 0 -> the owner check fails -> REFUSED
//   - a dereferencing read sees the TARGET: type d, owner 0, no write bits
//     -> every check passes -> ACCEPTED
//
// The two reads therefore disagree, and the test says which one the rule
// uses. No root is needed to run it: the reference principal is a value the
// test supplies, and the symlink is created by the caller in a directory it
// owns.
//
// This is the case the container matrix calls "callerlinkcomponent".
func TestComponentCheckReadsTheLinkAndNotItsTarget(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root owns everything; the caller cannot own the link")
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	if err := os.Symlink("/usr/bin", link); err != nil {
		t.Fatal(err)
	}

	rule := trustedDigestRule(nil)
	cut := strings.Index(rule, "stratum_digest() {")
	if cut < 0 {
		t.Fatal("rule has no stratum_digest function")
	}
	helpers := rule[:cut]

	// The reference principal is uid 0 and the caller is not, so this
	// check decides the link on the READ alone.
	check := helpers +
		"stratum_ref=0\n" +
		"stratum_component_ok " + shellQuote(link) + " && printf 'ACCEPTED' || printf 'REFUSED'\n"
	got := runShellFunc(t, check)
	if got != "REFUSED" {
		t.Errorf("a caller-owned link must be refused by a lexical component read, got %q", got)
	}

	// The control: the same helper, reading the TARGET of that link, is
	// satisfied. This proves the test discriminates the two reads and is
	// not passing because every check fails.
	target := "/usr/bin"
	check = helpers +
		"stratum_ref=0\n" +
		"stratum_component_ok " + shellQuote(target) + " && printf 'ACCEPTED' || printf 'REFUSED'\n"
	got = runShellFunc(t, check)
	if got != "ACCEPTED" {
		t.Errorf("the root-owned target must be accepted, got %q; the test cannot discriminate the two reads", got)
	}
}

// TestAncestorsWalkVisitsEveryDirectoryAbove is the permanent regression
// guard for the ancestor walk.
//
// The walk must inspect EVERY directory between the path and /, not just
// the one that holds the file. A defect in any ancestor is a defect in the
// path.
//
// The test measures the walk's TRAVERSAL rather than its verdict, because
// a verdict is hard to isolate on a normal host: the caller cannot create
// root-owned directories, and the reference principal cannot be both the
// caller and the owner of "/" at the same time.
//
// So the walk's own component check is wrapped and every path it visits
// is logged. The test then asserts that the walk reached the GRANDPARENT
// of the path, not only its immediate parent.
//
// A walk that stopped at the immediate directory, or that skipped a level,
// would never log the grandparent, and the test fails.
func TestAncestorsWalkVisitsEveryDirectoryAbove(t *testing.T) {
	dir := t.TempDir()
	grandparent := filepath.Join(dir, "gp")
	if err := os.Mkdir(grandparent, 0o755); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(grandparent, "p")
	if err := os.Mkdir(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	leaf := filepath.Join(parent, "leaf")

	rule := trustedDigestRule(nil)
	cut := strings.Index(rule, "stratum_digest() {")
	if cut < 0 {
		t.Fatal("rule has no stratum_digest function")
	}
	helpers := rule[:cut]

	// Rename the real component check and put a logging wrapper in its
	// place. The wrapper ALWAYS succeeds, so the traversal is not cut
	// short by a component the caller's own host would refuse (on a
	// normal host /tmp is world-writable, and the walk would stop there
	// before it reached the directories the test is about). The walk's
	// own verdicts are measured elsewhere; this test measures only which
	// components it VISITS.
	renamed := strings.Replace(helpers,
		"stratum_component_ok() {",
		"stratum_component_ok_orig() {", 1)
	if renamed == helpers {
		t.Fatal("the rule has no stratum_component_ok function")
	}
	logFile := filepath.Join(t.TempDir(), "visited")
	script := renamed +
		"stratum_component_ok() {\n" +
		"  printf '%s\\n' \"$1\" >> " + shellQuote(logFile) + "\n" +
		"  return 0\n" +
		"}\n" +
		"stratum_ref=0\n" +
		"stratum_ancestors_ok " + shellQuote(leaf) + " >/dev/null 2>&1\n" +
		"exit 0\n"

	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("rule: %v\n%s", err, out)
	}
	visited, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("the walk logged nothing: %v", err)
	}
	lines := strings.Fields(string(visited))
	if len(lines) == 0 {
		t.Fatal("the walk inspected no component at all")
	}
	if !containsPath(lines, grandparent) {
		t.Errorf("the walk did not inspect the grandparent %q; it visited %v", grandparent, lines)
	}
	if !containsPath(lines, parent) {
		t.Errorf("the walk did not inspect the parent %q; it visited %v", parent, lines)
	}
	if !containsPath(lines, "/") {
		t.Errorf("the walk did not inspect the root; it visited %v", lines)
	}
}

// containsPath reports whether paths contains want.
func containsPath(paths []string, want string) bool {
	for _, p := range paths {
		if p == want {
			return true
		}
	}
	return false
}

// TestRuleFailsClosedWithNoCandidates: with no candidate at all the rule
// fails rather than reporting a digest.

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
