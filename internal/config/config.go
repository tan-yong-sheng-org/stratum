// Package config loads the stratum fleet configuration directory.
//
// A config directory holds:
//
//	config.toml                       fleet config (machines, origins, secrets)
//	auth.json                         secret values (never committed)
//	origins/<name>/origin.toml        origin plugin manifests
//	components/<name>/component.toml  component plugin manifests
//	clients/<name>/client.toml        client plugin manifests
//	schema/*.json                     JSON Schemas the manifests must satisfy
package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// KitVersion is the newest configuration format this kit understands.
const KitVersion = 1

// Component kinds. The kind selects the algorithm the kit uses to reach the
// desired state on a machine.
const (
	KindInstall   = "install"
	KindAgent     = "agent"
	KindSync      = "sync"
	KindConfigure = "configure"
	// KindPackage declares an artifact an AGENT installs into itself, with
	// the agent owning the clone, the dependency install and the settings
	// record. The kit does not ship the tree and does not reimplement that
	// lifecycle; it asks the agent to install a source and, on teardown,
	// to remove it.
	KindPackage = "package"
)

// Config is the parsed fleet configuration (config.toml).
type Config struct {
	Kit      Kit                `toml:"kit"`
	Origins  map[string]Origin  `toml:"origins"`
	Machines map[string]Machine `toml:"machines"`
	Secrets  map[string]Secret  `toml:"secrets"`
}

// Kit holds fleet-wide settings.
type Kit struct {
	Version          int      `toml:"version"`
	DefaultRuntime   string   `toml:"default_runtime"`
	OriginSources    []string `toml:"origin_sources"`
	ComponentSources []string `toml:"component_sources"`
	ClientSources    []string `toml:"client_sources"`
	RedactEnv        []string `toml:"redact_env"`
}

// Origin is one origin instance: where machines come from, as a plugin type
// plus that plugin's settings.
type Origin struct {
	Type     string         `toml:"type"`
	Region   string         `toml:"region"`
	Template string         `toml:"template"`
	Team     string         `toml:"team"`
	Location string         `toml:"location"`
	Settings map[string]any `toml:"settings"`

	// Lifecycle says whether Stratum owns the machines this origin makes.
	//
	// "owned" (the default): Stratum creates, configures, updates and may
	// delete them. Disposable sandboxes.
	//
	// "adopted": Stratum adopts a machine that already exists and may be
	// in use. Installs must not clobber what it finds, and deleting the
	// machine is refused unless the operator overrides it explicitly.
	// A laptop is adopted by construction.
	//
	// See docs/design/adr/ADR-008-origin-lifecycle-owned-vs-adopted.md.
	Lifecycle string `toml:"lifecycle"`
}

// LifecycleOwned means Stratum owns the machines this origin makes.
const LifecycleOwned = "owned"

// LifecycleAdopted means the machine already exists and may be in use;
// Stratum adopts it rather than owning its lifecycle.
const LifecycleAdopted = "adopted"

// MachineLifecycle returns the origin's lifecycle, defaulting to "owned"
// when it is not declared. An unset lifecycle must behave exactly as it
// did before the field existed.
func (o Origin) MachineLifecycle() string {
	if o.Lifecycle == "" {
		return LifecycleOwned
	}
	return o.Lifecycle
}

// IsAdopted reports whether the origin's machines are adopted rather than
// owned.
func (o Origin) IsAdopted() bool {
	return o.MachineLifecycle() == LifecycleAdopted
}

// OriginSettings returns the instance's origin settings as a flat key/value
// map: the named fields (region, template, team, location) plus anything in
// [settings]. Named fields win over [settings] when both set the same key.
func (o Origin) OriginSettings() map[string]string {
	out := map[string]string{}
	for k, v := range o.Settings {
		out[k] = fmt.Sprintf("%v", v)
	}
	for k, v := range map[string]string{
		"region": o.Region, "template": o.Template,
		"team": o.Team, "location": o.Location,
	} {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

// MergeOriginSettings merges an origin instance's settings with a machine's
// [machines.<name>.origin_settings]. The machine wins: an instance is an
// account, a machine is a role, and anything that differs between two
// machines of one account belongs to the machine.
//
// The result is what the adapter receives as STRATUM_ORIGIN_<KEY>.
func MergeOriginSettings(inst Origin, machine map[string]any) map[string]string {
	out := inst.OriginSettings()
	for k, v := range machine {
		out[k] = fmt.Sprintf("%v", v)
	}
	return out
}

// Machine is one deploy target.
type Machine struct {
	Origin         *string                   `toml:"origin"`
	Address        string                    `toml:"address"`
	Runtime        string                    `toml:"runtime"`
	Components     []string                  `toml:"components"`
	Clients        []string                  `toml:"clients"`
	DefaultAgent   string                    `toml:"default_agent"`
	Secrets        []string                  `toml:"secrets"`
	SecretEnv      map[string]string         `toml:"secret_env"`
	Env            map[string]string         `toml:"env"`
	EnvPolicy      *EnvPolicy                `toml:"env_policy"`
	Overrides      map[string]map[string]any `toml:"overrides"`
	OriginSettings map[string]any            `toml:"origin_settings"`
}

// EnvPolicy filters the environment passed to a machine. Deny wins over allow.
type EnvPolicy struct {
	Allow []string `toml:"allow"`
	Deny  []string `toml:"deny"`
}

// Secret says where one secret's value comes from. The value itself lives in
// auth.json (or another source), never in config.toml.
type Secret struct {
	Source   string `toml:"source"`
	When     any    `toml:"when"`
	Required *bool  `toml:"required"`
}

// IsRequired reports whether the secret must be present. Absent means required.
func (s Secret) IsRequired() bool {
	if s.Required == nil {
		return true
	}
	return *s.Required
}

// OriginPlugin is origins/<name>/origin.toml.
type OriginPlugin struct {
	Name          string   `toml:"name"`
	Description   string   `toml:"description"`
	Homepage      string   `toml:"homepage"`
	Version       string   `toml:"version"`
	MinKitVersion int      `toml:"min_kit_version"`
	CLI           string   `toml:"cli"`
	Verbs         []string `toml:"verbs"`
	Capabilities  []string `toml:"capabilities"`
	Auth          *Auth    `toml:"auth"`

	// key is the map key this plugin was registered under (e.g. "instabox"
	// or "user/local"). It may differ from Name when the plugin is namespaced.
	key string
}

// Key returns the registration key for this plugin. It falls back to
// Name when the plugin was constructed by hand (tests) rather than
// loaded from a config directory.
func (p *OriginPlugin) Key() string {
	if p.key != "" {
		return p.key
	}
	return p.Name
}

// Auth describes how an origin plugin authenticates.
type Auth struct {
	Env   []string `toml:"env"`
	Login string   `toml:"login"`
	Keys  []string `toml:"keys"`
}

// Component is components/<name>/component.toml.
//
// One manifest shape covers all four kinds. The kind decides which fields are
// meaningful; the schema and the validator reject the rest, so a configure
// component can never silently carry an install version.
type Component struct {
	Name          string   `toml:"name"`
	Description   string   `toml:"description"`
	Homepage      string   `toml:"homepage"`
	Kind          string   `toml:"kind"`
	Version       string   `toml:"version"`
	MinKitVersion int      `toml:"min_kit_version"`
	Runtime       string   `toml:"runtime"`
	PerMachine    []string `toml:"per_machine"`
	Daemon        bool     `toml:"daemon"`
	Probe         string   `toml:"probe"`

	// key is the map key this component was registered under (e.g. "pi" or
	// "user/myagent"). It may differ from Name when the component is
	// namespaced under the user plugin home.
	key string

	// Ordering and presence edges between components on one machine.
	After         []string `toml:"after"`
	AfterOptional []string `toml:"after_optional"`
	Requires      []string `toml:"requires"`
	Targets       string   `toml:"targets"`

	// install
	Install        string `toml:"install"`
	Uninstall      string `toml:"uninstall"`
	InstallVersion string `toml:"install_version"`

	// update
	Update string `toml:"update"`

	// sync
	Source      string `toml:"source"`
	Destination string `toml:"destination"`
	Mode        string `toml:"mode"`
	Receipt     string `toml:"receipt"`
	Backup      string `toml:"backup"`

	// configure
	Program string `toml:"program"`

	// agent
	Agent *AgentContract `toml:"agent"`

	Config         map[string]any     `toml:"config"`
	SecretBindings map[string]Binding `toml:"secret_bindings"`
	Container      *Container         `toml:"container"`
}

// Key returns the registration key for this component. It falls back to
// Name when the component was constructed by hand (tests) rather than
// loaded from a config directory.
func (c *Component) Key() string {
	if c.key != "" {
		return c.key
	}
	return c.Name
}

// AgentContract is the per-agent knowledge an agent component declares, so it
// lives in a manifest instead of a shell case statement.
//
// A machine may install several agents, so every field here is per-agent and
// none of them imply exclusivity.
// AgentContract is what a component knows about an agent it may act on.
// It is declared in agentcontract.go, next to the capability rules.

// CLIName returns the agent's executable name, falling back to the component
// name when the contract does not declare one.
func (a *AgentContract) CLIName(component string) string {
	if a == nil {
		return component
	}
	if a.CLI != "" {
		return a.CLI
	}
	return component
}

// Binding says where a component needs a secret: an env var or a file.
type Binding struct {
	Env  string `toml:"env"`
	File string `toml:"file"`
}

// Container is the container recipe a podman/docker runtime reads.
type Container struct {
	Image       string            `toml:"image"`
	Command     []string          `toml:"command"`
	Volumes     []string          `toml:"volumes"`
	Ports       []any             `toml:"ports"`
	Environment map[string]string `toml:"environment"`
}

// ClientPlugin is clients/<name>/client.toml.
type ClientPlugin struct {
	Name          string         `toml:"name"`
	Description   string         `toml:"description"`
	Homepage      string         `toml:"homepage"`
	Version       string         `toml:"version"`
	MinKitVersion int            `toml:"min_kit_version"`
	LocalBin      string         `toml:"local_bin"`
	Verbs         []string       `toml:"verbs"`
	Requires      []string       `toml:"requires"`
	Scripts       ClientScripts  `toml:"scripts"`
	PerMachine    []string       `toml:"per_machine"`
	Config        map[string]any `toml:"config"`

	// key is the map key this client was registered under (e.g. "t3" or
	// "user/t3"). It may differ from Name when the client is namespaced
	// under the user plugin home.
	key string
}

// Key returns the registration key for this client plugin. It falls back
// to Name when the client was constructed by hand (tests) rather than
// loaded from a config directory.
func (p *ClientPlugin) Key() string {
	if p.key != "" {
		return p.key
	}
	return p.Name
}

// ClientScripts names the four scripts a client may have. The remote_* pair
// runs on the target; the other pair runs on the control plane.
type ClientScripts struct {
	Link         string `toml:"link"`
	Unlink       string `toml:"unlink"`
	RemoteLink   string `toml:"remote_link"`
	RemoteUnlink string `toml:"remote_unlink"`
}

// Doc is a fully loaded configuration directory.
type Doc struct {
	Dir        string
	Config     *Config
	Origins    map[string]*OriginPlugin
	Components map[string]*Component
	Clients    map[string]*ClientPlugin
	// PluginDirs maps "<axis>/<key>" to the directory a plugin's files live
	// in. Built-ins resolve under Dir; sourced plugins may live elsewhere.
	PluginDirs map[string]string
	// UserHome is the user plugin home (~/.stratum), scanned for namespaced
	// user plugins. Empty disables the user layer.
	UserHome string
}

// Dir resolves the configuration directory: --config, then
// $STRATUM_CONFIG_DIR, then $XDG_CONFIG_HOME/stratum, then ~/.config/stratum.
func Dir(flag string) string {
	if flag != "" {
		return flag
	}
	if v := os.Getenv("STRATUM_CONFIG_DIR"); v != "" {
		return v
	}
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "stratum")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "stratum")
}

// UserPluginHome resolves the user plugin home: $STRATUM_USER_HOME, then
// ~/.stratum. This is where user-authored plugin bundles live, separate
// from the fleet config in Dir. See ADR-002.
func UserPluginHome() string {
	if v := os.Getenv("STRATUM_USER_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".stratum")
}

// pluginDir returns the directory a plugin's files live in, falling back to
// the built-in location under Dir for plugins loaded before PluginDirs
// existed (tests that construct Doc by hand).
//
// A key may be namespaced as "user/<key>" to select a user plugin from the
// user home (~/.stratum) instead of a built-in. This is the explicit
// namespaced resolution ADR-002 requires: user plugins shadow built-ins
// only when the config names them with the "user/" prefix.
func (d *Doc) PluginDir(axis, key string) string {
	if strings.HasPrefix(key, "user/") {
		bare := strings.TrimPrefix(key, "user/")
		if d.UserHome != "" {
			return filepath.Join(d.UserHome, axis, bare)
		}
	}
	if d.PluginDirs != nil {
		if p, ok := d.PluginDirs[axis+"/"+key]; ok {
			return p
		}
	}
	return filepath.Join(d.Dir, axis, key)
}

// Load reads a configuration directory.
func Load(dir string) (*Doc, error) {
	doc := &Doc{
		Dir:        dir,
		Origins:    map[string]*OriginPlugin{},
		Components: map[string]*Component{},
		Clients:    map[string]*ClientPlugin{},
		PluginDirs: map[string]string{},
	}

	cfgPath := filepath.Join(dir, "config.toml")
	if _, err := os.Stat(cfgPath); err != nil {
		return nil, fmt.Errorf("config.toml: %w", err)
	}
	cfg, err := decodeFile[Config](cfgPath)
	if err != nil {
		return nil, err
	}
	doc.Config = cfg

	originDirs, err := pluginDirs(dir, "origins")
	if err != nil {
		return nil, err
	}
	for _, name := range originDirs {
		o, err := decodeFile[OriginPlugin](filepath.Join(dir, "origins", name, "origin.toml"))
		if err != nil {
			return nil, fmt.Errorf("origins/%s/origin.toml: %w", name, err)
		}
		o.key = name
		doc.Origins[name] = o
		doc.PluginDirs["origins/"+name] = filepath.Join(dir, "origins", name)
	}

	componentDirs, err := pluginDirs(dir, "components")
	if err != nil {
		return nil, err
	}
	for _, name := range componentDirs {
		c, err := decodeFile[Component](filepath.Join(dir, "components", name, "component.toml"))
		if err != nil {
			return nil, fmt.Errorf("components/%s/component.toml: %w", name, err)
		}
		c.key = name
		doc.Components[name] = c
		doc.PluginDirs["components/"+name] = filepath.Join(dir, "components", name)
	}

	clientDirs, err := pluginDirs(dir, "clients")
	if err != nil {
		return nil, err
	}
	for _, name := range clientDirs {
		c, err := decodeFile[ClientPlugin](filepath.Join(dir, "clients", name, "client.toml"))
		if err != nil {
			return nil, fmt.Errorf("clients/%s/client.toml: %w", name, err)
		}
		c.key = name
		doc.Clients[name] = c
		doc.PluginDirs["clients/"+name] = filepath.Join(dir, "clients", name)
	}

	// User plugin home (~/.stratum): namespaced user plugins. They are
	// registered under "user/<key>" so they never collide with built-ins;
	// the config opts in by referencing the namespaced key. See ADR-002.
	doc.UserHome = UserPluginHome()
	if doc.UserHome != "" {
		if err := doc.loadUserPlugins(); err != nil {
			return nil, err
		}
	}

	if err := doc.loadSources(); err != nil {
		return nil, err
	}
	return doc, nil
}

// loadUserPlugins scans the user plugin home for namespaced plugins and
// registers them under "user/<key>" on each axis. A user plugin is a
// whole-bundle copy of a built-in (or a new plugin) under
// ~/.stratum/<axis>/<key>/ with the same manifest file.
func (d *Doc) loadUserPlugins() error {
	type axisDef struct {
		kind     string
		manifest string
	}
	for _, axis := range []axisDef{
		{"origins", "origin.toml"},
		{"components", "component.toml"},
		{"clients", "client.toml"},
	} {
		root := filepath.Join(d.UserHome, axis.kind)
		names, err := pluginDirsWithManifest(root, axis.manifest)
		if err != nil {
			return fmt.Errorf("user plugins %s: %w", axis.kind, err)
		}
		for _, name := range names {
			key := "user/" + name
			manifestPath := filepath.Join(root, name, axis.manifest)
			switch axis.kind {
			case "origins":
				o, err := decodeFile[OriginPlugin](manifestPath)
				if err != nil {
					return fmt.Errorf("user plugin origins/%s: %w", name, err)
				}
				o.key = key
				d.Origins[key] = o
			case "components":
				c, err := decodeFile[Component](manifestPath)
				if err != nil {
					return fmt.Errorf("user plugin components/%s: %w", name, err)
				}
				c.key = key
				d.Components[key] = c
			case "clients":
				c, err := decodeFile[ClientPlugin](manifestPath)
				if err != nil {
					return fmt.Errorf("user plugin clients/%s: %w", name, err)
				}
				c.key = key
				d.Clients[key] = c
			}
			d.PluginDirs[axis.kind+"/"+key] = filepath.Join(root, name)
		}
	}
	return nil
}

// loadSources resolves [kit].*_sources entries and registers the plugins
// they carry under "<source>/<plugin>". A source spec is either
// "name=path:/dir", "name=git:<url>[@ref]", or a bare path/git URL (the
// source name is then the directory or repository base name).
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

func decodeFile[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v T
	if err := toml.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &v, nil
}

// pluginDirs lists the subdirectories of dir/kind that contain a manifest.
func pluginDirs(dir, kind string) ([]string, error) {
	return pluginDirsWithManifest(filepath.Join(dir, kind), manifestName(kind))
}

func pluginDirsWithManifest(root, manifest string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, e.Name(), manifest)); err == nil {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func manifestName(axis string) string {
	switch axis {
	case "origins":
		return "origin.toml"
	case "clients":
		return "client.toml"
	default:
		return "component.toml"
	}
}
