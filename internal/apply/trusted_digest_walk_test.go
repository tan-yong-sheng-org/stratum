package apply

// Tests for the lexical traversal the trust rule performs.
//
// The rule inspects the components of a candidate path WITHOUT
// dereferencing them, and walks from the containing directory up to the
// root. These tests cover that traversal: that it reads a link rather
// than the object it points at, and that it visits every directory above
// the one holding the candidate.
//
// The verdicts the rule reaches are tested in trusted_digest_test.go.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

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
	lines := splitVisited(string(visited))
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

// splitVisited splits the walk log into paths, one per line. A path may
// contain a space, so strings.Fields would cut it in half.
func splitVisited(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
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
