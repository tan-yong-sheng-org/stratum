package apply

// The owner and mode checks the trust rule makes on the target.
//
// Every check here answers one question: can a caller who is not the
// reference principal change what the rule is about to read or run?
//
// The answers are read from the FILESYSTEM, so the reads must not be
// influenced by the caller. The helpers are therefore absolute paths,
// and the rule sanitises PATH before any of them runs.
//
// The checks use POSIX primitives only: "ls -dn" for a path and
// "ls -Ldn" for the object a path resolves to. There is no "stat -c",
// which is not on BSD or macOS, and no "readlink -f", which is GNU
// only.
//
// The shell lives here rather than in the rule file so both stay
// within the repository's per-file size limit, and so the checks can
// be read, and tested, on their own.

import "strings"

// ownerShell is the shell that defines the filesystem checks:
// stratum_mode_field, stratum_type, stratum_group_write,
// stratum_other_write, stratum_link_owner, stratum_component_ok,
// stratum_dir_ok, stratum_tool_ok, stratum_ancestors_ok and
// stratum_resolve.
const ownerShell = `# The mode field of "ls -dn" starts with a type character and then nine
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
# The SUFFIX of a mode field: the character ls puts after the permissions.
#
# A "+" means the object carries an EXTENDED ACL. An ACL can grant the
# invoking user write access even when the mode bits say nobody may
# write, so a mode-bit check alone does not decide who can change the
# object. The suffix is therefore read separately, and an ACL-marked
# object is refused rather than trusted on the strength of its mode bits.
#
# A "." means an SELinux context but no ACL. The mode bits are the whole
# story there, so "." is not a reason to refuse.
stratum_mode_acl() {
  stratum_m=$1
  stratum_m=${stratum_m#??????????}
  printf '%s' "$stratum_m"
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
  # An extended ACL can grant the invoking user write access that the
  # mode bits do not show, so an ACL-marked object is refused. The mode
  # bits below cannot answer the question on their own.
  [ "$(stratum_mode_acl "$stratum_mode")" != + ] || return 1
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
  # An extended ACL can grant the invoking user write access that the
  # mode bits do not show, so an ACL-marked directory is refused.
  [ "$(stratum_mode_acl "$stratum_mode")" != + ] || return 1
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
  # An extended ACL can grant the invoking user write access that the
  # mode bits do not show. The tool is what decides whether machine.env
  # is deleted, so a tool the caller can rewrite is not a tool.
  [ "$(stratum_mode_acl "$stratum_mode")" != + ] || return 1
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
`

// trustedOwnerShell returns the shell that defines the filesystem
// checks.
func trustedOwnerShell() string {
	var b strings.Builder
	b.WriteString(ownerShell)
	return b.String()
}
