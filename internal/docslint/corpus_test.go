package docslint

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// testCountRe matches a count of the tests, such as "57 tests".
var testCountRe = regexp.MustCompile(`\b[0-9]+ tests?\b`)

// TestNoStatusSnapshots checks that no status snapshot has come back.
//
// A snapshot says what the code did at a point in time. The code is the
// status, so a snapshot is wrong the day after it is written and every
// reader has to work out which half of it is true.
func TestNoStatusSnapshots(t *testing.T) {
	for _, rel := range []string{
		filepath.Join("docs", "design", "implemented.md"),
		filepath.Join("docs", "design", "implemented"),
	} {
		path := filepath.Join(repoRoot(t), rel)
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatalf("stat %s: %v", rel, err)
		}
		if !info.IsDir() {
			t.Errorf("%s is a status snapshot; the code and the test suite are the status", rel)
			continue
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		for _, entry := range entries {
			t.Errorf("%s is a status snapshot; the code and the test suite are the status", filepath.Join(rel, entry.Name()))
		}
	}
}

// TestDocsDoNotStateTestCounts checks that no document quotes a count of
// the tests.
//
// A count of the tests is true only on the day it was measured, and a
// reader cannot tell a stale count from a fresh one.
func TestDocsDoNotStateTestCounts(t *testing.T) {
	for _, path := range markdownFiles(t, ".") {
		text := readRepoFile(t, path)
		for _, line := range strings.Split(text, "\n") {
			if m := testCountRe.FindString(line); m != "" {
				t.Errorf("%s states %q; a test count is true only on the day it was measured", path, m)
			}
		}
	}
}

// runResultRe matches a claim that the code was run. It accepts the
// spaced and the hyphenated spelling of the same phrases, because a
// reader cannot tell which spelling is the stale one.
var runResultRe = regexp.MustCompile(`(?i)\b(live[- ]tested|tested[- ]live|tested end[- ]to[- ]end|verified end[- ]to[- ]end|run[s]? end[- ]to[- ]end|ran end[- ]to[- ]end)\b`)

// TestReadmeStatesNoRunResult checks that the README does not claim that
// the code was run.
//
// The README states the shape of the tool. A claim about one run goes
// stale the moment the code moves, and a reader cannot check it from
// the repository. A run result belongs to the design doc that records
// it, with the day it was measured.
func TestReadmeStatesNoRunResult(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	for _, line := range strings.Split(readme, "\n") {
		if m := runResultRe.FindString(line); m != "" {
			t.Errorf("the README states %q; a run result is true only on the day it was run", m)
		}
	}
}

// markdownFiles returns the markdown files under a directory of the
// repository, as paths relative to the repository root.
func markdownFiles(t *testing.T, rel string) []string {
	t.Helper()
	root := filepath.Join(repoRoot(t), rel)
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".md") {
			return nil
		}
		rel, err := filepath.Rel(repoRoot(t), path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", rel, err)
	}
	return out
}
