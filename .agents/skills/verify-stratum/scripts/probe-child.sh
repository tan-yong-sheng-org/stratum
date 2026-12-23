#!/usr/bin/env bash
# probe-child.sh - the shell that actually sources the harness.
#
# Usage: probe-child.sh <harness> <trap-marker> <not-finished-marker> <pgid-file>
#
# This script is what the probe observes. It sources the harness in a
# shell of its own and prints the signals the probe reads:
#
#   source status: N     the exit status of the source itself
#   flags=[...]          the shell option flags after sourcing
#   HOME UNCHANGED / HOME REDIRECTED: <path>
#   USER PLUGIN HOME NOW: <path>, plus whether it points in the fixture
#   EXIT TRAP REMOVED    the harness removed the caller's EXIT trap
#   REACHED END          printed only if the shell survived a failing
#                        command; with errexit leaked it never appears
#   SOURCE NOT FINISHED  written to a file, not printed: it says the
#                        source line has not returned yet
#
# It runs as a CHILD of the probe, in its own process group, so a
# leaked errexit kills this shell instead of the probe, and so the probe
# can kill this whole group - the grandchild a hanging EXIT trap leaves
# behind included - when a bound expires.
#
# The trap marker is a side effect, not a signal: only the marker
# proves the trap actually RAN. A trap that was replaced prints
# nothing, and the missing marker is what the probe reads as
# "replaced".

set +u +e
before_home="$HOME"
before_user_home="${STRATUM_USER_HOME:-}"
before_pipefail="$(set -o | awk '$1=="pipefail"{print $2}')"
# The shell option flags BEFORE sourcing, so a change can be
# REPORTED rather than only detected.
#
# The whole flag string is not comparable: it also carries hashall and
# the interactive/shell-mode bits, and a difference in any of those is
# not something a harness could have caused. Only the three options
# that matter to the operator's shell are compared - errexit, nounset
# and pipefail - and each is compared on its own value.
before_flags="$-"
before_errexit="$(set -o | awk '$1=="errexit"{print $2}')"
before_nounset="$(set -o | awk '$1=="nounset"{print $2}')"

# The harness may TERMINATE the sourcing shell (an `exit N` in the
# harness), in which case the source line below never returns and the
# "source status" line is never printed. The child records that it did
# not get past the source, so the parent can tell an exit-abort from a
# harness that ran to the end.
# The probe kills this child's whole process group when the source
# bound expires, so it needs the group's id. The child asks the KERNEL
# which group it really belongs to and reports that.
#
# Reporting "$$" would be a tautology: the probe compares this report
# against the child's own pid, so a child writing its own pid always
# agrees with itself, whatever group it is actually in. The failure
# that matters is exactly the one a tautology cannot catch - job
# control failed to place the child in its own group, so the child's
# real group is the probe's own group, `kill -KILL -"$$"` finds no
# such group and silently degrades to a direct kill, and the
# grandchild of a hanging EXIT trap survives. Asking the kernel from
# inside the child has no launch race and cannot lie.
printf '%s\n' "$(ps -o pgid= -p $$ 2>/dev/null | tr -d '[:space:]')" > "$4"

marker="$2"
rm -f "$marker"
trap ': > "$marker"' EXIT
printf 'SOURCE NOT FINISHED\n' > "$3"

# The harness's OWN stderr is kept, and only its stdout is dropped.
#
# Dropping stderr too hid real setup failures: a harness that died
# with "cannot create the evidence directory" produced a child whose
# stdout was silent, so the probe saw a clean source and the operator
# was told the harness was clean. The stderr reaches the probe's own
# stderr stream, where the setup failure is readable.
#
# shellcheck source=/dev/null
. "$1" >/dev/null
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
printf 'flags before=[%s]\n' "$before_flags"
after_errexit="$(set -o | awk '$1=="errexit"{print $2}')"
after_nounset="$(set -o | awk '$1=="nounset"{print $2}')"
if [ "$after_errexit" != "$before_errexit" ]; then
  printf 'ERREXIT CHANGED: %s -> %s\n' "$before_errexit" "$after_errexit"
fi
if [ "$after_nounset" != "$before_nounset" ]; then
  printf 'NOUNSET CHANGED: %s -> %s\n' "$before_nounset" "$after_nounset"
fi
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
