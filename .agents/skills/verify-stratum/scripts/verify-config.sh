#!/usr/bin/env bash
# verify-config.sh - config validate and config show.
#
# Proves the operator can point stratum at a config directory and be told
# whether it is valid, and can see the resolved fleet.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=config

# A valid fixture validates.
expect_exit "$F" validate-ok 0 -- "$STRATUM_BIN" config validate "$FIXTURE"
expect_stdout "$F" validate-ok "^ok: "

# An invalid config is refused, with a reason, and a non-zero exit. The
# bad fixture parses as TOML but breaks the schema: kit.version must be an
# integer, so a string is a schema violation, not a parse error.
BAD="$RUN_DIR/bad-config"
mkdir -p "$BAD"
cp -R "$FIXTURE/." "$BAD/"
# Rewrite the config into a broken one. Portable: BSD sed takes the
# substitution as a backup suffix, so `sed -i` without one is GNU-only.
sed 's/^version = 1$/version = "one"/' "$BAD/config.toml" > "$BAD/config.toml.tmp" \
  && mv "$BAD/config.toml.tmp" "$BAD/config.toml"
expect_exit "$F" validate-bad 1 -- "$STRATUM_BIN" config validate "$BAD"
expect_stdout "$F" validate-bad "version"

# config show prints the resolved fleet: the machine, its origin and its
# components.
expect_exit "$F" show 0 -- "$STRATUM_BIN" config show "$FIXTURE"
expect_stdout "$F" show "testbox"
expect_stdout "$F" show "marker"

summary "$F"
