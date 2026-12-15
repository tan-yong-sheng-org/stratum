#!/usr/bin/env bash
# probe-fixture-abort.sh - a harness that ABORTS while being sourced.
#
# Usage: probe-fixture-abort.sh
#
# The harness fails on the FIRST source line, so the sourcing shell
# dies before the source returns. The child therefore prints
# "SOURCE ABORTED" and never prints "REACHED END".
#
# This is the shape of a real setup failure - a harness that needs a
# build step which did not succeed. The probe must report it as the
# abort it is, ONCE, not also as a separate post-source failure.

echo "harness: failing while being sourced"
exit 1
