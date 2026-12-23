#!/usr/bin/env bash
# probe-fixture-nounset.sh - a harness that turns on NOUNSET in the caller.
#
# Usage: probe-fixture-nounset.sh
#
# `set -u` makes an unset variable an error. A harness that turns it on
# while it is being sourced leaks it into the caller's shell, and the
# next command that reads an unset variable ends that shell.
#
# The leak is introduced by the SOURCED harness, not by the child: the
# child turns nounset OFF before it sources anything, so a child that
# reported "NOUNSET ON" on its own would be reporting on itself.
#
# The fixture also points the user plugin home at a path inside its own
# RUN_DIR, so every OTHER signal the probe reads reads clean. That makes
# the nounset signal the only thing that can be wrong, which is what
# makes this fixture a test of the nounset branch and nothing else.
#
# Nothing is created on disk: the paths are names, not directories, and
# the probe only compares them.

set -u

RUN_DIR="/tmp/stratum-probe-fixture-nounset"
export RUN_DIR
STRATUM_USER_HOME="$RUN_DIR/plugins"
export STRATUM_USER_HOME

echo "harness: turned on nounset"
