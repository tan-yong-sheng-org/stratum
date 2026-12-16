package status

import (
	"fmt"
	"sort"
	"strings"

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
// The paths are the canonical keys the hashes are keyed by; declared maps
// each key to the spelling the manifest wrote, and that spelling is what
// the finding reports.
//
// The reference is the hash a strict majority of the machines that have
// the path agree on. With no strict majority there is no fleet source to
// point at, and every machine reports drift rather than one machine being
// picked as the winner by map order.
func evaluateAgentConfig(agent string, paths []string, declared map[string]string, machines []agentConfigMachine) []AgentConfigFinding {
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
			// The report names the path the way the manifest declared it.
			// A path with no declared spelling (a caller that keys the
			// hashes some other way) falls back to the canonical key.
			shown := declared[path]
			if shown == "" {
				shown = path
			}
			f := AgentConfigFinding{
				Machine:   m.Name,
				Agent:     agent,
				Path:      shown,
				Hash:      hash,
				Reference: reference,
			}
			switch {
			case hash == "":
				f.State = AgentConfigMissing
			case reference == "":
				// No hash has a strict majority, so no machine is the
				// source the fleet should converge on.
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
//
// The host filter narrows what is REPORTED, not what is COMPARED. A
// machine's verdict is always computed against the whole fleet, so a
// drifted host is still drifted when it is the only machine selected;
// comparing it against itself would make every path on it read as a match.
func CheckAgentConfigDrift(d *config.Doc, host string) (*AgentConfigReport, error) {
	return checkAgentConfigDrift(d, host, nil)
}

// checkAgentConfigDrift is CheckAgentConfigDrift with a set of machines to
// leave out. Live passes the machines whose probe already failed: hashing
// them again would spend the origin timeout per agent on a host known to be
// down, and stall the report for every healthy machine behind it.
func checkAgentConfigDrift(d *config.Doc, host string, skip map[string]bool) (*AgentConfigReport, error) {
	r := &AgentConfigReport{}
	// The host filter narrows what is REPORTED, not what is COMPARED.
	// The reference is the fleet's majority, so a host can only be
	// judged against the other machines: hashing the host alone would
	// make it its own reference, and every path on it would read as a
	// match while its real drift went unnoticed.
	selected, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	machines, err := selectedMachines(d, "")
	if err != nil {
		return nil, err
	}

	// Collect hashes per machine per agent. A machine that cannot be
	// probed is recorded as a problem rather than dropped: an unhashable
	// fleet must not read as a clean one.
	type agentGroup struct {
		paths    []string
		declared map[string]string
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
			declared := agentConfigDeclaredPaths(c.Agent)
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
				group = &agentGroup{paths: paths, declared: declared}
				byAgent[compName] = group
				order = append(order, compName)
			}
			group.machines = append(group.machines, agentConfigMachine{Name: name, Hashes: hashes, Unhashed: unhashed})
		}
	}

	for _, agent := range order {
		group := byAgent[agent]
		r.Findings = append(r.Findings,
			evaluateAgentConfig(agent, group.paths, group.declared, group.machines)...)
	}
	return filterAgentConfigReport(r, selected), nil
}

// filterAgentConfigReport narrows a fleet-wide comparison to the machines
// that were SELECTED.
//
// The verdicts are already computed against the whole fleet, so a filter
// never changes what a machine's verdict is - it only decides which
// machines the report talks about. The problems are filtered the same way:
// a hashing failure on another machine is not this machine's problem, and
// an unhashable fleet must still not read as a clean one.
func filterAgentConfigReport(r *AgentConfigReport, selected []string) *AgentConfigReport {
	keep := make(map[string]bool, len(selected))
	for _, name := range selected {
		keep[name] = true
	}
	out := &AgentConfigReport{}
	for _, f := range r.Findings {
		if keep[f.Machine] {
			out.Findings = append(out.Findings, f)
		}
	}
	for _, p := range r.Problems {
		if agentConfigProblemNames(p, keep) {
			out.Problems = append(out.Problems, p)
		}
	}
	return out
}

// agentConfigProblemNames reports whether a problem is about one of the
// kept machines. A problem names its machine first, so the machine is the
// prefix.
func agentConfigProblemNames(problem string, keep map[string]bool) bool {
	if len(keep) == 0 {
		return false
	}
	for name := range keep {
		if strings.HasPrefix(problem, name+": ") {
			return true
		}
	}
	return false
}
