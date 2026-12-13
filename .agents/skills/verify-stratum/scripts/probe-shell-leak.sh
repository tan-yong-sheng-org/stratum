#!/usr/bin/env bash
# probe-shell-leak.sh - check that sourcing harness.sh does not change
# the operator's shell.
#
# Usage: scripts/probe-shell-leak.sh [path-to-harness.sh]
#
# A harness that is sourced by hand must not:
#   - turn on "exit on error" in the caller's shell, because the next
#     non-zero command (a grep with no match, say) would end an
#     interactive shell;
#   - repoint HOME at the fixture, because every later command would
#     read the fixture instead of the operator's dotfiles, and the EXIT
#     trap would delete what they wrote;
#   - throw away the caller's own EXIT trap;
#   - point the user plugin home anywhere but the fixture, because
#     `plugin eject` writes there and `plugin reset` deletes from
#     there. Pointing it at the fixture is expected and safe.
#
# The harness is sourced by a CHILD bash process, not by this script, so
# a leaked errexit kills the child instead of the probe and the probe's
# own shell options are never at risk. The child prints these signals:
#
#   source status: N     the exit status of the source itself. This is
#                        the signal that catches a harness which ABORTED
#                        while being sourced: such a harness never
#                        reached the steps that would change the
#                        options or HOME, so the shell looks untouched
#                        and every other signal reads clean.
#   flags=[...]        the shell option flags after sourcing
#   HOME UNCHANGED     or HOME REDIRECTED: <path>
#   USER PLUGIN HOME NOW: <path>
#                      the user plugin home after sourcing, plus
#                      whether it points inside the fixture
#   EXIT TRAP PRESERVED / EXIT TRAP REPLACED
#                      whether the caller's own EXIT trap still runs
#   REACHED END        printed only if the shell survived a failing
#                      command; with errexit leaked it never appears
#
# Read the source status, not the other signals, to decide whether the
# harness actually finished.
#
# The check covers every shell option a harness could leak, not just
# errexit: `set -u` makes an unset variable an error, and `set -o
# pipefail` changes the exit code of a pipeline. A harness that turns
# any of them on in the caller's shell is leaking.
#
# Exit code 0 when the harness leaks nothing, 1 when it leaks. To see
# the leak on an old harness, pass one:
#
#   git show <old-sha>:.agents/skills/verify-stratum/scripts/harness.sh \
#     > /tmp/old-harness.sh
#   STRATUM_REPO=$PWD .agents/skills/verify-stratum/scripts/probe-shell-leak.sh \
#     /tmp/old-harness.sh
#
# Environment:
#   STRATUM_REPO   repo root (default: two levels above this script)

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(dirname "$SCRIPT_DIR")"
: "${STRATUM_REPO:=$(cd "$SKILL_DIR/../../.." && pwd)}"
export STRATUM_REPO

harness="${1:-$SCRIPT_DIR/harness.sh}"
if [ ! -r "$harness" ]; then
  printf 'cannot read harness: %s\n' "$harness" >&2
  exit 2
fi

printf 'harness: %s\n' "$harness"

work="$(mktemp -d "${TMPDIR:-/tmp}/stratum-verify-probe-XXXXXX")" || {
  printf 'cannot create a temporary directory under %s\n' "${TMPDIR:-/tmp}" >&2
  exit 2
}
[ -n "$work" ] && [ -d "$work" ] || {
  printf 'mktemp returned no usable directory (got [%s])\n' "$work" >&2
  exit 2
}
trap 'rm -rf -- "$work"' EXIT

cat > "$work/child.sh" <<'CHILD'
set +u +e
before_home="$HOME"
before_user_home="${STRATUM_USER_HOME:-}"
before_pipefail="$(set -o | awk '$1=="pipefail"{print $2}')"

# The harness may TERMINATE the sourcing shell (an `exit N` in the
# harness), in which case the source line below never returns and the
# "source status" line is never printed. The child records that it did
# not get past the source, so the parent can tell an exit-abort from a
# harness that ran to the end.
marker="$2"
rm -f "$marker"
trap ': > "$marker"' EXIT
printf 'SOURCE NOT FINISHED\n' > "$3"

# shellcheck source=/dev/null
. "$1" >/dev/null 2>&1
source_status=$?
rm -f "$3"
printf 'source status: %s\n' "$source_status"
if [ "$source_status" -ne 0 ]; then
  # The harness aborted while being sourced. Stop here on purpose: it
  # never reached the steps that would change the options or HOME, so
  # printing HOME UNCHANGED and REACHED END would describe a shell that
  # looks clean when the operator actually got no working harness.
  echo 'SOURCE ABORTED'
  exit "$source_status"
fi
after_trap="$(trap -p EXIT)"
if [ -z "$after_trap" ]; then
  # The harness removed the caller's EXIT trap outright.
  echo 'EXIT TRAP REMOVED'
fi
printf 'flags=[%s]\n' "$-"
case "$-" in
  *e*) echo 'ERREXIT ON' ;;
  *) echo 'ERREXIT OFF' ;;
esac
case "$-" in
  *u*) echo 'NOUNSET ON' ;;
  *) echo 'NOUNSET OFF' ;;
esac
after_pipefail="$(set -o | awk '$1=="pipefail"{print $2}')"
if [ "$after_pipefail" = "$before_pipefail" ]; then
  echo 'PIPEFAIL UNCHANGED'
else
  printf 'PIPEFAIL CHANGED: %s -> %s\n' "$before_pipefail" "$after_pipefail"
fi
if [ "$HOME" = "$before_home" ]; then
  echo 'HOME UNCHANGED'
else
  printf 'HOME REDIRECTED: %s\n' "$HOME"
fi
if [ -z "${STRATUM_USER_HOME:-}" ]; then
  # No user plugin home at all. The harness is supposed to point this at
  # the fixture: `plugin eject` writes there and `plugin reset` deletes
  # from there, and with it unset they fall back to the operator's real
  # ~/.stratum/plugins. An unset value is therefore NOT clean.
  echo 'USER PLUGIN HOME NOT SET'
elif [ -n "$before_user_home" ] && [ "${STRATUM_USER_HOME:-}" = "$before_user_home" ]; then
  # The caller already had a user plugin home and the harness left it
  # alone. That is only clean if it is inside the fixture.
  case "$before_user_home" in
    "${RUN_DIR:-}"/*)
      if [ -n "${RUN_DIR:-}" ]; then
        echo 'USER PLUGIN HOME UNCHANGED'
      else
        echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'
      fi
      ;;
    *) echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE' ;;
  esac
else
  # Deliberately not "HOME REDIRECTED: ..." - the probe matches that
  # phrase to mean the caller's HOME was repointed, and a substring
  # match here would report a leak that did not happen.
  printf 'USER PLUGIN HOME NOW: %s\n' "${STRATUM_USER_HOME:-}"
  # The harness is allowed to point the user plugin home at the fixture -
  # that is what keeps `plugin eject` and `plugin reset` away from the
  # operator's real plugins. It is not allowed to point it anywhere
  # else, though: that would still write into a real home.
  case "${STRATUM_USER_HOME:-}" in
    "${RUN_DIR:-}"/*)
      # RUN_DIR must be set: an empty value would make this pattern
      # "/*", which matches every path and would pass anything.
      if [ -n "${RUN_DIR:-}" ]; then
        echo 'USER PLUGIN HOME IS IN THE FIXTURE'
      else
        echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'
      fi
      ;;
    *) echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE' ;;
  esac
fi
false
echo 'REACHED END'
CHILD

# A separate process, and NOT the left side of a || list: bash suppresses
# errexit inside a command substitution that is part of an || list, which
# would hide the very leak being probed for.
bash "$work/child.sh" "$harness" "$work/marker" "$work/finished" > "$work/out" 2>&1
child_status=$?

child_out="$(cat "$work/out")"
printf '%s\n' "$child_out"
printf 'child exit status: %s\n' "$child_status"

# The harness is also sourced a SECOND time in the same shell, and the
# shell is then asked to exit. A harness whose EXIT trap captures its
# own chained body on re-source makes that exit recurse forever - the
# shell hangs or crashes. This is checked here, in its own process, so
# a recursion bug cannot take the probe down with it.
#
# The check needs `timeout` to bound a hang. Where `timeout` is missing
# the command is not found, the status is 127, and the check would
# report CLEAN for a harness that actually hangs. A check that cannot
# run must say so, not pass.
if ! command -v timeout >/dev/null 2>&1; then
  # Every other verdict in this probe goes to stdout, so a reader that
  # captures only stdout sees them. These two lines are verdicts too,
  # and a verdict that lands on a different stream is a verdict that
  # gets missed. They go to stdout like the rest, and are also mirrored
  # to stderr so a reader that captures stdout only still cannot miss
  # them by accident.
  printf 'INCONCLUSIVE: no `timeout` to bound the re-source check\n'
  printf 'LEAK: the re-source check could not run, so it proves nothing\n'
  printf 'INCONCLUSIVE: no `timeout` to bound the re-source check\n' >&2
  printf 'LEAK: the re-source check could not run, so it proves nothing\n' >&2
  exit 2
fi
resourced_out="$(timeout 20 bash -c "
trap ': > \"\$2\"' EXIT
. \"\$1\" >/dev/null 2>&1
. \"\$1\" >/dev/null 2>&1
" _ "$harness" "$work/marker2" 2>&1)"
resourced_status=$?
printf 're-source exit status: %s\n' "$resourced_status"
case "$resourced_status" in
  0)
    resourced_leak=0
    ;;
  124)
    # The timeout: the shell hung, which is the recursion.
    printf 'LEAK: sourcing the harness twice makes the shell hang at exit\n'
    resourced_leak=1
    ;;
  126|127)
    # The command could not be run or not found. The check did not
    # happen, so it must not report a clean result.
    printf 'LEAK: the re-source check could not run (status %s), so it proves nothing\n' "$resourced_status"
    resourced_leak=1
    ;;
  *)
    if [ "$resourced_status" -ge 128 ]; then
      # A signal: 139 is the segfault the recursion produces.
      printf 'LEAK: sourcing the harness twice makes the shell crash at exit (status %s)\n' "$resourced_status"
      resourced_leak=1
    else
      # A non-zero exit that is not a hang or a crash is the harness
      # aborting on its own, which the abort checks report. It is not a
      # recursion.
      resourced_leak=0
    fi
    ;;
esac

# The child's own EXIT trap creates the marker when it runs. If the
# harness replaced that trap, the marker is absent.
if [ -e "$work/marker" ]; then
  trap_verdict='EXIT TRAP PRESERVED'
else
  trap_verdict='EXIT TRAP REPLACED'
fi
case "$child_out" in
  *'EXIT TRAP REMOVED'*) trap_verdict='EXIT TRAP REMOVED' ;;
esac
case "$child_out" in
  *'SOURCE ABORTED'*)
    # The harness never finished, so the trap check did not happen in
    # any meaningful sense. Reporting a verdict here would put a
    # clean-looking signal next to an aborted run - the same mistake
    # the probe already stopped making for HOME and REACHED END.
    trap_verdict='EXIT TRAP NOT CHECKED (the harness aborted)'
    ;;
esac

# The harness TERMINATED the sourcing shell, so the source line never
# returned and no source status was printed. That is an abort too, and
# it has to be labelled like one.
if [ -e "$work/finished" ]; then
  case "$trap_verdict" in
    'EXIT TRAP PRESERVED')
      # The child's own trap really did run, so this verdict is true -
      # but a run that aborted is not a clean run, and the trap check
      # did not happen. Say so.
      trap_verdict='EXIT TRAP NOT CHECKED (the harness aborted)'
      ;;
  esac
fi

printf '%s\n' "$trap_verdict"

leaked=0
# A harness that aborted while being sourced is not clean. It stopped
# before it finished, so the options and HOME it did not reach were
# never changed - but the operator did not get a working harness
# either. The probe must not read that as success.
case "$child_out" in
  *'SOURCE ABORTED'*)
    printf 'LEAK: the harness aborted while being sourced (see source status)\n'
    leaked=1
    ;;
esac

if [ -e "$work/finished" ]; then
  printf 'LEAK: the harness terminated the shell while being sourced (exit %s)\n' "$child_status"
  leaked=1
fi
child_out="$child_out
$trap_verdict"

case "$child_out" in
  *'ERREXIT ON'*)
    printf 'LEAK: the harness turned on errexit in the caller shell\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'NOUNSET ON'*)
    printf 'LEAK: the harness turned on nounset in the caller shell\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'PIPEFAIL CHANGED:'*)
    printf 'LEAK: the harness changed pipefail in the caller shell\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'EXIT TRAP REPLACED'*|*'EXIT TRAP REMOVED'*)
    printf 'LEAK: the harness replaced the caller EXIT trap\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'*|*'USER PLUGIN HOME NOT SET'*)
    printf 'LEAK: the harness left the user plugin home pointing at a real home\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'HOME REDIRECTED:'*)
    printf 'LEAK: the harness repointed HOME at the fixture\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'REACHED END'*) ;;
  *)
    if [ -e "$work/finished" ]; then
      # The source itself never returned; that abort is already
      # reported above with its exit status. Reporting it a second
      # time as a failure AFTER sourcing would misdescribe what
      # happened.
      :
    else
      printf 'LEAK: the shell was aborted by a failing command after sourcing\n'
      leaked=1
    fi
    ;;
esac

if [ "$resourced_leak" -eq 1 ]; then
  leaked=1
fi

if [ "$leaked" -eq 0 ]; then
  printf '\nOK: sourcing the harness changed nothing in the caller shell\n'
  exit 0
fi
printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n'
exit 1
