package apply

// Tests for the KERNEL-STYLE path resolution the trust rule performs.
//
// The rule resolves a candidate the way the kernel resolves it:
// component by component, following a symlink wherever it appears. That
// matters because the kernel resolves the path at exec time, so a
// symlink in the MIDDLE of the path puts the exec in the directory the
// link points at, and a caller who owns that directory can replace what
// is below it.
//
// The verdict for that case is hard to isolate on a normal host: the
// caller cannot create root-owned directories, and the reference
// principal cannot be both the caller and the owner of "/" at the same
// time. So these tests measure the RESOLUTION and the WALK - which
// directories the rule inspects - rather than the verdict, and the
// verdict is exercised in a container.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ruleHelpers returns the function definitions of the generated rule,
// without the stratum_digest body.
func ruleHelpers(t *testing.T) string {
	t.Helper()
	rule := trustedDigestRule(nil)
	cut := strings.Index(rule, "stratum_digest() {")
	if cut < 0 {
		t.Fatal("rule has no stratum_digest function")
	}
	return rule[:cut]
}

// TestResolvePathFollowsAnIntermediateSymlink is the regression guard
// for the resolution.
//
// The rule used to expand a symlink only when the FINAL component was
// one. A link in the MIDDLE of the path was therefore never followed,
// and the directory the kernel ends up in was never inspected.
//
// The test pins the reference principal and lays out the case:
//
//	<base>/link -> <base>/target      (the link points at a directory)
//	<base>/target/sub/sha256sum        (the candidate, behind the link)
//
// The control: the same candidate WITHOUT the link resolves to the path
// the caller wrote. The attack: the same candidate THROUGH the link
// resolves to the path the link points at.
//
// The two resolutions therefore differ, and the test says which one the
// rule performs.
func TestResolvePathFollowsAnIntermediateSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(target, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	through := filepath.Join(link, "sub", "sha256sum")
	direct := filepath.Join(target, "sub", "sha256sum")

	helpers := ruleHelpers(t)
	script := helpers +
		"stratum_resolve_path " + shellQuote(through) + "\n"
	got := runShellFunc(t, script)
	if strings.TrimSpace(got) != direct {
		t.Errorf("resolution through an intermediate symlink = %q, want %q", strings.TrimSpace(got), direct)
	}
}

// TestResolvePathWalksIntoTheLinkedDirectory is the regression guard for
// the WALK that follows the resolution.
//
// Resolving the path is only half the job. The rule must also inspect
// every directory of the RESOLVED path, because a caller who owns any of
// them can replace the tool.
//
// The test wraps the rule's own directory check and logs every
// directory it inspects. The wrapper always succeeds, so the traversal
// is not cut short by a directory the caller's own host would refuse.
//
// The candidate is reached through a link that points at a directory the
// caller owns. The linked directory must appear in the log; a walk that
// only followed the lexical ancestors would never visit it.
func TestResolvePathWalksIntoTheLinkedDirectory(t *testing.T) {
	dir := t.TempDir()
	// The directory the caller owns, reached through the link.
	owned := filepath.Join(dir, "owned")
	if err := os.Mkdir(owned, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(owned, link); err != nil {
		t.Fatal(err)
	}
	candidate := filepath.Join(link, "sha256sum")

	helpers := ruleHelpers(t)
	renamed := strings.Replace(helpers,
		"stratum_dir_ok() {",
		"stratum_dir_ok_orig() {", 1)
	if renamed == helpers {
		t.Fatal("the rule has no stratum_dir_ok function")
	}
	logFile := filepath.Join(t.TempDir(), "visited")
	script := renamed +
		"stratum_dir_ok() {\n" +
		"  printf '%s\\n' \"$1\" >> " + shellQuote(logFile) + "\n" +
		"  return 0\n" +
		"}\n" +
		"stratum_ref=0\n" +
		"stratum_resolved=$(stratum_resolve_path " + shellQuote(candidate) + ") || exit 3\n" +
		"[ -n \"$stratum_resolved\" ] || exit 4\n" +
		"while IFS= read -r stratum_row; do\n" +
		"  case \"$stratum_row\" in\n" +
		"    'D '*) stratum_dir_ok \"${stratum_row#D }\" ;;\n" +
		"  esac\n" +
		"done <<EOF\n" +
		"$(stratum_dir_chain \"$stratum_resolved\")\n" +
		"EOF\n" +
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
	if !containsPath(lines, owned) {
		t.Errorf("the walk did not inspect the linked directory %q; it visited %v", owned, lines)
	}
}

// TestResolvePathRefusesToLoop is the fail-closed case for the
// resolution: a link that points at itself must not spin.
//
// The rule must stop and refuse, not hang, and not print a path. A
// non-zero status with no output is the refusal.
func TestResolvePathRefusesToLoop(t *testing.T) {
	dir := t.TempDir()
	loop := filepath.Join(dir, "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Fatal(err)
	}
	helpers := ruleHelpers(t)
	script := helpers +
		"out=$(stratum_resolve_path " + shellQuote(loop) + " 2>/dev/null); rc=$?\n" +
		"echo \"rc=$rc\"\n" +
		"echo \"out=$out\"\n"
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("rule: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "rc=1") {
		t.Errorf("a self-referential link must be refused, not resolved: %s", text)
	}
	if !strings.Contains(text, "out=\n") {
		t.Errorf("a refused resolution must print no path: %s", text)
	}
}
