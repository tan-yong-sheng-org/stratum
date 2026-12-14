package status

import (
	"fmt"
	"sort"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

type agentConfigMachine struct {
	Name   string
	Hashes map[string]string
	// Unhashed names the paths that are PRESENT on this machine but whose
	// hash could not be computed. They are not missing and they are not
	// drifted: nothing was compared. They get no finding, and the problem
	// that records the failure is what says so.
	Unhashed map[string]bool
}

// evaluateAgentConfig compares one agent's per-machine hashes into
// findings. It never touches a machine, so its verdicts are testable.
//
// The reference is the hash a strict majority of the machines that have
// the path agree on. With no strict majority there is no fleet source to
// point at, and every machine reports drift rather than one machine being
// picked as the winner by map order.
func evaluateAgentConfig(agent string, paths []string, machines []agentConfigMachine) []AgentConfigFinding {
	var out []AgentConfigFinding

	for _, path := range paths {
		hashes := make([]string, 0, len(machines))
		for _, m := range machines {
			// A path that is present but could not be hashed has no
			// digest to vote with and no finding to make.
			if m.Unhashed[path] {
				continue
			}
			hashes = append(hashes, m.Hashes[path])
		}
		reference := agentConfigReference(hashes)

		for _, m := range machines {
			// The same path on the same machine: nothing was compared, so
			// there is nothing to report. The problem that records the
			// failure is what says so.
			if m.Unhashed[path] {
				continue
			}
			hash := m.Hashes[path]
			f := AgentConfigFinding{
				Machine:   m.Name,
				Agent:     agent,
				Path:      path,
				Hash:      hash,
				Reference: reference,
			}
			switch {
			case hash == "":
				f.State = AgentConfigMissing
			case reference == "":
				// Every machine differs from every other, so none of them
				// is the source the fleet should converge on.
				f.State = AgentConfigDrift
			case hash == reference:
				f.State = AgentConfigMatch
			default:
				f.State = AgentConfigDrift
			}
			out = append(out, f)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Agent != out[j].Agent {
			return out[i].Agent < out[j].Agent
		}
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Machine < out[j].Machine
	})
	return out
}

// agentConfigReference returns the hash a strict majority of the machines
// that have the path agree on, or "" when no hash has one. A single
// machine is trivially its own reference; two machines that disagree have
// no reference at all.
func agentConfigReference(hashes []string) string {
	counts := make(map[string]int)
	present := 0
	for _, h := range hashes {
		if h == "" {
			continue
		}
		// The ERROR sentinel is a failure marker, never a digest. If it
		// voted it could become the fleet reference, and the fleet would
		// converge on a probe failure.
		if h == agentConfigHashError {
			continue
		}
		counts[h]++
		present++
	}
	for h, c := range counts {
		if 2*c > present {
			return h
		}
	}
	return ""
}

// CheckAgentConfigDrift compares portable agent config paths across
// machines. It is a live check: it runs commands on each machine via the
// origin's exec verb.
func CheckAgentConfigDrift(d *config.Doc, host string) (*AgentConfigReport, error) {
	return checkAgentConfigDrift(d, host, nil)
}

// checkAgentConfigDrift is CheckAgentConfigDrift with a set of machines to
// leave out. Live passes the machines whose probe already failed: hashing
// them again would spend the origin timeout per agent on a host known to be
// down, and stall the report for every healthy machine behind it.
func checkAgentConfigDrift(d *config.Doc, host string, skip map[string]bool) (*AgentConfigReport, error) {
	r := &AgentConfigReport{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}

	// Collect hashes per machine per agent. A machine that cannot be
	// probed is recorded as a problem rather than dropped: an unhashable
	// fleet must not read as a clean one.
	type agentGroup struct {
		paths    []string
		machines []agentConfigMachine
	}
	byAgent := make(map[string]*agentGroup)
	order := make([]string, 0)

	for _, name := range machines {
		if skip[name] {
			continue
		}
		m := d.Config.Machines[name]
		if m.Origin == nil {
			continue
		}
		for _, compName := range m.Components {
			c := d.Components[compName]
			if c == nil || c.Agent == nil {
				continue
			}
			// An agent with no portable paths hashes nothing: agentConfigHashes
			// returns an empty map without probing, so nothing is compared.
			paths := agentConfigPortablePaths(c.Agent)
			hashes, err := agentConfigHashes(d, name, m, c.Agent)
			unhashed := map[string]bool{}
			if err != nil {
				// The problem is recorded, but the machine is still
				// compared: a hash failure on one path says nothing about
				// the others, and dropping the machine wholesale would
				// hide real drift on the paths that did hash.
				r.Problems = append(r.Problems,
					fmt.Sprintf("%s: agent %s config not hashed: %v", name, compName, err))
				if len(hashes) == 0 {
					continue
				}
				// The failed paths leave the comparison. The ERROR
				// sentinel is not a digest, and a digest that votes can
				// become the fleet reference - which would report a probe
				// failure as a clean match, or as drift against the
				// sentinel.
				hashes, unhashed = agentConfigComparableHashes(hashes)
				if len(hashes) == 0 {
					continue
				}
			}
			group, ok := byAgent[compName]
			if !ok {
				group = &agentGroup{paths: paths}
				byAgent[compName] = group
				order = append(order, compName)
			}
			group.machines = append(group.machines, agentConfigMachine{Name: name, Hashes: hashes, Unhashed: unhashed})
		}
	}

	for _, agent := range order {
		group := byAgent[agent]
		r.Findings = append(r.Findings,
			evaluateAgentConfig(agent, group.paths, group.machines)...)
	}
	return r, nil
}
