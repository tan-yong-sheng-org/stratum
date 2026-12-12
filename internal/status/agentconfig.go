// Agent config drift: portable vs machine-local paths.
//
// Issue #10 asks for a fleet-level view of agent config drift. The first
// slice is read-only: report which machines have matching portable config
// and which do not. Sync is a later slice.
//
// An agent component declares portable_paths and machine_local_paths in
// its [agent] contract. portable_paths are hashed on each machine via the
// origin's exec verb; machine_local_paths are excluded from drift verdicts.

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

// AgentConfigDrift is one finding about one agent on one machine.
type AgentConfigDrift struct {
	Machine   string
	Agent     string
	Path      string
	Hash      string
	Reference string // hash from the most common machine
	Match     bool
}

// AgentConfigReport is everything agent config drift found.
type AgentConfigReport struct {
	Findings []AgentConfigDrift
}

// Has reports whether any drift was found.
func (r *AgentConfigReport) Has() bool { return len(r.Findings) > 0 }

// Lines renders the drift report as human-readable lines.
func (r *AgentConfigReport) Lines() []string {
	if !r.Has() {
		return nil
	}
	var out []string
	for _, f := range r.Findings {
		status := "match"
		if !f.Match {
			status = "DRIFT"
		}
		out = append(out, fmt.Sprintf("  %-12s %-30s %-10s %s", f.Agent, f.Path, status, f.Hash))
	}
	return out
}

// agentConfigHash runs a command on a machine to hash portable paths and
// returns a map of path -> hash. Paths that do not exist are skipped.
func agentConfigHash(d *config.Doc, machineName string, m config.Machine, agent *config.AgentContract) (map[string]string, error) {
	if m.Origin == nil {
		return nil, fmt.Errorf("no origin")
	}

	// Resolve the origin instance to get its type.
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return nil, fmt.Errorf("origin instance %q not found", *m.Origin)
	}

	// Build a shell script that hashes each portable path.
	var script strings.Builder
	script.WriteString("set -e\n")
	for _, p := range agent.PortablePaths {
		// Resolve ~ to $HOME on the remote machine.
		remotePath := strings.ReplaceAll(p, "~", "$HOME")
		if !filepath.IsAbs(remotePath) && !strings.HasPrefix(remotePath, "$") {
			// Relative to config_dir.
			remotePath = filepath.Join(agent.ConfigDir, remotePath)
			remotePath = strings.ReplaceAll(remotePath, "~", "$HOME")
		}
		escaped := shellEscape(remotePath)
		// Output: path<TAB>hash or path<TAB>MISSING
		script.WriteString(fmt.Sprintf(
			`if [ -d %s ]; then h=$(find %s -type f -exec sha256sum {} + 2>/dev/null | sort | sha256sum | cut -d' ' -f1); echo -e "%s\\t$h"; elif [ -f %s ]; then h=$(sha256sum %s | cut -d' ' -f1); echo -e "%s\\t$h"; else echo -e "%s\\tMISSING"; fi
`,
			escaped, escaped, p, escaped, escaped, p, p,
		))
	}

	if len(agent.PortablePaths) == 0 {
		return map[string]string{}, nil
	}

	// Run the script via origin exec and capture output.
	out, code, err := runOriginCapture(d, machineName, inst.Type, script.String())
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("exit %d", code)
	}

	result := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}
	return result, nil
}

// runOriginCapture runs a script on a machine and captures stdout.
func runOriginCapture(d *config.Doc, machineName string, originType string, script string) (string, int, error) {
	// Find the origin script for this plugin type.
	pluginDir := d.PluginDir("origins", originType)
	originScript := filepath.Join(pluginDir, "origin.sh")
	if _, err := os.Stat(originScript); err != nil {
		return "", -1, fmt.Errorf("origin %s adapter not found: %w", originType, err)
	}

	// Build environment for the origin script.
	// For now, we pass minimal env; secrets are not needed for hashing.
	env := map[string]string{}
	m := d.Config.Machines[machineName]
	for k, v := range m.Env {
		env[k] = v
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", originScript, "exec", machineName, "--", "bash", "-lc", script)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return string(out), -1, fmt.Errorf("timed out")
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

// CheckAgentConfigDrift compares portable agent config paths across
// machines. It is a live check: it runs commands on each machine via the
// origin's exec verb.
func CheckAgentConfigDrift(d *config.Doc, host string) (*AgentConfigReport, error) {
	r := &AgentConfigReport{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}

	// Collect hashes per machine per agent.
	type machineHashes struct {
		machine string
		agent   string
		hashes  map[string]string
	}
	var all []machineHashes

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
			agent := c.Agent
			if len(agent.PortablePaths) == 0 {
				continue
			}
			hashes, err := agentConfigHash(d, name, m, agent)
			if err != nil {
				// Machine unreachable or command failed; skip silently.
				// The live probe already reports reachability.
				continue
			}
			all = append(all, machineHashes{machine: name, agent: compName, hashes: hashes})
		}
	}

	// Compare hashes across machines for each agent+path.
	type key struct {
		agent string
		path  string
	}
	groups := make(map[key][]machineHashes)
	for _, mh := range all {
		for path, hash := range mh.hashes {
			if hash == "MISSING" {
				continue
			}
			k := key{agent: mh.agent, path: path}
			groups[k] = append(groups[k], mh)
		}
	}

	for k, mhs := range groups {
		// Find reference hash: the most common hash.
		hashCount := make(map[string]int)
		for _, mh := range mhs {
			if h, ok := mh.hashes[k.path]; ok && h != "MISSING" {
				hashCount[h]++
			}
		}
		var refHash string
		var maxCount int
		for h, c := range hashCount {
			if c > maxCount {
				maxCount = c
				refHash = h
			}
		}
		if refHash == "" {
			continue
		}

		for _, mh := range mhs {
			h, ok := mh.hashes[k.path]
			if !ok || h == "MISSING" {
				continue
			}
			r.Findings = append(r.Findings, AgentConfigDrift{
				Machine:   mh.machine,
				Agent:     mh.agent,
				Path:      k.path,
				Hash:      h,
				Reference: refHash,
				Match:     h == refHash,
			})
		}
	}

	// Sort findings for stable output.
	sort.Slice(r.Findings, func(i, j int) bool {
		if r.Findings[i].Agent != r.Findings[j].Agent {
			return r.Findings[i].Agent < r.Findings[j].Agent
		}
		if r.Findings[i].Path != r.Findings[j].Path {
			return r.Findings[i].Path < r.Findings[j].Path
		}
		return r.Findings[i].Machine < r.Findings[j].Machine
	})

	return r, nil
}
