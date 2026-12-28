package kit

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The git hook in .githooks/ enforces the same token budget this package
// enforces. If the two drift, the repository answers "how big may a
// file be" in two different ways, and whichever one an agent reads, it
// disagrees with the other. The tests below pin them together.

// hookScriptPath is the path of the hook script, relative to this
// package.
const hookScriptPath = "../../.githooks/check-file-budget.sh"

// TestHookBudgetMatchesKitBudget pins the budget the hook enforces to
// the constants the kit enforces.
func TestHookBudgetMatchesKitBudget(t *testing.T) {
	src, err := os.ReadFile(hookScriptPath)
	if err != nil {
		t.Fatalf("read %s: %v", hookScriptPath, err)
	}

	got := map[string]int{}
	for _, name := range []string{"MAX_TOKENS", "WARN_TOKENS", "BYTES_PER_TOKEN"} {
		re := regexp.MustCompile(`(?m)^` + name + `=(\d+)$`)
		m := re.FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s does not set %s", hookScriptPath, name)
		}
		n, err := strconv.Atoi(string(m[1]))
		if err != nil {
			t.Fatalf("%s is not a number: %v", name, err)
		}
		got[name] = n
	}

	if got["BYTES_PER_TOKEN"] != BudgetBytesPerToken {
		t.Errorf("hook bytes per token = %d, kit = %d",
			got["BYTES_PER_TOKEN"], BudgetBytesPerToken)
	}
	if max := got["MAX_TOKENS"] * got["BYTES_PER_TOKEN"]; max != BudgetMaxBytes {
		t.Errorf("hook max = %d bytes, kit = %d", max, BudgetMaxBytes)
	}
	if warn := got["WARN_TOKENS"] * got["BYTES_PER_TOKEN"]; warn != BudgetWarnBytes {
		t.Errorf("hook warn = %d bytes, kit = %d", warn, BudgetWarnBytes)
	}
}

// TestHookBudgetBlocksGrowthOverTheLimit drives the hook script against
// a scratch repository. A gate that has never been seen to fail is not
// a gate.
func TestHookBudgetBlocksGrowthOverTheLimit(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	script, err := filepath.Abs(hookScriptPath)
	if err != nil {
		t.Fatal(err)
	}

	repo := t.TempDir()
	gitRun(t, repo, "init", "-q")
	gitRun(t, repo, "config", "user.email", "hook@example.com")
	gitRun(t, repo, "config", "user.name", "hook test")

	// A file that is already over the limit, committed before the hook
	// existed. It may shrink, but it may not grow.
	writeFile(t, repo, "legacy.md", strings.Repeat("a", 25000))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "legacy")

	t.Run("a new file over the limit is blocked", func(t *testing.T) {
		writeFile(t, repo, "big.md", strings.Repeat("b", 25000))
		gitRun(t, repo, "add", "big.md")
		out, err := runHook(t, repo, script, "staged")
		if err == nil {
			t.Fatalf("the hook accepted a new 25000 byte file, output:\n%s", out)
		}
		if !strings.Contains(out, "big.md") {
			t.Errorf("the failure does not name the file, output:\n%s", out)
		}
	})

	t.Run("a file no agent authors is not measured", func(t *testing.T) {
		// A lockfile is a generated index of other people's packages, and
		// generated code is build output. Neither is authored by an
		// agent, and splitting one means nothing.
		for _, name := range []string{"go.sum", "api.pb.go", "types_generated.go", "Cargo.lock"} {
			gitRun(t, repo, "reset", "-q")
			writeFile(t, repo, name, strings.Repeat("b", 25000))
			gitRun(t, repo, "add", name)
			out, err := runHook(t, repo, script, "staged")
			if err != nil {
				t.Errorf("the hook blocked %s: %v\n%s", name, err, out)
			}
			if strings.Contains(out, name) {
				t.Errorf("the hook reported %s, output:\n%s", name, out)
			}
		}
	})

	t.Run("a file under the limit is accepted", func(t *testing.T) {
		gitRun(t, repo, "reset", "-q")
		writeFile(t, repo, "small.md", strings.Repeat("c", 100))
		gitRun(t, repo, "add", "small.md")
		out, err := runHook(t, repo, script, "staged")
		if err != nil {
			t.Fatalf("the hook rejected a 100 byte file: %v\n%s", err, out)
		}
		// A file under the warning line is not worth a mention. A hook
		// that names every file it looks at teaches the reader to
		// ignore it.
		if strings.Contains(out, "small.md") {
			t.Errorf("the hook reported a file under the warning line, output:\n%s", out)
		}
	})

	t.Run("a file over the warning line is reported but not blocked", func(t *testing.T) {
		gitRun(t, repo, "reset", "-q")
		writeFile(t, repo, "warn.md", strings.Repeat("c", 17000))
		gitRun(t, repo, "add", "warn.md")
		out, err := runHook(t, repo, script, "staged")
		if err != nil {
			t.Fatalf("the hook blocked a file under the limit: %v\n%s", err, out)
		}
		if !strings.Contains(out, "warn.md") {
			t.Errorf("the hook did not report a file over the warning line, output:\n%s", out)
		}
	})

	t.Run("a legacy file that grows is blocked", func(t *testing.T) {
		gitRun(t, repo, "reset", "-q")
		writeFile(t, repo, "legacy.md", strings.Repeat("a", 26000))
		gitRun(t, repo, "add", "legacy.md")
		out, err := runHook(t, repo, script, "staged")
		if err == nil {
			t.Fatalf("the hook accepted a legacy file that grew, output:\n%s", out)
		}
	})

	t.Run("a legacy file that shrinks is accepted", func(t *testing.T) {
		gitRun(t, repo, "reset", "-q")
		writeFile(t, repo, "legacy.md", strings.Repeat("a", 24000))
		gitRun(t, repo, "add", "legacy.md")
		out, err := runHook(t, repo, script, "staged")
		if err != nil {
			t.Fatalf("the hook rejected a legacy file that shrank: %v\n%s", err, out)
		}
	})

	t.Run("a binary file is not measured", func(t *testing.T) {
		gitRun(t, repo, "reset", "-q")
		// NUL bytes: build output or an image, where a byte count says
		// nothing about the context it costs.
		writeFile(t, repo, "blob.bin", strings.Repeat("\x00", 25000))
		gitRun(t, repo, "add", "blob.bin")
		out, err := runHook(t, repo, script, "staged")
		if err != nil {
			t.Fatalf("the hook rejected a binary file: %v\n%s", err, out)
		}
		if strings.Contains(out, "blob.bin") {
			t.Errorf("the hook measured a binary file, output:\n%s", out)
		}
	})
}

// TestHookBudgetBlocksGrowthInARange covers the mode the pre-push hook
// and CI use: the files that changed between two commits, rather than
// the files in the index.
func TestHookBudgetBlocksGrowthInARange(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	script, err := filepath.Abs(hookScriptPath)
	if err != nil {
		t.Fatal(err)
	}

	repo := t.TempDir()
	gitRun(t, repo, "init", "-q")
	gitRun(t, repo, "config", "user.email", "hook@example.com")
	gitRun(t, repo, "config", "user.name", "hook test")
	writeFile(t, repo, "small.md", strings.Repeat("a", 100))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "small")
	base := gitRevParse(t, repo, "HEAD")

	writeFile(t, repo, "big.md", strings.Repeat("b", 25000))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "big")
	head := gitRevParse(t, repo, "HEAD")

	out, err := runHook(t, repo, script, "range", base, head)
	if err == nil {
		t.Fatalf("the hook accepted a range with a new 25000 byte file, output:\n%s", out)
	}
	if !strings.Contains(out, "big.md") {
		t.Errorf("the failure does not name the file, output:\n%s", out)
	}

	// The same range without the oversize file has to pass.
	writeFile(t, repo, "small.md", strings.Repeat("a", 200))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "small again")
	clean := gitRevParse(t, repo, "HEAD")
	out, err = runHook(t, repo, script, "range", head, clean)
	if err != nil {
		t.Fatalf("the hook rejected a range of small files: %v\n%s", err, out)
	}

	// A base or head that does not resolve has to fail. A hook that
	// measures nothing and reports success is worse than no hook: it
	// looks like the gate ran.
	t.Run("a base that does not resolve fails", func(t *testing.T) {
		out, err := runHook(t, repo, script, "range", "nosuchref", head)
		if err == nil {
			t.Fatalf("the hook accepted a base that does not resolve, output:\n%s", out)
		}
		if !strings.Contains(out, "unknown base") {
			t.Errorf("the failure does not name the problem, output:\n%s", out)
		}
	})

	t.Run("a head that does not resolve fails", func(t *testing.T) {
		out, err := runHook(t, repo, script, "range", base, "nosuchref")
		if err == nil {
			t.Fatalf("the hook accepted a head that does not resolve, output:\n%s", out)
		}
		if !strings.Contains(out, "unknown head") {
			t.Errorf("the failure does not name the problem, output:\n%s", out)
		}
	})
}

// TestHookBudgetMatchesTheCICommand runs the budget gate the way the CI
// workflow runs it: over the range between a commit and its parent. If
// the workflow and the script ever disagree about what a range is, the
// server would enforce something other than what the local hooks do.
func TestHookBudgetMatchesTheCICommand(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	script, err := filepath.Abs(hookScriptPath)
	if err != nil {
		t.Fatal(err)
	}

	repo := t.TempDir()
	gitRun(t, repo, "init", "-q")
	gitRun(t, repo, "config", "user.email", "hook@example.com")
	gitRun(t, repo, "config", "user.name", "hook test")
	writeFile(t, repo, "small.md", strings.Repeat("a", 100))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "small")

	// The command the CI workflow runs.
	command := `bash "` + script + `" range "$(git rev-parse HEAD^1)" HEAD`
	run := func() (string, error) {
		t.Helper()
		cmd := exec.Command("bash", "-c", command)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	writeFile(t, repo, "big.md", strings.Repeat("b", 25000))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "big")

	out, err := run()
	if err == nil {
		t.Fatalf("the CI command accepted a commit with a 25000 byte file, output:\n%s", out)
	}
	if !strings.Contains(out, "big.md") {
		t.Errorf("the failure does not name the file, output:\n%s", out)
	}

	// Shrinking the file back under the limit has to pass. The gate is a
	// ratchet, not a ban on the file.
	writeFile(t, repo, "big.md", strings.Repeat("b", 100))
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "small again")

	out, err = run()
	if err != nil {
		t.Fatalf("the CI command rejected a commit that shrank the file: %v\n%s", err, out)
	}
}

// TestHookPrePushMeasuresOnlyThePushedCommits covers the base the
// pre-push hook computes. It is the commit the pushed commits sit on,
// not the tip the remote had: for a branch that does not exist on the
// remote yet the remote SHA is all zeros, and using it would make the
// push look like it added every file in the repository.
func TestHookPrePushMeasuresOnlyThePushedCommits(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	script, err := filepath.Abs("../../.githooks/pre-push")
	if err != nil {
		t.Fatal(err)
	}

	repo := t.TempDir()
	gitRun(t, repo, "init", "-q", "-b", "develop")
	gitRun(t, repo, "config", "user.email", "hook@example.com")
	gitRun(t, repo, "config", "user.name", "hook test")
	// A Go module, so the build and vet steps of the hook have something
	// to work with. A library package, so the build leaves no binary
	// behind.
	writeFile(t, repo, "go.mod", "module scratch\n\ngo 1.24.0\n")
	writeFile(t, repo, "scratch.go", "package scratch\n\nfunc Value() int { return 1 }\n")
	// A file that is already over the budget, committed before the hook
	// existed. The push below does not touch it.
	writeFile(t, repo, "legacy.md", strings.Repeat("a", 25000))
	gitRun(t, repo, "add", "go.mod", "scratch.go", "legacy.md")
	gitRun(t, repo, "commit", "-q", "-m", "legacy")
	// The remote tracking ref, so the hook can tell what the remote has.
	gitRun(t, repo, "update-ref", "refs/remotes/origin/develop", gitRevParse(t, repo, "HEAD"))

	gitRun(t, repo, "checkout", "-q", "-b", "feature")
	writeFile(t, repo, "small.md", strings.Repeat("b", 100))
	gitRun(t, repo, "add", "small.md")
	gitRun(t, repo, "commit", "-q", "-m", "small")
	head := gitRevParse(t, repo, "HEAD")

	// A branch that does not exist on the remote yet: the remote SHA is
	// all zeros.
	push := "refs/heads/feature " + head + " refs/heads/feature " + strings.Repeat("0", 40)

	t.Run("a new branch does not drag the legacy files in", func(t *testing.T) {
		out, err := runHookStdin(t, repo, script, push+"\n")
		if err != nil {
			t.Fatalf("the hook blocked a push that did not touch the legacy file: %v\n%s", err, out)
		}
		if strings.Contains(out, "legacy.md") {
			t.Errorf("the hook measured a file the push did not change, output:\n%s", out)
		}
	})

	t.Run("a push that grows a legacy file is blocked", func(t *testing.T) {
		writeFile(t, repo, "legacy.md", strings.Repeat("a", 26000))
		gitRun(t, repo, "add", "legacy.md")
		gitRun(t, repo, "commit", "-q", "-m", "grow")
		grown := gitRevParse(t, repo, "HEAD")
		out, err := runHookStdin(t, repo, script,
			"refs/heads/feature "+grown+" refs/heads/feature "+strings.Repeat("0", 40)+"\n")
		if err == nil {
			t.Fatalf("the hook accepted a push that grew a legacy file, output:\n%s", out)
		}
		if !strings.Contains(out, "legacy.md") {
			t.Errorf("the failure does not name the file, output:\n%s", out)
		}
	})
}

// gitRevParse returns the commit a ref points at.
func gitRevParse(t *testing.T, dir, ref string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", ref)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git rev-parse %s: %v", ref, err)
	}
	return strings.TrimSpace(string(out))
}

// gitRun runs a git command in dir and fails the test when it fails.
func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// runHook runs the hook script in dir and returns its output and error.
func runHook(t *testing.T, dir, script string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// runHookStdin runs the hook script in dir with stdin set to input, the
// way git runs the pre-push hook.
func runHookStdin(t *testing.T, dir, script, input string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", script)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
