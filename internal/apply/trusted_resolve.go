package apply

// The path resolution the trust rule performs on the target.
//
// The rule inspects a candidate the way the KERNEL inspects it: component
// by component, following a symlink wherever it appears. Following only
// the LAST symlink is not enough, because a path can hold a symlink in
// the MIDDLE, and the kernel then enters the directory the link points
// at. A directory that is never inspected is a directory whose owner can
// replace what is below it.
//
// The resolution produces a path with no symlink left in it, and the
// directory chain of THAT path is the chain the kernel walks. Every
// directory on it is checked.
//
// The helpers are shell functions because the rule runs on the target,
// where no other language is guaranteed. They use absolute paths for
// their own helpers, so PATH cannot decide what they read.

import "strings"

// resolveShell is the shell that defines the resolution helpers:
// stratum_resolve_path and stratum_dir_chain.
//
// stratum_resolve_path prints the resolved path. stratum_dir_chain prints
// one "D " line per directory of a path, from the one holding the file
// up to the root.
//
// They live in their own file so the rule file stays within the
// repository's per-file size limit, and so the resolution can be read,
// and tested, on its own.
const resolveShell = `# Resolve a path the way the KERNEL resolves it: component by component,
# following a symlink wherever it appears, not only at the end.
#
# Following only the LAST symlink is not enough. A path can hold a
# symlink in the MIDDLE, and the kernel then enters the directory the
# link points at. If that directory is never inspected, a caller who
# owns it can replace what is below it.
#
# The output is the resolved path, with no symlink left in it.
stratum_resolve_path() {
  stratum_out=
  stratum_q=$1
  stratum_n=0
  while [ -n "$stratum_q" ]; do
    stratum_n=$((stratum_n + 1))
    [ "$stratum_n" -le 64 ] || return 1
    # A leading slash is the root, not a component.
    case "$stratum_q" in
      /*) stratum_q=${stratum_q#/} ;;
    esac
    [ -n "$stratum_q" ] || break
    # The first component of what is left, and the rest.
    case "$stratum_q" in
      */*) stratum_comp=${stratum_q%%/*}; stratum_rest=${stratum_q#*/} ;;
      *)   stratum_comp=$stratum_q; stratum_rest= ;;
    esac
    case "$stratum_comp" in
      .) stratum_q=$stratum_rest; continue ;;
      ..)
        if [ -n "$stratum_out" ]; then
          stratum_out=$("$stratum_dirname" "$stratum_out")
        fi
        stratum_q=$stratum_rest
        continue ;;
    esac
    if [ -z "$stratum_out" ]; then
      stratum_cand=/$stratum_comp
    else
      stratum_cand=$stratum_out/$stratum_comp
    fi
    if [ -L "$stratum_cand" ]; then
      # A link is followed where it stands. An absolute target restarts
      # the walk from the root; a relative one is read from the
      # directory that holds the link.
      stratum_t=$("$stratum_readlink" "$stratum_cand" 2>/dev/null) || return 1
      [ -n "$stratum_t" ] || return 1
      case "$stratum_t" in
        /*)
          stratum_out=
          stratum_q=$stratum_t
          ;;
        *)
          stratum_q=$stratum_t
          ;;
      esac
      [ -n "$stratum_rest" ] && stratum_q="$stratum_q/$stratum_rest"
      continue
    fi
    if [ -z "$stratum_out" ]; then
      stratum_out=/$stratum_comp
    else
      stratum_out=$stratum_out/$stratum_comp
    fi
    stratum_q=$stratum_rest
  done
  [ -n "$stratum_out" ] || return 1
  printf '%s\n' "$stratum_out"
}
# Print every directory of a path, from the one holding the file up to
# the root. The output is one "D " line per directory.
stratum_dir_chain() {
  stratum_d=$("$stratum_dirname" "$1")
  [ -n "$stratum_d" ] || return 1
  stratum_n=0
  while :; do
    stratum_n=$((stratum_n + 1))
    [ "$stratum_n" -le 64 ] || return 1
    printf 'D %s\n' "$stratum_d"
    [ "$stratum_d" = / ] && break
    stratum_d=$("$stratum_dirname" "$stratum_d")
    [ -n "$stratum_d" ] || return 1
  done
  return 0
}
`

// trustedResolveShell returns the shell that defines the resolution
// helpers.
func trustedResolveShell() string {
	var b strings.Builder
	b.WriteString(resolveShell)
	return b.String()
}
