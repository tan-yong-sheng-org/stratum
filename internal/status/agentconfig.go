// Agent config drift: portable vs machine-local paths.
//
// Issue #10 asks for a fleet-level view of agent config drift. The first
// slice is read-only: report which machines have matching portable config
// and which do not. Sync is a later slice.
//
// An agent component declares portable_paths and machine_local_paths in
// its [agent] contract. portable_paths are hashed on each machine via the
// origin's exec verb. A path declared machine-local is never hashed, even
// when it also appears in portable_paths: the exclusion is explicit, not
// a consequence of being left out of the list.
//
// The comparison is split from the probing so it can be tested without a
// machine: probeAgentConfig produces the hashes, evaluateAgentConfig
// turns them into per-machine findings.

package status

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// AgentConfigState is the verdict for one portable path on one machine.
type AgentConfigState string

const (
	// AgentConfigMatch means the machine's content hashes to the fleet
	// reference.
	AgentConfigMatch AgentConfigState = "match"
	// AgentConfigDrift means the machine has the path but its content
	// differs from the fleet reference.
	AgentConfigDrift AgentConfigState = "drift"
	// AgentConfigMissing means the machine does not have the path at all.
	// It is reported apart from drift: a file that is absent is not a file
	// whose content changed.
	AgentConfigMissing AgentConfigState = "missing"
)

// AgentConfigFinding is one verdict about one agent on one machine.
type AgentConfigFinding struct {
	Machine   string
	Agent     string
	Path      string
	Hash      string           // empty when the path is missing
	Reference string           // empty when the fleet has no majority
	State     AgentConfigState // match, drift or missing
}

// AgentConfigReport is everything agent config drift found.
type AgentConfigReport struct {
	Findings []AgentConfigFinding
}

// Has reports whether any finding at all was produced.
func (r *AgentConfigReport) Has() bool { return len(r.Findings) > 0 }

// Drifted reports whether the fleet is inconsistent: any mismatch or any
// missing path. A report that only holds matches is not drifted.
func (r *AgentConfigReport) Drifted() bool {
	for _, f := range r.Findings {
		if f.State != AgentConfigMatch {
			return true
		}
	}
	return false
}

// Lines renders the drift report as human-readable lines.
func (r *AgentConfigReport) Lines() []string {
	var out []string
	for _, f := range r.Findings {
		switch f.State {
		case AgentConfigMissing:
			out = append(out, fmt.Sprintf("  %-12s %-30s %-10s -", f.Agent, f.Path, "MISSING"))
		case AgentConfigMatch:
			out = append(out, fmt.Sprintf("  %-12s %-30s %-10s %s", f.Agent, f.Path, "match", f.Hash))
		default:
			out = append(out, fmt.Sprintf("  %-12s %-30s %-10s %s %s", f.Agent, f.Path, "DRIFT", f.Hash, f.referenceNote()))
		}
	}
	return out
}

// referenceNote says what the machine failed to match, or why there is no
// fleet source to match against.
func (f AgentConfigFinding) referenceNote() string {
	if f.Reference == "" {
		return "(no fleet majority)"
	}
	return "!= " + f.Reference
}

// agentConfigPortablePaths returns the paths to hash: the declared portable
// paths, minus any the contract also declares machine-local.
//
// Both lists can name the same path by accident, and the contract's promise
// is that machine-local state never enters a drift verdict. Exclusion wins.
func agentConfigPortablePaths(agent *config.AgentContract) []string {
	machineLocal := make(map[string]bool, len(agent.MachineLocalPaths))
	for _, p := range agent.MachineLocalPaths {
		machineLocal[normalizeAgentPath(p)] = true
	}

	out := make([]string, 0, len(agent.PortablePaths))
	for _, p := range agent.PortablePaths {
		if machineLocal[normalizeAgentPath(p)] {
			continue
		}
		out = append(out, p)
	}
	return out
}

// normalizeAgentPath makes two spellings of the same declared path compare
// equal: "skills" and "skills/", "~/.pi/agent/skills" and its clean form.
func normalizeAgentPath(p string) string {
	return filepath.Clean(strings.TrimSuffix(strings.TrimSpace(p), "/"))
}

// agentConfigHashScript builds the remote shell script that hashes one
// agent's portable paths. Each line it prints is "<declared path>\t<hash>"
// for a path the machine has, and "<declared path>\tMISSING" for one it
// does not: absence is a result, not an omission.
func agentConfigHashScript(agent *config.AgentContract) string {
	paths := agentConfigPortablePaths(agent)
	if len(paths) == 0 {
		return ""
	}

	var script strings.Builder
	script.WriteString("set -e\n")
	for _, p := range paths {
		// Resolve ~ to $HOME on the remote machine, and a relative path
		// against the agent's config dir.
		remote := strings.ReplaceAll(p, "~", "$HOME")
		if !filepath.IsAbs(remote) && !strings.HasPrefix(remote, "$") {
			remote = strings.ReplaceAll(filepath.Join(agent.ConfigDir, p), "~", "$HOME")
		}
		escaped := shellEscape(remote)
		script.WriteString(fmt.Sprintf(
			`if [ -d %s ]; then h=$(find %s -type f -exec sha256sum {} + 2>/dev/null | sort | sha256sum | cut -d' ' -f1); echo -e "%s\t$h"; elif [ -f %s ]; then h=$(sha256sum %s | cut -d' ' -f1); echo -e "%s\t$h"; else echo -e "%s\tMISSING"; fi
`,
			escaped, escaped, p, escaped, escaped, p, p,
		))
	}
	return script.String()
}

// parseAgentConfigOutput reads the script's lines into path -> hash. A
// missing path is kept with an empty hash, so the comparison can report it.
func parseAgentConfigOutput(out string) map[string]string {
	result := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		path, hash, ok := strings.Cut(line, "\t")
		if !ok || path == "" {
			continue
		}
		hash = strings.TrimSpace(hash)
		if hash == "MISSING" {
			hash = ""
		}
		result[path] = hash
	}
	return result
}

// agentConfigMachine is one machine's hashes for one agent, the input to
// the comparison. A path absent from Hashes, or mapped to "", was missing
// on that machine.
type agentConfigMachine struct {
	Name   string
	Hashes map[string]string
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
			hashes = append(hashes, m.Hashes[path])
		}
		reference := agentConfigReference(hashes)

		for _, m := range machines {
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
	r := &AgentConfigReport{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}

	// Collect hashes per machine per agent. A machine that cannot be
	// probed is left out of the comparison: the live probe already
	// reports reachability, and a broken connection is not config drift.
	type agentMachines struct {
		paths    []string
		machines []agentConfigMachine
	}
	byAgent := make(map[string]*agentMachines)
	order := make([]string, 0)

	for _, name := range machines {
		m := d.Config.Machines[name]
		if m.Origin == nil {
			continue
		}
		for _, compName := range m.Components {
			c := d.Components[compName]
			if c == nil || c.Agent == nil {
				continue
			}
			paths := agentConfigPortablePaths(c.Agent)
			if len(paths) == 0 {
				continue
			}
			hashes, err := agentConfigHashes(d, name, m, c.Agent)
			if err != nil {
				continue
			}
			group, ok := byAgent[compName]
			if !ok {
				group = &agentMachines{paths: paths}
				byAgent[compName] = group
				order = append(order, compName)
			}
			group.machines = append(group.machines, agentConfigMachine{Name: name, Hashes: hashes})
		}
	}

	for _, agent := range order {
		group := byAgent[agent]
		r.Findings = append(r.Findings,
			evaluateAgentConfig(agent, group.paths, group.machines)...)
	}
	return r, nil
}

// agentConfigHashes probes one machine for one agent's portable paths.
func agentConfigHashes(d *config.Doc, machineName string, m config.Machine, agent *config.AgentContract) (map[string]string, error) {
	script := agentConfigHashScript(agent)
	if script == "" {
		return map[string]string{}, nil
	}
	originScript, env, err := originFor(d, m)
	if err != nil {
		return nil, err
	}
	if originScript == "" {
		return nil, fmt.Errorf("no origin")
	}

	out, code, err := runOriginCapture(originScript, []string{"exec", machineName, "--", "bash", "-lc", script}, env)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("exit %d", code)
	}
	return parseAgentConfigOutput(out), nil
}

// runOriginCapture runs an origin adapter and captures its standard output,
// which for a hash probe carries only hashes. Standard error is dropped for
// the same reason runOrigin swallows both: an adapter may echo an
// authenticated request, and that must not reach a terminal or a CI log.
func runOriginCapture(script string, args []string, extraEnv map[string]string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", append([]string{script}, args...)...)
	cmd.Env = os.Environ()
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", -1, fmt.Errorf("timed out after 30s")
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return string(out), ee.ExitCode(), nil
		}
		return string(out), -1, err
	}
	return string(out), 0, nil
}

// shellEscape escapes a string for safe use in a shell command.
func shellEscape(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
