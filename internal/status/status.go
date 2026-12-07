// Package status implements stratum's read-only reporting verbs: graph,
// status and doctor. It never runs installers, never prints secret values,
// and never mutates a machine.
package status

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// Report is the result of a read-only verb.
type Report struct {
	Lines    []string
	Problems []string
}

// Graph returns the ordered component graph for the selected machines.
func Graph(d *config.Doc, host string) (*Report, error) {
	r := &Report{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		m := d.Config.Machines[name]
		r.Lines = append(r.Lines, "machine "+name)
		if m.Origin != nil {
			inst := d.Config.Origins[*m.Origin]
			plugin := d.Origins[inst.Type]
			cli := ""
			if plugin != nil {
				cli = plugin.CLI
			}
			r.Lines = append(r.Lines, fmt.Sprintf("  origin %s (%s, plugin %s%s)", *m.Origin, inst.Type, inst.Type, cliSuffix(cli)))
		} else if m.Address != "" {
			r.Lines = append(r.Lines, "  origin address "+m.Address)
		} else {
			r.Lines = append(r.Lines, "  origin none")
		}

		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			return nil, fmt.Errorf("machine %s: %w", name, err)
		}
		for i, compName := range ordered {
			c := d.Components[compName]
			if c == nil {
				r.Lines = append(r.Lines, fmt.Sprintf("  component %02d %-18s <missing manifest>", i+1, compName))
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
			if c.Targets != "" {
				targets := c.Targets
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
			r.Lines = append(r.Lines, fmt.Sprintf("  component %02d %-18s %-24s %s", i+1, compName, detail, strings.Join(edges, " ")))
		}
		for _, clientName := range m.Clients {
			r.Lines = append(r.Lines, "  client    "+clientName)
		}
	}
	return r, nil
}

// Status returns a config-level health report for the selected machines.
func Status(d *config.Doc, host string) (*Report, error) {
	r := &Report{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		m := d.Config.Machines[name]
		r.Lines = append(r.Lines, "machine "+name)
		r.Lines = append(r.Lines, "  origin   "+originSummary(d, m))
		r.Lines = append(r.Lines, "  runtime  "+runtimeOf(d, m))
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			r.Problems = append(r.Problems, name+": "+err.Error())
		} else {
			r.Lines = append(r.Lines, fmt.Sprintf("  components %d ordered: %s", len(ordered), strings.Join(ordered, ", ")))
		}
		if len(m.Clients) > 0 {
			r.Lines = append(r.Lines, "  clients  "+strings.Join(m.Clients, ", "))
		}
		// Capabilities: what the machine's agents can be asked to do, and
		// which agent provides each. ADR-009 keeps the set open, so this
		// reports whatever the manifests declare.
		if caps := d.AgentCapabilities(m); len(caps) > 0 {
			parts := make([]string, 0, len(caps))
			for _, c := range caps {
				parts = append(parts, c.Capability+":"+strings.Join(c.Providers, ","))
			}
			r.Lines = append(r.Lines, "  capabilities "+strings.Join(parts, " "))
		}
		if len(m.Env) > 0 {
			keys := sortedKeysAny(m.Env)
			r.Lines = append(r.Lines, "  env      "+strings.Join(keys, ", "))
		}
		if len(m.SecretEnv) > 0 {
			pairs := make([]string, 0, len(m.SecretEnv))
			for _, k := range sortedKeysAny(m.SecretEnv) {
				pairs = append(pairs, k+"->"+m.SecretEnv[k])
			}
			r.Lines = append(r.Lines, "  secret_env "+strings.Join(pairs, ", "))
		}

		secrets := requiredSecrets(d, m, ordered)
		states := secretStates(d, secrets)
		missing := []string{}
		for _, s := range secrets {
			state := states[s]
			if state == "missing" {
				missing = append(missing, s)
			}
		}
		if len(secrets) > 0 {
			r.Lines = append(r.Lines, "  secrets  "+strings.Join(secrets, ", ")+" (values not shown)")
		}
		if len(missing) > 0 {
			r.Problems = append(r.Problems, name+": missing required secret(s): "+strings.Join(missing, ", "))
		}
	}

	// Drift: what the config says against what the lockfile says was
	// applied. This is a config-side comparison only - it does not touch
	// the machine, so it is safe in a plain `status`.
	drift, err := CheckDrift(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		var mine []string
		for _, f := range drift.Findings {
			if f.Machine == name {
				mine = append(mine, fmt.Sprintf("  %-22s %-10s %s", f.Component, f.Kind, f.Detail))
			}
		}
		if len(mine) == 0 {
			r.Lines = append(r.Lines, "machine "+name+"  drift: none")
			continue
		}
		r.Lines = append(r.Lines, "machine "+name+"  drift:")
		r.Lines = append(r.Lines, mine...)
	}
	return r, nil
}

// Doctor checks config validity, plugin prerequisites and secret availability.
func Doctor(dir string, host string) (*Report, error) {
	r := &Report{}
	problems := config.Validate(dir)
	for _, p := range problems {
		r.Problems = append(r.Problems, p.String())
	}
	if len(problems) > 0 {
		r.Lines = append(r.Lines, fmt.Sprintf("config validation: %d problem(s)", len(problems)))
		return r, nil
	}
	r.Lines = append(r.Lines, "config validation: ok")

	d, err := config.Load(dir)
	if err != nil {
		return nil, err
	}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}

	usedOrigins := map[string]bool{}
	usedRuntimes := map[string]bool{}
	usedClients := map[string]bool{}
	for _, name := range machines {
		m := d.Config.Machines[name]
		if m.Origin != nil {
			usedOrigins[d.Config.Origins[*m.Origin].Type] = true
		}
		usedRuntimes[runtimeOf(d, m)] = true
		for _, c := range m.Clients {
			usedClients[c] = true
		}
	}

	for _, typ := range sortedKeysBool(usedOrigins) {
		p := d.Origins[typ]
		if p == nil {
			r.Problems = append(r.Problems, "origin plugin "+typ+" manifest missing")
			continue
		}
		if p.CLI == "" || p.CLI == "none" {
			r.Lines = append(r.Lines, "origin "+typ+": self-contained (cli none)")
			continue
		}
		if path, err := exec.LookPath(p.CLI); err == nil {
			r.Lines = append(r.Lines, "origin "+typ+": cli "+p.CLI+" at "+path)
		} else {
			r.Problems = append(r.Problems, "origin "+typ+": cli "+p.CLI+" not on PATH")
		}
	}

	for _, rt := range sortedKeysBool(usedRuntimes) {
		switch rt {
		case "", "bare":
			continue
		case "podman", "docker":
			if path, err := exec.LookPath(rt); err == nil {
				r.Lines = append(r.Lines, "runtime "+rt+": "+path)
			} else {
				r.Problems = append(r.Problems, "runtime "+rt+" not on PATH")
			}
		default:
			r.Problems = append(r.Problems, "unknown runtime "+rt)
		}
	}

	for _, clientName := range sortedKeysBool(usedClients) {
		c := d.Clients[clientName]
		if c == nil {
			r.Problems = append(r.Problems, "client "+clientName+" manifest missing")
			continue
		}
		if c.LocalBin == "" {
			r.Lines = append(r.Lines, "client "+clientName+": no local binary declared")
			continue
		}
		if path, err := exec.LookPath(c.LocalBin); err == nil {
			r.Lines = append(r.Lines, "client "+clientName+": "+c.LocalBin+" at "+path)
		} else {
			r.Problems = append(r.Problems, "client "+clientName+": "+c.LocalBin+" not on PATH")
		}
	}

	for _, name := range machines {
		m := d.Config.Machines[name]
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			r.Problems = append(r.Problems, name+": "+err.Error())
			continue
		}
		secrets := requiredSecrets(d, m, ordered)
		states := secretStates(d, secrets)
		for _, s := range secrets {
			if states[s] == "missing" {
				r.Problems = append(r.Problems, name+": secret "+s+" is not resolvable")
			}
		}
	}
	if len(r.Problems) == 0 {
		r.Lines = append(r.Lines, "doctor: ok")
	}
	return r, nil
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

func originSummary(d *config.Doc, m config.Machine) string {
	if m.Origin == nil {
		return "address " + m.Address
	}
	inst := d.Config.Origins[*m.Origin]
	summary := *m.Origin + " (" + inst.Type + ")"
	if inst.IsAdopted() {
		summary += ", adopted"
	}
	return summary
}

func runtimeOf(d *config.Doc, m config.Machine) string {
	if m.Runtime != "" {
		return m.Runtime
	}
	return d.Config.Kit.DefaultRuntime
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

func cliSuffix(cli string) string {
	if cli == "" {
		return ""
	}
	return " cli=" + cli
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysAny[V any](m map[string]V) []string { return sortedKeys(m) }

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
