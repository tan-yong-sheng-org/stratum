package config

// Sourced plugins: a plugin may live outside the kit and the user home, either
// on disk (path:) or in a git repository (git:). The spec names the axis, the
// directory and an optional git ref; git sources are cloned into the user
// cache dir and reused.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// loadSources resolves [kit].*_sources entries and registers the plugins
// they carry under "<source>/<plugin>". A source spec is "name=path:/dir",
// "name=git:<url>[@ref]", or a bare path to an existing directory (the
// source name is then the directory base name). A git URL is only accepted
// with the git: prefix: the bare form is taken as a directory only when
// os.Stat finds one, so a bare "https://..." fails to parse.
func (d *Doc) loadSources() error {
	if d.Config == nil {
		return nil
	}
	axes := []struct {
		kind  string
		specs []string
		put   func(string, any)
	}{
		{"origins", d.Config.Kit.OriginSources, func(key string, v any) {
			if p, ok := v.(*OriginPlugin); ok {
				if _, exists := d.Origins[key]; exists {
					return
				}
				p.key = key
				d.Origins[key] = p
			}
		}},
		{"components", d.Config.Kit.ComponentSources, func(key string, v any) {
			if p, ok := v.(*Component); ok {
				if _, exists := d.Components[key]; exists {
					return
				}
				p.key = key
				d.Components[key] = p
			}
		}},
		{"clients", d.Config.Kit.ClientSources, func(key string, v any) {
			if p, ok := v.(*ClientPlugin); ok {
				if _, exists := d.Clients[key]; exists {
					return
				}
				p.key = key
				d.Clients[key] = p
			}
		}},
	}
	for _, axis := range axes {
		for _, spec := range axis.specs {
			if err := d.loadSource(axis.kind, spec, axis.put); err != nil {
				return err
			}
		}
	}
	return nil
}

type sourceSpec struct {
	name string
	kind string // path | git
	loc  string
}

func parseSourceSpec(spec string) (sourceSpec, error) {
	name := ""
	rest := spec
	if i := strings.Index(spec, "="); i > 0 && !strings.Contains(spec[:i], "/") {
		name = spec[:i]
		rest = spec[i+1:]
	}
	switch {
	case strings.HasPrefix(rest, "path:"):
		if name == "" {
			name = filepath.Base(strings.TrimPrefix(rest, "path:"))
		}
		return sourceSpec{name: name, kind: "path", loc: strings.TrimPrefix(rest, "path:")}, nil
	case strings.HasPrefix(rest, "git:"):
		if name == "" {
			name = filepath.Base(strings.TrimSuffix(strings.TrimPrefix(rest, "git:"), ".git"))
		}
		return sourceSpec{name: name, kind: "git", loc: strings.TrimPrefix(rest, "git:")}, nil
	default:
		// A bare path is the common case; anything else is an error.
		if st, err := os.Stat(rest); err == nil && st.IsDir() {
			if name == "" {
				name = filepath.Base(rest)
			}
			return sourceSpec{name: name, kind: "path", loc: rest}, nil
		}
		return sourceSpec{}, fmt.Errorf("cannot parse source %q (want name=path:/dir or name=git:url)", spec)
	}
}

func (d *Doc) loadSource(axis, spec string, put func(string, any)) error {
	s, err := parseSourceSpec(spec)
	if err != nil {
		return fmt.Errorf("%s source: %w", axis, err)
	}
	root, err := s.resolve(axis)
	if err != nil {
		return fmt.Errorf("%s source %q: %w", axis, spec, err)
	}
	manifest := manifestName(axis)
	names, err := pluginDirsWithManifest(root, manifest)
	if err != nil {
		return err
	}
	for _, pluginName := range names {
		key := s.name + "/" + pluginName
		switch axis {
		case "origins":
			p, err := decodeFile[OriginPlugin](filepath.Join(root, pluginName, manifest))
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			put(key, p)
			d.PluginDirs[axis+"/"+key] = filepath.Join(root, pluginName)
		case "components":
			p, err := decodeFile[Component](filepath.Join(root, pluginName, manifest))
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			put(key, p)
			d.PluginDirs[axis+"/"+key] = filepath.Join(root, pluginName)
		case "clients":
			p, err := decodeFile[ClientPlugin](filepath.Join(root, pluginName, manifest))
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			put(key, p)
			d.PluginDirs[axis+"/"+key] = filepath.Join(root, pluginName)
		}
	}
	return nil
}

func (s sourceSpec) resolve(axis string) (string, error) {
	if s.kind == "path" {
		if st, err := os.Stat(s.loc); err != nil || !st.IsDir() {
			return "", fmt.Errorf("path source %q is not a directory", s.loc)
		}
		return s.loc, nil
	}
	// git source: cache under the user cache dir. A missing cache clones;
	// an existing cache is reused as-is (no auto-update in v1).
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	dir := filepath.Join(cache, "stratum", "sources", axis, s.name)
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir, nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", err
	}
	url, ref := splitGitRef(s.loc)
	args := []string{"clone", "--depth", "1"}
	if ref != "" {
		args = append(args, "--branch", ref)
	}
	args = append(args, url, dir)
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		return "", fmt.Errorf("git clone %s: %v: %s", s.loc, err, strings.TrimSpace(string(out)))
	}
	return dir, nil
}

func splitGitRef(s string) (url, ref string) {
	i := strings.LastIndex(s, "@")
	if i > 0 {
		candidate := s[i+1:]
		if candidate != "" && !strings.ContainsAny(candidate, "/:") {
			return s[:i], candidate
		}
	}
	return s, ""
}
