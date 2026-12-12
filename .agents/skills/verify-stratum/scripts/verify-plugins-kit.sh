#!/usr/bin/env bash
# verify-plugins-kit.sh - plugin eject/diff/reset and kit status/sync.
#
# Proves the operator can take ownership of a built-in plugin, compare it
# with the built-in, put it back, and check the installed kit against its
# source.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=plugins-kit

# No user plugins yet.
expect_exit "$F" list-empty 0 -- "$STRATUM_BIN" plugin list "$FIXTURE"
expect_stdout "$F" list-empty "no user plugins"

# eject copies the built-in into the user home and says where.
expect_exit "$F" eject 0 -- "$STRATUM_BIN" plugin eject "$FIXTURE" origins/local
expect_stdout "$F" eject "ejected  origins/local -> user/local"
expect_file "$F" eject "$FIXTURE_HOME/.stratum/plugins/origins/local/origin.sh" "origin.sh"

# The ejected copy is listed, and matches the built-in.
expect_exit "$F" list-after-eject 0 -- "$STRATUM_BIN" plugin list "$FIXTURE"
expect_stdout "$F" list-after-eject "origins/local"
expect_exit "$F" diff 0 -- "$STRATUM_BIN" plugin diff "$FIXTURE" origins/local
expect_stdout "$F" diff "matches the built-in"

# Editing the ejected copy is visible in the diff.
printf '\n# local edit\n' >> "$FIXTURE_HOME/.stratum/plugins/origins/local/origin.sh"
expect_exit "$F" diff-edited 0 -- "$STRATUM_BIN" plugin diff "$FIXTURE" origins/local
expect_stdout "$F" diff-edited "origin.sh"

# reset removes the user copy and the built-in takes over again.
expect_exit "$F" reset 0 -- "$STRATUM_BIN" plugin reset "$FIXTURE" origins/local
expect_no_file "$F" reset "$FIXTURE_HOME/.stratum/plugins/origins/local/origin.sh"

# kit status compares the installed kit with its source.
expect_exit "$F" kit-status 0 -- "$STRATUM_BIN" kit status "$FIXTURE"
expect_stdout "$F" kit-status "in sync"

summary "$F"
