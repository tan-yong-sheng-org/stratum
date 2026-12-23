#!/usr/bin/env bash
# probe-verdict.sh - turn the probe's observations into a verdict.
#
# Usage: . probe-verdict.sh   (sourced; it ends the probe with an exit)
#
# This file decides what the probe SAYS. It runs after both check
# children have finished, and it works from what they actually did:
#
#   - what the child PRINTED (positive evidence it really observed)
#   - what the MARKERS show (the trap ran, the source returned)
#   - whether a bound expired and the child was killed
#
# Two rules run through the whole file.
#
# ONE: a conclusion drawn from ABSENCE is only admissible when the
# check finished. A child the watchdog killed never reached its trap
# check, so its missing trap marker means "killed", not "the harness
# replaced the trap". Those two look identical from the marker alone,
# and guessing turns a slow but correct harness into a reported leak.
#
# TWO: a conclusion drawn from something the child PRINTED stays
# admissible even after a kill. If the child printed "ERREXIT ON" it
# really did observe that, and being killed afterwards does not
# un-observe it. Discarding it would report a real leak as
# INCONCLUSIVE - and an inconclusive check must never hide a definite
# one.
#
# The rule that follows from both: the boundary is CHILD-EMITTED
# evidence versus PARENT INFERENCE from a missing file, not "positive"
# versus "negative". "EXIT TRAP REPLACED" is inferred by the parent
# from a missing marker, so it is not admissible after a kill.
# "EXIT TRAP REMOVED" is printed by the child, so it is.
#
# The file ends the probe: it prints the verdict and exits.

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

# The child was killed at the source bound, so it never reached the
# trap check at all. The marker is absent because the child was killed,
# NOT because the harness replaced the trap - those two look identical
# from the marker alone. Reporting the trap as replaced here would turn
# a slow but correct harness into a reported leak, which is exactly
# what this check must never do.
#
# EXIT TRAP REMOVED is the exception, and it is kept. The child PRINTS
# that line, so it is positive evidence: it was observed before the
# kill, and the kill does not un-observe it. Overwriting it would drop
# a real leak and leave the verdict saying the trap was not checked
# while the LEAK line above reports that the trap was removed.
if [ "$source_bound_hit" -eq 1 ]; then
  case "$trap_verdict" in
    'EXIT TRAP REMOVED') ;;
    *) trap_verdict='EXIT TRAP NOT CHECKED (the harness was killed at the source bound)' ;;
  esac
fi

printf '%s\n' "$trap_verdict"

# Did the SOURCE check itself finish? A child the watchdog killed at the
# source bound produced no usable signal for the conclusions that are
# based on ABSENCE: its trap marker is missing because it was killed,
# not because the harness replaced the trap; it left the "SOURCE NOT
# FINISHED" file behind because it was killed, not because the harness
# terminated the shell; and it never reached "REACHED END" for the same
# reason. Those conclusions are therefore unreadable when the bound
# fired, and they are skipped.
#
# But a conclusion based on POSITIVE evidence stays admissible. If the
# child printed "ERREXIT ON" or "HOME REDIRECTED:", it really did
# observe that, and the fact that it was killed afterwards does not
# un-observe it. Discarding that would report a real leak as
# INCONCLUSIVE - the same way an inconclusive check must never hide a
# definite one.
source_inconclusive=0
if [ "$source_bound_hit" -eq 1 ]; then
  source_inconclusive=1
fi

leaked=0

# --- Positive evidence: admissible whether or not the bound fired ---
#
# The child prints these only after the source line returned, so
# seeing one means it was genuinely observed.
case "$child_out" in
  *'SOURCE ABORTED'*)
    printf 'LEAK: the harness aborted while being sourced (see source status)\n'
    leaked=1
    ;;
esac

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

# --- Absence-based conclusions: only when the source check finished ---
if [ "$source_inconclusive" -eq 0 ]; then
  # The harness terminated the sourcing shell: the source line never
  # returned, so the caller shell was killed by the harness.
  if [ -e "$work/finished" ]; then
    printf 'LEAK: the harness terminated the shell while being sourced (exit %s)\n' "$child_status"
    leaked=1
  fi

  case "$child_out" in
    *'REACHED END'*) ;;
    *)
      # A harness that ABORTED while being sourced never reached the end
      # of the source, so "REACHED END" is absent - but the absence says
      # nothing new: the abort was already reported above, with its own
      # status, as the setup failure it is. Reporting it a second time
      # as a failure AFTER sourcing would misdescribe it as a leak that
      # happened once the source had returned.
      #
      # An abort that TERMINATED the shell is a different shape: the
      # source line never returned at all, and $work/finished is left
      # behind. That one is reported above too, and skipped here.
      case "$child_out" in
        *'SOURCE ABORTED'*|*'REACHED END'*) ;;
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
      ;;
  esac
fi

if [ "$source_inconclusive" -eq 1 ]; then
  printf 'INCONCLUSIVE: the source check exceeded its %s s bound and was killed, so it proves nothing about leaks\n' "$SOURCE_BOUND"
  printf 'INCONCLUSIVE: the source check exceeded its %s s bound and was killed, so it proves nothing about leaks\n' "$SOURCE_BOUND" >&2
fi

if [ "$resourced_leak" -eq 1 ]; then
  leaked=1
fi

# An inconclusive re-source check is not a clean result and it is not a
# leak either. It means the probe could not observe the thing it set
# out to observe. Reporting it as OK would be a false clean - the same
# failure mode as the missing-`setsid` case - so it exits 2 and says
# why.
#
# But a definite leak found by the OTHER checks outranks it. A harness
# that clobbers the caller's trap is a leak whether or not the
# re-source check managed to finish; reporting "inconclusive" there
# would let a real defect hide behind a check that did not run. So the
# leak verdict wins, and the inconclusive line still prints so the
# reason is on the record.
if [ "$leaked" -eq 1 ]; then
  if [ "$resourced_inconclusive" -eq 1 ]; then
    printf '\nINCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n'
    printf 'INCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n' >&2
  fi
  printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n'
  printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n' >&2
  exit 1
fi

if [ "$resourced_inconclusive" -eq 1 ]; then
  printf '\nINCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n'
  printf 'INCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n' >&2
  exit 2
fi

# A child that did not prove it ran in the group the probe holds makes
# the whole run unverifiable: the probe cannot prove that the checks it
# ran were the checks it intended to run. That is inconclusive, not a
# pass - the same rule as every other check that could not verify its
# own premise.
#
# A definite leak still outranks it, so a real defect cannot hide
# behind an unverifiable group.
if [ "$pgid_anomaly" -eq 1 ]; then
  printf '\nINCONCLUSIVE: a check child did not confirm the process group the probe would have killed, so this run proves nothing\n'
  printf 'INCONCLUSIVE: a check child did not confirm the process group the probe would have killed, so this run proves nothing\n' >&2
  exit 2
fi

# The source check was killed at its bound and the re-source check
# completed. The re-source check is a separate child with its own
# bound and its own markers, so its verdict stands on its own - but the
# single-source check proved nothing, so the probe cannot call the
# whole run clean either. That is an inconclusive result, not a pass.
#
# The reason was already printed above, next to the bound that caused
# it, so this block only exits. Printing it a second time put the same
# INCONCLUSIVE line on each stream twice.
if [ "$source_inconclusive" -eq 1 ]; then
  exit 2
fi

if [ "$leaked" -eq 0 ]; then
  printf '\nOK: sourcing the harness changed nothing in the caller shell\n'
  printf 'OK: sourcing the harness changed nothing in the caller shell\n' >&2
  exit 0
fi
printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n'
printf 'LEAK DETECTED: sourcing the harness changed the caller shell\n' >&2
exit 1
