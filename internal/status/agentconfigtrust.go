package status

import "strings"

// The trust rule for the host's SHA-256 tool.
//
// A name-resolved sha256sum is whatever the caller's PATH finds first,
// and the PATH is not always the operator's:
// config/components/magpie/install.sh prepends $HOME/.local/bin, which
// the operator owns, and the probe runs as the invoking user. A tool
// found that way reports whatever it likes, so the digest it produces
// is the digest the tool wanted, not the digest of the file.
//
// The rule is OWNER AND CONTAINMENT. The tool - and every helper the
// proof needs - must be owned by the reference principal of the target
// namespace (the owner of / as the target namespace sees it), must not
// be group or other writable, and must live in a directory that is
// likewise owned and not writable by group or other. A writable parent
// lets its owner replace a child between the check and the exec.
//
// The rule FAILS CLOSED. If no candidate passes, the probe reports
// ERROR for every path instead of hashing with a tool it could not
// vouch for.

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
	// find and sort are part of the directory-hash pipeline, so they
	// carry the same trust as the digest tool itself. A PATH-resolved
	// find or sort can emit constant output, which makes every
	// directory hash identical and hides real drift.
	hashHelperTrustedFind = []string{
		"/usr/bin/find",
		"/bin/find",
		"/usr/local/bin/find",
	}
	hashHelperTrustedSort = []string{
		"/usr/bin/sort",
		"/bin/sort",
		"/usr/local/bin/sort",
	}
	// stat is the independent metadata read the trust rule cross-checks
	// ls against. Without it the rule cannot confirm an owner or mode
	// reading, so it fails closed.
	hashHelperTrustedSTAT = []string{
		"/usr/bin/stat",
		"/bin/stat",
		"/usr/local/bin/stat",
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
// The snippet is POSIX sh. It uses no readlink and no test(1) -w or
// -O, neither of which can answer the question portably: readlink -f is
// absent on macOS 12 and earlier, and test(1) -w answers for the
// caller, not the reference principal. The owner and mode come from
// `ls -l -n -d`, whose long form puts the mode in field 1 and the
// numeric owner in field 3 on both GNU and BusyBox; stat is used only
// as an independent cross-check, with its GNU (-c) and BSD (-f) forms
// probed once and then pinned (see hashToolTrustChainShell).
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
		{"__t_id", hashHelperTrustedID, "no trusted id helper found"},
		{"__t_dn", hashHelperTrustedDirname, "no trusted dirname helper found"},
		{"__t_find", hashHelperTrustedFind, "no trusted find helper found"},
		{"__t_sort", hashHelperTrustedSort, "no trusted sort helper found"},
		{"__t_stat", hashHelperTrustedSTAT, "no trusted stat helper found"},
	} {
		b.WriteString(helper.varName + `=""; for __t_c in`)
		for _, p := range helper.paths {
			b.WriteString(" " + shellDoubleQuote(p))
		}
		b.WriteString(`; do if [ -x "$__t_c" ]; then ` + helper.varName + `="$__t_c"; break; fi; done; ` +
			`if [ -z "$` + helper.varName + `" ]; then echo ` + shellDoubleQuote(helper.absent) + ` >&2; return 1; fi; `)
	}

	// The field readers.
	//
	// These parse the `ls` output with shell built-ins, NOT with awk.
	// The trust rule has to decide whether the awk it is validating is
	// trustworthy, so it cannot let that same awk parse the answer:
	// an awk that reports owner 0 for everything would decide that every
	// helper is trusted, and would then be the tool that runs. Parsing
	// with the shell removes the tool from its own verdict.
	//
	// The long form of `ls -n` puts the mode in field 1 and the numeric
	// owner in field 3 on both GNU and BusyBox. The fields are split on
	// single spaces with globbing off, so a name containing spaces or
	// a wildcard cannot shift the fields.
	b.WriteString(`__t_parse() { __t_ifs_saved=$IFS; IFS=" "; set -f; set -- $1; set +f; IFS=$__t_ifs_saved; __t_mode=$1; __t_links=$2; __t_uid=$3; }; `)
	b.WriteString(`__t_f1() { __t_parse "$1"; printf %s "$__t_mode"; }; `)
	b.WriteString(`__t_f3() { __t_parse "$1"; printf %s "$__t_uid"; }; `)
	// __t_bit prints the nth character of the mode string. The mode is
	// always ten characters: a type char, a permission char per class,
	// and the setuid, setgid and sticky bits.
	b.WriteString(`__t_bit() { __t_parse "$1"; __t_cs=$__t_mode; __t_cn=$2; while [ "$__t_cn" -gt 1 ]; do __t_cs=${__t_cs#?}; __t_cn=$((__t_cn-1)); done; printf %s "${__t_cs%"${__t_cs#?}"}"; }; `)

	// __t_first prints the first whitespace-separated field of its
	// argument. It replaces awk in the digest pipeline for the same
	// reason as the field readers: the tool that parses the output must
	// not be one of the tools whose trust is being decided.
	//
	// It takes the text as an ARGUMENT rather than reading stdin: in the
	// directory pipeline it runs after a pipe, where stdin is already
	// the end of the pipeline, not the digest.
	b.WriteString(`__t_first() { __t_rest=""; __t_first_field=""; read -r __t_first_field __t_rest <<EOF
$1
EOF
printf %s "$__t_first_field"; }; `)

	// The independent metadata reads and the ancestor walk. These are
	// defined before the reference owner is read, because the reference
	// owner itself is cross-checked against them: ls alone must not be
	// able to certify the owner of / and then certify itself.
	b.WriteString(hashToolTrustChainShell())

	// The reference principal: the owner of / as the target namespace
	// sees it. A test may bake a literal instead, because a test cannot
	// create files owned by another uid.
	//
	// The ls reading is confirmed by stat: a compromised ls that
	// reports a chosen owner for / is caught here, before it can
	// certify anything else.
	b.WriteString(`__t_ref=` + shellDoubleQuote(hashToolReferenceOwner) + `; ` +
		`if [ -z "$__t_ref" ]; then __t_refline=$("$__t_ls" -dn / 2>/dev/null) || __t_refline=""; __t_ref=$(__t_f3 "$__t_refline"); ` +
		`if [ -z "$__t_ref" ]; then echo "cannot read the reference owner of /" >&2; return 1; fi; ` +
		`__t_stat_meta / || { echo "cannot read the reference owner of /" >&2; return 1; }; ` +
		`[ "$__t_su" = "$__t_ref" ] || { echo "cannot read the reference owner of /" >&2; return 1; }; fi; `)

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
		`case "$__t_dm" in *+) return 1 ;; esac; ` +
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
		// The ls readings are confirmed by the independent primitives:
		// find's owner predicate, stat's owner and mode, and the
		// shell's own type builtins. A helper that misreports itself
		// or another file disagrees with at least one of them.
		`__t_xcheck "$__t_res" "$__t_rm" "$__t_ru" || { echo "the resolved file is not trusted: $__t_res" >&2; return 1; }; ` +
		`__t_xcheck "$__t_p" "$__t_om" "$__t_ou" || { echo "the path is not trusted: $__t_p" >&2; return 1; }; ` +
		// Every ancestor of the original path and of the resolved
		// path is a trust boundary: a caller who owns any directory on
		// either chain can replace what is below it before the exec.
		`__t_ancestors_ok "$__t_p" || { echo "an ancestor directory is not trusted: $__t_p" >&2; return 1; }; ` +
		`__t_ancestors_ok "$__t_res" || { echo "an ancestor directory is not trusted: $__t_res" >&2; return 1; }; ` +
		`__t_exec="$__t_res"; return 0; }; `)

	// The helpers are trusted by the same rule as the digest tool. They
	// are checked before they are used, so a hijacked ls cannot decide
	// the trust question.
	b.WriteString(`for __t_h in "$__t_ls" "$__t_id" "$__t_dn" "$__t_find" "$__t_sort" "$__t_stat"; do ` +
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
