package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var englishPrinter = message.NewPrinter(language.English)

// Problem is one validation finding.
type Problem struct {
	File string
	Msg  string
}

func (p Problem) String() string {
	if p.File == "" {
		return p.Msg
	}
	return p.File + ": " + p.Msg
}

// Validate checks a configuration directory and returns every problem found.
// An empty result means the directory is clean.
func Validate(dir string) []Problem {
	var problems []Problem

	schemas, schemaProblems := loadSchemas(SchemaDir(dir))
	problems = append(problems, schemaProblems...)

	// Plugin manifests live in the kit directory, not the fleet config
	// directory (ADR-002).
	kitDir := KitDir(dir)
	problems = append(problems, schemas.validateTOML(dir, "config.schema.json", "config.toml")...)
	problems = append(problems, schemas.validatePlugins(kitDir, "origins", "origin.toml", "origin.schema.json")...)
	problems = append(problems, schemas.validatePlugins(kitDir, "components", "component.toml", "component.schema.json")...)
	problems = append(problems, schemas.validatePlugins(kitDir, "clients", "client.toml", "client.schema.json")...)
	// Stacks are fleet data, not kit plugins, so they live in the config
	// directory rather than the kit directory (ADR-002).
	problems = append(problems, schemas.validatePlugins(dir, "stacks", "stack.toml", "stack.schema.json")...)

	doc, err := Load(dir)
	if err != nil {
		return append(problems, Problem{"", err.Error()})
	}
	return append(problems, doc.crossRefs()...)
}

// schemaSet holds the compiled JSON Schemas of one config directory.
type schemaSet struct {
	schemas map[string]*jsonschema.Schema
}

// loadSchemas compiles schema/*.json. Cross-file $refs resolve because every
// schema is registered on the same compiler under its own $id.
func loadSchemas(schemaDir string) (*schemaSet, []Problem) {
	var problems []Problem

	entries, err := os.ReadDir(schemaDir)
	if err != nil {
		return &schemaSet{schemas: map[string]*jsonschema.Schema{}},
			[]Problem{{"schema", err.Error()}}
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft7)

	type loaded struct {
		name string
		url  string
	}
	var order []loaded

	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		doc, err := readJSONFile(filepath.Join(schemaDir, name))
		if err != nil {
			problems = append(problems, Problem{"schema/" + name, err.Error()})
			continue
		}
		url := schemaID(doc, name)
		if err := compiler.AddResource(url, doc); err != nil {
			problems = append(problems, Problem{"schema/" + name, err.Error()})
			continue
		}
		order = append(order, loaded{name: name, url: url})
	}

	set := &schemaSet{schemas: map[string]*jsonschema.Schema{}}
	for _, l := range order {
		sch, err := compiler.Compile(l.url)
		if err != nil {
			problems = append(problems, Problem{"schema/" + l.name, "not a usable schema: " + err.Error()})
			continue
		}
		set.schemas[l.name] = sch
	}
	return set, problems
}

// schemaID returns the schema's $id, falling back to the file name.
func schemaID(doc any, name string) string {
	obj, ok := doc.(map[string]any)
	if !ok {
		return name
	}
	if id, ok := obj["$id"].(string); ok && id != "" {
		return id
	}
	return name
}

func readJSONFile(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("JSON parse error: %w", err)
	}
	return doc, nil
}

// validateTOML validates one manifest against one schema.
func (s *schemaSet) validateTOML(dir, schemaName, rel string) []Problem {
	sch := s.schemas[schemaName]
	if sch == nil {
		return nil // the schema problem was already reported
	}
	inst, err := tomlAsJSON(filepath.Join(dir, rel))
	if err != nil {
		return []Problem{{rel, err.Error()}}
	}
	if err := sch.Validate(inst); err != nil {
		return schemaErrors(rel, err)
	}
	return nil
}

// validatePlugins validates every <kind>/<name>/<manifest> in dir.
func (s *schemaSet) validatePlugins(dir, kind, manifest, schemaName string) []Problem {
	entries, err := os.ReadDir(filepath.Join(dir, kind))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return []Problem{{kind, err.Error()}}
	}
	var problems []Problem
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		rel := filepath.Join(kind, e.Name(), manifest)
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			continue
		}
		problems = append(problems, s.validateTOML(dir, schemaName, rel)...)
	}
	return problems
}

// tomlAsJSON reads TOML and returns it in the JSON data model, so numbers are
// float64 and the schema validator sees what a JSON parser would see.
func tomlAsJSON(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("TOML parse error: %w", err)
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	return jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
}

// schemaErrors turns a validation error into one Problem per leaf cause.
func schemaErrors(rel string, err error) []Problem {
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return []Problem{{rel, err.Error()}}
	}
	var problems []Problem
	var walk func(*jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) == 0 {
			where := strings.Join(e.InstanceLocation, ".")
			if where == "" {
				where = "(root)"
			}
			problems = append(problems, Problem{rel, where + ": " + e.ErrorKind.LocalizedString(englishPrinter)})
			return
		}
		for _, c := range e.Causes {
			walk(c)
		}
	}
	walk(ve)
	return problems
}

// crossRefs checks that every reference between manifests resolves.
func (d *Doc) crossRefs() []Problem {
	var problems []Problem
	cfg := d.Config

	if cfg.Kit.Version > KitVersion {
		problems = append(problems, Problem{"config.toml",
			fmt.Sprintf("kit.version = %d is newer than this kit understands (%d)", cfg.Kit.Version, KitVersion)})
	}

	registered := map[string]bool{}
	for name := range cfg.Secrets {
		registered[name] = true
	}

	for name, inst := range cfg.Origins {
		if inst.Type == "" || strings.Contains(inst.Type, "/") {
			continue // source/name is resolved at install time
		}
		if _, ok := d.Origins[inst.Type]; !ok {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("origins.%s.type = %q has no origins/%s/origin.toml", name, inst.Type, inst.Type)})
		}
		switch inst.MachineLifecycle() {
		case LifecycleOwned, LifecycleAdopted:
		default:
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("origins.%s.lifecycle = %q must be %q or %q", name, inst.Lifecycle, LifecycleOwned, LifecycleAdopted)})
		}
	}

	// The record files are named after the machine, and the filesystem is
	// not case-sensitive on every platform (macOS APFS and HFS+ are by
	// default). Two machine names that differ only in case would share
	// one record file, so the second machine would read the first one's
	// record and skip its link. The names are compared in lower case.
	seenMachines := map[string]string{}
	for _, name := range sortedKeys(cfg.Machines) {
		m := cfg.Machines[name]
		at := "machines." + name

		// The create guard parses an origin's list output by its first
		// character: a leading [ or { is read as JSON. A machine name
		// starting with either would be invisible to the guard (or
		// impersonate another machine), so it is rejected here rather
		// than discovered as a paid duplicate.
		if strings.HasPrefix(name, "[") || strings.HasPrefix(name, "{") {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s: machine name %q starts with %q, which the create guard's list parser treats as JSON; rename it", at, name, name[:1])})
		}
		// A machine name becomes a file name under client-links/<client>/
		// (the link record, its hash and its marker), so a name with a
		// path separator would write outside the record directory. The
		// client unlink scripts already refuse such names; the config
		// refuses them up front.
		if !plainKeyName(name) {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s: machine name %q is not a plain file name; client link records are files named after machines", at, name)})
		}

		if lower := strings.ToLower(name); true {
			if other, dup := seenMachines[lower]; dup {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s: machine name %q differs from %q only in case; client link records are files named after machines and would collide", at, name, other)})
			} else {
				seenMachines[lower] = name
			}
		}

		switch {
		case m.Origin == nil && m.Address == "":
			problems = append(problems, Problem{"config.toml", at + " has neither origin nor address"})
		case m.Origin != nil && m.Address != "":
			problems = append(problems, Problem{"config.toml", at + " sets both origin and address; pick one"})
		case m.Origin != nil:
			if _, ok := cfg.Origins[*m.Origin]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.origin = %q is not an origin instance", at, *m.Origin)})
			}
		}

		if len(m.OriginSettings) > 0 && m.Origin == nil {
			problems = append(problems, Problem{"config.toml",
				at + ".origin_settings needs origin; a machine reached by address has no adapter to receive them"})
		}

		for _, comp := range m.Components {
			if strings.Contains(comp, "/") {
				continue
			}
			if _, ok := d.Components[comp]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.components has %q but components/%s/component.toml does not exist", at, comp, comp)})
			}
		}

		for _, secret := range m.Secrets {
			if !registered[secret] {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.secrets lists %q which is not in [secrets]", at, secret)})
			}
		}

		// A machine's default_agent must name an agent the machine
		// actually installs. Otherwise the preference silently points at
		// nothing.
		//
		// The name may be the component's key ("pi", "user/pi") or the
		// agent's CLI name ("pi"). A namespaced user plugin keeps the
		// agent's identity - its CLI name - so default_agent = "pi" still
		// names it.
		if m.DefaultAgent != "" {
			// The name may be the component's key ("pi", "user/pi") or the
			// agent's CLI name ("pi"). A namespaced user plugin keeps the
			// agent's identity - its CLI name - so default_agent = "pi"
			// still names it.
			//
			// The CLI name is checked first: it is the agent's identity,
			// and a component key that happens to collide with it (the
			// built-in "pi" when the machine installs "user/pi") must not
			// shadow the check.
			if d.hasAgentByCLIName(m, m.DefaultAgent) {
				continue
			}
			c, ok := d.Components[m.DefaultAgent]
			switch {
			case !ok:
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.default_agent = %q does not name an agent on this machine", at, m.DefaultAgent)})
			case c.Kind != KindAgent:
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.default_agent = %q is a %q component, not an agent", at, m.DefaultAgent, c.Kind)})
			case !contains(m.Components, m.DefaultAgent):
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.default_agent = %q but that agent is not in %s.components", at, m.DefaultAgent, at)})
			}
		}

		for _, envName := range sortedKeys(m.SecretEnv) {
			secretName := m.SecretEnv[envName]
			if !validEnvName(envName) {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.secret_env key %q is not a valid environment variable name", at, envName)})
			}
			if !registered[secretName] {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.secret_env.%s references %q which is not in [secrets]", at, envName, secretName)})
			}
		}

		for _, client := range m.Clients {
			if strings.Contains(client, "/") {
				continue
			}
			if _, ok := d.Clients[client]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.clients has %q but clients/%s/client.toml does not exist", at, client, client)})
			}
		}

		for _, compName := range sortedKeys(m.Overrides) {
			keys := m.Overrides[compName]
			// A name is either a component or a client; both allow overrides.
			if comp, ok := d.Components[compName]; ok {
				// A name can be both a component and a client (t3 is);
				// the override table feeds both, so a key is valid when
				// either side declares it in per_machine.
				client, hasClient := d.Clients[compName]
				for _, key := range sortedKeys(keys) {
					if contains(comp.PerMachine, key) {
						continue
					}
					if hasClient && contains(client.PerMachine, key) {
						continue
					}
					problems = append(problems, Problem{"config.toml",
						fmt.Sprintf("%s.overrides.%s.%s is not in that component's per_machine list", at, compName, key)})
				}
				continue
			}
			if client, ok := d.Clients[compName]; ok {
				for _, key := range sortedKeys(keys) {
					if !contains(client.PerMachine, key) {
						problems = append(problems, Problem{"config.toml",
							fmt.Sprintf("%s.overrides.%s.%s is not in that client's per_machine list", at, compName, key)})
					}
				}
				continue
			}
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s.overrides.%s does not name a known component or client", at, compName)})
		}
	}

	for _, compName := range sortedKeys(d.Components) {
		c := d.Components[compName]
		at := "components/" + compName + "/component.toml"

		if !pluginNameOK(c.Name, compName) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("name = %q does not match its directory %q", c.Name, compName)})
		}
		if c.MinKitVersion > KitVersion {
			problems = append(problems, Problem{at,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", c.MinKitVersion, KitVersion)})
		}

		// Ordering and presence edges must name real components.
		for _, edge := range []struct {
			field string
			names []string
		}{
			{"after", c.After},
			{"after_optional", c.AfterOptional},
			{"requires", c.Requires},
		} {
			for _, ref := range edge.names {
				if _, ok := d.Components[ref]; !ok {
					problems = append(problems, Problem{at,
						fmt.Sprintf("%s names %q, which is not a component", edge.field, ref)})
				}
			}
		}

		for _, secret := range sortedKeys(c.SecretBindings) {
			if !registered[secret] {
				problems = append(problems, Problem{at,
					fmt.Sprintf("secret_bindings.%s is not in the fleet [secrets] registry", secret)})
			}
		}

		// An agent's contract must be internally consistent: a capability
		// that needs a template has to have one, or the component that
		// asks for it has nothing to run.
		problems = append(problems, ValidateAgentContract(at, c)...)

		switch c.Kind {
		case KindInstall, KindAgent, KindPackage:
			if c.Runtime == "bare" && c.Install == "" {
				problems = append(problems, Problem{at, `runtime = "bare" needs an install script`})
			}
		case KindSync:
			if c.Update != "" {
				problems = append(problems, Problem{at,
					`kind = "sync" cannot declare update; re-running install.sh IS the update`})
			}
			if c.Targets != "" && c.Targets != TargetAllAgents {
				t, ok := d.Components[c.Targets]
				switch {
				case !ok:
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q, which is not a component", c.Targets)})
				case t.Kind != KindAgent:
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q is a %q component, not an agent", c.Targets, t.Kind)})
				}
			}
		case KindConfigure:
			if c.Update != "" {
				problems = append(problems, Problem{at,
					`kind = "configure" cannot declare update; re-running install.sh IS the update`})
			}
			// A configure component learns agent names from its [config].agents
			// list. Every entry must be an agent component, otherwise a typo
			// silently routes nothing. The wildcard "*" is allowed: it expands
			// to the agents installed on each machine at apply time.
			for _, ref := range stringList(c.Config["agents"]) {
				if ref == TargetAllAgents {
					continue
				}
				agent, ok := d.Components[ref]
				switch {
				case !ok:
					problems = append(problems, Problem{at,
						fmt.Sprintf("config.agents names %q, which is not a component", ref)})
				case agent.Kind != KindAgent:
					problems = append(problems, Problem{at,
						fmt.Sprintf("config.agents names %q, which is a %q component, not an agent", ref, agent.Kind)})
				}
			}
		}
		if c.Kind == KindPackage {
			// A package component is installed BY an agent, so it must name
			// that agent and the source the agent installs. Without both, the
			// kit cannot say what to install or who installs it.
			// targets may be the wildcard: the package is installed once per
			// agent on the machine.
			if c.Targets == "" {
				problems = append(problems, Problem{at,
					"kind = \"package\" needs targets = <agent component>"})
			} else if c.Targets != TargetAllAgents {
				if t, ok := d.Components[c.Targets]; !ok {
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q, which is not a component", c.Targets)})
				} else if t.Kind != KindAgent {
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q is a %q component, not an agent", c.Targets, t.Kind)})
				}
			}
			if c.Source == "" {
				problems = append(problems, Problem{at,
					"kind = \"package\" needs a source = <package spec the agent installs>"})
			}
		}
	}

	// The record directory is named after the resolved plugin segment,
	// so two clients whose keys resolve to the same segment share one
	// record directory and one hash sidecar: the second client's skip
	// could read the first client's record. Reject the collision - but
	// only among clients a machine actually references, because a record
	// is only written for a referenced client. A loaded but unreferenced
	// copy (an ejected copy of a built-in) writes no record and cannot
	// collide on disk.
	referenced := map[string]bool{}
	for _, m := range cfg.Machines {
		for _, client := range m.Clients {
			referenced[client] = true
		}
	}
	seenSegments := map[string]string{}
	for _, clientName := range sortedKeys(d.Clients) {
		c := d.Clients[clientName]
		at := "clients/" + clientName + "/client.toml"
		// The record directory is named after the resolved plugin
		// segment, not the raw key: a namespaced key like user/t3
		// records under client-links/t3. Validate that segment, the
		// same way the apply helpers do.
		segment := filepath.Base(d.PluginDir("clients", clientName))
		if segment == "." || segment == string(filepath.Separator) || segment == "" {
			segment = clientName
		}
		if !plainKeyName(segment) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("client name %q resolves to record segment %q, which is not a plain file name", clientName, segment)})
		} else if !referenced[clientName] {
			// Loaded but not named by any machine (an ejected copy of a
			// built-in): no link record is ever written for it, so it
			// cannot collide on disk.
		} else if other, dup := seenSegments[strings.ToLower(segment)]; dup {
			problems = append(problems, Problem{at,
				fmt.Sprintf("client %q resolves to record segment %q, already used by %q; link records would collide", clientName, segment, other)})
		} else {
			// The record directory is not case-sensitive on every
			// platform (macOS APFS and HFS+ are by default), so the
			// segments are compared in lower case: t3 and T3 would
			// share one client-links directory.
			seenSegments[strings.ToLower(segment)] = clientName
		}
		if !pluginNameOK(c.Name, clientName) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("name = %q does not match its directory %q", c.Name, clientName)})
		}
		if c.MinKitVersion > KitVersion {
			problems = append(problems, Problem{at,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", c.MinKitVersion, KitVersion)})
		}
		for _, ref := range c.Requires {
			if _, ok := d.Components[ref]; !ok {
				problems = append(problems, Problem{at,
					fmt.Sprintf("requires names %q, which is not a component", ref)})
			}
		}
		for script, rel := range map[string]string{
			"link":          c.Scripts.Link,
			"unlink":        c.Scripts.Unlink,
			"remote_link":   c.Scripts.RemoteLink,
			"remote_unlink": c.Scripts.RemoteUnlink,
		} {
			if rel == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(d.PluginDir("clients", clientName), rel)); err != nil {
				problems = append(problems, Problem{at,
					fmt.Sprintf("scripts.%s = %q does not exist", script, rel)})
			}
		}
	}

	for _, originName := range sortedKeys(d.Origins) {
		o := d.Origins[originName]
		at := "origins/" + originName + "/origin.toml"
		if o.MinKitVersion > KitVersion {
			problems = append(problems, Problem{at,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", o.MinKitVersion, KitVersion)})
		}
		if !pluginNameOK(o.Name, originName) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("name = %q does not match its directory %q", o.Name, originName)})
		}
	}

	problems = append(problems, d.stackRefs()...)

	return problems
}

// stackRefs checks the enabled stacks themselves. The machines a stack
// creates are already checked by the machine loop above, because expansion
// put them there; this checks what only the stack manifest can get wrong.
func (d *Doc) stackRefs() []Problem {
	var problems []Problem

	for _, name := range d.Config.Stacks.Enabled {
		at := "stacks." + name
		if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("stacks.enabled lists %q, which is not a usable stack directory name", name)})
			continue
		}

		st, ok := d.Stacks[name]
		if !ok {
			// Load already failed on a missing or unreadable stack, so this
			// is only reachable if expansion never ran.
			continue
		}

		manifest := "stacks/" + name + "/stack.toml"
		if st.Name != "" && st.Name != name {
			problems = append(problems, Problem{manifest,
				fmt.Sprintf("name = %q does not match its directory %q", st.Name, name)})
		}
		if st.MinKitVersion > KitVersion {
			problems = append(problems, Problem{manifest,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", st.MinKitVersion, KitVersion)})
		}
		if len(st.Members) == 0 {
			problems = append(problems, Problem{manifest, "members is empty; a stack must name its machines"})
		}

		memberSet := map[string]bool{}
		for _, member := range st.Members {
			if member == "" {
				problems = append(problems, Problem{manifest, "members lists an empty name"})
				continue
			}
			if memberSet[member] {
				problems = append(problems, Problem{manifest,
					fmt.Sprintf("members lists %q twice", member)})
			}
			memberSet[member] = true
		}

		// A per-member override must name a member, or it silently applies
		// to nothing.
		for _, key := range sortedKeys(st.Machines) {
			if !memberSet[key] {
				problems = append(problems, Problem{manifest,
					fmt.Sprintf("machines.%s is not in members", key)})
			}
		}

		// Components and clients the stack names must exist. On a created
		// machine the machine loop already reports these, but a stack that
		// only contributes to config.toml machines can still name a bad one,
		// and the stack is the better place to say so.
		checkComponents := func(where string, list []string) {
			for _, ref := range list {
				if _, ok := d.Components[ref]; !ok {
					problems = append(problems, Problem{manifest,
						fmt.Sprintf("%s names %q, which is not a component", where, ref)})
				}
			}
		}
		checkClients := func(where string, list []string) {
			for _, ref := range list {
				if _, ok := d.Clients[ref]; !ok {
					problems = append(problems, Problem{manifest,
						fmt.Sprintf("%s names %q, which is not a client", where, ref)})
				}
			}
		}

		checkComponents(at, st.Components)
		checkClients(at, st.Clients)
		for _, member := range sortedKeys(st.Machines) {
			over := st.Machines[member]
			where := fmt.Sprintf("machines.%s", member)
			checkComponents(where, over.Components)
			checkClients(where, over.Clients)
		}
	}

	return problems
}

// stringList returns v as a []string when it is a TOML array of strings.
func stringList(v any) []string {
	items, ok := v.([]any)
	if !ok {
		if ss, ok := v.([]string); ok {
			return ss
		}
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// pluginNameOK accepts the built-in rule (manifest name == directory) and
// the sourced-plugin form source/name, where the manifest keeps the short
// plugin name and the key carries the source prefix.
func pluginNameOK(manifestName, key string) bool {
	return manifestName == key || strings.HasSuffix(key, "/"+manifestName)
}

// plainKeyName reports whether a config key can be used as a file name
// under the state dir: a plain name with no path separators and no "."
// or ".." component. Client link records are files named after the
// machine and the client, so a key with a separator would escape
// client-links/<client>/.
func plainKeyName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	return !strings.ContainsAny(name, `/\`)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// validEnvName reports whether s is a POSIX-style environment variable name.
func validEnvName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		ok := r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
			(i > 0 && r >= '0' && r <= '9')
		if !ok {
			return false
		}
	}
	return true
}
