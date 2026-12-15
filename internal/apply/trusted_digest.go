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
//   - a SCRIPT candidate (one whose first bytes are a shebang) runs its
//     INTERPRETER, which is a second program the rule must trust: the
//     interpreter must be an absolute path that passes the same checks,
//     and it must not itself be a script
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
func trustedFileHelpers(needed ...string) string {
	if len(needed) == 0 {
		needed = []string{"rm", "mv", "grep", "rmdir"}
	}
	var b strings.Builder
	for _, name := range []string{"rm", "mv", "grep", "rmdir"} {
		fmt.Fprintf(&b, "stratum_%s=''\n", name)
		fmt.Fprintf(&b, "for stratum_cand in /usr/bin/%s /bin/%s; do if [ -z \"$stratum_%s\" ] && [ -x \"$stratum_cand\" ]; then stratum_%s=\"$stratum_cand\"; fi; done\n",
			name, name, name, name)
	}
	b.WriteString("stratum_helper='';\n")
	for _, name := range needed {
		fmt.Fprintf(&b, "case \"$stratum_%s\" in\n  \"\") printf '%%s\\n' '[warn] no %s helper; leaving the kit landing in place' >&2; exit 127 ;;\nesac\n",
			name, name)
	}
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
	for _, name := range []string{"ls", "awk", "readlink", "dirname", "id", "env"} {
		fmt.Fprintf(&b, "stratum_%s=/usr/bin/%s; [ -x \"$stratum_%s\" ] || stratum_%s=/bin/%s\n",
			name, name, name, name, name)
	}
	b.WriteString(trustedOwnerShell())
	b.WriteString(trustedResolveShell())
	b.WriteString(`
stratum_path_trusted() {
  stratum_p=$1
  # Every ancestor of the candidate is checked, lexically and WITHOUT
  # dereferencing. A caller who owns any directory on this path can
  # replace what is below it, and the kernel resolves the candidate
  # lexically at exec time, so an unchecked ancestor is enough to make
  # the exec point at a different program than the one inspected.
  stratum_ancestors_ok "$stratum_p" || return 1
  # The link's own owner: meaningful, so it is checked.
  [ "$(stratum_link_owner "$stratum_p")" = "$stratum_ref" ] || return 1
  stratum_chain=$(stratum_resolve "$stratum_p") || return 1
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
  [ "$stratum_bad" = 0 ] || return 1
  [ -n "$stratum_real" ] || return 1
  # The object the link points at must also be a trusted regular file.
  # A link owned by the reference principal whose target is not is just
  # another way for someone else to supply the program.
  stratum_tool_ok "$stratum_real" || return 1
  # Every directory the KERNEL ends up in is checked. The kernel
  # resolves a path component by component, so a symlink in the middle
  # of the path puts the kernel in the directory the link points at.
  # Checking only the lexical ancestors of the target misses that
  # directory, and a caller who owns it can replace what is below it.
  # The resolved path has no symlink left in it, so its directory
  # chain is the kernel's chain and every one of them is checked.
  stratum_resolved=$(stratum_resolve_path "$stratum_p") || return 1
  [ -n "$stratum_resolved" ] || return 1
  stratum_bad=0
  while IFS= read -r stratum_row; do
    case "$stratum_row" in
      'D '*) stratum_dir_ok "${stratum_row#D }" || { stratum_bad=1; break; } ;;
    esac
  done <<EOF
$(stratum_dir_chain "$stratum_resolved")
EOF
  [ "$stratum_bad" = 0 ] || return 1
  # The object the kernel will open is the RESOLVED path, and it must
  # be the trusted regular file the checks above described.
  [ "$stratum_resolved" = "$stratum_real" ] || stratum_tool_ok "$stratum_resolved"
}

stratum_interpreter_ok() {
  stratum_sb=''
  # The shebang is read with the shell's own builtin, so no helper the
  # caller can influence is consulted. A file that is not readable is
  # treated as a binary: the exec below fails closed if it cannot run.
  IFS= read -r stratum_sb < "$1" 2>/dev/null || true
  case "$stratum_sb" in
    '#!'*) ;;
    *) return 0 ;;
  esac
  stratum_sb=${stratum_sb#\#!}
  # Drop the blanks after the #!, then take the first word: that is the
  # interpreter, and any arguments after it are the script's business.
  stratum_sb=${stratum_sb#"${stratum_sb%%[![:space:]]*}"}
  stratum_interp=${stratum_sb%%[[:space:]]*}
  case "$stratum_interp" in
    /*) ;;
    *) return 1 ;;
  esac
  # env resolves its argument through PATH, which the caller chose, so an
  # env shebang is not an interpreter this rule can trust.
  case "$stratum_interp" in
    */env) return 1 ;;
  esac
  stratum_path_trusted "$stratum_interp" || return 1
  # The interpreter must not itself be a script: a script interpreter
  # would need the same check again, and the rule refuses rather than
  # recurse.
  stratum_ib=''
  IFS= read -r stratum_ib < "$stratum_interp" 2>/dev/null || true
  case "$stratum_ib" in
    '#!'*) return 1 ;;
  esac
  return 0
}

stratum_digest() {
  stratum_path=$1
  # Every helper above is absolute and PATH is sanitised, so no helper the
  # decision depends on can be chosen by the caller.
  if [ ! -x "$stratum_ls" ] || [ ! -x "$stratum_awk" ] || [ ! -x "$stratum_readlink" ] \
     || [ ! -x "$stratum_dirname" ] || [ ! -x "$stratum_id" ] || [ ! -x "$stratum_env" ]; then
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
  # The same hole exists for the INTERPRETER of a candidate, and it is
  # wider than the loader variables: one of the candidates is a PERL
  # SCRIPT, and perl reads PERL5LIB into @INC and PERL5OPT as command
  # line switches before the script runs; PYTHONPATH, RUBYOPT and
  # NODE_OPTIONS do the same for other interpreters. Unsetting a list of
  # interpreter variables is whack-a-mole, so the candidates are NOT run
  # with this shell's environment at all: each is launched through the
  # pinned env with -i, which clears everything except the PATH the rule
  # sets. No interpreter variable survives that.
  # The shell's OWN startup files are the same hole, and the rule cannot
  # close it from inside: bash has already read BASH_ENV and imported the
  # caller's exported functions by the time this text runs. The caller
  # therefore invokes the rule as
  #   bash --noprofile --norc -p -c ...
  # -p stops BASH_ENV and the import of exported functions, and the two
  # flags stop the profile and rc files. The unsets below stay as a
  # second line for anything the rule itself starts.
  unset BASH_ENV ENV CDPATH
  # An alias only takes effect when expand_aliases is on, and a startup
  # file can turn it on, so it is turned off here as well.
  shopt -u expand_aliases 2>/dev/null || true
  # An exported FUNCTION is imported by bash before it runs any command
  # and shadows a builtin of the same name, so a caller who exports
  # "printf" controls the helper. The rule's own functions are all
  # named stratum_*, and the rule defines them itself, so only the
  # IMPORTED ones have to go. They are the ones bash reports as
  # exported: "declare -fx" marks a function that came from the
  # environment.
  for stratum_fn in $(declare -F 2>/dev/null | awk '$2 == "-fx" {print $3}'); do
    unset -f "$stratum_fn" 2>/dev/null || true
  done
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
    # The candidate path itself must be trusted end to end: every lexical
    # ancestor, the link's own owner, the object the link points at, and
    # every directory the kernel ends up in. stratum_path_trusted holds
    # those checks, so a script candidate can ask the same question of its
    # interpreter.
    stratum_path_trusted "$stratum_c" || continue
    # A script candidate runs its INTERPRETER, which is a second program
    # the rule must trust: a candidate whose shebang names a path the
    # caller can rewrite would print whatever the caller wants. The
    # interpreter must be an absolute trusted path and must not itself be
    # a script.
    stratum_interpreter_ok "$stratum_c" || continue
    # Run the CANDIDATE, not the resolved path. On a system where the tool
    # is a symlink to a multi-call binary - Alpine's sha256sum is a link to
    # busybox or coreutils - running the resolved path loses the applet
    # dispatch and the tool no longer computes a SHA-256 at all. The link
    # itself is trusted (its owner is the reference principal and its
    # directory is not writable by anyone else) and its target is trusted
    # by the check above, so the kernel resolves the same object the rule
    # just inspected. The digest is the first field of the tool's output; it
    # is split with parameter expansion so no further helper is consulted.
    # The candidate runs under env -i, so no variable the caller set -
    # loader, interpreter or shell - reaches it. Only the PATH the rule
    # pins is passed.
    case "$stratum_c" in
      */sha256sum) stratum_out=$("$stratum_env" -i PATH=/usr/bin:/bin "$stratum_c" "$stratum_path" 2>/dev/null) || continue ;;
      */shasum)    stratum_out=$("$stratum_env" -i PATH=/usr/bin:/bin "$stratum_c" -a 256 "$stratum_path" 2>/dev/null) || continue ;;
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
