// Choosing a digest tool on the target, and refusing one that cannot be
// trusted.
//
// The kit teardown has to decide whether machine.env still holds the bytes
// apply wrote, and it decides that by running a digest tool ON THE TARGET.
// That makes the tool part of the decision: a digest tool that lies makes an
// operator-edited machine.env look unchanged, and the teardown deletes it.
//
// So the tool is not looked up by name. There is no PATH fallback, because
// the caller controls PATH. A candidate is used only when ALL of the
// following hold, all read as the TARGET sees them:
//
//   - it is a regular file (not a directory, not a symlink to one)
//   - its owner is the reference principal: the owner of "/" AS SEEN AT THE
//     TARGET, which is not necessarily uid 0
//   - neither group-write nor other-write is set on it
//   - the same is true of the link itself, and of EVERY directory the
//     resolution passes through
//
// Every ancestor is checked LEXICALLY, without dereferencing it, because a
// dereferencing read describes a component's TARGET and never the
// component itself. A consequence worth knowing: a candidate anywhere under
// a world-writable directory (a sticky /tmp, for instance) is refused. That
// is fail-closed and matches the intent, and it does not affect the shipped
// candidate list, whose paths live under /usr and /usr/local.
//
// Every helper command is an ABSOLUTE path, and PATH is sanitised before
// any of them runs. A rule that decides trust by asking a program it did
// not choose is a rule whose decision the policed party makes.
//
// The caller's own uid comes from a pinned absolute id, never from
// ${EUID} or ${UID}: bash inherits and re-exports those from the
// environment, so the environment would control the trust decision.
//
// Every failure is closed: if a helper is missing, if the reference
// principal cannot be read, if the caller cannot be read, or if the caller
// IS the reference principal, the rule refuses rather than guessing.
//
// This is the same rule #98 needs for its hash-tool probe.

package apply

import (
	"fmt"
	"strings"
)

// trustedDigestCandidates are the absolute paths the digest rule may use, in
// preference order. There is no PATH lookup: a name search would let the
// caller choose the program that decides whether its own file is deleted.
//
// /usr/local/bin stays in the list because a legitimate site install lives
// there, but a candidate there is subject to exactly the same ownership and
// mode checks as one in /usr/bin. A candidate that fails a check is skipped,
// not silently accepted.
var trustedDigestCandidates = []string{
	"/usr/bin/sha256sum",
	"/bin/sha256sum",
	"/usr/local/bin/sha256sum",
	"/usr/bin/shasum",
	"/bin/shasum",
	"/usr/local/bin/shasum",
}

// trustedFileHelpers returns the shell snippet that pins the file-mutating
// commands the kit teardown uses, so a program planted on PATH cannot
// decide what the teardown deletes.
//
// The digest tool chooses WHICH file to delete; these commands decide
// WHETHER to delete it. A lying rm would delete an operator-edited
// machine.env whatever the digest said, so the digest check alone would not
// save the file.
//
// Every helper is an absolute path, and each one that is missing fails the
// teardown closed: without rm the teardown cannot remove the landing, and
// it must say so rather than pretend it did.
func trustedFileHelpers() string {
	var b strings.Builder
	for _, name := range []string{"rm", "mv", "grep", "rmdir"} {
		fmt.Fprintf(&b, "stratum_%s=''\n", name)
		fmt.Fprintf(&b, "for stratum_cand in /usr/bin/%s /bin/%s; do if [ -z \"$stratum_%s\" ] && [ -x \"$stratum_cand\" ]; then stratum_%s=\"$stratum_cand\"; fi; done\n",
			name, name, name, name)
	}
	b.WriteString(`case "$stratum_rm" in
  "") printf '%s\n' '[warn] no rm helper; leaving the kit landing in place' >&2; exit 127 ;;
esac
case "$stratum_mv" in
  "") printf '%s\n' '[warn] no mv helper; leaving the kit landing in place' >&2; exit 127 ;;
esac
case "$stratum_grep" in
  "") printf '%s\n' '[warn] no grep helper; leaving the kit landing in place' >&2; exit 127 ;;
esac
case "$stratum_rmdir" in
  "") printf '%s\n' '[warn] no rmdir helper; leaving the kit landing in place' >&2; exit 127 ;;
esac
`)
	return b.String()
}

// trustedDigestShell returns the shell snippet that sets $actual to the
// SHA-256 digest of the file at path, or leaves $actual empty when no
// digest tool can be trusted.
//
// path must already be a shell fragment that expands to the file's name -
// double quotes around it, so $HOME expands and the name stays one word.
//
// The snippet never exits the surrounding script: a teardown that cannot
// verify must leave the file in place, not abort the whole uninstall.
func trustedDigestShell(path string) string {
	return "actual=$(" + trustedDigestCall(path) + ") || actual=''; "
}

// trustedDigestCall returns the command substitution that prints the
// SHA-256 digest of the file at path, and nothing else. It prints nothing
// and fails when no candidate is trustworthy.
//
// path must already be a shell fragment that expands to the file's name.
func trustedDigestCall(path string) string {
	return "stratum_digest " + path + " 2>/dev/null"
}

// trustedDigestRule returns the shell that defines the stratum_digest
// function. It defines it rather than running it so the caller can decide
// what to do when no tool is trusted.
//
// The function takes one argument, the file to digest, and prints the
// digest. It prints nothing and returns non-zero when no candidate is
// trustworthy.
//
// candidates are the absolute paths the rule may use, in preference order.
// The parameter exists so a test can point the rule at a scratch directory
// and exercise the owner and mode checks for real; production always passes
// trustedDigestCandidates.
func trustedDigestRule(candidates []string) string {
	var b strings.Builder
	b.WriteString("\n")
	for _, name := range []string{"ls", "awk", "readlink", "dirname", "id"} {
		fmt.Fprintf(&b, "stratum_%s=/usr/bin/%s; [ -x \"$stratum_%s\" ] || stratum_%s=/bin/%s\n",
			name, name, name, name, name)
	}
	b.WriteString(`# The mode field of "ls -dn" starts with a type character and then nine
# permission characters. Group-write is position 6 and other-write is
# position 9, counting the type character as position 1.
#
# The field can carry a SUFFIX after the permissions: ls prints "+" when
# the file has an ACL and "." when it has a SELinux context but no ACL.
# The permissions are therefore read by POSITION, and the field is first
# cut to its first ten characters. Stripping a fixed number of characters
# from the end would shift every position when a suffix is present.
stratum_mode_field() {
  # The first ten characters of the field.
  printf '%s' "${1%"${1#??????????}"}"
}
stratum_type() {
  # Position 1.
  printf '%s' "${1%"${1#?}"}"
}
stratum_group_write() {
  # Position 6.
  stratum_m=$(stratum_mode_field "$1")
  stratum_m=${stratum_m#?????}
  printf '%s' "${stratum_m%"${stratum_m#?}"}"
}
stratum_other_write() {
  # Position 9.
  stratum_m=$(stratum_mode_field "$1")
  stratum_m=${stratum_m#????????}
  printf '%s' "${stratum_m%"${stratum_m#?}"}"
}
# The owner of a path that is NOT a symlink. For a symlink this is the
# owner of the link, which is what the rule checks for the link itself.
stratum_link_owner() {
  "$stratum_ls" -dn "$1" 2>/dev/null | "$stratum_awk" 'NR==1{print $3}'
}
# A path COMPONENT is trustworthy when it is owned by the reference
# principal and, if it is a real directory, has neither write bit set.
#
# The read is NOT dereferencing, because this describes the component as
# the kernel sees it. A dereferencing read on a symlink would describe
# the link's TARGET and never the link itself, so the link would go
# unchecked.
#
# A symlink's write bits are always set (lrwxrwxrwx) and mean nothing, so
# only the owner is checked for one. What decides whether a link can be
# repointed is the directory that holds it, and that directory is a real
# directory and is checked on its own turn.
stratum_component_ok() {
  stratum_line=$("$stratum_ls" -dn "$1" 2>/dev/null) || return 1
  stratum_mode=${stratum_line%% *}
  stratum_owner=$(printf '%s\n' "$stratum_line" | "$stratum_awk" 'NR==1{print $3}')
  [ -n "$stratum_mode" ] && [ -n "$stratum_owner" ] || return 1
  [ "$stratum_owner" = "$stratum_ref" ] || return 1
  case "$(stratum_type "$stratum_mode")" in
    d)
      [ "$(stratum_group_write "$stratum_mode")" != w ] || return 1
      [ "$(stratum_other_write "$stratum_mode")" != w ] || return 1
      ;;
    l) ;;
    *) return 1 ;;
  esac
  return 0
}
# A directory is trustworthy when it is a directory owned by the reference
# principal with neither write bit set. This read DOES dereference: it
# describes the directory the kernel ends up in, after any link has been
# followed.
stratum_dir_ok() {
  stratum_line=$("$stratum_ls" -Ldn "$1" 2>/dev/null) || return 1
  stratum_mode=${stratum_line%% *}
  stratum_owner=$(printf '%s\n' "$stratum_line" | "$stratum_awk" 'NR==1{print $3}')
  [ -n "$stratum_mode" ] && [ -n "$stratum_owner" ] || return 1
  [ "$(stratum_type "$stratum_mode")" = d ] || return 1
  [ "$stratum_owner" = "$stratum_ref" ] || return 1
  [ "$(stratum_group_write "$stratum_mode")" != w ] || return 1
  [ "$(stratum_other_write "$stratum_mode")" != w ] || return 1
  return 0
}
# The tool itself is trustworthy when the object it resolves to is a regular
# file owned by the reference principal with neither write bit set. This
# read DOES dereference, because it describes the object that will run.
stratum_tool_ok() {
  stratum_line=$("$stratum_ls" -Ldn "$1" 2>/dev/null) || return 1
  stratum_mode=${stratum_line%% *}
  stratum_owner=$(printf '%s\n' "$stratum_line" | "$stratum_awk" 'NR==1{print $3}')
  [ -n "$stratum_mode" ] && [ -n "$stratum_owner" ] || return 1
  [ "$(stratum_type "$stratum_mode")" = - ] || return 1
  [ "$stratum_owner" = "$stratum_ref" ] || return 1
  [ "$(stratum_group_write "$stratum_mode")" != w ] || return 1
  [ "$(stratum_other_write "$stratum_mode")" != w ] || return 1
  return 0
}
# Check every ANCESTOR of a path, from the directory that holds it up
# to /.
#
# The walk is lexical: it never dereferences a component, so each
# component is checked as the kernel sees it. A symlinked ancestor is
# checked as a symlink - its owner must be the reference principal - and
# the real directory holding that link is a component in its own right
# and is checked on the next turn.
#
# Every ancestor is a trust boundary. A caller who owns any directory on
# this path can replace what is below it. The rule cannot call a deeper
# directory trustworthy while an ancestor above it is not.
stratum_ancestors_ok() {
  stratum_a=$("$stratum_dirname" "$1")
  [ -n "$stratum_a" ] || return 1
  stratum_n=0
  while [ -n "$stratum_a" ] && [ "$stratum_a" != / ]; do
    stratum_n=$((stratum_n + 1))
    [ "$stratum_n" -le 64 ] || return 1
    stratum_component_ok "$stratum_a" || return 1
    stratum_a=$("$stratum_dirname" "$stratum_a")
    [ -n "$stratum_a" ] || return 1
  done
  stratum_component_ok / || return 1
  return 0
}
# Print every directory the resolution passes through, then the resolved
# file. A plain one-level readlink in a loop: no GNU-only readlink -f.
#
# The walk is COMPONENT BY COMPONENT, the way the kernel resolves a path.
# Following the last symlink only is not enough: a path can hold a
# symlink in the MIDDLE, and the directory the link points at is then
# the directory the kernel ends up in. If that directory is not
# inspected, a caller who owns it can replace what is below it.
#
# So each component is resolved in turn, and the directory the component
# lives in is printed before the component is followed.
stratum_resolve() {
  stratum_p=$1
  stratum_d=$("$stratum_dirname" "$stratum_p")
  printf 'D %s\n' "$stratum_d"
  stratum_n=0
  while [ -L "$stratum_p" ]; do
    stratum_n=$((stratum_n + 1))
    [ "$stratum_n" -le 40 ] || return 1
    stratum_t=$("$stratum_readlink" "$stratum_p" 2>/dev/null) || return 1
    [ -n "$stratum_t" ] || return 1
    case "$stratum_t" in
      /*) stratum_p=$stratum_t ;;
      *)  stratum_p=$stratum_d/$stratum_t ;;
    esac
    stratum_d=$("$stratum_dirname" "$stratum_p")
    printf 'D %s\n' "$stratum_d"
  done
  printf 'F %s\n' "$stratum_p"
}
`)
	b.WriteString(trustedResolveShell())
	b.WriteString(`
stratum_digest() {
  stratum_path=$1
  # Every helper above is absolute and PATH is sanitised, so no helper the
  # decision depends on can be chosen by the caller.
  if [ ! -x "$stratum_ls" ] || [ ! -x "$stratum_awk" ] || [ ! -x "$stratum_readlink" ] \
     || [ ! -x "$stratum_dirname" ] || [ ! -x "$stratum_id" ]; then
    return 127
  fi
  PATH=/usr/bin:/bin
  export PATH
  # A loader variable is not reached through PATH, so pinning the helper
  # does not stop it. LD_PRELOAD makes the dynamic loader run a library
  # the caller chose BEFORE the helper starts, and that library can
  # change what stat reports - which is exactly the field every owner
  # check in this rule reads. The loader variables are therefore cleared
  # before any helper runs. They are unset rather than set to empty,
  # because a loader reads the variable and acts on it if it is present.
  unset LD_PRELOAD LD_LIBRARY_PATH LD_AUDIT LD_ORIGIN_PATH
  # The same hole exists for the INTERPRETER of a candidate. One of the
  # candidates is a PERL SCRIPT, and perl reads PERL5LIB into @INC and
  # PERL5OPT as command line switches, before the script runs. A caller
  # who plants a module there owns the output: with a Digest::SHA on
  # PERL5LIB, shasum prints whatever the caller wants instead of a
  # digest. These are unset for the same reason and in the same place.
  unset PERL5LIB PERL5OPT PERLLIB PERL5SHELL
  # A shell that starts helpers through a function or an alias would reach
  # the caller's definition instead of the pinned path, so the shell is
  # told not to read the startup files.
  stratum_ref=$("$stratum_ls" -Ldn / 2>/dev/null | "$stratum_awk" 'NR==1{print $3}')
  if [ -z "$stratum_ref" ]; then
    return 127
  fi
  stratum_caller=$("$stratum_id" -u 2>/dev/null)
  if [ -z "$stratum_caller" ]; then
    return 127
  fi
  # The reference principal owns the trusted tools. A caller who IS that
  # principal is refused: that principal can rewrite any of them, so their
  # content proves nothing about who wrote them.
  if [ "$stratum_caller" = "$stratum_ref" ]; then
    return 127
  fi
`)
	b.WriteString("  for stratum_c in \\\n")
	for _, c := range candidates {
		fmt.Fprintf(&b, "  %s \\\n", shellQuote(c))
	}
	b.WriteString(`  ; do
    [ -x "$stratum_c" ] || continue
    # Every ancestor of the candidate is checked, lexically and WITHOUT
    # dereferencing. A caller who owns any directory on this path can
    # replace what is below it, and the kernel resolves the candidate
    # lexically at exec time, so an unchecked ancestor is enough to make
    # the exec point at a different program than the one inspected.
    stratum_ancestors_ok "$stratum_c" || continue
    # The link's own owner: meaningful, so it is checked.
    [ "$(stratum_link_owner "$stratum_c")" = "$stratum_ref" ] || continue
    stratum_chain=$(stratum_resolve "$stratum_c") || continue
    stratum_real=''
    stratum_bad=0
    while IFS= read -r stratum_row; do
      case "$stratum_row" in
        'F '*) stratum_real=${stratum_row#F } ;;
        'D '*) stratum_dir_ok "${stratum_row#D }" || { stratum_bad=1; break; } ;;
      esac
    done <<EOF
$stratum_chain
EOF
    [ "$stratum_bad" = 0 ] || continue
    [ -n "$stratum_real" ] || continue
    # The object the link points at must also be a trusted regular file.
    # A link owned by the reference principal whose target is not is just
    # another way for someone else to supply the program.
    stratum_tool_ok "$stratum_real" || continue
    # Every directory the KERNEL ends up in is checked. The kernel
    # resolves a path component by component, so a symlink in the middle
    # of the path puts the kernel in the directory the link points at.
    # Checking only the lexical ancestors of the target misses that
    # directory, and a caller who owns it can replace what is below it.
    # The resolved path has no symlink left in it, so its directory
    # chain is the kernel's chain and every one of them is checked.
    stratum_resolved=$(stratum_resolve_path "$stratum_c") || continue
    [ -n "$stratum_resolved" ] || continue
    stratum_bad=0
    while IFS= read -r stratum_row; do
      case "$stratum_row" in
        'D '*) stratum_dir_ok "${stratum_row#D }" || { stratum_bad=1; break; } ;;
      esac
    done <<EOF
$(stratum_dir_chain "$stratum_resolved")
EOF
    [ "$stratum_bad" = 0 ] || continue
    # The object the kernel will open is the RESOLVED path, and it must
    # be the trusted regular file the checks above described.
    [ "$stratum_resolved" = "$stratum_real" ] || stratum_tool_ok "$stratum_resolved" || continue
    # Run the CANDIDATE, not the resolved path. On a system where the tool
    # is a symlink to a multi-call binary - Alpine's sha256sum is a link to
    # busybox or coreutils - running the resolved path loses the applet
    # dispatch and the tool no longer computes a SHA-256 at all. The link
    # itself is trusted (its owner is the reference principal and its
    # directory is not writable by anyone else) and its target is trusted
    # by the check above, so the kernel resolves the same object the rule
    # just inspected. The digest is the first field of the tool's output; it
    # is split with parameter expansion so no further helper is consulted.
    case "$stratum_c" in
      */sha256sum) stratum_out=$("$stratum_c" "$stratum_path" 2>/dev/null) || continue ;;
      */shasum)    stratum_out=$("$stratum_c" -a 256 "$stratum_path" 2>/dev/null) || continue ;;
      *) continue ;;
    esac
    stratum_value=${stratum_out%% *}
    [ -n "$stratum_value" ] || continue
    printf '%s\n' "$stratum_value"
    return 0
  done
  return 1
}
`)
	return b.String()
}
