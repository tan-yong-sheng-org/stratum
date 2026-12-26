package webui

// The fleet config editor.
//
// This is the one place the surface writes to a file, and it is deliberately
// narrow:
//
//   - the operator edits the file's own text, so its comments survive;
//   - nothing is written until the text has been checked with the same
//     rules the CLI uses;
//   - the check is against the file the operator was shown. A file that
//     changed since is never overwritten.
//
// Everything else that changes the fleet stays in the CLI. See ADR-021.

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// configFileName is the file the operator edits, inside the fleet config
// directory.
const configFileName = "config.toml"

// ConfigPayload is what the editor loads.
type ConfigPayload struct {
	// File is the name of the file, not a path. The client never sends a
	// path, and the server never takes one.
	File string `json:"file"`
	// Hash is the sha256 of the bytes on disk when the text was read. The
	// save carries it back, so a file that changed since can be spotted.
	Hash string `json:"hash"`
	// Text is the file's text.
	Text string `json:"text"`
}

// DiffLine is one line of the difference between the file on disk and the
// proposed text.
type DiffLine struct {
	// Kind is "same", "add" or "remove".
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// ConfigCheck is the answer to "is this text allowed to land".
type ConfigCheck struct {
	// OK is true when the text loads and passes every rule.
	OK bool `json:"ok"`
	// Problems is one plain sentence per problem found.
	Problems []string `json:"problems"`
	// Diff is the difference between the file on disk and the text.
	Diff []DiffLine `json:"diff"`
	// Hash is the hash of the file on disk, so the client can save against
	// the text it was shown.
	Hash string `json:"hash"`
}

// configRequest is the body of a validate or a save.
type configRequest struct {
	Text string `json:"text"`
	Hash string `json:"hash"`
}

// configError is a failure with the status code it should answer with.
type configError struct {
	code int
	msg  string
}

func (e *configError) Error() string { return e.msg }

func (s *Server) apiConfig(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.dir, configFileName)
	raw, err := os.ReadFile(path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "the fleet config could not be read: "+err.Error())
		return
	}
	writeJSON(w, ConfigPayload{
		File: configFileName,
		Hash: hashBytes(raw),
		Text: string(raw),
	})
}

// apiConfigValidate checks a proposed text. Nothing is written.
func (s *Server) apiConfigValidate(w http.ResponseWriter, r *http.Request) {
	var req configRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	check, err := s.checkConfig(req.Text)
	if err != nil {
		writeError(w, err.code, err.msg)
		return
	}
	writeJSON(w, check)
}

// apiConfigSave writes a checked text. It refuses a text that fails the
// rules, and refuses a file that changed since the operator was shown it.
func (s *Server) apiConfigSave(w http.ResponseWriter, r *http.Request) {
	var req configRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	check, err := s.checkConfig(req.Text)
	if err != nil {
		writeError(w, err.code, err.msg)
		return
	}
	if !check.OK {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"error":    "that text does not pass the checks",
			"problems": check.Problems,
			"check":    check,
		})
		return
	}
	path := filepath.Join(s.dir, configFileName)
	// One save at a time. The file is read, compared and written under
	// this lock, so two saves cannot both pass the comparison and then
	// write over each other.
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	raw, readErr := os.ReadFile(path)
	if readErr != nil {
		writeError(w, http.StatusInternalServerError, "the fleet config could not be read: "+readErr.Error())
		return
	}
	if hashBytes(raw) != req.Hash {
		writeJSONStatus(w, http.StatusConflict, map[string]any{
			"error": "the file changed since you opened it. Reload it and make the change again.",
			"stale": true,
			"hash":  hashBytes(raw),
		})
		return
	}
	if err := writeFileAtomic(path, []byte(req.Text), fileMode(path)); err != nil {
		writeError(w, http.StatusInternalServerError, "the fleet config could not be saved: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{
		"ok":   true,
		"hash": hashBytes([]byte(req.Text)),
		"file": configFileName,
	})
}

// checkConfig validates a proposed text against the same rules the CLI
// uses, without touching the file on disk.
//
// The check runs in a shadow directory: the proposed text sits where the
// config file sits, and the kit's plugins and schemas are linked in, so
// the same rules read the same files they would read for the real file.
func (s *Server) checkConfig(text string) (ConfigCheck, *configError) {
	path := filepath.Join(s.dir, configFileName)
	raw, err := os.ReadFile(path)
	if err != nil {
		return ConfigCheck{}, &configError{code: http.StatusInternalServerError, msg: "the fleet config could not be read: " + err.Error()}
	}
	return s.checkConfigAgainst(raw, text)
}

// checkConfigAgainst is checkConfig against bytes the caller has already
// read. A proposal is composed from the file it was read from, so the
// difference and the hash it is checked against belong to the same file.
func (s *Server) checkConfigAgainst(raw []byte, text string) (ConfigCheck, *configError) {
	check := ConfigCheck{
		Problems: []string{},
		Diff:     diffLines(string(raw), text),
		Hash:     hashBytes(raw),
	}

	shadow, cleanup, shadowErr := s.shadowConfig(text)
	if shadowErr != nil {
		return ConfigCheck{}, shadowErr
	}
	defer cleanup()

	for _, p := range config.Validate(shadow) {
		check.Problems = append(check.Problems, p.String())
	}
	check.OK = len(check.Problems) == 0
	return check, nil
}

// shadowConfig builds a directory that holds the proposed text, and the
// links the validation needs to read the same kit the real config uses.
func (s *Server) shadowConfig(text string) (string, func(), *configError) {
	dir, err := os.MkdirTemp("", "stratum-webui-config")
	if err != nil {
		return "", nil, &configError{code: http.StatusInternalServerError, msg: "a place to check the text could not be made: " + err.Error()}
	}
	cleanup := func() { os.RemoveAll(dir) }

	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte(text), 0o600); err != nil {
		cleanup()
		return "", nil, &configError{code: http.StatusInternalServerError, msg: "the text could not be prepared for the check: " + err.Error()}
	}

	kit := config.KitDir(s.dir)
	for _, name := range []string{"origins", "components", "clients", "schema"} {
		if err := link(dir, name, filepath.Join(kit, name)); err != nil {
			cleanup()
			return "", nil, &configError{code: http.StatusInternalServerError, msg: "the kit could not be prepared for the check: " + err.Error()}
		}
	}
	if err := link(dir, "stacks", filepath.Join(s.dir, "stacks")); err != nil {
		cleanup()
		return "", nil, &configError{code: http.StatusInternalServerError, msg: "the stacks could not be prepared for the check: " + err.Error()}
	}
	return dir, cleanup, nil
}

// link puts a directory from elsewhere into the shadow, when it is there.
// A missing one is left out: the check then reports it the same way the
// CLI would. A link that cannot be made is reported, because a shadow
// without its kit would check the text against the wrong rules.
func link(dir, name, from string) error {
	if st, err := os.Stat(from); err != nil || !st.IsDir() {
		return nil
	}
	if err := os.Symlink(from, filepath.Join(dir, name)); err != nil {
		return err
	}
	return nil
}

// hashBytes is the sha256 of a file's bytes, in hex.
func hashBytes(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// fileMode is the mode of a file, or 0644 when it cannot be read.
func fileMode(path string) os.FileMode {
	st, err := os.Stat(path)
	if err != nil {
		return 0o644
	}
	return st.Mode().Perm()
}

// writeFileAtomic writes a file by writing a temporary one next to it and
// renaming it over. A reader sees either the old file or the new one.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// diffMaxCells is the largest comparison table the diff builds.
//
// A config file is a few hundred lines, so a table of a million cells is
// more than enough. Past the cap the two texts are compared coarsely, so a
// huge text cannot make the surface use a lot of memory.
const diffMaxCells = 1_000_000

// diffLines is the difference between two texts, line by line. The lines
// that are the same come first, in order, so the operator reads it as one
// list rather than two.
func diffLines(oldText, newText string) []DiffLine {
	oldLines := strings.Split(oldText, "\n")
	newLines := strings.Split(newText, "\n")

	// The longest common subsequence table. The rows are the old lines
	// and the columns are the new lines.
	cols := len(newLines) + 1
	if (len(oldLines)+1)*cols > diffMaxCells {
		return coarseDiff(oldLines, newLines)
	}
	table := make([]int32, (len(oldLines)+1)*cols)
	row := func(i int) []int32 {
		return table[i*cols : (i+1)*cols]
	}
	for i := len(oldLines) - 1; i >= 0; i-- {
		cur := row(i)
		next := row(i + 1)
		for j := len(newLines) - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				cur[j] = next[j+1] + 1
				continue
			}
			if next[j] >= cur[j+1] {
				cur[j] = next[j]
			} else {
				cur[j] = cur[j+1]
			}
		}
	}

	out := []DiffLine{}
	i, j := 0, 0
	for i < len(oldLines) && j < len(newLines) {
		switch {
		case oldLines[i] == newLines[j]:
			out = append(out, DiffLine{Kind: "same", Text: oldLines[i]})
			i++
			j++
		case row(i + 1)[j] >= row(i)[j+1]:
			out = append(out, DiffLine{Kind: "remove", Text: oldLines[i]})
			i++
		default:
			out = append(out, DiffLine{Kind: "add", Text: newLines[j]})
			j++
		}
	}
	for ; i < len(oldLines); i++ {
		out = append(out, DiffLine{Kind: "remove", Text: oldLines[i]})
	}
	for ; j < len(newLines); j++ {
		out = append(out, DiffLine{Kind: "add", Text: newLines[j]})
	}
	return out
}

// coarseDiff is the difference when the texts are too large to compare
// line by line: everything removed, everything added.
func coarseDiff(oldLines, newLines []string) []DiffLine {
	out := []DiffLine{}
	for _, l := range oldLines {
		out = append(out, DiffLine{Kind: "remove", Text: l})
	}
	for _, l := range newLines {
		out = append(out, DiffLine{Kind: "add", Text: l})
	}
	return out
}
