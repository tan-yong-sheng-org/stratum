package webui

// The rollback of one gateway change: what each file held before it was
// written, so a failure halfway through can put them back.

import (
	"errors"
	"io/fs"
	"os"
)

// trackedWriter writes the files of one change and remembers what each one
// held before, so a failure halfway through can put them back.
//
// A gateway change lands in three files, and a failure between them must
// not leave the fleet half changed. Every write goes through here.
type trackedWriter struct {
	written []fileRollback
}

// write writes one file through the given writer and remembers what was
// there before.
func (t *trackedWriter) write(path string, put func() error) error {
	fb, err := rememberFile(path)
	if err != nil {
		return err
	}
	if err := put(); err != nil {
		return err
	}
	t.written = append(t.written, fb)
	return nil
}

// undo puts every file written so far back the way it was. It returns the
// paths of the files it could not put back.
func (t *trackedWriter) undo() []string {
	var left []string
	for i := len(t.written) - 1; i >= 0; i-- {
		if err := t.written[i].undo(); err != nil {
			left = append(left, t.written[i].path)
		}
	}
	return left
}

// fileRollback is what a file held before it was written.
type fileRollback struct {
	path string
	// before is the file's content, when it had one.
	before []byte
	// existed says whether the file was there at all.
	existed bool
	// mode is the file's permission bits.
	mode os.FileMode
}

// rememberFile reads what a file holds now, so a later write can be undone.
func rememberFile(path string) (fileRollback, error) {
	fb := fileRollback{path: path}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fb, nil
		}
		return fb, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fb, err
	}
	fb.existed = true
	fb.before = data
	fb.mode = info.Mode().Perm()
	return fb, nil
}

// undo puts a file back the way it was.
func (fb fileRollback) undo() error {
	if !fb.existed {
		err := os.Remove(fb.path)
		if err != nil && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return writeFileAtomic(fb.path, fb.before, fb.mode)
}
