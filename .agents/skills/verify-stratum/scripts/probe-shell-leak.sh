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

# The child installs an EXIT trap of its own before sourcing, so there
# is something for the harness to preserve or throw away. The trap
# creates a marker file. When the child exits, the parent checks the
# marker: present means the child's trap still ran, absent means the
# harness threw it away.
#
# This is behavioural on purpose. Comparing trap text would flag every
# harness edit as a leak, because chaining rewrites the trap text.
marker="$2"
rm -f "$marker"
trap ': > "$marker"' EXIT

# shellcheck source=/dev/null
. "$1" >/dev/null 2>&1
source_status=$?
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
if [ "${STRATUM_USER_HOME:-}" = "$before_user_home" ]; then
  echo 'USER PLUGIN HOME UNCHANGED'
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
bash "$work/child.sh" "$harness" "$work/marker" > "$work/out" 2>&1
child_status=$?

child_out="$(cat "$work/out")"
printf '%s\n' "$child_out"
printf 'child exit status: %s\n' "$child_status"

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
printf '%s\n' "$trap_verdict"
child_out="$child_out
$trap_verdict"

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
  *'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'*)
    printf 'LEAK: the harness pointed the user plugin home outside the fixture\n'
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
    printf 'LEAK: the shell was aborted by a failing command after sourcing\n'
    leaked=1
    ;;
esac

if [ "$leaked" -eq 0 ]; then
  printf '\nOK: sourcing the harness changed nothing in the caller shell\n'
  exit 0
fi
printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n'
exit 1
