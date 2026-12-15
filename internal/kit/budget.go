package kit

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The token budget for a shipped plugin file.
//
// The number a human cares about is the token count: how much of a model's
// context the file eats when it is read. The budget counts bytes, because
// bytes are what the filesystem can measure exactly, and converts them to
// tokens with a fixed ratio.
//
// The limits are the same ones the repository's file gate already applies
// to any changed file: a file may not exceed 5000 tokens, and a file over
// 4000 tokens is close enough to the limit to be worth splitting before it
// gets there.
const (
	// BudgetBytesPerToken is the byte-to-token ratio used for the budget.
	BudgetBytesPerToken = 4
	// BudgetMaxBytes is the largest a shipped plugin file may be: 5000
	// tokens.
	BudgetMaxBytes = 5000 * BudgetBytesPerToken
	// BudgetWarnBytes is the size at which a file is reported as close to
	// the limit: 4000 tokens.
	BudgetWarnBytes = 4000 * BudgetBytesPerToken
)

// BudgetTokens converts a byte count into the token count the budget
// measures. It rounds up, so a file is never reported as smaller than the
// context it actually takes.
func BudgetTokens(bytes int) int {
	return (bytes + BudgetBytesPerToken - 1) / BudgetBytesPerToken
}

// BudgetFile is one shipped file, measured against the budget.
type BudgetFile struct {
	// Path is the file's path relative to the kit source root.
	Path string
	// Bytes is the file's size.
	Bytes int
	// Tokens is the file's size in tokens.
	Tokens int
}

// BudgetReport is the result of measuring a kit source against the budget.
type BudgetReport struct {
	// Files holds every shipped file, largest first.
	Files []BudgetFile
	// Over holds the files that exceed the limit.
	Over []BudgetFile
	// Warn holds the files that are close to the limit.
	Warn []BudgetFile
}

// BudgetExceeded reports whether any shipped file is over the limit.
func (r *BudgetReport) BudgetExceeded() bool {
	return len(r.Over) > 0
}

// Budget measures every file the kit ships from source.
//
// The shipped set is the plugin axes and the schema axis: the directories
// under origins/, components/ and clients/, and everything under schema/.
// A file that sits directly in an axis directory is not shipped - the kit
// copies plugin directories, not loose axis files - so it is not measured.
func Budget(source string) (*BudgetReport, error) {
	// The source must exist and be a directory. Without this check a
	// mistyped kit source yields an empty report and a zero exit, which
	// silently disables the gate instead of failing it.
	if st, err := os.Stat(source); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("kit source %s is not a directory", source)
	}
	rep := &BudgetReport{}

	for _, axis := range Axes {
		dirs, err := pluginDirs(filepath.Join(source, axis))
		if err != nil {
			return nil, fmt.Errorf("source %s: %w", axis, err)
		}
		for _, dir := range dirs {
			if err := budgetWalk(rep, filepath.Join(source, axis, dir), filepath.Join(axis, dir)); err != nil {
				return nil, err
			}
		}
	}

	schemaDir := filepath.Join(source, SchemaAxis)
	st, err := os.Stat(schemaDir)
	switch {
	case err == nil && st.IsDir():
		// WalkDir does NOT descend into a symlinked root: it reports the
		// link itself and stops. So a schema/ that is a symlink to a
		// directory would measure as zero schema files, while kit sync
		// still copies that directory onto the host - so an oversize
		// schema file would pass the gate. The target is resolved first.
		target, err := filepath.EvalSymlinks(schemaDir)
		if err != nil {
			return nil, fmt.Errorf("resolve the %s directory: %w", SchemaAxis, err)
		}
		if err := budgetWalk(rep, target, SchemaAxis); err != nil {
			return nil, err
		}
	case err != nil && os.IsNotExist(err):
		// No schema directory: nothing to measure. That is the one stat
		// error that is not a failure.
	case err != nil:
		// Any OTHER stat error - a directory we cannot read, a path
		// component that is not a directory - is a failure. Skipping it
		// would let the budget command pass without measuring the
		// schemas, which is the same silent hole as measuring zero.
		return nil, fmt.Errorf("read the %s directory: %w", SchemaAxis, err)
	}

	sort.Slice(rep.Files, func(i, j int) bool {
		if rep.Files[i].Bytes != rep.Files[j].Bytes {
			return rep.Files[i].Bytes > rep.Files[j].Bytes
		}
		return rep.Files[i].Path < rep.Files[j].Path
	})
	for _, f := range rep.Files {
		switch {
		case f.Bytes > BudgetMaxBytes:
			rep.Over = append(rep.Over, f)
		case f.Bytes > BudgetWarnBytes:
			rep.Warn = append(rep.Warn, f)
		}
	}
	return rep, nil
}

// budgetWalk measures every regular file under dir, recording it under the
// given path prefix.
func budgetWalk(rep *BudgetReport, dir, prefix string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// A __pycache__ directory holds only build output, so it is
			// skipped whole rather than walked.
			if d.Name() == "__pycache__" {
				return fs.SkipDir
			}
			return nil
		}
		if isGeneratedArtefact(d.Name()) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		// A symlink is copied by the kit as the file it points at, so the
		// bytes that reach the host are the target's, not the link's.
		// Measuring the link itself would miss an oversize file.
		if info.Mode()&fs.ModeSymlink != 0 {
			target, err := os.Stat(path)
			if err != nil {
				return err
			}
			info = target
			if !info.Mode().IsRegular() {
				return nil
			}
		} else if !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		size := int(info.Size())
		rep.Files = append(rep.Files, BudgetFile{
			Path:   filepath.ToSlash(filepath.Join(prefix, rel)),
			Bytes:  size,
			Tokens: BudgetTokens(size),
		})
		return nil
	})
}

// isGeneratedArtefact reports whether a file name is build output rather
// than source.
//
// Python writes a compiled copy of every module it imports next to the
// module, so a plugin directory can carry a __pycache__ directory that no
// one wrote by hand and that the kit would happily copy onto a host. Such
// a file is not source and must not count against the budget: it is
// regenerated on the host, and its size is an accident of the Python
// version that ran last.
//
// The name is the only signal available: the gate walks a directory tree
// without consulting git, so it cannot ask what is tracked.
//
// The exemption is by SUFFIX, so it applies to a .pyc anywhere - not
// only inside a __pycache__ directory. A directory that is skipped whole
// never reaches here; this catches the loose .pyc a build left next to
// the module. AGENTS.md and the design doc say a shipped file is
// measured, so both name this exemption rather than claiming the
// exemption does not exist.
func isGeneratedArtefact(name string) bool {
	return strings.HasSuffix(name, ".pyc") || strings.HasSuffix(name, ".pyo")
}

// FormatBudget renders a budget report for a human.
func FormatBudget(rep *BudgetReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "token budget: %d shipped file(s), %d over the limit, %d close to it\n",
		len(rep.Files), len(rep.Over), len(rep.Warn))
	if len(rep.Files) > 0 {
		fmt.Fprintf(&b, "  largest: %s (%d tokens)\n", rep.Files[0].Path, rep.Files[0].Tokens)
	}
	for _, f := range rep.Warn {
		fmt.Fprintf(&b, "  close  %s: %d tokens (limit %d)\n",
			f.Path, f.Tokens, BudgetMaxBytes/BudgetBytesPerToken)
	}
	for _, f := range rep.Over {
		fmt.Fprintf(&b, "  OVER   %s: %d tokens (limit %d)\n",
			f.Path, f.Tokens, BudgetMaxBytes/BudgetBytesPerToken)
	}
	return b.String()
}
