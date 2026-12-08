package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	problems = append(problems, d.machineRefs()...)
	problems = append(problems, d.componentRefs()...)
	problems = append(problems, d.clientRefs()...)
	problems = append(problems, d.originRefs()...)
	problems = append(problems, d.stackRefs()...)
	problems = append(problems, d.profileRefs()...)

	return problems
}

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
