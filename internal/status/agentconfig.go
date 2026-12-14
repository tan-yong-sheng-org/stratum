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
// The digest tool is chosen by an OWNER AND CONTAINMENT rule, not by
// name and not by writability.
//
// A name-resolved sha256sum is whatever the caller's PATH finds first,
// and the PATH is not always the operator's:
// config/components/magpie/install.sh prepends $HOME/.local/bin, which
// the operator owns, and the probe runs as the invoking user. A tool
// found that way reports whatever it likes, so the digest it produces
// is the operator's, not the file's - and a tampered file hashes to the
// value the operator chose.
//
// POSIX test(1) -w cannot close that hole. It answers "can the CALLER
// write this file", so it accepts a file the caller owns but has made
// read-only (0555), and the caller can chmod it back at will. It also
// changes meaning under a user namespace, where the caller may appear
// to own files it does not. The same is true of test(1) -O: it
// compares against the effective user, so it cannot tell a trusted
// system owner from an attacker's.
//
// So trust is decided by OWNERSHIP, measured against a reference the
// target namespace itself supplies: the owner of /. A host that is not
// maintained by one principal has no reference, and the rule refuses.
//
// The rule, for the digest tool and for every helper it uses:
//
//   - the resolved target must be a regular file;
//   - the resolved target's owner must be the reference owner;
//   - the path's own owner (a symlink's own owner) must be the
//     reference owner;
//   - the tool must not be group-writable or other-writable;
//   - the containing directory of the resolved target, and of a
//     symlink, must be reference-owned and not group- or
//     other-writable, so the path cannot be swapped between the check
//     and the exec;
//   - the caller must not be the reference principal.
//
// The check and the exec use the SAME resolved path. Checking a path
// and then executing the original pathname is the forging bug: an
// attacker who can swap the link between the two steps chooses what
// runs.
//
// The helpers come from absolute paths only. A PATH-resolved ls, awk,
// id or dirname is exactly the thing being defended against, so the
// rule never consults PATH and never uses command -v.
//
// The digest tool is found by trying the trusted absolute paths in
// order; the first one that passes the rule is used. There is no
// name-resolved fallback: a host whose tools live somewhere unusual
// gets an explicit error instead of a digest it cannot trust.
//
// The lists are variables so a test can point them at a fixture
// directory: the failure-injection fixtures have to replace the tool
// the probe RUNS, and after this change the tool the probe runs is the
// trusted one, not the one PATH would name.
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
	hashHelperTrustedLS = []string{
		"/usr/bin/ls",
		"/bin/ls",
		"/usr/local/bin/ls",
	}
	hashHelperTrustedAWK = []string{
		"/usr/bin/awk",
		"/bin/awk",
		"/usr/local/bin/awk",
	}
	hashHelperTrustedID = []string{
		"/usr/bin/id",
		"/bin/id",
		"/usr/local/bin/id",
	}
	hashHelperTrustedDirname = []string{
		"/usr/bin/dirname",
		"/bin/dirname",
		"/usr/local/bin/dirname",
	}
)

// hashToolReferenceOwner and hashToolCallerUID are TEST SEAMS for the
// two identities the trust rule derives from the target namespace:
// the reference principal (the owner of /) and the caller.
//
// Both are EMPTY in production, and the rule then derives the reference
// from `ls -dn /` and the caller from the pinned `id -u`. A test sets
// them to literals so it can run the rule against fixtures it owns,
// because a test cannot create files owned by another uid.
//
// The values are BAKED INTO THE GENERATED SCRIPT by the Go code. They
// are never read from the environment, so a caller cannot talk the
// probe into trusting its own files by exporting a variable.
var (
	hashToolReferenceOwner = ""
	hashToolCallerUID      = ""
)

// hashToolExtraOwners is a TEST SEAM for extra trusted owners.
//
// It is EMPTY in production, so the only trusted owner is the reference
// principal. A test sets it to the owners of its own fixtures, because a
// test cannot create a file owned by the reference principal, and it
// needs a fixture the rule will accept - to inject a hash FAILURE, or to
// model a tool owned by an unprivileged owner.
//
// It is BAKED INTO THE GENERATED SCRIPT, never read from the
// environment.
var hashToolExtraOwners = []string{}

// hashToolSetup is the shell snippet that selects and PROVES the host's
// SHA-256 tool. It runs ONCE, at the start of the probe script, and
// leaves the resolved tool in __t_run with its arguments in __t_arg.
//
// The tool - and every helper the proof needs - must be owned by the
// reference principal of the target namespace (the owner of / as the
// target namespace sees it), must not be group or other writable, and
// must live in a directory that is likewise owned and not writable by
// group or other. A writable parent lets its owner replace a child
// between the check and the exec.
//
// The snippet is POSIX sh. It uses no stat, no readlink and no test(1)
// -w or -O, none of which can answer the question portably: stat -c does
// not exist on BSD, and readlink -f is absent on macOS 12 and earlier.
// The owner and mode come from `ls -l -n -d`, whose long form puts the
// mode in field 1 and the numeric owner in field 3 on both GNU and
// BusyBox.
//
// Every literal is double quoted and every generated value goes through
// shellDoubleQuote, so the snippet stays single-quote-free.
//
// The rule FAILS CLOSED. A missing helper, an unreadable owner, a
// missing pinned id and a caller that is the reference principal all
// leave __t_run empty and make the setup fail, rather than running a
// tool that cannot be trusted. The caller then reports the ERROR
// sentinel for every path, so the drift report names the paths it could
// not hash instead of silently dropping the machine.
//
// It resolves the tool ONCE, before any file is hashed, and every later
// use is of the resolved path - so the path that was checked is the
// path that runs.
func hashToolSetup() string {
	var b strings.Builder

	// The helpers. Each is taken from an absolute path, and the first
	// one that exists is the one used; there is no PATH lookup.
	b.WriteString(`__t_setup() { `)
	for _, helper := range []struct {
		varName string
		paths   []string
		absent  string
	}{
		{"__t_ls", hashHelperTrustedLS, "no trusted ls helper found"},
		{"__t_awk", hashHelperTrustedAWK, "no trusted awk helper found"},
		{"__t_id", hashHelperTrustedID, "no trusted id helper found"},
		{"__t_dn", hashHelperTrustedDirname, "no trusted dirname helper found"},
	} {
		b.WriteString(helper.varName + `=""; for __t_c in`)
		for _, p := range helper.paths {
			b.WriteString(" " + shellDoubleQuote(p))
		}
		b.WriteString(`; do if [ -x "$__t_c" ]; then ` + helper.varName + `="$__t_c"; break; fi; done; ` +
			`if [ -z "$` + helper.varName + `" ]; then echo ` + shellDoubleQuote(helper.absent) + ` >&2; return 1; fi; `)
	}

	// The field readers. awk is used rather than cut because BusyBox cut
	// splits on runs of spaces differently from GNU cut, while awk's
	// field numbers are the same on both.
	b.WriteString(`__t_f1() { printf %s "$1" | "$__t_awk" "{print \$1}"; }; `)
	b.WriteString(`__t_f3() { printf %s "$1" | "$__t_awk" "{print \$3}"; }; `)
	b.WriteString(`__t_bit() { __t_b=$(printf %s "$1" | "$__t_awk" "{print \$1}"); printf %s "$__t_b" | "$__t_awk" -v n="$2" "{print substr(\$1,n,1)}"; }; `)

	// The reference principal: the owner of / as the target namespace
	// sees it. A test may bake a literal instead, because a test cannot
	// create files owned by another uid.
	b.WriteString(`__t_ref=` + shellDoubleQuote(hashToolReferenceOwner) + `; ` +
		`if [ -z "$__t_ref" ]; then __t_refline=$("$__t_ls" -dn / 2>/dev/null) || __t_refline=""; __t_ref=$(__t_f3 "$__t_refline"); ` +
		`if [ -z "$__t_ref" ]; then echo "cannot read the reference owner of /" >&2; return 1; fi; fi; `)

	// The caller. A pinned id is required: ${EUID} and ${UID} are
	// inherited from the environment and can be spoofed, and id is the
	// only identity the rule may trust. A test may bake a literal
	// instead, so it can model a host where the probe runs as a user
	// other than the reference principal.
	b.WriteString(`__t_caller=` + shellDoubleQuote(hashToolCallerUID) + `; ` +
		`if [ -z "$__t_caller" ]; then __t_caller=$("$__t_id" -u 2>/dev/null) || __t_caller=""; ` +
		`if [ -z "$__t_caller" ]; then echo "cannot determine the caller identity" >&2; return 1; fi; fi; ` +
		`if [ "$__t_caller" = "$__t_ref" ]; then echo "refusing: the caller owns the reference root" >&2; return 1; fi; `)

	// The owners whose files are trusted. The reference principal is
	// always one of them. hashToolExtraOwner is EMPTY in production, so
	// the production set is the reference principal alone; a test adds
	// the owner of its own fixtures, because a test cannot create a file
	// owned by the reference principal.
	b.WriteString(`__t_extra=` + shellDoubleQuote(strings.Join(hashToolExtraOwners, " ")) + `; ` +
		`__t_owner_ok() { if [ "$1" = "$__t_ref" ]; then return 0; fi; ` +
		`for __t_e in $__t_extra; do if [ "$1" = "$__t_e" ]; then return 0; fi; done; return 1; }; `)

	// Symlink resolution. ls -dn reports the link itself with its
	// target after "-> ", which is how the link chain is walked without
	// readlink. The containing directory is resolved with cd -P, so the
	// result is a physical path.
	b.WriteString(`__t_resolve() { __t_path="$1"; __t_dir=$("$__t_dn" "$__t_path"); ` +
		`__t_phys=$(CDPATH= cd -P "$__t_dir" 2>/dev/null && pwd -P) || return 1; [ -n "$__t_phys" ] || return 1; ` +
		`__t_cur="$__t_phys/${__t_path##*/}"; __t_n=0; ` +
		`while [ "$__t_n" -lt 40 ]; do __t_l=$("$__t_ls" -dn "$__t_cur" 2>/dev/null) || return 1; ` +
		`__t_m=$(__t_f1 "$__t_l"); case "$__t_m" in l*) ;; *) printf %s "$__t_cur"; return 0 ;; esac; ` +
		`__t_t=${__t_l##*-> }; [ -n "$__t_t" ] || return 1; ` +
		`case "$__t_t" in /*) __t_next="$__t_t" ;; *) __t_next="$__t_phys/$__t_t" ;; esac; ` +
		`__t_ndir=$("$__t_dn" "$__t_next"); __t_nphys=$(CDPATH= cd -P "$__t_ndir" 2>/dev/null && pwd -P) || return 1; ` +
		`[ -n "$__t_nphys" ] || return 1; __t_next="$__t_nphys/${__t_next##*/}"; ` +
		`[ "$__t_next" != "$__t_cur" ] || return 1; __t_cur="$__t_next"; __t_phys="$__t_nphys"; __t_n=$((__t_n+1)); done; return 1; }; `)

	// A directory is acceptable only if it is a directory owned by a
	// trusted owner and not writable by group or other. A writable
	// parent lets its owner replace a child between the check and the
	// exec.
	b.WriteString(`__t_dir_ok() { __t_dp="$1"; __t_dl=$("$__t_ls" -dn "$__t_dp" 2>/dev/null) || return 1; ` +
		`__t_dm=$(__t_f1 "$__t_dl"); __t_du=$(__t_f3 "$__t_dl"); ` +
		`[ -n "$__t_dm" ] && [ -n "$__t_du" ] || return 1; ` +
		`case "$__t_dm" in d*) ;; *) return 1 ;; esac; ` +
		`__t_owner_ok "$__t_du" || return 1; ` +
		`[ "$(__t_bit "$__t_dl" 6)" != "w" ] || return 1; ` +
		`[ "$(__t_bit "$__t_dl" 9)" != "w" ] || return 1; return 0; }; `)

	// The trust check for one path. On success __t_exec holds the
	// RESOLVED path, and that is the path the caller must execute.
	//
	// Each rejection writes a reason to stderr, so a test can tell
	// WHICH condition refused the tool rather than only that it did.
	b.WriteString(`__t_check() { __t_p="$1"; ` +
		`__t_res=$(__t_resolve "$__t_p") || { echo "cannot resolve: $__t_p" >&2; return 1; }; ` +
		`__t_own_l=$("$__t_ls" -dn "$__t_p" 2>/dev/null) || { echo "cannot read: $__t_p" >&2; return 1; }; ` +
		`__t_om=$(__t_f1 "$__t_own_l"); __t_ou=$(__t_f3 "$__t_own_l"); ` +
		`__t_own_r=$("$__t_ls" -dn "$__t_res" 2>/dev/null) || { echo "cannot read: $__t_res" >&2; return 1; }; ` +
		`__t_rm=$(__t_f1 "$__t_own_r"); __t_ru=$(__t_f3 "$__t_own_r"); ` +
		`[ -n "$__t_om" ] && [ -n "$__t_ou" ] && [ -n "$__t_rm" ] && [ -n "$__t_ru" ] || { echo "cannot read the owner: $__t_p" >&2; return 1; }; ` +
		`case "$__t_rm" in -*) ;; *) { echo "not a regular file: $__t_res" >&2; return 1; } ;; esac; ` +
		`__t_owner_ok "$__t_ru" || { echo "the owner is not the reference: $__t_res" >&2; return 1; }; ` +
		`__t_owner_ok "$__t_ou" || { echo "the link owner is not the reference: $__t_p" >&2; return 1; }; ` +
		`if [ "$(__t_bit "$__t_own_r" 6)" = "w" ]; then echo "group writable: $__t_res" >&2; return 1; fi; ` +
		`if [ "$(__t_bit "$__t_own_r" 9)" = "w" ]; then echo "other writable: $__t_res" >&2; return 1; fi; ` +
		`case "$__t_om" in l*) ` +
		`__t_ld=$("$__t_dn" "$__t_p"); __t_lp=$(CDPATH= cd -P "$__t_ld" 2>/dev/null && pwd -P) || { echo "cannot resolve the link directory: $__t_p" >&2; return 1; }; ` +
		`[ -n "$__t_lp" ] || { echo "cannot resolve the link directory: $__t_p" >&2; return 1; }; ` +
		`if ! __t_dir_ok "$__t_lp"; then echo "the link directory is not trusted: $__t_lp" >&2; return 1; fi ;; esac; ` +
		`if [ ! -x "$__t_res" ]; then echo "not executable: $__t_res" >&2; return 1; fi; ` +
		`__t_rd=$("$__t_dn" "$__t_res"); __t_rp=$(CDPATH= cd -P "$__t_rd" 2>/dev/null && pwd -P) || { echo "cannot resolve the directory: $__t_res" >&2; return 1; }; ` +
		`[ -n "$__t_rp" ] || { echo "cannot resolve the directory: $__t_res" >&2; return 1; }; ` +
		`if ! __t_dir_ok "$__t_rp"; then echo "the directory is not trusted: $__t_rp" >&2; return 1; fi; ` +
		`__t_exec="$__t_res"; return 0; }; `)

	// The helpers are trusted by the same rule as the digest tool. They
	// are checked before they are used, so a hijacked ls cannot decide
	// the trust question.
	b.WriteString(`for __t_h in "$__t_ls" "$__t_awk" "$__t_id" "$__t_dn"; do ` +
		`if ! __t_check "$__t_h"; then echo "untrusted helper: $__t_h" >&2; return 1; fi; done; `)

	// The digest tool. The first trusted absolute path that passes the
	// rule wins; there is no name-resolved fallback.
	b.WriteString(`__t_run=""; __t_arg=""; for __t_c in`)
	for _, p := range hashToolTrustedSHA256 {
		b.WriteString(" " + shellDoubleQuote(p))
	}
	b.WriteString(`; do if __t_check "$__t_c"; then __t_run="$__t_exec"; __t_arg=""; break; fi; done; ` +
		`if [ -z "$__t_run" ]; then for __t_c in`)
	for _, p := range hashToolTrustedShasum {
		b.WriteString(" " + shellDoubleQuote(p))
	}
	b.WriteString(`; do if __t_check "$__t_c"; then __t_run="$__t_exec"; __t_arg="-a 256"; break; fi; done; fi; ` +
		`if [ -z "$__t_run" ]; then echo "no trusted SHA-256 tool found" >&2; return 1; fi; return 0; }; `)

	return b.String()
}

func agentConfigHashScript(agent *config.AgentContract) string {
	paths := agentConfigPortablePaths(agent)
	if len(paths) == 0 {
		return ""
	}

	var script strings.Builder
	script.WriteString("set -e\n")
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
		// The path is already the probed one (agentConfigProbePath), so
		// it must not be resolved against the config dir a second time.
		expr := remotePathExpr(p)
		label := shellEscape(p)
		script.WriteString(fmt.Sprintf(
			`if [ -d %s ]; then h=$(set -o pipefail; cd %s && find . -type f -exec "$__t_run" $__t_arg {} + 2>/dev/null | LC_ALL=C sort | "$__t_run" $__t_arg | "$__t_awk" "{print \$1}") || h="ERROR"; printf '%%s\t%%s\n' %s "$h"; elif [ -f %s ]; then h=$("$__t_run" $__t_arg %s 2>/dev/null | "$__t_awk" "{print \$1}"); if [ -z "$h" ]; then h="ERROR"; fi; printf '%%s\t%%s\n' %s "$h"; else printf '%%s\t%%s\n' %s 'MISSING'; fi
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
