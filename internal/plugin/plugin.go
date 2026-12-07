// Package plugin manages user-owned plugin copies.
//
// The kit ships the built-in plugins. The user plugin home holds copies the
// operator owns, registered as "user/<key>". A user plugin shadows a
// built-in only when the config names it with the "user/" prefix, so a local
// edit can never silently change what a machine gets (ADR-002).
//
// The verbs here are the ADR-004 workflow:
//
//	eject   copy a built-in into the user plugin home
//	diff    compare an ejected copy with the built-in it came from
//	reset   delete an ejected copy, so the built-in takes over
package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Axes are the plugin axes a user plugin can live on.
var Axes = []string{"origins", "components", "clients"}

// Manifest returns the manifest filename for an axis.
func Manifest(axis string) string {
	switch axis {
	case "origins":
		return "origin.toml"
	case "clients":
		return "client.toml"
	default:
		return "component.toml"
	}
}

// ParseRef splits a plugin reference of the form "<axis>/<name>" into its
// two parts.
func ParseRef(ref string) (axis, name string, err error) {
	parts := strings.SplitN(ref, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("plugin reference %q must be <axis>/<name>, where axis is one of %s", ref, strings.Join(Axes, ", "))
	}
	axis = parts[0]
	name = parts[1]
	if !validAxis(axis) {
		return "", "", fmt.Errorf("unknown axis %q in %q; expected one of %s", axis, ref, strings.Join(Axes, ", "))
	}
	if strings.Contains(name, "/") {
		return "", "", fmt.Errorf("plugin name %q must not contain a slash", name)
	}
	return axis, name, nil
}

// validAxis reports whether axis is a plugin axis.
func validAxis(axis string) bool {
	for _, a := range Axes {
		if a == axis {
			return true
		}
	}
	return false
}

// EjectResult records what an eject did.
type EjectResult struct {
	// Axis and Name are the built-in plugin that was copied.
	Axis, Name string
	// Key is the user plugin's key: "user/<key>".
	Key string
	// From is the built-in's directory.
	From string
	// To is the user plugin's directory.
	To string
	// Files lists the files that were copied.
	Files []string
}

// Eject copies a built-in plugin into the user plugin home.
//
// The copy is a whole bundle. The manifest's name field is rewritten to the
// key, so the manifest and the directory agree; that is the only edit.
//
// The built-in is not touched, and an existing user plugin is never
// overwritten: ejecting twice is an error, and `reset` is the way to start
// over.
func Eject(kitDir, userHome, axis, name, key string) (*EjectResult, error) {
	if key == "" {
		key = name
	}
	if strings.ContainsAny(key, "/\\") {
		return nil, fmt.Errorf("plugin key %q must not contain a path separator", key)
	}

	src := filepath.Join(kitDir, axis, name)
	manifestPath := filepath.Join(src, Manifest(axis))
	if _, err := os.Stat(manifestPath); err != nil {
		return nil, fmt.Errorf("no built-in %s plugin %q in %s", axis, name, kitDir)
	}

	dst := filepath.Join(userHome, axis, key)
	if _, err := os.Stat(filepath.Join(dst, Manifest(axis))); err == nil {
		return nil, fmt.Errorf("user plugin %q already exists at %s; use `stratum plugin reset %s/%s` to remove it first", key, dst, axis, name)
	}

	files, err := copyBundle(src, dst)
	if err != nil {
		return nil, err
	}

	// The manifest name must match the directory it lives in, or the
	// loader registers it under a different key than the operator expects.
	if err := rewriteManifestName(filepath.Join(dst, Manifest(axis)), key); err != nil {
		return nil, err
	}

	return &EjectResult{
		Axis: axis, Name: name, Key: "user/" + key,
		From: src, To: dst, Files: files,
	}, nil
}

// Reset deletes an ejected plugin so the built-in takes over again.
//
// It deletes only the user's copy; the built-in is untouched. A plugin that
// is not ejected is reported, not deleted.
//
// The axis directory is removed too when it is left empty, so a reset does
// not leave a stray components/ or origins/ behind.
func Reset(userHome, axis, name string) (string, error) {
	dst := filepath.Join(userHome, axis, name)
	if _, err := os.Stat(filepath.Join(dst, Manifest(axis))); err != nil {
		return "", fmt.Errorf("no user plugin %q at %s; nothing to reset", name, dst)
	}
	if err := os.RemoveAll(dst); err != nil {
		return "", fmt.Errorf("reset %s/%s: %w", axis, name, err)
	}
	pruneEmptyAxisDir(userHome, axis)
	return dst, nil
}

// pruneEmptyAxisDir removes an axis directory under the user plugin home
// when nothing is left in it.
func pruneEmptyAxisDir(userHome, axis string) {
	parent := filepath.Join(userHome, axis)
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		return
	}
	_ = os.Remove(parent)
}

// FileDiff is one file's difference between a user plugin and its built-in.
type FileDiff struct {
	// Path is the file's path relative to the plugin directory.
	Path string
	// State is one of: only-user, only-builtin, changed, same.
	State string
}

// Diff states.
const (
	StateSame        = "same"
	StateOnlyUser    = "only-user"
	StateOnlyBuiltin = "only-builtin"
	StateChanged     = "changed"
)

// Diff compares an ejected plugin with the built-in of the same name.
//
// A plugin that is not ejected is not an error: there is nothing to
// compare, and the caller reports that.
func Diff(kitDir, userHome, axis, name string) ([]FileDiff, error) {
	src := filepath.Join(kitDir, axis, name)
	dst := filepath.Join(userHome, axis, name)
	if _, err := os.Stat(filepath.Join(dst, Manifest(axis))); err != nil {
		return nil, nil
	}

	srcFiles, err := bundleFiles(src)
	if err != nil {
		return nil, fmt.Errorf("built-in %s/%s: %w", axis, name, err)
	}
	dstFiles, err := bundleFiles(dst)
	if err != nil {
		return nil, fmt.Errorf("user plugin %s/%s: %w", axis, name, err)
	}

	names := union(srcFiles, dstFiles)
	var out []FileDiff
	for _, rel := range names {
		inSrc := contains(srcFiles, rel)
		inDst := contains(dstFiles, rel)
		switch {
		case inSrc && inDst:
			same, err := sameContent(filepath.Join(src, rel), filepath.Join(dst, rel))
			if err != nil {
				return nil, err
			}
			state := StateChanged
			if same {
				state = StateSame
			}
			out = append(out, FileDiff{Path: rel, State: state})
		case inSrc:
			out = append(out, FileDiff{Path: rel, State: StateOnlyBuiltin})
		default:
			out = append(out, FileDiff{Path: rel, State: StateOnlyUser})
		}
	}
	return out, nil
}

// Ejected reports whether a user plugin exists for this axis and name.
func Ejected(userHome, axis, name string) bool {
	_, err := os.Stat(filepath.Join(userHome, axis, name, Manifest(axis)))
	return err == nil
}

// List returns the ejected plugins in the user home, as "<axis>/<name>".
func List(userHome string) ([]string, error) {
	var out []string
	for _, axis := range Axes {
		entries, err := os.ReadDir(filepath.Join(userHome, axis))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, err := os.Stat(filepath.Join(userHome, axis, e.Name(), Manifest(axis))); err != nil {
				continue
			}
			out = append(out, axis+"/"+e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// copyBundle copies a plugin directory's files into dst and returns the
// relative paths copied.
func copyBundle(src, dst string) ([]string, error) {
	files, err := bundleFiles(src)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	var copied []string
	for _, rel := range files {
		s := filepath.Join(src, rel)
		d := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
			return nil, err
		}
		st, err := os.Stat(s)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(s)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(d, data, st.Mode().Perm()); err != nil {
			return nil, err
		}
		copied = append(copied, rel)
	}
	return copied, nil
}

// bundleFiles lists a plugin directory's files, relative to it. Files inside
// sub-directories are included, because a plugin may ship a recipe tree.
func bundleFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		out = append(out, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// rewriteManifestName sets the manifest's name field.
func rewriteManifestName(path, name string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	found := false
	inTable := false
	for i, line := range lines {
		if isTableHeader(line) {
			inTable = true
			continue
		}
		if inTable {
			continue
		}
		if isNameLine(line) {
			lines[i] = "name = \"" + name + "\""
			found = true
			break
		}
	}
	if !found {
		// The manifest has no name field. Put one in, at the top, so the
		// loader sees the key the operator asked for.
		lines = append([]string{"name = \"" + name + "\""}, lines...)
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

// isTableHeader reports whether a manifest line opens a table.
//
// A name declared after a table header belongs to that table, not to the
// manifest's top level, so it is a different key and must not be rewritten.
func isTableHeader(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "[") {
		return false
	}
	// An array-of-tables header or a table header; both open a table.
	return strings.HasPrefix(trimmed, "[[") || strings.HasPrefix(trimmed, "[")
}

// isNameLine reports whether a manifest line declares the top-level name
// field.
func isNameLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "name") {
		return false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "name"))
	if !strings.HasPrefix(rest, "=") {
		return false
	}
	return !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t")
}

// sameContent reports whether two files hold the same bytes.
func sameContent(a, b string) (bool, error) {
	da, err := os.ReadFile(a)
	if err != nil {
		return false, err
	}
	db, err := os.ReadFile(b)
	if err != nil {
		return false, err
	}
	return string(da) == string(db), nil
}

// contains reports whether list holds s.
func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// union merges two sorted file lists.
func union(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, list := range [][]string{a, b} {
		for _, s := range list {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	sort.Strings(out)
	return out
}

// UserHome is the user plugin home, from the config package, so both agree
// on where user plugins live.
func UserHome() string {
	return config.UserPluginHome()
}
