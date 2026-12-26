package config

// Plugin manifests: the three axes the kit loads, the fields they declare, and
// the loader that scans the user plugin home. See internal/config/kit.go for
// the built-in loaders and KitDir resolution (ADR-002).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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

// HasCapability reports whether the plugin declares the given capability.
// The kit only reads the declaration; what the capability means is the
// plugin's business.
func (p *OriginPlugin) HasCapability(want string) bool {
	for _, c := range p.Capabilities {
		if strings.EqualFold(strings.TrimSpace(c), want) {
			return true
		}
	}
	return false
}

// HasVerb reports whether the plugin declares the given verb.
func (p *OriginPlugin) HasVerb(want string) bool {
	for _, v := range p.Verbs {
		if strings.EqualFold(strings.TrimSpace(v), want) {
			return true
		}
	}
	return false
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

// Component is components/<name>/component.toml.
//
// One manifest shape covers all five kinds. The kind decides which fields are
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

	// Capabilities names what this component offers a machine. It is the
	// component-side counterpart to the agent contract's capabilities
	// (ADR-009): a component declares what it brings, another component
	// asks for it by name instead of naming a program.
	//
	// The names are free-form. The kit knows the ones its own components
	// use and carries any other name through unchanged, so a plugin can
	// add its own without a kit change.
	Capabilities []string `toml:"capabilities"`

	// ServiceUnit names the systemd user unit this component owns.
	//
	// A component that installs a user service declares the unit here,
	// and the kit then wires the machine's environment into it: the kit
	// writes an environment drop-in for the unit and restarts it, so the
	// running service sees the values the machine declared.
	//
	// The unit is the component's own, so the restart is the kit's to
	// make. A unit stratum does not own is named by the machine's
	// `service_units` instead, and the kit only drops an environment
	// file into it.
	ServiceUnit string `toml:"service_unit"`

	// key is the map key this component was registered under (e.g. "pi" or
	// "user/myagent"). It may differ from Name when the component is
	// namespaced under the user plugin home.
	key string

	// Ordering and presence edges between components on one machine.
	After         []string `toml:"after"`
	AfterOptional []string `toml:"after_optional"`
	Requires      []string `toml:"requires"`
	Targets       string   `toml:"targets"`

	// Invalidates names the components whose cached state this component
	// invalidates when it changes something. It is a consequence edge, not
	// a sequence edge: it does not order the components, it says that the
	// invalidated component has to be restarted to read the new state.
	Invalidates []string `toml:"invalidates"`

	// install
	Install        string `toml:"install"`
	Uninstall      string `toml:"uninstall"`
	InstallVersion string `toml:"install_version"`

	// update
	Update string `toml:"update"`

	// restart re-reads the component's state. It runs when another
	// component invalidates this one, so a daemon that caches what it read
	// at boot can pick up the new state.
	Restart string `toml:"restart"`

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
}

// Dependencies returns the components this one needs, deduplicated and in
// name order.
//
// A dependency is a hard edge: `after` says the other component must reach
// its state first, and `requires` says it must be present for this one to
// do anything useful. `after_optional` is not a dependency - the component
// works without it - and `invalidates` is a consequence edge, not a need.
func (c *Component) Dependencies() []string {
	deps := make([]string, 0, len(c.After)+len(c.Requires))
	seen := map[string]bool{}
	for _, group := range [][]string{c.After, c.Requires} {
		for _, name := range group {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			deps = append(deps, name)
		}
	}
	sort.Strings(deps)
	return deps
}

// OptionalDependencies returns the components this one must go after when
// they are present, in name order.
//
// An optional edge is not a need: the component still works without the
// other one, it just has to come after it when it is there.
func (c *Component) OptionalDependencies() []string {
	out := make([]string, 0, len(c.AfterOptional))
	seen := map[string]bool{}
	for _, name := range c.AfterOptional {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// InvalidatedComponents returns the components whose cached state this one
// invalidates, in name order.
func (c *Component) InvalidatedComponents() []string {
	out := make([]string, 0, len(c.Invalidates))
	seen := map[string]bool{}
	for _, name := range c.Invalidates {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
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

// AgentContract is what a component knows about an agent it may act on. The
// type itself is declared in agentcontract.go, next to the capability rules;
// this method stays with the manifest types it reads.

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

// ClientPlugin is clients/<name>/client.toml.
type ClientPlugin struct {
	Name          string        `toml:"name"`
	Description   string        `toml:"description"`
	Homepage      string        `toml:"homepage"`
	Version       string        `toml:"version"`
	MinKitVersion int           `toml:"min_kit_version"`
	LocalBin      string        `toml:"local_bin"`
	Verbs         []string      `toml:"verbs"`
	Requires      []string      `toml:"requires"`
	Scripts       ClientScripts `toml:"scripts"`
	PerMachine    []string      `toml:"per_machine"`
	// IgnoredOverrides are [config] keys the client accepts but does
	// not use. A name that is both a component and a client shares one
	// override table, so the component's keys have to be accepted
	// here - but they must stay out of the link hash, or a
	// component-only change would force the environment to pair again.
	IgnoredOverrides []string          `toml:"ignored_overrides"`
	Config           map[string]any    `toml:"config"`
	Preflight        []ClientPreflight `toml:"preflight"`

	// key is the map key this client was registered under (e.g. "t3" or
	// "user/t3"). It may differ from Name when the client is namespaced
	// under the user plugin home.
	key string
}

// ClientPreflight is one read-only check a client declares to run before
// it is linked. Kind is "binary" (the binary is on PATH), "min_version"
// (the binary reports a version at least MinVersion), or "probe" (a
// read-only Command on the check's side exits 0). Severity is
// "blocking" (the default) or "warning".
//
// Side says where the check runs: "local" (the default) on the operator's
// machine, "remote" on the target. A remote check runs on the target
// before the link script spends a pairing token, so a host missing the
// runtime is refused before anything is minted.
type ClientPreflight struct {
	ID         string `toml:"id"`
	Kind       string `toml:"kind"`
	Bin        string `toml:"bin"`
	MinVersion string `toml:"min_version"`
	Command    string `toml:"command"`
	// Failure names the exit-code class a failed probe carries:
	// "incompatible" (version or protocol), "wrong_mode" (pairing or
	// address mode), or "no_link". Empty means "wrong_mode".
	Failure  string `toml:"failure"`
	Severity string `toml:"severity"`
	Reason   string `toml:"reason"`
	Side     string `toml:"side"`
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

// ClientScripts names the scripts a client may have. The remote_* pair
// runs on the target; the other pair runs on the control plane. LinkBatch
// is optional: when set, the kit collects the pairing lines of every
// machine that has no link record yet and links them with one call,
// instead of one link per machine.
//
// Aux names helper files the control-plane scripts source or call: a
// shared lock library, a JSON helper. They are hashed with the scripts,
// because a link that runs a changed helper behaves differently even
// though the script that calls it did not change.
type ClientScripts struct {
	Link         string   `toml:"link"`
	Unlink       string   `toml:"unlink"`
	RemoteLink   string   `toml:"remote_link"`
	RemoteUnlink string   `toml:"remote_unlink"`
	Aux          []string `toml:"aux"`
	LinkBatch    string   `toml:"link_batch"`
}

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
