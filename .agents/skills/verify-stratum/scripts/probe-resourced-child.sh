#!/usr/bin/env bash
# probe-resourced-child.sh - the shell that sources the harness TWICE.
#
# Usage: probe-resourced-child.sh <harness> <trap-marker> <sourced1> <sourced2> <pgid-file>
#
# The probe runs this alongside the single-source check, in its own
# process group, because a harness whose EXIT trap captures its own
# chained body on re-source makes the exit recurse forever - the shell
# hangs or crashes. It runs in a separate process so a recursion bug
# cannot take the probe down with it.
#
# Three markers, because the bound expiring means two opposite things
# and no single marker can tell them apart:
#
#   sourced1  written the moment the FIRST source returns
#   sourced2  written the moment the SECOND source returns
#   marker2   the child's own EXIT trap ran (a side effect, not a
#             signal - only the marker proves the trap actually RAN)
#
#   sourced2 absent                  -> killed mid-work: no verdict.
#   sourced2 present, marker2 absent -> both sources finished and the
#                                      trap then hung or recursed. Leak.
#   sourced2 present, marker2 present -> both sources finished and the
#                                      trap ran cleanly. The child was
#                                      slow, not recursive. Not a leak.
#
# The child is killed with SIGKILL when the bound expires, so the EXIT
# trap does NOT run for a killed child and `marker2` is absent.

set +u +e
# The probe kills this child's whole process group when the bound
# expires, so it needs the group's id. The child reports it from in
# here: job control put this shell in its own process group, so this
# shell's pid IS its process-group id. Reporting it from in here means
# the probe never has to guess it, and there is no race.
printf '%s\n' "$$" > "$5"
trap ': > "$2"' EXIT
. "$1" >/dev/null 2>&1
: > "$3"
. "$1" >/dev/null 2>&1
: > "$4"
