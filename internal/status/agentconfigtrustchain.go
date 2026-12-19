package status

import "strings"

// The independent metadata reads the trust rule cross-checks.
//
// ls -dn is the primary metadata read, but a compromised ls can
// certify itself: it reports the owner of / and then reports the same
// owner for every file it is asked about. The rule therefore never
// trusts one read. Every owner and mode decision is confirmed by an
// INDEPENDENT primitive that must agree:
//
//   - stat reports the numeric owner and the octal permission bits.
//     Its syntax differs between GNU (-c) and BSD (-f), so the working
//     form is probed once and then pinned.
//   - find's -user predicate is evaluated by find against the kernel's
//     own lstat, and find never follows a symlink, so it confirms the
//     owner of a link itself rather than of its target.
//   - the shell's test builtins ([ -f ], [ -d ], [ -L ]) are kernel
//     stat calls made by the shell itself, so the object type cannot be
//     invented by either metadata helper.
//
// A disagreement between any two of them fails closed.
//
// The ancestor walk checks EVERY directory the kernel can end up in:
// each ancestor of the original path, taken lexically without
// dereferencing, and each ancestor of the resolved path, which has no
// symlink left in it. A caller who owns any directory on either chain
// can replace what is below it between the check and the exec.
func hashToolTrustChainShell() string {
	var b strings.Builder

	// Probe the stat syntax once. GNU stat takes -c, BSD stat takes
	// -f; the two are mutually exclusive, so the first form that
	// answers on / is the one the host has. A host with neither fails
	// closed.
	b.WriteString(`__t_statfmt=; ` +
		`if [ -n "$__t_stat" ]; then ` +
		`if "$__t_stat" -c %u:%a / >/dev/null 2>&1; then __t_statfmt=g; ` +
		`elif "$__t_stat" -f %u:%Lp / >/dev/null 2>&1; then __t_statfmt=b; fi; fi; ` +
		`if [ -z "$__t_statfmt" ]; then echo "no usable stat helper found" >&2; return 1; fi; `)

	// __t_kind prints the object type from the shell's own builtins,
	// which are kernel stat calls. -L is tested first because -f and
	// -d follow a symlink and would describe the target, not the link.
	b.WriteString(`__t_kind() { if [ -L "$1" ]; then printf l; elif [ -f "$1" ]; then printf f; elif [ -d "$1" ]; then printf d; else printf o; fi; }; `)

	// __t_stat_meta sets __t_su (owner), __t_sgw and __t_sow (group and
	// other write, w or -) from stat. The permission field is read from
	// the LAST three octal digits, so a setuid or sticky prefix cannot
	// shift the group and other positions.
	b.WriteString(`__t_stat_meta() { __t_su=""; __t_sgw=-; __t_sow=-; ` +
		`case "$__t_statfmt" in ` +
		`g) __t_sm=$("$__t_stat" -c %u:%a "$1" 2>/dev/null) || return 1 ;; ` +
		`*) __t_sm=$("$__t_stat" -f %u:%Lp "$1" 2>/dev/null) || return 1 ;; esac; ` +
		`[ -n "$__t_sm" ] || return 1; ` +
		`case "$__t_sm" in *:*) ;; *) return 1 ;; esac; ` +
		`__t_su=${__t_sm%%:*}; __t_sa=${__t_sm##*:}; ` +
		`[ -n "$__t_su" ] && [ -n "$__t_sa" ] || return 1; ` +
		`__t_o=$__t_sa; while [ ${#__t_o} -gt 3 ]; do __t_o=${__t_o#?}; done; ` +
		`while [ ${#__t_o} -lt 3 ]; do __t_o="0$__t_o"; done; ` +
		`__t_go=${__t_o#?}; __t_gd=${__t_go%"${__t_go#?}"}; __t_od=${__t_o#??}; ` +
		`case "$__t_gd" in 2|3|6|7) __t_sgw=w ;; esac; ` +
		`case "$__t_od" in 2|3|6|7) __t_sow=w ;; esac; return 0; }; `)

	// __t_xcheck confirms one ls -dn reading against the independent
	// primitives. $1 is the path, $2 the mode field and $3 the numeric
	// owner from that reading. It returns 1 on any disagreement, so a
	// helper that misreports itself or another file is refused.
	//
	// The owner is confirmed by find's -user predicate, which find
	// evaluates against the kernel's own lstat and never follows, so
	// it also confirms the owner of a link itself. find is used only
	// for files and links: on a directory it would walk the whole
	// tree, and a directory's owner is already confirmed by stat.
	//
	// A symlink's permission bits are always rwxrwxrwx and mean
	// nothing, so only its owner is cross-checked; a regular file or
	// directory gets the full owner and mode agreement.
	b.WriteString(`__t_xcheck() { __t_mp="$1"; __t_mm="$2"; __t_mu="$3"; ` +
		`__t_k=$(__t_kind "$__t_mp"); case "$__t_k" in l|f|d) ;; *) return 1 ;; esac; ` +
		`case "$__t_mm" in *+) return 1 ;; esac; ` +
		`case "$__t_mm" in -*) [ "$__t_k" = f ] || return 1 ;; d*) [ "$__t_k" = d ] || return 1 ;; l*) [ "$__t_k" = l ] || return 1 ;; *) return 1 ;; esac; ` +
		`if [ "$__t_k" != d ]; then [ -n "$("$__t_find" "$__t_mp" -user "$__t_mu" 2>/dev/null)" ] || return 1; fi; ` +
		`if [ "$__t_k" != l ]; then __t_stat_meta "$__t_mp" || return 1; ` +
		`[ "$__t_su" = "$__t_mu" ] || return 1; ` +
		`__t_lgw=-; [ "$(__t_bit "$__t_mm" 6)" = "w" ] && __t_lgw=w; ` +
		`__t_low=-; [ "$(__t_bit "$__t_mm" 9)" = "w" ] && __t_low=w; ` +
		`[ "$__t_sgw" = "$__t_lgw" ] || return 1; [ "$__t_sow" = "$__t_low" ] || return 1; fi; ` +
		`return 0; }; `)

	// __t_component_ok accepts one ancestor component: a directory
	// owned by a trusted owner with neither write bit set, or a
	// symlink owned by a trusted owner. Anything else - a regular
	// file, a socket, an owner outside the trusted set - is refused.
	b.WriteString(`__t_component_ok() { __t_cp="$1"; ` +
		`__t_cl=$("$__t_ls" -dn "$__t_cp" 2>/dev/null) || return 1; ` +
		`__t_cm=$(__t_f1 "$__t_cl"); __t_cu=$(__t_f3 "$__t_cl"); ` +
		`[ -n "$__t_cm" ] && [ -n "$__t_cu" ] || return 1; ` +
		`case "$__t_cm" in *+) return 1 ;; esac; ` +
		`__t_xcheck "$__t_cp" "$__t_cm" "$__t_cu" || return 1; ` +
		`__t_owner_ok "$__t_cu" || return 1; ` +
		`case "$__t_cm" in d*) ` +
		`[ "$(__t_bit "$__t_cl" 6)" != "w" ] || return 1; ` +
		`[ "$(__t_bit "$__t_cl" 9)" != "w" ] || return 1 ;; ` +
		`l*) ;; *) return 1 ;; esac; return 0; }; `)

	// __t_ancestors_ok walks every ancestor of a path, from the
	// directory that holds it up to and including /. The walk is
	// lexical and never dereferences, so each component is checked as
	// the kernel sees it; a symlinked ancestor is checked as a symlink
	// and the real directory it points at is a component of the
	// resolved path's own chain.
	b.WriteString(`__t_ancestors_ok() { __t_a=$("$__t_dn" "$1"); [ -n "$__t_a" ] || return 1; __t_n=0; ` +
		`while [ -n "$__t_a" ] && [ "$__t_a" != / ]; do __t_n=$((__t_n+1)); [ "$__t_n" -le 64 ] || return 1; ` +
		`__t_component_ok "$__t_a" || return 1; __t_a=$("$__t_dn" "$__t_a"); [ -n "$__t_a" ] || return 1; done; ` +
		`__t_component_ok / || return 1; return 0; }; `)

	return b.String()
}
