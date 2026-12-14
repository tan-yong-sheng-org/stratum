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
// machine: agentConfigHashScript and parseAgentConfigOutput handle the
// remote side, evaluateAgentConfig turns the hashes into findings.

package status

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	// Problems are machines or agents that could not be hashed at all. They
	// are not drift - nothing was compared - but they must not be silent
	// either, or an unreachable fleet reads as a clean one.
	Problems []string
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

// Lines renders the report as human-readable lines, one per finding. The
// machine is always named: two machines with the same agent and path
// otherwise render identically.
func (r *AgentConfigReport) Lines() []string {
	var out []string
	for _, f := range r.Findings {
		switch f.State {
		case AgentConfigMissing:
			out = append(out, fmt.Sprintf("  %-10s %-12s %-30s %-10s -", f.Machine, f.Agent, f.Path, "MISSING"))
		case AgentConfigMatch:
			out = append(out, fmt.Sprintf("  %-10s %-12s %-30s %-10s %s", f.Machine, f.Agent, f.Path, "match", f.Hash))
		default:
			out = append(out, fmt.Sprintf("  %-10s %-12s %-30s %-10s %s %s",
				f.Machine, f.Agent, f.Path, "DRIFT", f.Hash, f.referenceNote()))
		}
	}
	for _, p := range r.Problems {
		out = append(out, "  "+p)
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
// The comparison resolves both lists against the agent's config dir first,
// so "config.json" and "~/.pi/agent/config.json" are seen as one path, and
// an empty declaration is skipped rather than hashing the config dir itself.
//
// The path returned is the canonical one (agentConfigPathKey), which is
// both the path that gets probed and the path the hashes are keyed by.
// The exclusion test canonicalizes a spelling, so the probe has to use
// the same spelling: probing the raw declaration would run the target's
// "[ -f ]" test against a relative path the target cannot resolve, and
// report MISSING for a file that is there. One spelling, one probe, one
// key.
func agentConfigPortablePaths(agent *config.AgentContract) []string {
	machineLocal := make(map[string]bool, len(agent.MachineLocalPaths))
	for _, p := range agent.MachineLocalPaths {
		if key := agentConfigPathKey(agent, p); key != "" {
			machineLocal[key] = true
		}
	}

	out := make([]string, 0, len(agent.PortablePaths))
	seen := make(map[string]bool, len(agent.PortablePaths))
	for _, p := range agent.PortablePaths {
		key := agentConfigPathKey(agent, p)
		if key == "" || machineLocal[key] || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return out
}

// agentConfigPathKey canonicalizes a declared path for comparison: relative
// paths resolve against the agent's config dir, and the ~ and $HOME
// spellings of the home directory collapse to one form. An empty
// declaration has no key.
func agentConfigPathKey(agent *config.AgentContract, p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = agentRemotePath(agent, p)
	for _, prefix := range []string{"~/", "$HOME/"} {
		if strings.HasPrefix(p, prefix) {
			p = "$HOME/" + strings.TrimPrefix(p, prefix)
			break
		}
	}
	if p == "~" || p == "$HOME" {
		p = "$HOME"
	}
	return normalizeAgentPath(p)
}

// normalizeAgentPath makes two spellings of the same declared path compare
// equal: "skills" and "skills/", "~/.pi/agent/skills" and its clean form.
func normalizeAgentPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(strings.TrimSuffix(p, "/")))
}

// agentConfigHashScript builds the remote shell script that hashes one
// agent's portable paths. Each line it prints is "<declared path>\t<hash>"
// for a path the machine has, "<declared path>\tMISSING" for one it does
// not, and "<declared path>\tERROR" for one that exists but could not be
// hashed: absence is a result, not an omission, and a failed hash is not
// absence either.
//
// Three things the script has to get right:
//
//   - $HOME must expand. The path is emitted as "$HOME" followed by a
//     single-quoted remainder, because shellEscape alone would quote the
//     variable and every tilde path would read as missing.
//   - A directory is hashed relative to itself, so the same content under
//     two different home directories hashes the same. Hashing absolute
//     paths would report drift that is only the machines' layout.
//   - The declared path is printed through printf with an escaped label,
//     so a path containing a quote or a dollar sign cannot break out of the
//     quoting and run as shell on the target.
func agentConfigHashScript(agent *config.AgentContract) string {
	paths := agentConfigPortablePaths(agent)
	if len(paths) == 0 {
		return ""
	}

	var script strings.Builder
	script.WriteString("set -e\n")
	for _, p := range paths {
		// The path is already the probed one (agentConfigProbePath), so
		// it must not be resolved against the config dir a second time.
		expr := remotePathExpr(p)
		label := shellEscape(p)
		script.WriteString(fmt.Sprintf(
			`if [ -d %s ]; then h=$(cd %s && find . -type f -exec sha256sum {} + 2>/dev/null | LC_ALL=C sort | sha256sum | cut -d' ' -f1) || h="ERROR"; printf '%%s\t%%s\n' %s "$h"; elif [ -f %s ]; then h=$(sha256sum %s 2>/dev/null | cut -d' ' -f1); if [ -z "$h" ]; then h="ERROR"; fi; printf '%%s\t%%s\n' %s "$h"; else printf '%%s\t%%s\n' %s 'MISSING'; fi
`,
			expr, expr, label, expr, expr, label, label,
		))
	}
	return script.String()
}

// agentRemotePath resolves a declared path against the agent's config dir
// when it is relative, leaving ~ and $HOME forms alone for the shell to
// expand.
func agentRemotePath(agent *config.AgentContract, p string) string {
	if filepath.IsAbs(p) || strings.HasPrefix(p, "~/") || p == "~" ||
		strings.HasPrefix(p, "$") {
		return p
	}
	return filepath.Join(agent.ConfigDir, p)
}

// remotePathExpr renders a path for the remote shell: a leading ~ or $HOME
// stays expandable, everything else is single-quoted.
func remotePathExpr(p string) string {
	rest := p
	for _, prefix := range []string{"~/", "$HOME/"} {
		if strings.HasPrefix(rest, prefix) {
			rest = strings.TrimPrefix(rest, prefix)
			if rest == "" {
				return `"$HOME"`
			}
			return `"$HOME"` + shellEscape("/"+rest)
		}
	}
	if rest == "~" || rest == "$HOME" {
		return `"$HOME"`
	}
	return shellEscape(rest)
}

// agentConfigHashError is the sentinel the remote script prints when a path
// exists but its hash could not be computed. The parser keeps it and
// agentConfigHashes turns it into a problem: a path that cannot be hashed
// is not a path that is missing.
const agentConfigHashError = "ERROR"

// agentConfigHashPattern is the only hash shape the remote script produces.
// Anything else on the stream is not a hash and is dropped rather than
// reported as one.
var agentConfigHashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// parseAgentConfigOutput reads the script's lines into path -> hash. A
// missing path is kept with an empty hash, so the comparison can report it;
// a failed hash is kept as agentConfigHashError; a line whose hash is
// neither MISSING, ERROR nor a sha256 digest is ignored.
func parseAgentConfigOutput(out string) map[string]string {
	result := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		path, hash, ok := strings.Cut(line, "\t")
		if !ok || path == "" {
			continue
		}
		hash = strings.TrimSpace(hash)
		switch {
		case hash == "MISSING":
			result[path] = ""
		case hash == agentConfigHashError:
			result[path] = agentConfigHashError
		case agentConfigHashPattern.MatchString(hash):
			result[path] = hash
		}
	}
	return result
}

// agentConfigHashFailures names the paths whose hash the remote script
// reported as ERROR.
func agentConfigHashFailures(hashes map[string]string) []string {
	var failed []string
	for path, hash := range hashes {
		if hash == agentConfigHashError {
			failed = append(failed, path)
		}
	}
	sort.Strings(failed)
	return failed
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
			}
			group, ok := byAgent[compName]
			if !ok {
				group = &agentGroup{paths: paths}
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
//
// A path that exists but cannot be hashed is reported as a problem, not as
// absence, and it does NOT discard the hashes of the other paths: one
// unhashable file would otherwise hide the drift on every portable path
// of that agent, and the fleet would read as clean because the machine was
// skipped wholesale. The failed path is kept in the map under the
// ERROR sentinel, so the caller can name it, and the paths that did hash
// are still compared.
//
// The error is returned alongside the map so the caller records the
// problem, and the map is returned too so the caller keeps the paths that
// did hash.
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
	hashes := parseAgentConfigOutput(out)
	if failed := agentConfigHashFailures(hashes); len(failed) > 0 {
		// The failed path stays in the map under the ERROR sentinel, and
		// the paths that did hash are returned with it. The caller records
		// the problem and still compares the rest.
		return hashes, fmt.Errorf("hash failed for %s", strings.Join(failed, ", "))
	}
	return hashes, nil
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
