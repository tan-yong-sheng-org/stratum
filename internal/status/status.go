// Package status implements stratum's read-only reporting verbs: graph,
// status, doctor and inventory. It never runs installers, never prints
// secret values, and never mutates a machine.
package status

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// Graph returns the ordered component graph for the selected machines.
func Graph(d *config.Doc, host string) (*Report, error) {
	r := &Report{Verb: "graph"}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		m := d.Config.Machines[name]
		row := GraphRow{Machine: name, Origin: originKey(d, m)}
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			return nil, fmt.Errorf("machine %s: %w", name, err)
		}
		for i, compName := range ordered {
			c := d.Components[compName]
			if c == nil {
				row.Steps = append(row.Steps, GraphStep{Index: i + 1, Name: compName, Detail: "missing manifest"})
				continue
			}
			edges := []string{}
			for _, dep := range c.After {
				edges = append(edges, "after="+dep)
			}
			for _, dep := range c.AfterOptional {
				edges = append(edges, "after_optional="+dep)
			}
			for _, dep := range c.Requires {
				edges = append(edges, "requires="+dep)
			}
			for _, dep := range c.Invalidates {
				edges = append(edges, "invalidates="+dep)
			}
			targets := ""
			if c.Targets != "" {
				targets = c.Targets
				if c.Targets == config.TargetAllAgents {
					if agents := d.AgentsOnMachine(m); len(agents) > 0 {
						targets = strings.Join(agents, ",")
					} else {
						targets = "no agents on this machine"
					}
				}
				edges = append(edges, "targets="+targets)
			}
			detail := c.Kind
			if c.Runtime != "" {
				detail += "/" + c.Runtime
			}
			if c.Daemon {
				detail += "/daemon"
			}
			step := GraphStep{
				Index:       i + 1,
				Name:        compName,
				Detail:      detail,
				Edges:       edges,
				Kind:        c.Kind,
				App:         c.Kind == config.KindAgent,
				Depends:     c.Dependencies(),
				Optional:    c.OptionalDependencies(),
				Invalidates: c.InvalidatedComponents(),
				Targets:     targets,
			}
			if step.App {
				// An app owns the packages it installs, so they are listed
				// under the app rather than as loose entries of their own.
				step.Packages = d.PackagesOfAgent(m, compName)
			}
			if owners := d.PackageOwners(m, c); len(owners) > 0 {
				step.Owner = strings.Join(owners, ",")
			}
			row.Steps = append(row.Steps, step)
		}
		for _, clientName := range m.Clients {
			row.Steps = append(row.Steps, GraphStep{Index: len(row.Steps) + 1, Name: clientName, Detail: "client", Kind: "client"})
		}
		r.Graph = append(r.Graph, row)
	}
	r.Summary = fmt.Sprintf("%d machine(s), %d node(s).", len(r.Graph), countGraphNodes(r.Graph))
	r.Next = "stratum plan"
	return r, nil
}

func countGraphNodes(rows []GraphRow) int {
	n := 0
	for _, row := range rows {
		n += len(row.Steps)
	}
	return n
}

// Status returns a config-level health report for the selected machines.
func Status(d *config.Doc, host string) (*Report, error) {
	return statusReport(d, host, false)
}

func statusReport(d *config.Doc, host string, includeLiveLinks bool) (*Report, error) {
	r := &Report{Verb: "status"}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	rows := make([]MachineRow, 0, len(machines))
	for _, name := range machines {
		row, err := statusRow(d, name)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}

	// Drift: what the config says against what the lockfile says was
	// applied. This is a config-side comparison only - it does not touch
	// the machine, so it is safe in a plain `status`.
	drift, err := CheckDrift(d, host)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		for _, f := range drift.Findings {
			if f.Machine == rows[i].Name {
				if f.Kind == DriftUnrecorded {
					rows[i].Unapplied = append(rows[i].Unapplied, driftLine(f))
				} else {
					rows[i].Drift = append(rows[i].Drift, driftLine(f))
				}
			}
		}
	}
	links, problems, _ := inspectClientLinks(d, machines, includeLiveLinks)
	for i := range rows {
		rows[i].ClientLinks = links[rows[i].Name]
		rows[i].settleLinks(includeLiveLinks)
		rows[i].settle()
	}
	r.Problems = append(r.Problems, problems...)
	r.Machines = rows
	attachOriginUsage(r, d)
	r.Summary, r.Next = statusSummary(rows)
	return r, nil
}

// statusRow collects the config-side facts about one machine.
func statusRow(d *config.Doc, name string) (MachineRow, error) {
	m := d.Config.Machines[name]
	row := MachineRow{Name: name, Origin: originKey(d, m), Runtime: runtimeOf(d, m), Observed: ObservedNotProbed}

	ordered, err := plan.OrderComponents(d, m.Components)
	if err != nil {
		row.Components = len(m.Components)
		row.Notes = append(row.Notes, "component order: "+err.Error())
		row.State = StateBlocked
		return row, nil
	}
	row.Components = len(ordered)

	// The origin's capabilities, so a fleet that mixes
	// snapshot-capable and plain origins is visible in one report.
	if plugin := d.MachineOriginPlugin(m); plugin != nil {
		row.OriginCapabilities = append(row.OriginCapabilities, plugin.Capabilities...)
		row.OriginVersion = plugin.Version
	}

	row.Clients = append(row.Clients, m.Clients...)
	for _, c := range d.AgentCapabilities(m) {
		row.Capabilities = append(row.Capabilities, c.Capability+":"+strings.Join(c.Providers, ","))
	}
	for _, c := range d.ComponentCapabilities(m) {
		row.ComponentCapabilities = append(row.ComponentCapabilities, c.Capability+":"+strings.Join(c.Providers, ","))
	}
	row.Env = sortedKeys(m.Env)
	for _, k := range sortedKeys(m.SecretEnv) {
		row.SecretEnv = append(row.SecretEnv, k+"->"+m.SecretEnv[k])
	}

	secrets := requiredSecrets(d, m, ordered)
	states := secretStates(d, secrets)
	for _, s := range secrets {
		if states[s] != "set" {
			row.Missing = append(row.Missing, s)
		}
	}
	return row, nil
}

// statusSummary is the one-line verdict and the one command to run next.
func statusSummary(rows []MachineRow) (summary, next string) {
	counts := countStates(rows)
	unapplied := 0
	for _, m := range rows {
		if len(m.Unapplied) > 0 {
			unapplied++
		}
	}
	parts := []string{fmt.Sprintf("%d machine(s)", len(rows))}
	for _, state := range []State{StateFailed, StateOK, StateDrift, StateBlocked, StateMissing} {
		if counts[state] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[state], state))
		}
	}
	if unapplied > 0 {
		parts = append(parts, fmt.Sprintf("%d unapplied", unapplied))
	}
	summary = strings.Join(parts, ", ") + "."

	switch {
	case counts[StateFailed] > 0:
		next = "fix connectivity, then rerun"
	case counts[StateMissing] > 0:
		next = "stratum apply (the config declares machines the provider does not have)"
	case counts[StateBlocked] > 0:
		next = "stratum doctor (fix what blocks the deploy)"
	case unapplied > 0:
		next = "stratum plan (review the drift, then apply)"
	default:
		next = ""
	}
	return summary, next
}

func selectedMachines(d *config.Doc, host string) ([]string, error) {
	if host != "" {
		if _, ok := d.Config.Machines[host]; !ok {
			return nil, fmt.Errorf("no machine named %q", host)
		}
		return []string{host}, nil
	}
	return sortedKeys(d.Config.Machines), nil
}

// originKey is how a machine's origin reads in the table: type/instance,
// so two instabox accounts are distinguishable at a glance.
func originKey(d *config.Doc, m config.Machine) string {
	if m.Origin == nil {
		if m.Address != "" {
			return m.Address
		}
		return "none"
	}
	inst := d.Config.Origins[*m.Origin]
	key := inst.Type + "/" + *m.Origin
	if inst.IsAdopted() {
		key += " (adopted)"
	}
	return key
}

func runtimeOf(d *config.Doc, m config.Machine) string {
	if m.Runtime != "" {
		return m.Runtime
	}
	if d.Config.Kit.DefaultRuntime != "" {
		return d.Config.Kit.DefaultRuntime
	}
	return "bare"
}

func driftLine(f Drift) string {
	if f.Component == "(all)" {
		if f.Kind == DriftUnrecorded {
			return "never applied (no lockfile)"
		}
		return f.Detail
	}
	return f.Component + ": " + f.Detail
}

func requiredSecrets(d *config.Doc, m config.Machine, ordered []string) []string {
	set := map[string]bool{}
	for _, name := range m.Secrets {
		set[name] = true
	}
	for _, secretName := range m.SecretEnv {
		set[secretName] = true
	}
	for _, compName := range ordered {
		c := d.Components[compName]
		if c == nil {
			continue
		}
		for secretName := range c.SecretBindings {
			set[secretName] = true
		}
	}
	return sortedKeysBool(set)
}

// secretStates reports whether each registry secret resolves, without
// returning or printing the value.
func secretStates(d *config.Doc, names []string) map[string]string {
	out := map[string]string{}
	if len(names) == 0 {
		return out
	}
	auth, _ := loadAuth(d.Dir)
	for _, name := range names {
		reg, ok := d.Config.Secrets[name]
		if !ok {
			out[name] = "unregistered"
			continue
		}
		src := reg.Source
		if src == "" {
			src = "auth.json://secrets." + name
		}
		switch {
		case strings.HasPrefix(src, "auth.json://"):
			rest := strings.TrimPrefix(src, "auth.json://")
			parts := strings.SplitN(rest, ".", 2)
			if len(parts) != 2 || parts[0] != "secrets" {
				out[name] = "unsupported"
				continue
			}
			if auth != nil && strings.TrimSpace(auth.Secrets[parts[1]]) != "" {
				out[name] = "set"
			} else {
				out[name] = "missing"
			}
		case strings.HasPrefix(src, "env://"):
			if strings.TrimSpace(os.Getenv(strings.TrimPrefix(src, "env://"))) != "" {
				out[name] = "set"
			} else {
				out[name] = "missing"
			}
		case strings.HasPrefix(src, "file://"):
			path := strings.TrimPrefix(src, "file://")
			if st, err := os.Stat(path); err == nil && !st.IsDir() {
				out[name] = "set"
			} else {
				out[name] = "missing"
			}
		default:
			out[name] = "external"
		}
	}
	return out
}

type authFile struct {
	Secrets map[string]string         `json:"secrets"`
	Origins map[string]map[string]any `json:"origins"`
}

func loadAuth(dir string) (*authFile, error) {
	b, err := os.ReadFile(filepath.Join(dir, "auth.json"))
	if err != nil {
		return nil, err
	}
	var a authFile
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysBool(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
