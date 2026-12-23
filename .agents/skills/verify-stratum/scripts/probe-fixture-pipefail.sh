#!/usr/bin/env bash
# probe-fixture-pipefail.sh - a harness that turns on PIPEFAIL in the
# caller.
#
# Usage: probe-fixture-pipefail.sh
#
# `set -o pipefail` changes the exit code of a pipeline: a pipeline that
# fails in its middle now fails as a whole, where the caller expected
# the exit code of its last command. A harness that turns it on while
# it is being sourced leaks it into the caller's shell.
#
# The child's own shell starts with pipefail OFF, so the probe sees a
# CHANGE rather than a state the child happened to be in already.
#
# The fixture also points the user plugin home at a path inside its own
# RUN_DIR, so every OTHER signal the probe reads reads clean. That makes
# the pipefail signal the only thing that can be wrong.
#
# Nothing is created on disk: the paths are names, not directories, and
# the probe only compares them.

set -o pipefail

RUN_DIR="/tmp/stratum-probe-fixture-pipefail"
export RUN_DIR
STRATUM_USER_HOME="$RUN_DIR/plugins"
export STRATUM_USER_HOME

echo "harness: turned on pipefail"
