package kit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The git hook in .githooks/ enforces the same token budget this package
// enforces on a shipped plugin file. If the two drift, the repository
// answers "how big may a file be" in two different ways, and whichever
// one an agent reads, it disagrees with the other. The tests below pin
// them together and drive the hook against scratch repositories.

const (
	hookScript = "../../.githooks/check-filesize.py"
	budgetFile = "../../.filesize.json"
)

// scratch is a throwaway git repository the hook runs against.
type scratch struct {
	t   *testing.T
	dir string
}

// newScratch makes a repository that holds the repository's own budget.
func newScratch(t *testing.T) *scratch {
	t.Helper()
	s := &scratch{t: t, dir: t.TempDir()}
	s.git("init", "-q", ".")
	s.git("config", "user.email", "gate@example.com")
	s.git("config", "user.name", "gate")
	s.write(".filesize.json", s.budget())
	return s
}

// budget reads the committed budget.
func (s *scratch) budget() string {
	s.t.Helper()
	data, err := os.ReadFile(budgetFile)
	if err != nil {
		s.t.Fatalf("read %s: %v", budgetFile, err)
	}
	return string(data)
}

func (s *scratch) git(args ...string) string {
	s.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = s.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (s *scratch) write(path, content string) {
	s.t.Helper()
	full := filepath.Join(s.dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		s.t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		s.t.Fatalf("write %s: %v", path, err)
	}
}

// filler is a file of about the given number of tokens.
func filler(tokens int) string {
	return strings.Repeat("x", tokens*4)
}

// source is Go-like source of about the given number of tokens, so the
// hook has top-level declarations to report.
func source(tokens int) string {
	var b strings.Builder
	for i := 0; b.Len() < tokens*4; i++ {
		fmt.Fprintf(&b, "func f%d() {\n\tprintln(%d)\n}\n\n", i, i)
	}
	return b.String()
}

// run the hook in the scratch repository and report what it did.
func (s *scratch) run(env []string, args ...string) (string, string, int) {
	s.t.Helper()
	script, err := filepath.Abs(hookScript)
	if err != nil {
		s.t.Fatalf("resolve %s: %v", hookScript, err)
	}
	cmd := exec.Command("python3", append([]string{script}, args...)...)
	cmd.Dir = s.dir
	cmd.Env = append(withoutCI(), env...)
	var out, errors bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errors
	err = cmd.Run()
	code := 0
	switch typed := err.(type) {
	case nil:
	case *exec.ExitError:
		code = typed.ExitCode()
	default:
		s.t.Fatalf("run hook: %v", err)
	}
	return out.String(), errors.String(), code
}

// withoutCI drops the CI markers of the machine the test runs on, so the
// hook sees only the environment the test sets up.
func withoutCI() []string {
	var env []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "CI=") || strings.HasPrefix(entry, "GITHUB_ACTIONS=") {
			continue
		}
		env = append(env, entry)
	}
	return env
}

// wantExit fails when the hook did not exit with the expected code.
func (s *scratch) wantExit(code int, stderr string, want int) {
	s.t.Helper()
	if code != want {
		s.t.Fatalf("hook exited %d, want %d\n%s", code, want, stderr)
	}
}

// wantText fails when the output is missing a phrase.
func (s *scratch) wantText(text, phrase string) {
	s.t.Helper()
	if !strings.Contains(text, phrase) {
		s.t.Fatalf("output is missing %q:\n%s", phrase, text)
	}
}

// TestHookBudgetMatchesKitBudget pins the budget the hook enforces to the
// budget this package enforces.
func TestHookBudgetMatchesKitBudget(t *testing.T) {
	data, err := os.ReadFile(budgetFile)
	if err != nil {
		t.Fatalf("read %s: %v", budgetFile, err)
	}
	var config struct {
		BytesPerToken int `json:"bytes_per_token"`
		WarnTokens    int `json:"warn_tokens"`
		BlockTokens   int `json:"block_tokens"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("parse %s: %v", budgetFile, err)
	}
	if config.BytesPerToken != BudgetBytesPerToken {
		t.Errorf("hook bytes per token = %d, kit = %d",
			config.BytesPerToken, BudgetBytesPerToken)
	}
	if warn := config.WarnTokens * config.BytesPerToken; warn != BudgetWarnBytes {
		t.Errorf("hook warn = %d bytes, kit = %d", warn, BudgetWarnBytes)
	}
	if block := config.BlockTokens * config.BytesPerToken; block != BudgetMaxBytes {
		t.Errorf("hook block = %d bytes, kit = %d", block, BudgetMaxBytes)
	}
}

// TestHookAllowsAFileUnderTheLimit covers a file well under the warning
// line.
func TestHookAllowsAFileUnderTheLimit(t *testing.T) {
	s := newScratch(t)
	s.write("small.go", filler(1000))
	s.git("add", "small.go")
	out, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
	s.wantText(out, "none over the limit")
}

// TestHookWarnsBetweenTheLines covers a file past the warning line but
// under the limit: it is reported, and the commit still goes through.
func TestHookWarnsBetweenTheLines(t *testing.T) {
	s := newScratch(t)
	s.write("warn.go", filler(4500))
	s.git("add", "warn.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
	s.wantText(stderr, "warning line 4000")
}

// TestHookBlocksAFileOverTheLimit covers the block, and the error the
// agent acts on.
func TestHookBlocksAFileOverTheLimit(t *testing.T) {
	s := newScratch(t)
	s.write("big.go", source(6000))
	s.git("add", "big.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 1)
	for _, phrase := range []string{
		"big.go",
		"estimated tokens",
		"limit 5000",
		"largest top-level declarations",
		"How to split big.go:",
		"Do NOT create part1/part2",
		"Keep the public API stable",
	} {
		s.wantText(stderr, phrase)
	}
}

// TestHookBlocksOnlyPastTheLimit covers the boundary: a file of exactly
// the limit is allowed, one token more is not.
func TestHookBlocksOnlyPastTheLimit(t *testing.T) {
	s := newScratch(t)
	s.write("edge.go", filler(5000))
	s.git("add", "edge.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)

	s.write("over.go", filler(5001))
	s.git("add", "over.go")
	_, stderr, code = s.run(nil, "staged")
	s.wantExit(code, stderr, 1)
}

// TestHookMeasuresTheStagedContentNotTheWorkingTree covers a partially
// staged file in both directions.
func TestHookMeasuresTheStagedContentNotTheWorkingTree(t *testing.T) {
	s := newScratch(t)
	s.write("part.go", filler(1000))
	s.git("add", "part.go")
	s.git("commit", "-qm", "small")

	// The staged content is large, the working tree copy is small.
	s.write("part.go", filler(6000))
	s.git("add", "part.go")
	s.write("part.go", filler(1000))
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 1)
	s.wantText(stderr, "part.go")

	// The staged content is small, the working tree copy is large.
	s.git("add", "part.go")
	s.write("part.go", filler(6000))
	_, stderr, code = s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
}

// TestHookSkipsADeletedFile covers a file that is removed by the commit.
func TestHookSkipsADeletedFile(t *testing.T) {
	s := newScratch(t)
	s.write("gone.go", filler(6000))
	s.git("add", "gone.go")
	s.git("commit", "-qm", "add")
	s.git("rm", "-q", "gone.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
}

// TestHookSkipsABinaryFile covers a binary file, which has no token
// count worth measuring.
func TestHookSkipsABinaryFile(t *testing.T) {
	s := newScratch(t)
	s.write("blob.bin", "\x00\x01"+strings.Repeat("\x00", 30000))
	s.git("add", "blob.bin")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
}

// TestHookSkipsIgnoredFiles covers a file matched by an ignore glob.
func TestHookSkipsIgnoredFiles(t *testing.T) {
	s := newScratch(t)
	s.write("go.sum", filler(6000))
	s.write("vendor/dep.go", filler(6000))
	s.write("pkg/app.min.js", filler(6000))
	for _, path := range []string{"go.sum", "vendor/dep.go", "pkg/app.min.js"} {
		s.git("add", path)
	}
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
}

// TestHookSkipsLinguistGeneratedFiles covers a file .gitattributes marks
// as generated.
func TestHookSkipsLinguistGeneratedFiles(t *testing.T) {
	s := newScratch(t)
	s.write(".gitattributes", "gen.go linguist-generated\n")
	s.write("gen.go", filler(6000))
	s.git("add", ".gitattributes")
	s.git("add", "gen.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
}

// TestHookAllowsALegacyFileThatShrank covers a file that was already
// over the limit and got smaller.
func TestHookAllowsALegacyFileThatShrank(t *testing.T) {
	s := newScratch(t)
	s.write("legacy.go", filler(6000))
	s.git("add", "legacy.go")
	s.git("commit", "-qm", "add")

	s.write("legacy.go", filler(5500))
	s.git("add", "legacy.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
	s.wantText(stderr, "did not grow")
}

// TestHookBlocksALegacyFileThatGrew covers a file that was already over
// the limit and got bigger.
func TestHookBlocksALegacyFileThatGrew(t *testing.T) {
	s := newScratch(t)
	s.write("legacy.go", filler(6000))
	s.git("add", "legacy.go")
	s.git("commit", "-qm", "add")

	s.write("legacy.go", filler(7000))
	s.git("add", "legacy.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 1)
}

// TestHookFollowsARename covers a file that is renamed rather than
// edited: the ratchet follows the file to its new name.
func TestHookFollowsARename(t *testing.T) {
	s := newScratch(t)
	s.write("old.go", filler(6000))
	s.git("add", "old.go")
	s.git("commit", "-qm", "add")

	s.git("mv", "old.go", "new.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
	s.wantText(stderr, "did not grow")

	s.write("new.go", filler(7000))
	s.git("add", "new.go")
	_, stderr, code = s.run(nil, "staged")
	s.wantExit(code, stderr, 1)
}

// TestHookAllowsAFileWithAnException covers a per-file exception, which
// needs a reason.
func TestHookAllowsAFileWithAnException(t *testing.T) {
	s := newScratch(t)
	s.write(".filesize.json", `{"bytes_per_token":4,"warn_tokens":4000,`+
		`"block_tokens":5000,"count_test_files":true,"ignore":[],`+
		`"exceptions":[{"path":"big.go","reason":"a fixture that has to stay whole"}]}`)
	s.write("big.go", filler(6000))
	s.git("add", "big.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 0)
}

// TestHookRejectsAnExceptionWithoutAReason covers an exception nobody can
// review.
func TestHookRejectsAnExceptionWithoutAReason(t *testing.T) {
	s := newScratch(t)
	s.write(".filesize.json", `{"bytes_per_token":4,"warn_tokens":4000,`+
		`"block_tokens":5000,"count_test_files":true,"ignore":[],`+
		`"exceptions":[{"path":"big.go","reason":""}]}`)
	s.write("big.go", filler(6000))
	s.git("add", "big.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 2)
	s.wantText(stderr, "no reason")
}

// TestHookSkipIsLocalOnly covers the one-off bypass: it works on a
// developer machine and does nothing in CI.
func TestHookSkipIsLocalOnly(t *testing.T) {
	s := newScratch(t)
	s.write("big.go", filler(6000))
	s.git("add", "big.go")

	_, stderr, code := s.run([]string{"FILESIZE_SKIP=1"}, "staged")
	s.wantExit(code, stderr, 0)
	s.wantText(stderr, "FILESIZE_SKIP")

	_, stderr, code = s.run([]string{"FILESIZE_SKIP=1", "CI=true"}, "staged")
	s.wantExit(code, stderr, 1)
	s.wantText(stderr, "CI ignores")
}

// TestHookHandlesPathsWithSpaces covers a path that needs quoting
// everywhere.
func TestHookHandlesPathsWithSpaces(t *testing.T) {
	s := newScratch(t)
	s.write("a dir/a file.go", filler(6000))
	s.git("add", "a dir/a file.go")
	_, stderr, code := s.run(nil, "staged")
	s.wantExit(code, stderr, 1)
	s.wantText(stderr, "a dir/a file.go")
}

// TestHookChecksTheRangeOfARepullRequest covers the mode CI runs: the
// changed files between two commits, measured against the base.
func TestHookChecksTheRangeOfARepullRequest(t *testing.T) {
	s := newScratch(t)
	s.write("small.go", filler(1000))
	s.git("add", "small.go")
	s.git("commit", "-qm", "small")

	s.write("small.go", filler(6000))
	s.git("add", "small.go")
	s.git("commit", "-qm", "big")

	_, stderr, code := s.run([]string{"CI=true"}, "range", "HEAD~1", "HEAD")
	s.wantExit(code, stderr, 1)
	s.wantText(stderr, "small.go")

	// The bypass does not work in CI either.
	_, stderr, code = s.run([]string{"FILESIZE_SKIP=1", "CI=true"}, "range", "HEAD~1", "HEAD")
	s.wantExit(code, stderr, 1)
}
