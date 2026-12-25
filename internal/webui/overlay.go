package webui

// The component config editor.
//
// Round 10 answer D: the surface writes the config in the files an
// operator already edits. The fleet config.toml is the first one; a
// component's own config.toml overlay, sitting next to its manifest, is
// the second.
//
// The rules are the ones the fleet editor already follows: the operator
// edits the file's own text, so its comments survive; nothing lands until
// the text passes the check; a file that changed since the operator was
// shown it is never overwritten.
//
// Two things differ from the fleet editor. The path is never taken from
// the request - the operator names a component and the path comes from
// the kit. And a component may have no overlay yet, which is not the
// same as an empty one.

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// overlayFileName is the overlay file inside a component's directory.
const overlayFileName = "config.toml"

// overlayAbsent is the hash the editor shows when a component has no
// overlay file yet. It is not a sha256, so it can never be mistaken for
// the hash of an empty file.
const overlayAbsent = "absent"

// OverlayPayload is what the overlay editor loads.
type OverlayPayload struct {
	// Component is the component's name, so the page can say which file
	// it is editing.
	Component string `json:"component"`
	// File is the name of the file inside the component's directory. It
	// is a name, not a path.
	File string `json:"file"`
	// Hash is the sha256 of the bytes on disk when the text was read, or
	// overlayAbsent when there is no file yet. The save carries it back,
	// so a file that changed since can be spotted.
	Hash string `json:"hash"`
	// Text is the file's text.
	Text string `json:"text"`
}

// apiComponentConfig loads a component's own config overlay.
func (s *Server) apiComponentConfig(w http.ResponseWriter, r *http.Request) {
	c, path, cerr := s.componentOverlay(r)
	if cerr != nil {
		writeError(w, cerr.code, cerr.msg)
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			writeJSON(w, OverlayPayload{
				Component: c.Name,
				File:      overlayFileName,
				Hash:      overlayAbsent,
				Text:      overlayTemplate(c),
			})
			return
		}
		writeError(w, http.StatusInternalServerError, "the component config could not be read: "+err.Error())
		return
	}
	writeJSON(w, OverlayPayload{
		Component: c.Name,
		File:      overlayFileName,
		Hash:      hashBytes(raw),
		Text:      string(raw),
	})
}

// apiComponentConfigValidate checks a proposed overlay text. Nothing is
// written.
func (s *Server) apiComponentConfigValidate(w http.ResponseWriter, r *http.Request) {
	var req configRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_, path, cerr := s.componentOverlay(r)
	if cerr != nil {
		writeError(w, cerr.code, cerr.msg)
		return
	}
	writeJSON(w, checkOverlay(path, req.Text))
}

// apiComponentConfigSave writes a checked overlay text. It refuses a text
// that fails the checks, and refuses a file that changed since the
// operator was shown it.
func (s *Server) apiComponentConfigSave(w http.ResponseWriter, r *http.Request) {
	var req configRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	c, path, cerr := s.componentOverlay(r)
	if cerr != nil {
		writeError(w, cerr.code, cerr.msg)
		return
	}
	check := checkOverlay(path, req.Text)
	if !check.OK {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"error":    "that text does not pass the checks",
			"problems": check.Problems,
			"check":    check,
		})
		return
	}
	// One save at a time. The file is read, compared and written under
	// this lock, so two saves cannot both pass the comparison and then
	// write over each other.
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	if req.Hash == overlayAbsent {
		// There was no file when the operator was shown this one, so a
		// file that has appeared since is a change, not something to
		// overwrite.
		if _, err := os.Stat(path); err == nil {
			writeJSONStatus(w, http.StatusConflict, map[string]any{
				"error": "the file appeared since you opened it. Reload it and make the change again.",
				"stale": true,
				"hash":  overlayHash(path),
			})
			return
		} else if !errors.Is(err, fs.ErrNotExist) {
			writeError(w, http.StatusInternalServerError, "the component config could not be read: "+err.Error())
			return
		}
		if err := createFileExclusive(path, []byte(req.Text), fileMode(path)); err != nil {
			writeError(w, http.StatusInternalServerError, "the component config could not be saved: "+err.Error())
			return
		}
	} else {
		raw, err := os.ReadFile(path)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "the component config could not be read: "+err.Error())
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
			writeError(w, http.StatusInternalServerError, "the component config could not be saved: "+err.Error())
			return
		}
	}
	writeJSON(w, map[string]any{
		"ok":        true,
		"hash":      hashBytes([]byte(req.Text)),
		"file":      overlayFileName,
		"component": c.Name,
	})
}

// componentOverlay resolves the component named in the request to the
// overlay file it owns.
//
// The name is looked up in the fleet's own components and the path comes
// from the kit, so a request can never point at a file outside the
// component's directory.
func (s *Server) componentOverlay(r *http.Request) (*config.Component, string, *configError) {
	key := r.PathValue("key")
	doc, err := config.Load(s.dir)
	if err != nil {
		return nil, "", &configError{
			code: http.StatusInternalServerError,
			msg:  "the fleet config could not be loaded: " + err.Error(),
		}
	}
	c, ok := doc.Components[key]
	if !ok || c == nil {
		return nil, "", &configError{
			code: http.StatusNotFound,
			msg:  "this fleet has no component called " + key,
		}
	}
	return c, filepath.Join(doc.PluginDir("components", c.Key()), overlayFileName), nil
}

// checkOverlay checks a proposed overlay text against the file on disk.
// It writes nothing.
func checkOverlay(path, text string) ConfigCheck {
	check := ConfigCheck{Problems: []string{}, Hash: overlayAbsent}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		check.Hash = hashBytes(raw)
		check.Diff = diffLines(string(raw), text)
	case errors.Is(err, fs.ErrNotExist):
		check.Diff = diffLines("", text)
	default:
		check.Problems = append(check.Problems, "the component config could not be read: "+err.Error())
		return check
	}
	check.Problems = append(check.Problems, overlayProblems(text)...)
	check.OK = len(check.Problems) == 0
	return check
}

// overlayProblems returns the reasons a proposed overlay text may not
// land.
//
// The overlay holds one table, [config]. The kit merges it over the
// manifest's own [config] table, and a table at the top level would be
// read by nothing.
func overlayProblems(text string) []string {
	var doc map[string]any
	if err := toml.Unmarshal([]byte(text), &doc); err != nil {
		return []string{"this is not valid TOML: " + err.Error()}
	}
	var problems []string
	for _, k := range sortedKeys(doc) {
		if k == "config" {
			continue
		}
		problems = append(problems,
			"the only table this file may hold is [config]; "+k+" sits at the top level")
	}
	return problems
}

// overlayTemplate is the text the editor opens with when a component has
// no overlay yet. It lists the keys the manifest declares, as comments,
// so the operator can see what there is to set.
func overlayTemplate(c *config.Component) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Your values for the %s component.\n", c.Name)
	b.WriteString("#\n")
	b.WriteString("# The kit merges the manifest's own values first, then this file,\n")
	b.WriteString("# then the per-machine overrides. Only list keys you change.\n")
	b.WriteString("#\n")
	b.WriteString("# [config]\n")
	for _, k := range sortedKeys(c.Config) {
		fmt.Fprintf(&b, "# %s = %v\n", k, c.Config[k])
	}
	return b.String()
}

// overlayHash is the hash of the file on disk, or overlayAbsent when
// there is no file.
func overlayHash(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return overlayAbsent
	}
	return hashBytes(raw)
}

// createFileExclusive creates a file that must not exist yet.
//
// The text goes into a temporary file next to it and that file is linked
// into place. Linking refuses to replace a file that is already there, so
// a file that appeared while the operator was typing is never
// overwritten, and a reader never sees half a file.
func createFileExclusive(path string, data []byte, mode os.FileMode) error {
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
	return os.Link(name, path)
}

// sortedKeys returns a table's keys in order, so a page and a test see
// the same order.
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
