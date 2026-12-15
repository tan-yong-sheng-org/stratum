#!/usr/bin/env bash
# probe-fixture-abort-command.sh - a harness whose source FAILS but
# whose shell SURVIVES.
#
# Usage: probe-fixture-abort-command.sh
#
# The harness fails on the FIRST source line, so the source returns a
# non-zero status, but the shell is not terminated: the failure is a
# command, not an `exit`. The child therefore prints "SOURCE ABORTED"
# and never prints "REACHED END".
#
# This is the shape of a real setup failure - a harness that needs a
# build step which did not succeed. The probe must report it as the
# abort it is, ONCE, not also as a separate post-source failure.
#
# This fixture and probe-fixture-abort.sh are two DIFFERENT shapes and
# both are real. `false` makes the source return non-zero and leaves
# the shell alive; `exit 1` terminates the sourcing shell outright, so
# the source line never returns at all and the probe sees a different
# signal. The two probe branches are "the source returned non-zero" and
# "the source never returned", and each needs its own fixture - or one
# of the branches goes untested while the suite still says it passed.

echo "harness: failing while being sourced"
false
