package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBudgetTokensRoundsUp pins the byte-to-token conversion. Rounding up
// matters: a file must never be reported as smaller than the context it
// actually takes.
func TestBudgetTokensRoundsUp(t *testing.T) {
	cases := []struct {
		bytes int
		want  int
	}{
		{0, 0},
		{1, 1},
		{4, 1},
		{5, 2},
		{BudgetMaxBytes, BudgetMaxBytes / BudgetBytesPerToken},
		{BudgetMaxBytes + 1, BudgetMaxBytes/BudgetBytesPerToken + 1},
	}
	for _, c := range cases {
		if got := BudgetTokens(c.bytes); got != c.want {
			t.Errorf("BudgetTokens(%d) = %d, want %d", c.bytes, got, c.want)
		}
	}
}

// TestBudgetMeasuresShippedFiles covers what the kit ships and what it
// does not: plugin directories under the axes, everything under schema/,
// and not the loose files that sit directly in an axis directory.
func TestBudgetMeasuresShippedFiles(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")
	writeFile(t, src, "components/pi/lib/helper.sh", "#!/bin/sh\n")
	writeFile(t, src, "clients/t3/link.sh", "#!/bin/sh\n")
	writeFile(t, src, "origins/ssh/origin.sh", "#!/bin/sh\n")
	writeFile(t, src, "schema/config.schema.json", "{}")
	// A loose file in an axis directory is not a plugin directory, so the
	// kit does not ship it.
	writeFile(t, src, "origins/README.md", "notes\n")

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range rep.Files {
		got[f.Path] = true
	}
	want := []string{
		"components/pi/install.sh",
		"components/pi/lib/helper.sh",
		"clients/t3/link.sh",
		"origins/ssh/origin.sh",
		"schema/config.schema.json",
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("budget must measure %s", w)
		}
	}
	if got["origins/README.md"] {
		t.Error("a loose file in an axis directory is not shipped and must not be measured")
	}
	if len(rep.Files) != len(want) {
		t.Errorf("measured %d file(s), want %d: %v", len(rep.Files), len(want), rep.Files)
	}
}

// TestBudgetFlagsOverAndNearTheLimit covers the three verdicts: over the
// limit, close to it, and comfortably inside.
func TestBudgetFlagsOverAndNearTheLimit(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/over.sh", strings.Repeat("a", BudgetMaxBytes+1))
	writeFile(t, src, "components/pi/near.sh", strings.Repeat("b", BudgetWarnBytes+1))
	writeFile(t, src, "components/pi/small.sh", "tiny\n")

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.BudgetExceeded() {
		t.Error("a file over the limit must make the report exceed the budget")
	}
	if len(rep.Over) != 1 {
		t.Fatalf("over-limit files = %v, want exactly components/pi/over.sh", rep.Over)
	}
	if rep.Over[0].Path != "components/pi/over.sh" {
		t.Errorf("over-limit file = %s, want components/pi/over.sh", rep.Over[0].Path)
	}
	if rep.Over[0].Tokens != BudgetMaxBytes/BudgetBytesPerToken+1 {
		t.Errorf("over-limit token count = %d, want %d",
			rep.Over[0].Tokens, BudgetMaxBytes/BudgetBytesPerToken+1)
	}
	if len(rep.Warn) != 1 || rep.Warn[0].Path != "components/pi/near.sh" {
		t.Errorf("near-limit files = %v, want components/pi/near.sh", rep.Warn)
	}
}

// TestBudgetFilesAreOrderedLargestFirst makes the report read top-down.
func TestBudgetFilesAreOrderedLargestFirst(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/small.sh", "a\n")
	writeFile(t, src, "components/pi/big.sh", strings.Repeat("c", 1000))

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Files) != 2 {
		t.Fatalf("measured %d file(s), want 2", len(rep.Files))
	}
	if rep.Files[0].Path != "components/pi/big.sh" {
		t.Errorf("largest file = %s, want components/pi/big.sh", rep.Files[0].Path)
	}
}

// TestFormatBudgetNamesTheOffendingFile makes sure a report a human reads
// names the file that broke the budget, not just a count.
func TestFormatBudgetNamesTheOffendingFile(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/over.sh", strings.Repeat("a", BudgetMaxBytes+1))

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	out := FormatBudget(rep)
	if !strings.Contains(out, "components/pi/over.sh") {
		t.Errorf("report must name the over-limit file, got:\n%s", out)
	}
	if !strings.Contains(out, "OVER") {
		t.Errorf("report must mark the over-limit file, got:\n%s", out)
	}
}

// TestBudgetFailsOnAMissingSource keeps a mistyped kit source from
// silently disabling the gate. An empty report with a zero exit looks
// like a clean budget.
func TestBudgetFailsOnAMissingSource(t *testing.T) {
	src := filepath.Join(t.TempDir(), "does-not-exist")
	if _, err := Budget(src); err == nil {
		t.Error("Budget must fail when the kit source is missing")
	}
}

// TestBudgetFailsWhenTheSourceIsAFile keeps a kit source that is a file
// rather than a directory from being read as an empty kit.
func TestBudgetFailsWhenTheSourceIsAFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "kit")
	if err := os.WriteFile(path, []byte("not a kit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Budget(path); err == nil {
		t.Error("Budget must fail when the kit source is not a directory")
	}
}

// TestBudgetMeasuresASymlinkedFile makes sure a symlink cannot carry an
// oversize file past the gate. The kit copies the target's bytes, so
// the target's size is what must be measured.
func TestBudgetMeasuresASymlinkedFile(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")

	// The target is deliberately large; the link itself is tiny.
	target := filepath.Join(src, "components", "pi", "big.sh")
	if err := os.WriteFile(target, []byte(strings.Repeat("x", 5000)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.sh")
	if err := os.WriteFile(outside, []byte(strings.Repeat("x", 5000)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, f := range rep.Files {
		if strings.HasSuffix(f.Path, "big.sh") {
			found = true
			if f.Bytes != 5000 {
				t.Errorf("symlinked file measured %d bytes, want the target's 5000", f.Bytes)
			}
		}
	}
	if !found {
		t.Error("the symlinked file was not measured at all")
	}
}

// TestBudgetIgnoresGeneratedBytecode keeps build output out of the
// budget. Python writes a compiled copy of every module it imports next
// to the module, so a plugin directory can carry a __pycache__ that
// nobody wrote by hand. Counting it would make the report depend on
// which Python version last ran.
func TestBudgetIgnoresGeneratedBytecode(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")
	writeFile(t, src, "components/pi/__pycache__/helper.cpython-315.pyc", "compiled")
	writeFile(t, src, "components/pi/leftover.pyc", "compiled")
	writeFile(t, src, "components/pi/leftover.pyo", "compiled")

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Files {
		if strings.Contains(f.Path, "__pycache__") || strings.HasSuffix(f.Path, ".pyc") || strings.HasSuffix(f.Path, ".pyo") {
			t.Errorf("generated bytecode must not be measured, got %s", f.Path)
		}
	}
	if len(rep.Files) != 1 || rep.Files[0].Path != "components/pi/install.sh" {
		t.Errorf("measured %v, want only components/pi/install.sh", rep.Files)
	}
}

// TestBudgetMeasuresDocumentationAndGoInsideAPluginDirectory covers the
// boundary the PR description draws.
//
// The budget does not enforce a limit on the repository's own Go and
// documentation files - that is the separate changed-file gate's job.
// But a .md or a .go file INSIDE a plugin directory is a different thing:
// the kit copies that directory onto the host, so the file is shipped and
// its bytes land in an agent's context window. It has to be measured.
//
// The only exclusion inside a plugin directory is generated bytecode.
func TestBudgetMeasuresDocumentationAndGoInsideAPluginDirectory(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")
	writeFile(t, src, "components/pi/README.md", "# the pi plugin\n")
	writeFile(t, src, "components/pi/helper.go", "package main\n")
	writeFile(t, src, "clients/t3/link.sh", "#!/bin/sh\n")
	writeFile(t, src, "clients/t3/notes.md", "notes\n")

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range rep.Files {
		got[f.Path] = true
	}
	want := []string{
		"components/pi/README.md",
		"components/pi/helper.go",
		"components/pi/install.sh",
		"clients/t3/link.sh",
		"clients/t3/notes.md",
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("%s is shipped but was not measured; measured %v", w, budgetPaths(rep))
		}
	}
}

// TestShippedPluginFilesStayWithinBudget is the repository gate: every file
// the kit ships out of this repo's own config/ directory must fit the
// token budget. A file that grows past the limit fails here, and the fix
// is to split the file, not to trim it.
//
// The repo's config directory is the kit source the fleet installs from.
func TestShippedPluginFilesStayWithinBudget(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "config"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("no config directory to measure: %v", err)
	}

	rep, err := Budget(root)
	if err != nil {
		t.Fatal(err)
	}
	if rep.BudgetExceeded() {
		for _, f := range rep.Over {
			t.Errorf("%s is %d tokens, over the %d token limit; split the file",
				f.Path, f.Tokens, BudgetMaxBytes/BudgetBytesPerToken)
		}
	}
}

// TestBudgetMeasuresASymlinkedSchemaDirectory covers a schema/ that is a
// symlink to a directory.
//
// WalkDir does not descend into a symlinked root: it reports the link
// itself and stops. So a symlinked schema/ measured as zero schema files,
// while kit sync still copies that directory onto the host - so an
// oversize schema file passed the gate. The target is resolved before the
// walk, and this test fails if that ever stops happening.
func TestBudgetMeasuresASymlinkedSchemaDirectory(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")

	// The schema lives OUTSIDE the kit source, and schema/ points at it.
	outside := t.TempDir()
	writeFile(t, outside, "config.schema.json", "{}")
	if err := os.Symlink(outside, filepath.Join(src, "schema")); err != nil {
		t.Skipf("this platform cannot make a symlink: %v", err)
	}

	rep, err := Budget(src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, f := range rep.Files {
		if f.Path == "schema/config.schema.json" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the symlinked schema directory was not measured; the files measured were %v",
			budgetPaths(rep))
	}
}

// TestBudgetFailsOnAnUnreadableSchemaDirectory covers a stat error that is
// not "the directory is absent".
//
// The old code skipped schema/ on ANY stat error, so a schema directory
// that could not be read made the budget command pass without measuring
// the schemas at all - the same silent hole as measuring zero files.
func TestBudgetFailsOnAnUnreadableSchemaDirectory(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")

	// The stat has to FAIL, and it has to fail in a way that is not
	// "the directory is absent". A symlink that points at itself does
	// that: the stat fails with ELOOP, which is not os.IsNotExist.
	//
	// A mode-000 directory would not do: os.Stat on it SUCCEEDS, because
	// the directory itself is readable - only its CONTENTS are not - so
	// the failure branch would never be reached. A mode-000 PARENT
	// would do it, but the axes are walked first, so the axis walk would
	// fail before the schema stat was ever reached.
	if err := os.Symlink("schema", filepath.Join(src, "schema")); err != nil {
		t.Skipf("this platform cannot make a symlink: %v", err)
	}

	rep, err := Budget(src)
	if err == nil {
		t.Fatalf("the budget measured an unreadable schema directory without complaining: %v",
			budgetPaths(rep))
	}
	if !strings.Contains(err.Error(), "schema") {
		t.Errorf("the error does not name the schema directory: %v", err)
	}
}

// TestBudgetSkipsAnAbsentSchemaDirectory pins the one stat error that is
// not a failure: a kit source with no schema/ directory measures the rest
// of the shipped set and says nothing about schemas.
func TestBudgetSkipsAnAbsentSchemaDirectory(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")

	rep, err := Budget(src)
	if err != nil {
		t.Fatalf("an absent schema directory is not a failure: %v", err)
	}
	for _, f := range rep.Files {
		if strings.HasPrefix(f.Path, "schema/") {
			t.Errorf("a schema file was measured with no schema directory: %s", f.Path)
		}
	}
}

// budgetPaths lists the measured paths, for a failure message.
func budgetPaths(rep *BudgetReport) []string {
	out := make([]string, 0, len(rep.Files))
	for _, f := range rep.Files {
		out = append(out, f.Path)
	}
	return out
}
