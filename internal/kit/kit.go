// Package kit manages the built-in plugin code that Stratum ships.
//
// The fleet config directory holds state: what the operator wants, what was
// applied, what the credentials are. The built-in plugins are program code:
// origin adapters, component installers, client link scripts, the JSON
// schemas. Those live in a kit directory, separate from the fleet config
// (ADR-002).
//
// Two directories matter:
//
//   - the kit directory, where the built-in plugins are installed
//     (~/.stratum/kit by default)
//   - the kit source, where the built-in plugins come from (a checkout, an
//     archive, a git repository)
//
// A sync copies the source's plugin axes into the kit directory. A status
// compares them, so an operator can see that the installed kit has drifted
// from its source before it bites.
package kit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Axes are the plugin axes a kit carries. The order is the report order.
var Axes = []string{"origins", "components", "clients"}

// SchemaAxis holds the JSON schemas the manifests validate against. It is
// not a plugin axis: it has no manifests of its own.
const SchemaAxis = "schema"

// manifestNames maps a plugin axis to the manifest file a plugin directory
// holds.
var manifestNames = map[string]string{
	"origins":    "origin.toml",
	"components": "component.toml",
	"clients":    "client.toml",
}

// Plugin describes one installed plugin and how it compares to its source.
type Plugin struct {
	// Axis is the plugin axis: origins, components or clients.
	Axis string
	// Name is the plugin's directory name under the axis.
	Name string
	// Version is the version the plugin's manifest declares. It is empty
	// when the manifest declares none.
	Version string
	// State is one of: added, changed, removed, same.
	State string
	// SourceHash is the hash of the plugin's files in the source.
	SourceHash string
	// InstalledHash is the hash of the plugin's files in the kit directory.
	InstalledHash string
}

// Plugin states.
const (
	StateSame    = "same"
	StateAdded   = "added"
	StateChanged = "changed"
	StateRemoved = "removed"
)

// Report is the comparison between the kit source and the installed kit.
type Report struct {
	// Source is the directory the kit is synced from.
	Source string
	// Installed is the kit directory the plugins are installed in.
	Installed string
	// Plugins is every plugin in the source or the installed kit.
	Plugins []Plugin
	// SchemasChanged reports whether the schema directory differs.
	SchemasChanged bool
	// SourceMissing is set when the source directory does not exist.
	SourceMissing bool
}

// Changed reports whether the installed kit differs from its source.
func (r *Report) Changed() bool {
	if r.SourceMissing {
		return false
	}
	if r.SchemasChanged {
		return true
	}
	for _, p := range r.Plugins {
		if p.State != StateSame {
			return true
		}
	}
	return false
}

// ChangedPlugins returns the plugins that differ, in report order.
func (r *Report) ChangedPlugins() []Plugin {
	var out []Plugin
	for _, p := range r.Plugins {
		if p.State != StateSame {
			out = append(out, p)
		}
	}
	return out
}

// Status compares the source directory with the installed kit directory.
//
// A plugin is compared by the hash of its files, so a changed install script
// or a changed manifest shows up as changed even when the file list matches.
func Status(source, installed string) (*Report, error) {
	rep := &Report{Source: source, Installed: installed}

	if st, err := os.Stat(source); err != nil || !st.IsDir() {
		rep.SourceMissing = true
		return rep, nil
	}

	for _, axis := range Axes {
		srcPlugins, err := pluginDirs(filepath.Join(source, axis))
		if err != nil {
			return nil, fmt.Errorf("source %s: %w", axis, err)
		}
		instPlugins, err := pluginDirs(filepath.Join(installed, axis))
		if err != nil {
			return nil, fmt.Errorf("installed %s: %w", axis, err)
		}

		names := union(srcPlugins, instPlugins)
		for _, name := range names {
			srcDir := filepath.Join(source, axis, name)
			instDir := filepath.Join(installed, axis, name)
			srcHash, srcErr := dirHash(srcDir)
			instHash, instErr := dirHash(instDir)
			switch {
			case srcErr != nil && instErr != nil:
				// Neither side has it; nothing to report.
				continue
			case srcErr != nil:
				// In the installed kit but not the source: the source is
				// newer, so a sync would drop it. The version is the one
				// still on disk.
				rep.Plugins = append(rep.Plugins, Plugin{
					Axis: axis, Name: name, State: StateRemoved,
					InstalledHash: instHash,
					Version:       manifestVersion(axis, instDir),
				})
			case instErr != nil:
				// In the source but not the installed kit.
				rep.Plugins = append(rep.Plugins, Plugin{
					Axis: axis, Name: name, State: StateAdded,
					SourceHash: srcHash,
					Version:    manifestVersion(axis, srcDir),
				})
			case srcHash != instHash:
				// The source is newer, so its version is the one a sync
				// would install.
				rep.Plugins = append(rep.Plugins, Plugin{
					Axis: axis, Name: name, State: StateChanged,
					SourceHash: srcHash, InstalledHash: instHash,
					Version: manifestVersion(axis, srcDir),
				})
			default:
				rep.Plugins = append(rep.Plugins, Plugin{
					Axis: axis, Name: name, State: StateSame,
					SourceHash: srcHash, InstalledHash: instHash,
					Version: manifestVersion(axis, srcDir),
				})
			}
		}
	}

	// The schemas travel with the kit but are not a plugin axis.
	srcSchema, srcErr := dirHash(filepath.Join(source, SchemaAxis))
	instSchema, instErr := dirHash(filepath.Join(installed, SchemaAxis))
	switch {
	case srcErr != nil:
		// The source has no schemas; nothing to compare.
	case instErr != nil:
		// The source has schemas and the installed kit does not.
		rep.SchemasChanged = true
	default:
		rep.SchemasChanged = srcSchema != instSchema
	}

	return rep, nil
}

// SyncResult records what a sync did.
type SyncResult struct {
	// Installed is the kit directory that was written.
	Installed string
	// Copied lists the plugin directories that were written.
	Copied []string
	// Removed lists the plugin directories that were removed because the
	// source no longer has them.
	Removed []string
	// SchemasSynced reports whether the schema directory was written.
	SchemasSynced bool
}

// Sync copies the source's plugin axes into the installed kit directory.
//
// It is a mirror, not an overlay: a plugin in the installed kit that the
// source no longer has is removed, so the installed kit always equals the
// source. That is why the source must be the whole kit, not a fragment.
//
// User plugin overrides live in a different directory and are never touched.
func Sync(source, installed string) (*SyncResult, error) {
	if st, err := os.Stat(source); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("kit source %s is not a directory", source)
	}
	res := &SyncResult{Installed: installed}

	for _, axis := range Axes {
		srcPlugins, err := pluginDirs(filepath.Join(source, axis))
		if err != nil {
			return nil, fmt.Errorf("source %s: %w", axis, err)
		}
		instPlugins, err := pluginDirs(filepath.Join(installed, axis))
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("installed %s: %w", axis, err)
		}

		// Write what the source has.
		for _, name := range srcPlugins {
			dst := filepath.Join(installed, axis, name)
			if err := copyDir(filepath.Join(source, axis, name), dst); err != nil {
				return nil, fmt.Errorf("copy %s/%s: %w", axis, name, err)
			}
			res.Copied = append(res.Copied, axis+"/"+name)
		}

		// Remove what the source no longer has.
		for _, name := range instPlugins {
			if contains(srcPlugins, name) {
				continue
			}
			if err := os.RemoveAll(filepath.Join(installed, axis, name)); err != nil {
				return nil, fmt.Errorf("remove %s/%s: %w", axis, name, err)
			}
			res.Removed = append(res.Removed, axis+"/"+name)
		}
	}

	// The schemas are not a plugin axis, but they travel with the kit.
	srcSchema := filepath.Join(source, SchemaAxis)
	if st, err := os.Stat(srcSchema); err == nil && st.IsDir() {
		if err := copyDir(srcSchema, filepath.Join(installed, SchemaAxis)); err != nil {
			return nil, fmt.Errorf("copy schema: %w", err)
		}
		res.SchemasSynced = true
	}

	return res, nil
}

// pluginDirs lists the plugin directories under an axis directory.
func pluginDirs(axisDir string) ([]string, error) {
	entries, err := os.ReadDir(axisDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// manifestVersion reads the version a plugin's manifest declares. It returns
// an empty string when the manifest is missing, unreadable or declares no
// version: the version is extra detail in a status report, not a reason to
// fail the report.
func manifestVersion(axis, dir string) string {
	name, ok := manifestNames[axis]
	if !ok {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	var manifest struct {
		Version string `toml:"version"`
	}
	if err := toml.Unmarshal(data, &manifest); err != nil {
		return ""
	}
	return manifest.Version
}

// dirHash hashes a directory's contents: every file's relative path and
// contents, in sorted order. Two directories with the same hash hold the
// same files.
//
// A directory that does not exist returns an error wrapping
// os.ErrNotExist, so a caller can tell "missing" from "empty".
func dirHash(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", e.Name(), len(data))
		if _, err := h.Write(data); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// copyDir copies a directory's files into dst, replacing what is there.
// Sub-directories are copied recursively.
func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		s := filepath.Join(src, e.Name())
		d := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := copyDir(s, d); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(s, d); err != nil {
			return err
		}
	}
	return nil
}

// copyFile copies one file, preserving its mode.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	st, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// union merges two sorted name lists.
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

// contains reports whether list holds s.
func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// FormatReport renders a status report the way the CLI prints it.
func FormatReport(rep *Report) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "kit source     %s\n", rep.Source)
	fmt.Fprintf(&sb, "kit installed  %s\n", rep.Installed)
	if rep.SourceMissing {
		sb.WriteString("source        MISSING (nothing to compare against)\n")
		return sb.String()
	}
	for _, axis := range Axes {
		shown := false
		for _, p := range rep.Plugins {
			if p.Axis != axis || p.State == StateSame {
				continue
			}
			if !shown {
				fmt.Fprintf(&sb, "\n%s\n", axis)
				shown = true
			}
			fmt.Fprintf(&sb, "  %-24s %-8s %-8s %s\n", p.Name, p.State, versionText(p.Version), shortHash(p.SourceHash, p.InstalledHash))
		}
	}
	if rep.SchemasChanged {
		fmt.Fprintf(&sb, "\n%-24s %-8s\n", SchemaAxis, StateChanged)
	}
	if !rep.Changed() {
		sb.WriteString("\nkit is in sync with its source\n")
	}
	return sb.String()
}

// versionText renders a plugin's version for the report, or "-" when its
// manifest declares none.
func versionText(v string) string {
	if v == "" {
		return "-"
	}
	return v
}

// shortHash renders the hashes of a plugin, one per line, shortened.
func shortHash(src, inst string) string {
	switch {
	case src != "" && inst != "":
		return fmt.Sprintf("source %s installed %s", short(src), short(inst))
	case src != "":
		return "source " + short(src)
	case inst != "":
		return "installed " + short(inst)
	default:
		return ""
	}
}

// short shortens a hash to its first 12 characters.
func short(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12]
}
