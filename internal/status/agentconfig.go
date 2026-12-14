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
// The TRUSTED ABSOLUTE paths come first. A name-resolved sha256sum is
// whatever the caller's PATH finds first, and the PATH is not always
// the operator's: config/components/magpie/install.sh prepends
// $HOME/.local/bin, which the operator owns, and the probe runs as the
// invoking user. A tool found that way reports whatever it likes, so
// the digest it produces is the operator's, not the file's - and a
// tampered file hashes to the value the operator chose.
//
// A fixed list can leave out a host whose tools live somewhere else,
// so the name-resolved lookup is kept as the fallback for exactly that
// case - but a name-resolved tool is only used when the invoking user
// CANNOT write it. The tool the probe runs has to report the file's
// digest; one the caller can replace reports whatever it likes, and the
// drift comparison then compares the caller's choice against the
// fleet's expected value and calls it drifted.
//
// The order is what matters: a host that has the tool at a trusted path
// never reaches the name-resolved branch, so nothing user-writable can
// shadow it there.
//
// The two lists are variables so a test can point them at a fixture
// directory: the failure-injection fixtures have to replace the tool
// the probe RUNS, and after this change the tool the probe runs is
// the trusted one, not the one PATH would name.
var (
	hashToolTrustedSHA256 = []string{
		"/usr/bin/sha256sum",
		"/bin/sha256sum",
		"/usr/local/bin/sha256sum",
	}
	hashToolTrustedShasum = []string{
		"/usr/bin/shasum",
		"/bin/shasum",
		"/usr/local/bin/shasum",
	}
)

// hashToolCommand is the shell snippet that runs the host's SHA-256
// tool. It is built from the trusted lists above, so a test can point
// them at a fixture.
//
// The snippet is run by `sh -c`, so it stays within POSIX sh: the
// trust test for the name-resolved fallback is the file being one the
// invoking user cannot write, which POSIX test(1) can answer with -w.
// The case this leaves open - a file the user owns but has made
// read-only - is not worth a dependency on ls or id inside the probe:
// a user who owns a digest tool can write it again at any time, and
// the trusted list covers every host that has the tool in the usual
// place.
func hashToolCommand() string {
	var b strings.Builder
	b.WriteString("for t in")
	for _, p := range hashToolTrustedSHA256 {
		b.WriteString(" " + shellDoubleQuote(p))
	}
	b.WriteString(`; do if [ -x "$t" ]; then exec "$t" "$@"; fi; done; for t in`)
	for _, p := range hashToolTrustedShasum {
		b.WriteString(" " + shellDoubleQuote(p))
	}
	b.WriteString(`; do if [ -x "$t" ]; then exec "$t" -a 256 "$@"; fi; done; ` +
		`p=$(command -v sha256sum 2>/dev/null) || p=""; ` +
		`if [ -n "$p" ] && [ -f "$p" ] && [ ! -w "$p" ]; then exec "$p" "$@"; fi; ` +
		`p=$(command -v shasum 2>/dev/null) || p=""; ` +
		`if [ -n "$p" ] && [ -f "$p" ] && [ ! -w "$p" ]; then exec "$p" -a 256 "$@"; fi; ` +
		`echo "no SHA-256 tool found" >&2; exit 127`)
	return b.String()
}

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
		tool := hashToolCommand()
		script.WriteString(fmt.Sprintf(
			`if [ -d %s ]; then h=$(set -o pipefail; cd %s && find . -type f -exec sh -c '%s' sh {} + 2>/dev/null | LC_ALL=C sort | sh -c '%s' | cut -d' ' -f1) || h="ERROR"; printf '%%s\t%%s\n' %s "$h"; elif [ -f %s ]; then h=$(sh -c '%s' sh %s 2>/dev/null | cut -d' ' -f1); if [ -z "$h" ]; then h="ERROR"; fi; printf '%%s\t%%s\n' %s "$h"; else printf '%%s\t%%s\n' %s 'MISSING'; fi
`,
			expr, expr, tool, tool, label, expr, tool, expr, label, label,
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
