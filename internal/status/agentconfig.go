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
//
// A directory path is hashed through the REGULAR FILES under it, and a
// symlinked entry INSIDE that directory is EXCLUDED. The exclusion is
// deliberate: find does not follow links, and a link's target may live
// outside the portable path - in machine-local state, which
// machine_local_paths exists to keep out of a portable verdict. Hashing
// the target's content would pull that state back in, and hashing the
// link path itself would need a readlink that the trust rule cannot
// vouch for. So two machines whose only difference is a symlink's target
// hash equal, and the report says the directory matches; the link is not
// part of the portable content.
//
// A declared path that is ITSELF a symlink is a different case, and it
// is followed: the declaration names the path the operator means, and
// the probe hashes what that path resolves to. That is the operator's
// statement of what is portable - the same statement that makes the
// whole config dir a symlink into a dotfiles repo legitimate - not an
// accident of the walk. Only the entries discovered UNDER a declared
// directory are subject to the exclusion above.

package status

import (
	"fmt"
	"strings"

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
// The paths returned are the CANONICAL ones (agentConfigPathKey), which are
// both the paths that get probed and the keys the hashes are stored under.
// The exclusion test canonicalizes a spelling, so the probe has to use
// the same spelling: probing the raw declaration would run the target's
// "[ -f ]" test against a relative path the target cannot resolve, and
// report MISSING for a file that is there. One spelling, one probe, one
// key.
//
// The DECLARED spelling is kept separately, by
// agentConfigDeclaredPaths, because the report has to name the path the
// way the manifest wrote it.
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

// agentConfigDeclaredPaths maps each portable path's canonical key to the
// spelling the manifest declared it with.
//
// The hash map is keyed by the canonical key, because that is the path the
// probe runs against. The report, though, has to name the path the way the
// operator wrote it: "config.json" is what the manifest declares, and
// "$HOME/.pi/agent/config.json" is the probe's internal spelling. A path
// declared under two spellings keeps the first one, so one path is
// reported under one name.
func agentConfigDeclaredPaths(agent *config.AgentContract) map[string]string {
	out := make(map[string]string)
	for _, p := range agent.PortablePaths {
		key := agentConfigPathKey(agent, p)
		if key == "" {
			continue
		}
		if _, ok := out[key]; ok {
			continue
		}
		out[key] = strings.TrimSpace(p)
	}
	return out
}

// agentConfigPathKey canonicalizes a declared path for comparison: relative
// paths resolve against the agent's config dir, and the ~ and $HOME
// spellings of the home directory collapse to one form. An empty
// declaration has no key.
//
// It is the config package's AgentConfigPathKey, not a second
// implementation: the manifest validator has to canonicalize the two
// path lists exactly the way the probe does, or a path declared both
// portable and machine-local can pass validation and then be dropped
// here, and the fleet would read clean for a path that is never hashed.
func agentConfigPathKey(agent *config.AgentContract, p string) string {
	return config.AgentConfigPathKey(agent, p)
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
//   - A directory is hashed through its REGULAR FILES only: find -type f
//     skips symlinked entries. That is deliberate - see the file's
//     doc comment - because a link's target may be machine-local state,
//     which must not enter a portable verdict. Two machines whose only
//     difference is a symlink's target therefore hash equal.
//   - The declared path is printed through printf with an escaped label,
//     so a path containing a quote or a dollar sign cannot break out of the
//     quoting and run as shell on the target.
//   - A failed digest must reach the ERROR sentinel. A pipeline's status
//     is its last command's, so without pipefail a sha256sum that fails
//     inside a directory walk still leaves cut's success, and the
//     directory gets the digest of empty (or partial) input - a real,
//     well-formed hash that compares equal across equally broken
//     machines. pipefail is set for the directory branch only: the file
//     branch below reports a failed digest through its empty $h.
//
// The digest tool itself is chosen by an OWNER AND CONTAINMENT rule, not
// by name and not by writability; that rule, and every helper it needs,
// lives in agentconfigtrust.go.
func agentConfigHashScript(agent *config.AgentContract) string {
	paths := agentConfigPortablePaths(agent)
	if len(paths) == 0 {
		return ""
	}

	var script strings.Builder
	script.WriteString("set -e\n")
	// The probe runs under `bash --noprofile --norc -p -c`, so no
	// startup file and no imported function reaches it. The loader and
	// interpreter variables are unset here as a second line, because
	// the helpers this script execs inherit THIS environment: a
	// caller-set LD_PRELOAD or PERL5LIB would otherwise run inside
	// sha256sum or shasum before the trust rule's own checks matter.
	// HOME and PATH are left alone: the path expressions expand $HOME,
	// and PATH is not used to resolve any helper.
	script.WriteString("unset LD_PRELOAD LD_LIBRARY_PATH LD_AUDIT LD_ORIGIN_PATH DYLD_INSERT_LIBRARIES DYLD_LIBRARY_PATH BASH_ENV ENV CDPATH PERL5LIB PERL5OPT PYTHONPATH RUBYOPT NODE_OPTIONS\n")
	// The trust rule runs ONCE, before any path is hashed. Every path
	// then uses the resolved tool the rule proved, so the tool is
	// selected and checked once per probe instead of once per path.
	script.WriteString(hashToolSetup())
	script.WriteString("__t_ok=0; if __t_setup; then __t_ok=1; fi\n")
	script.WriteString("if [ \"$__t_ok\" != 1 ]; then\n")
	for _, p := range paths {
		script.WriteString(fmt.Sprintf("printf '%%s\\t%%s\\n' %s 'ERROR'\n", shellEscape(p)))
	}
	script.WriteString("exit 0\nfi\n")
	for _, p := range paths {
		// The path is already the probed one (agentConfigPathKey), so
		// it must not be resolved against the config dir a second time.
		expr := remotePathExpr(p)
		// The label is the canonical key, because the hash map is keyed
		// by it. The DECLARED spelling is reported by the comparison.
		label := shellEscape(p)
		// The directory branch hashes through "find . -type f", so
		// symlinked entries are EXCLUDED from a directory's digest.
		// The exclusion is deliberate - the file's doc comment says
		// why - and it is what the digest means: the regular files
		// under the path, not the links among them.
		script.WriteString(fmt.Sprintf(
			`if [ -d %s ]; then __t_out=$(set -o pipefail; cd %s && "$__t_find" . -type f -exec "$__t_run" $__t_arg {} + 2>/dev/null | LC_ALL=C "$__t_sort" | "$__t_run" $__t_arg) || __t_out=""; h=$(__t_first "$__t_out"); if [ -z "$h" ]; then h="ERROR"; fi; printf '%%s\t%%s\n' %s "$h"; elif [ -f %s ]; then __t_out=$("$__t_run" $__t_arg %s 2>/dev/null) || __t_out=""; h=$(__t_first "$__t_out"); if [ -z "$h" ]; then h="ERROR"; fi; printf '%%s\t%%s\n' %s "$h"; else printf '%%s\t%%s\n' %s 'MISSING'; fi
`,
			expr, expr, label, expr, expr, label, label,
		))
	}
	return script.String()
}

// agentRemotePath renders a path for the remote shell: a leading ~ or $HOME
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

// shellEscape escapes a string for safe use in a shell command.
func shellEscape(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// shellDoubleQuote quotes a string for the shell WITHOUT using a single
// quote.
//
// The digest-tool snippet is embedded in the probe script inside a
// single-quoted `sh -c '...'`, so a single quote inside it would end the
// enclosing quote early and turn the rest of the snippet into shell
// words. The snippet therefore stays single-quote-free.
func shellDoubleQuote(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}
