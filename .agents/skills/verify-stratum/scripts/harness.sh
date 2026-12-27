#!/usr/bin/env bash
# harness.sh - build stratum and lay out the fixture the feature scripts drive.
#
# Usage: scripts/harness.sh
#
# Builds the binary from the repo under test, then creates a disposable
# fixture:
#
#   RUN_DIR/fixture/        a fleet config directory (local origin + a
#                           marker component whose install script writes a
#                           file, so a side effect can be observed)
#   RUN_DIR/home/           the HOME the CLI runs against (so the real
#                           ~/.stratum is never touched)
#   RUN_DIR/marker/         where the marker component's side effect lands
#   EVIDENCE_DIR/            proof artifacts, kept after teardown
#
# The fixture is rebuilt on every run: it is scratch state, never a
# fixture of the day. Proof artifacts are the only thing that survives.
#
# Environment:
#   STRATUM_REPO   repo root (default: four levels above the scripts directory)
#   EVIDENCE_DIR   where proof artifacts go (default: $STRATUM_REPO/.pi/verify-evidence)

# How this file was entered.
#
#   executed  - the operator ran harness.sh as a command. The fixture has
#               to outlive the process, so env.sh carries it.
#   script    - a feature script sourced it (STRATUM_VERIFY_SCRIPT=1).
#   hand      - the operator sourced it to drive the CLI by hand.
#
# When sourced, the caller's shell options must not be touched: `set -e`
# in an interactive shell ends it on the next non-zero command. The
# feature scripts already set their own options before sourcing, so the
# harness does not need to.
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  set -euo pipefail
  VERIFY_HARNESS_MODE=executed
elif [ "${STRATUM_VERIFY_SCRIPT:-}" = 1 ]; then
  VERIFY_HARNESS_MODE=script
else
  VERIFY_HARNESS_MODE=hand
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(dirname "$SCRIPT_DIR")"

: "${STRATUM_REPO:=$(cd "$SKILL_DIR/../../.." && pwd)}"
: "${EVIDENCE_DIR:=$STRATUM_REPO/.pi/verify-evidence}"
: "${RUN_ID:=$(date -u +%Y%m%dT%H%M%SZ)-$$}"

export STRATUM_REPO EVIDENCE_DIR RUN_ID

# Sourced by hand, the caller's shell keeps its own options, so the
# harness cannot rely on errexit to stop at a failed step. Every step
# that has to succeed is therefore checked explicitly, and a failure
# aborts the harness instead of leaving a half-built fixture behind
# that looks ready.
#
# The abort has to end the harness without ending the operator's shell.
# Sourced (by a feature script or by hand), `return` leaves the sourced
# file; executed, `return` is not allowed at the top level, so `exit`
# takes over. The failure message goes to stderr before either.
harness_fail() {
  printf 'harness: %s\n' "$1" >&2
}

RUN_DIR="$(mktemp -d "${TMPDIR:-/tmp}/stratum-verify-$RUN_ID-XXXXXX")" || {
  harness_fail "cannot create a scratch directory under ${TMPDIR:-/tmp}"
  return 1 2>/dev/null || exit 1
}
[ -n "$RUN_DIR" ] && [ -d "$RUN_DIR" ] || {
  harness_fail "mktemp returned no usable scratch directory (got [$RUN_DIR])"
  return 1 2>/dev/null || exit 1
}
export RUN_DIR

# Every scratch directory this shell has created, so re-sourcing the
# harness does not strand the previous one. The cleanup trap reads the
# LAST value of RUN_DIR, so a re-source would leave the first directory
# on disk with nothing pointing at it. The list is what gets cleaned.
#
# It is an ARRAY this shell owns, not a string read from the environment:
# an inherited value could name a directory the caller never created, and
# the trap would delete it. A TMPDIR containing whitespace cannot survive
# a space-separated string at all, so the fixture would leak instead.
# `declare -p` separates the three cases - the array an earlier source of
# this file left behind, which is kept so both directories still get
# cleaned; a string from the environment, which is discarded; and
# nothing at all, on the first source.
case "$(declare -p VERIFY_HARNESS_RUN_DIRS 2>/dev/null)" in
  'declare -a'*) ;;
  *) declare -a VERIFY_HARNESS_RUN_DIRS=() ;;
esac
if [ "${#VERIFY_HARNESS_RUN_DIRS[@]}" -eq 0 ]; then
  VERIFY_HARNESS_RUN_DIRS=("$RUN_DIR")
else
  VERIFY_HARNESS_RUN_DIRS=("${VERIFY_HARNESS_RUN_DIRS[@]}" "$RUN_DIR")
fi

# Each feature script sources this file and owns its fixture, so the scratch
# directory is removed when that script exits: one run-all.sh pass leaves
# nothing behind in /tmp. Executed directly (the hand-driving recipe in
# SKILL.md) the fixture must outlive this process so env.sh stays usable, so
# no trap is set. The pattern guard keeps the delete pointed at the mktemp
# directory and nowhere else.
cleanup() {
  # Every directory this shell created, not just the last one. The list is
  # iterated QUOTED, so a fixture whose path contains whitespace stays one
  # entry instead of splitting into two.
  local vd
  for vd in "${VERIFY_HARNESS_RUN_DIRS[@]}"; do
    case "$vd" in
      "${TMPDIR:-/tmp}"/stratum-verify-*) rm -rf -- "$vd" ;;
    esac
  done
}
if [ "$VERIFY_HARNESS_MODE" != executed ]; then
  # The caller may already have an EXIT trap of its own. Remember it and
  # run it as well, so sourcing the harness does not silently discard it.
  #
  # Two traps are involved and bash will not chain them for us: a trap
  # that is REPLACED while the EXIT trap runs is not run by bash. So the
  # caller's trap is kept in its original `trap -- 'body' EXIT` form and
  # re-installed in a subshell that then exits, which runs it exactly as
  # the caller wrote it.
  #
  # The line is kept whole on purpose. `trap -p EXIT` prints the body
  # quoted, with every embedded single quote escaped as '\''. Stripping
  # those outer quotes leaves an unbalanced string whenever the caller's
  # body contains a quote, and the eval then fails at exit.
  #
  # Re-sourcing the harness must not capture the harness's own trap as
  # the caller's trap. That body references the saved line and would
  # re-install itself, and the shell would recurse forever at exit. The
  # harness's own trap carries the marker VERIFY_HARNESS_TRAP, so a
  # captured line carrying it is recognised and the previously saved
  # line is kept.
  VERIFY_CHAINED_TRAP=': VERIFY_HARNESS_TRAP; cleanup; if [ -n "${VERIFY_PREVIOUS_EXIT_TRAP_LINE:-}" ]; then ( trap - EXIT; eval "$VERIFY_PREVIOUS_EXIT_TRAP_LINE"; exit ); fi'
  verify_previous_trap="$(trap -p EXIT)"
  if [ -n "$verify_previous_trap" ]; then
    case "$verify_previous_trap" in
      *VERIFY_HARNESS_TRAP*)
        # The harness's own trap from an earlier source. Keep the
        # caller's trap that was saved then.
        ;;
      *)
        VERIFY_PREVIOUS_EXIT_TRAP_LINE="$verify_previous_trap"
        ;;
    esac
  fi
  trap "$VERIFY_CHAINED_TRAP" EXIT
fi

export FIXTURE="$RUN_DIR/fixture"
export FIXTURE_HOME="$RUN_DIR/home"
export MARKER_DIR="$RUN_DIR/marker"

mkdir -p "$EVIDENCE_DIR/$RUN_ID" "$FIXTURE_HOME" "$MARKER_DIR" \
  || { harness_fail "cannot create the evidence and fixture directories"; return 1 2>/dev/null || exit 1; }
export EVIDENCE_DIR="$EVIDENCE_DIR/$RUN_ID"

# The binary under test. Built from the working tree, so the evidence
# describes the working tree, not a stale binary. The build goes through
# build-stratum.sh, which reuses a build only when every .go file,
# go.mod, go.sum and the toolchain are unchanged: a source change
# rebuilds, an unchanged tree does not.
export STRATUM_BIN="$RUN_DIR/stratum"
if ! "$SCRIPT_DIR/build-stratum.sh" "$STRATUM_REPO" "$STRATUM_BIN"; then
  harness_fail "the build failed, so there is no binary to drive"
  return 1 2>/dev/null || exit 1
fi
[ -x "$STRATUM_BIN" ] || { harness_fail "the build left no binary at $STRATUM_BIN"; return 1 2>/dev/null || exit 1; }

# The fixture config directory: the repo's own schema plus the local origin
# plugin, so the CLI has something real to validate and drive.
mkdir -p "$FIXTURE"/{origins,components,clients,schema} \
  || { harness_fail "cannot create the fixture directories"; return 1 2>/dev/null || exit 1; }
cp -R "$STRATUM_REPO/config/schema/." "$FIXTURE/schema/" \
  || { harness_fail "cannot copy config/schema into the fixture"; return 1 2>/dev/null || exit 1; }
cp -R "$STRATUM_REPO/config/origins/local" "$FIXTURE/origins/" \
  || { harness_fail "cannot copy config/origins/local into the fixture"; return 1 2>/dev/null || exit 1; }

# The marker component: a minimal install/uninstall pair whose only job is
# to leave an observable file behind. It proves the apply path really ran
# the script, not just that the CLI printed "ok".
#
# Every write below is checked. A HAND-SOURCED harness runs without
# `errexit` on purpose - the operator's shell must not die - so an
# unchecked write fails silently and the harness goes on to announce
# "fixture ready" with a fixture that is missing a file. A feature
# script that then drives that fixture fails for a reason that has
# nothing to do with the feature.
mkdir -p "$FIXTURE/components/marker" \
  || { harness_fail "cannot create the marker component directory"; return 1 2>/dev/null || exit 1; }
cat > "$FIXTURE/components/marker/component.toml" <<'EOF' || { harness_fail "cannot write the marker component manifest"; return 1 2>/dev/null || exit 1; }
name = "marker"
description = "Verification fixture component."
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
uninstall = "uninstall.sh"
probe = "true"
EOF
cat > "$FIXTURE/components/marker/install.sh" <<'EOF' || { harness_fail "cannot write the marker install script"; return 1 2>/dev/null || exit 1; }
#!/usr/bin/env bash
set -euo pipefail
echo "marker installed" > "$STRATUM_MARKER_DIR/marker.txt"
EOF
cat > "$FIXTURE/components/marker/uninstall.sh" <<'EOF' || { harness_fail "cannot write the marker uninstall script"; return 1 2>/dev/null || exit 1; }
#!/usr/bin/env bash
set -euo pipefail
rm -f "$STRATUM_MARKER_DIR/marker.txt"
EOF
chmod +x "$FIXTURE/components/marker/install.sh" "$FIXTURE/components/marker/uninstall.sh" \
  || { harness_fail "cannot make the marker scripts executable"; return 1 2>/dev/null || exit 1; }

cat > "$FIXTURE/config.toml" <<'EOF' || { harness_fail "cannot write the fixture config"; return 1 2>/dev/null || exit 1; }
[kit]
version = 1
default_runtime = "bare"

[origins.here]
type = "local"

[machines.testbox]
origin = "here"
components = ["marker"]

[secrets]
EOF
echo '{}' > "$FIXTURE/auth.json" || { harness_fail "cannot write the fixture auth file"; return 1 2>/dev/null || exit 1; }

export STRATUM_MARKER_DIR="$MARKER_DIR"

# Only a feature script redirects HOME. When the operator sources the
# harness by hand, redirecting HOME in their shell would point every
# later command at the fixture, and the EXIT trap would delete what
# they wrote. The hand-driving recipe passes HOME per command instead.
if [ "$VERIFY_HARNESS_MODE" = script ]; then
  # The operator's own home, kept before HOME moves to the fixture. A
  # live run drives the operator's real tools on this host, and those
  # keep their state under the real home: agent-device holds its
  # installed plugins there, and the agent CLIs hold their credentials
  # there. A feature script's live mode puts the real home back.
  export VERIFY_HARNESS_HOME="$HOME"
  export HOME="$FIXTURE_HOME"
fi

# The user plugin home is where `plugin eject` writes and `plugin reset`
# deletes. It resolves from $STRATUM_USER_HOME, falling back to
# ~/.stratum/plugins, so without this the hand-driving recipe would
# write into the operator's real plugin home and reset would delete
# from it. Pointing it at the fixture makes those verbs safe to drive by
# hand with or without a HOME prefix.
export STRATUM_USER_HOME="$FIXTURE_HOME/.stratum/plugins"

# The values are shell-ESCAPED, not interpolated raw. A path with a
# quote, a newline or a `$(...)` in it would otherwise produce a file
# that is invalid shell, or worse, one that runs code when it is
# sourced - and this file exists to be sourced.
{
  printf '# source this to reuse the fixture\n'
  printf 'export STRATUM_REPO=%q\n' "$STRATUM_REPO"
  printf 'export RUN_DIR=%q\n' "$RUN_DIR"
  printf 'export EVIDENCE_DIR=%q\n' "$EVIDENCE_DIR"
  printf 'export STRATUM_BIN=%q\n' "$STRATUM_BIN"
  printf 'export FIXTURE=%q\n' "$FIXTURE"
  printf 'export FIXTURE_HOME=%q\n' "$FIXTURE_HOME"
  printf 'export STRATUM_USER_HOME=%q\n' "$STRATUM_USER_HOME"
  printf 'export MARKER_DIR=%q\n' "$MARKER_DIR"
  printf 'export STRATUM_MARKER_DIR=%q\n' "$MARKER_DIR"
  printf 'export RUN_ID=%q\n' "$RUN_ID"
} > "$RUN_DIR/env.sh" || {
  harness_fail "cannot write $RUN_DIR/env.sh"
  return 1 2>/dev/null || exit 1
}

printf 'fixture ready\n'
printf '  repo      %s\n' "$STRATUM_REPO"
printf '  binary    %s\n' "$STRATUM_BIN"
printf '  fixture   %s\n' "$FIXTURE"
printf '  evidence  %s\n' "$EVIDENCE_DIR"
# The last line is the path of the env file, so a caller that cannot
# source this script can do:
#   ENV_FILE=$(scripts/harness.sh | tail -1)
printf '%s\n' "$RUN_DIR/env.sh"
