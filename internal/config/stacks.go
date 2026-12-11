package config

// Stacks: named presets that contribute machines, and the components, clients
// and settings they carry. See docs/design/proposals/stacks.md.
//
// A stack is data, not behaviour. It expands into ordinary machine
// declarations at load time, so every verb downstream (plan, apply, status,
// doctor) sees the same machines whether they were typed into config.toml by
// hand or given by a stack. The only switch is [stacks] enabled in
// config.toml: a stack that is present in stacks/ but not enabled contributes
// nothing.

import (
	"fmt"
	"path/filepath"
	"sort"
)

// Stack is stacks/<name>/stack.toml.
type Stack struct {
	Name          string `toml:"name"`
	Description   string `toml:"description"`
	Version       string `toml:"version"`
	MinKitVersion int    `toml:"min_kit_version"`

	// Defaults every member inherits. A member overrides any of these in
	// [machines.<name>].
	Origin         string            `toml:"origin"`
	Components     []string          `toml:"components"`
	Clients        []string          `toml:"clients"`
	DefaultAgent   string            `toml:"default_agent"`
	Secrets        []string          `toml:"secrets"`
	Env            map[string]string `toml:"env"`
	SecretEnv      map[string]string `toml:"secret_env"`
	OriginSettings map[string]any    `toml:"origin_settings"`

	// Members are the machine names this stack contributes, listed
	// explicitly. A count would renumber when a machine is deleted and
	// silently create a different fleet.
	Members []string `toml:"members"`

	// Machines holds per-member overrides, keyed by member name. A member
	// inherits every field above; a field it sets replaces the inherited
	// value, except maps, which merge key by key with the member winning.
	Machines map[string]Machine `toml:"machines"`
}

// Provenance kinds. They match plan.Kind's string values so a step can carry
// its owners without a translation table.
const (
	ProvMachine   = "machine"
	ProvComponent = "component"
	ProvClient    = "client"
)

// Ref names one contributed thing: a machine, or a component/client on one.
type Ref struct {
	Kind    string
	Machine string
	Target  string
}

// Provenance records where each resolved machine, component and client came
// from, so a planned step can say which stacks put it there and a later
// disable can know what it owns. It is nil when no stack is enabled.
type Provenance struct {
	// Contributors maps a ref to the stacks that contribute it.
	Contributors map[Ref][]string
	// Declared marks the refs config.toml declared directly, before any stack
	// was applied.
	Declared map[Ref]bool
}

// Owners returns the sorted, de-duplicated contributors of ref. config.toml
// is a contributor of every ref it declared, whether or not a stack also
// claims it. A nil Provenance means no stack is enabled, so nothing was
// declared by a stack and the caller reports config.toml alone.
func (p *Provenance) Owners(ref Ref) []string {
	seen := map[string]bool{}
	var out []string
	if p != nil && p.Declared[ref] {
		seen["config.toml"] = true
		out = append(out, "config.toml")
	}
	if p != nil {
		for _, s := range p.Contributors[ref] {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	sort.Strings(out)
	return out
}

func (p *Provenance) add(ref Ref, stack string) {
	for _, s := range p.Contributors[ref] {
		if s == stack {
			return
		}
	}
	p.Contributors[ref] = append(p.Contributors[ref], stack)
}

// stackDir is where stack manifests live inside a configuration directory.
func stackDir(dir string) string { return filepath.Join(dir, "stacks") }

// loadStack reads stacks/<name>/stack.toml.
func (d *Doc) loadStack(name string) (*Stack, error) {
	path := filepath.Join(stackDir(d.Dir), name, "stack.toml")
	st, err := decodeFile[Stack](path)
	if err != nil {
		return nil, fmt.Errorf("stack %q: %w", name, err)
	}
	return st, nil
}

// expandStacks folds every enabled stack into the fleet's machines and
// records where each machine and component came from. It runs at load time,
// after plugins are known, so a stack can name any component or client the
// kit provides.
func (d *Doc) expandStacks() error {
	enabled := d.Config.Stacks.Enabled
	if len(enabled) == 0 {
		return nil
	}

	d.Stacks = map[string]*Stack{}
	d.Provenance = newProvenance(d)
	created := map[string]string{} // machine -> stack that created it

	for _, name := range enabled {
		st, err := d.loadStack(name)
		if err != nil {
			return err
		}
		d.Stacks[name] = st
		if err := d.applyStack(name, st, created); err != nil {
			return err
		}
	}
	return nil
}

// newProvenance snapshots what config.toml declared before stacks add to it,
// so an owner set can say "config.toml" for hand-declared entries.
func newProvenance(d *Doc) *Provenance {
	p := &Provenance{
		Contributors: map[Ref][]string{},
		Declared:     map[Ref]bool{},
	}
	for name, m := range d.Config.Machines {
		p.Declared[Ref{Kind: ProvMachine, Machine: name}] = true
		for _, c := range m.Components {
			p.Declared[Ref{Kind: ProvComponent, Machine: name, Target: c}] = true
		}
		for _, c := range m.Clients {
			p.Declared[Ref{Kind: ProvClient, Machine: name, Target: c}] = true
		}
	}
	return p
}

// applyStack folds one stack into the fleet.
//
// A member that config.toml already declares is a contribution: the stack adds
// components and clients and leaves the machine's own settings alone. A member
// nobody has declared is created from the stack's defaults plus its override.
// A machine an earlier stack created is contributed to as well, and a second
// origin for it is an error rather than a silent choice.
func (d *Doc) applyStack(name string, st *Stack, created map[string]string) error {
	for _, member := range st.Members {
		resolved := stackMachine(st, st.Machines[member])

		m, exists := d.Config.Machines[member]
		declared := d.Provenance.Declared[Ref{Kind: ProvMachine, Machine: member}]

		switch {
		case declared:
			m.Components = union(m.Components, resolved.Components)
			m.Clients = union(m.Clients, resolved.Clients)
			d.Config.Machines[member] = m

		case exists:
			if c := originName(m); c != "" {
				if r := originName(resolved); r != "" && r != c {
					return fmt.Errorf("stack %q member %q: origin %q conflicts with %q, which stack %q already set",
						name, member, r, c, created[member])
				}
			}
			m.Components = union(m.Components, resolved.Components)
			m.Clients = union(m.Clients, resolved.Clients)
			// A stack that contributes to a machine also carries its
			// profile reference. Without this the reference is dropped
			// whole, and the machine loses the profile's components
			// before the profile is ever expanded.
			if resolved.Profile != "" {
				m.Profile = resolved.Profile
			}
			d.Config.Machines[member] = m

		default:
			// A member that names a profile inherits the profile's origin. A
			// stack that sets a different one is a conflict, not a silent
			// choice: the machine would land on the wrong provider.
			//
			// Only a machine this stack CREATES is checked. A stack that
			// contributes to a machine somebody else declared or an
			// earlier stack created does not set that machine's origin at
			// all - the machine keeps the origin it has - so a stack
			// origin that differs from the profile's is not a conflict
			// there and must not fail the load.
			if err := d.checkProfileOrigin(name, member, st, st.Machines[member]); err != nil {
				return err
			}
			d.Config.Machines[member] = resolved
			created[member] = name
		}

		for _, c := range resolved.Components {
			d.Provenance.add(Ref{Kind: ProvComponent, Machine: member, Target: c}, name)
		}
		for _, c := range resolved.Clients {
			d.Provenance.add(Ref{Kind: ProvClient, Machine: member, Target: c}, name)
		}
		if !declared && !exists {
			// Only the stack that creates a machine owns the machine itself.
			// A stack that contributes to a machine config.toml (or an earlier
			// stack) already owns does not own its origin or address, so it
			// must not appear on the origin step.
			d.Provenance.add(Ref{Kind: ProvMachine, Machine: member}, name)
		}
	}
	return nil
}

// checkProfileOrigin reports a conflict between a stack's origin and the
// origin the member's profile names, for a machine the stack creates.
//
// The profile's origin fills in only when the machine names none of its own,
// so a stack origin that differs from the profile's would silently win and
// the machine would land on the wrong provider.
//
// The check is about the origin the created machine ends up with. The stack
// sets it, so the stack's origin lands and the profile's is dropped: the two
// disagreeing is the conflict. A member that names an origin of its own
// keeps it - the profile only fills in a value the machine left empty - so
// there is no conflict there either. And a stack that sets no origin of its
// own leaves the profile's origin to land, so there is nothing to disagree
// with.
func (d *Doc) checkProfileOrigin(stack, member string, st *Stack, over Machine) error {
	if over.Profile == "" {
		return nil
	}
	p, ok := d.Config.Profiles[over.Profile]
	if !ok {
		// The validator reports the unknown profile.
		return nil
	}
	if p.Origin == "" {
		return nil
	}
	// A machine that names an origin of its own keeps it. The profile only
	// fills in a value the machine left empty, so the profile's origin and
	// the machine's own are not in conflict.
	if over.Origin != nil && *over.Origin != "" {
		return nil
	}
	// The stack sets no origin, so the profile's origin is the one that
	// lands on the machine. Nothing competes with it.
	if st.Origin == "" {
		return nil
	}
	if st.Origin == p.Origin {
		return nil
	}
	return fmt.Errorf("stack %q member %q: origin %q conflicts with %q, which profile %q sets",
		stack, member, st.Origin, p.Origin, over.Profile)
}

// stackMachine resolves one member: the stack's defaults with the member's own
// overrides laid over them. A member with no [machines.<name>] entry gets the
// defaults unchanged.
func stackMachine(st *Stack, over Machine) Machine {
	m := Machine{
		Components:     append([]string(nil), st.Components...),
		Clients:        append([]string(nil), st.Clients...),
		DefaultAgent:   st.DefaultAgent,
		Secrets:        append([]string(nil), st.Secrets...),
		Env:            cloneStringMap(st.Env),
		SecretEnv:      cloneStringMap(st.SecretEnv),
		OriginSettings: cloneAnyMap(st.OriginSettings),
	}
	if st.Origin != "" {
		origin := st.Origin
		m.Origin = &origin
	}
	return mergeMachine(m, over)
}

// mergeMachine overlays a member's overrides on the stack defaults. A field
// the member sets replaces the inherited value; maps merge per key, member
// winning.
func mergeMachine(base, over Machine) Machine {
	out := base
	if over.Origin != nil {
		out.Origin = over.Origin
	}
	if over.Address != "" {
		out.Address = over.Address
	}
	if over.Runtime != "" {
		out.Runtime = over.Runtime
	}
	if over.Components != nil {
		out.Components = over.Components
	}
	if over.Clients != nil {
		out.Clients = over.Clients
	}
	if over.DefaultAgent != "" {
		out.DefaultAgent = over.DefaultAgent
	}
	if over.Profile != "" {
		out.Profile = over.Profile
	}
	if over.Secrets != nil {
		out.Secrets = over.Secrets
	}
	if over.ServiceUnits != nil {
		out.ServiceUnits = over.ServiceUnits
	}
	if over.SystemdEnv != nil {
		out.SystemdEnv = over.SystemdEnv
	}
	if over.EnvPolicy != nil {
		out.EnvPolicy = over.EnvPolicy
	}
	if over.Overrides != nil {
		out.Overrides = over.Overrides
	}
	out.Env = mergeStringMaps(out.Env, over.Env)
	out.SecretEnv = mergeStringMaps(out.SecretEnv, over.SecretEnv)
	out.OriginSettings = mergeAnyMaps(out.OriginSettings, over.OriginSettings)
	return out
}

// union joins ordered lists, dropping empty and repeated names. It is how
// stacks and profiles add components without duplicating what another list
// already contributed.
func union(lists ...[]string) []string {
	var out []string
	seen := map[string]bool{}
	for _, list := range lists {
		for _, name := range list {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

func originName(m Machine) string {
	if m.Origin == nil {
		return ""
	}
	return *m.Origin
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneAnyMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func mergeStringMaps(base, over map[string]string) map[string]string {
	if len(over) == 0 {
		return base
	}
	out := cloneStringMap(base)
	if out == nil {
		out = map[string]string{}
	}
	for k, v := range over {
		out[k] = v
	}
	return out
}

func mergeAnyMaps(base, over map[string]any) map[string]any {
	if len(over) == 0 {
		return base
	}
	out := cloneAnyMap(base)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range over {
		out[k] = v
	}
	return out
}
