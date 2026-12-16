#!/usr/bin/env bash
# verify-probe-lib.sh - setup and assertions for verify-probe.sh.
#
# Usage: sourced by verify-probe.sh, never run on its own.
#
# This file knows HOW to run the probe and how to record a verdict. It
# knows nothing about any particular case: the cases, and what each one
# is a regression against, live in verify-probe.sh next to it.

set -uo pipefail

# SCRIPT_DIR stays the directory of the SCRIPT that sourced this file:
# verify-probe.sh sets it before sourcing, so both files resolve their
# sibling fixtures from the same place.
: "${SCRIPT_DIR:?verify-probe.sh must set SCRIPT_DIR before sourcing this}"

PROBE="${PROBE_OVERRIDE:-$SCRIPT_DIR/probe-shell-leak.sh}"
HARNESS="$SCRIPT_DIR/harness.sh"

# The harnesses the cases use as fixtures.
#
# They are files rather than heredocs, so the shape of a fixture is
# reviewable on its own, and so a case can be read next to the thing it
# drives. A fixture written as a heredoc in the middle of a case is
# easy to change by accident and impossible to diff.
#
# FIXTURE_HANG_AT_EXIT blocks in the EXIT trap, so the source SUCCEEDS
# and the shell hangs later, at exit.
#
# FIXTURE_ABORT and FIXTURE_ABORT_COMMAND are the two abort shapes,
# and both are needed. FIXTURE_ABORT TERMINATES the sourcing shell
# (`exit 1`), so the source line never returns and the probe sees a
# shell that was killed mid-source. FIXTURE_ABORT_COMMAND only FAILS
# the source (a command that returns non-zero), so the source returns
# and the shell survives. They drive two different probe branches, so
# one fixture cannot stand in for the other.
FIXTURE_HANG_AT_EXIT="$SCRIPT_DIR/probe-fixture-hang-at-exit.sh"
FIXTURE_ABORT="$SCRIPT_DIR/probe-fixture-abort.sh"
FIXTURE_ABORT_COMMAND="$SCRIPT_DIR/probe-fixture-abort-command.sh"

# FIXTURE_NOUNSET and FIXTURE_PIPEFAIL turn one shell option on while
# they are being sourced, and change nothing else. Each one exists to
# drive exactly one LEAK branch of the verdict, so the nounset and the
# pipefail branches are exercised by a real leak and not merely
# present in the source.
FIXTURE_NOUNSET="$SCRIPT_DIR/probe-fixture-nounset.sh"
FIXTURE_PIPEFAIL="$SCRIPT_DIR/probe-fixture-pipefail.sh"

# The check child that goes with the probe under test.
#
# The child is part of the probe: it is the thing that reports the
# process group. When PROBE_OVERRIDE points at an OLDER probe, the
# child from THIS directory would be a different implementation from
# the one that probe actually runs, and the suite would be comparing
# mismatched halves - the old probe against the new child - and would
# pass for the wrong reason. So the child is taken from the probe's
# own directory, and falls back to this one when the probe sits
# elsewhere.
PROBE_DIR="$(cd "$(dirname "$PROBE")" && pwd)"
CHILD="$PROBE_DIR/probe-child.sh"
[ -f "$CHILD" ] || CHILD="$SCRIPT_DIR/probe-child.sh"

# The repository root. The skill lives at <repo>/.agents/skills/verify-stratum,
# so the root is four levels up from the scripts directory.
#
# It can be OVERRIDDEN, and the suite's own cases need that: they run
# a COPY of the skill in a scratch directory. Four levels up from
# <scratch>/suite-good/scripts is `/`, which EXISTS - so the copy would
# not fail loudly on a missing root, it would run its harness preflight
# against `/` and exit 2 before any case ran. The override points the
# copy at the real repository.
REPO_ROOT="${STRATUM_REPO_OVERRIDE:-$(cd "$SCRIPT_DIR/../../../.." && pwd)}"

PASS=0
FAIL=0

# A directory for the throwaway fixtures. It is NOT removed at the end:
# removing files needs approval, and a leftover temp directory is
# harmless next to a wrong verdict.
#
# The assignment is guarded, because an unguarded one is worse than a
# failure: a failed mktemp leaves WORK EMPTY, and every path built
# from it collapses to the filesystem root - run_probe would redirect
# into /clean.out, and mkdir -p "$WORK/forkbin" would create /forkbin.
# The suite would then report a wall of misleading failures, or write
# stray files as root, instead of saying it could not create its
# scratch directory. Same guard as probe-shell-leak.sh:80-87.
WORK="$(mktemp -d "${TMPDIR:-/tmp}/stratum-probe-regress.XXXXXX")" || {
  printf 'verify-probe: cannot create a scratch directory under %s\n' "${TMPDIR:-/tmp}" >&2
  exit 1
}
[ -n "$WORK" ] && [ -d "$WORK" ] || {
  printf 'verify-probe: mktemp returned no usable directory (got [%s])\n' "$WORK" >&2
  exit 1
}

# probe_bound_prefix
#
# Sets PROBE_BOUND_PREFIX to the prefix that bounds a probe run, or to the
# empty string where `timeout` is unavailable.
#
# A probe that hangs must FAIL a case, not block the suite forever. Without
# a bound the "the probe did not hang" checks could not fail, and exit
# status 124 - the code `timeout` returns - was never reachable. A check
# that cannot fail is not evidence. Where `timeout` is absent the bound is
# simply absent and those checks say nothing (the suite still runs, it
# just cannot make that claim).
#
# The timeout and the shell that runs the probe are resolved to
# ABSOLUTE paths here, and the bound WRAPS the env call rather than
# being one of its assignments. A case that sets PATH to an empty
# directory would otherwise hide the tooling the runner itself needs:
# the run would exit 127 with "env: 'timeout': No such file or
# directory" instead of running the probe at all. The bound has to be
# the one this function verified, and the runner must not depend on the
# PATH the case hands it.
#
# The case's PATH still reaches the probe - that is the point of the
# case. A probe that needs `ps` on that PATH and does not find it
# reports its own honest failure; it is not the runner's tooling
# vanishing.
#
# `timeout` forks and waits for its command rather than exec'ing it, so
# the probe runs as a child of `timeout`; `env` execs the probe shell in
# turn, adding no process of its own.
probe_bound_prefix() {
  PROBE_BOUND_PREFIX=""
  PROBE_BASH=""
  if rp_timeout_path="$(command -v timeout 2>/dev/null)" && [ -n "$rp_timeout_path" ]; then
    case "$rp_timeout_path" in
      /*) ;;
      *) rp_timeout_path="$(cd "$(dirname "$rp_timeout_path")" && pwd)/$(basename "$rp_timeout_path")" ;;
    esac
    PROBE_BOUND_PREFIX="$rp_timeout_path ${PROBE_CASE_BOUND:-120}"
  fi
  if rp_bash_path="$(command -v bash 2>/dev/null)" && [ -n "$rp_bash_path" ]; then
    case "$rp_bash_path" in
      /*) ;;
      *) rp_bash_path="$(cd "$(dirname "$rp_bash_path")" && pwd)/$(basename "$rp_bash_path")" ;;
    esac
    PROBE_BASH="$rp_bash_path"
  fi
}

# run_probe <out-file> <probe-script> <harness> [env assignments...]
#
# Runs the probe with stdout and stderr kept SEPARATE, because the
# probe's contract says the verdict appears on both streams. A test
# that only reads stdout would miss a verdict that was printed on the
# wrong stream.
run_probe() {
  rp_out="$1"
  rp_probe="$2"
  rp_harness="$3"
  shift 3
  probe_bound_prefix
  # STRATUM_REPO is passed explicitly because a mutated copy of the
  # probe lives outside the skill directory, and the probe would
  # otherwise resolve the repo root relative to ITS OWN location and
  # point the harness at a directory that is not this repository.
  #
  # The bound WRAPS the env call rather than being one of its
  # assignments. `env` execs its command, so the process tree is
  # unchanged; but a PATH assignment in "$@" then applies to the probe
  # only, and cannot hide the timeout this function resolved.
  # shellcheck disable=SC2086
  $PROBE_BOUND_PREFIX env STRATUM_REPO="$REPO_ROOT" "$@" "$PROBE_BASH" "$rp_probe" "$rp_harness" > "$rp_out" 2> "$rp_out.err"
  return $?
}

# run_probe_with_child <out> <child-script> [env assignments...]
#
# Runs the probe with a SUBSTITUTE check child. The child is what
# reports the process group, so replacing it is how a test produces a
# child that reports the wrong group, or reports none, without
# touching the probe itself.
#
# The same bound applies here: a substitute child is exactly the kind
# that hangs, and a case exercising one has to reach its verdict.
run_probe_with_child() {
  rp_out="$1"
  rp_child="$2"
  shift 2
  probe_bound_prefix
  # The bound wraps the env call here too, for the same reason.
  # shellcheck disable=SC2086
  $PROBE_BOUND_PREFIX env STRATUM_REPO="$REPO_ROOT" CHILD_SCRIPT="$rp_child" "$@" \
    "$PROBE_BASH" "$PROBE" "$HARNESS" > "$rp_out" 2> "$rp_out.err"
  return $?
}

# require_working_harness
#
# The suite sources THIS repository's harness.sh as the clean harness
# under test, and that harness builds the CLI before it does anything
# else. If the build fails - no Go toolchain, no writable build cache,
# a broken tree - the harness aborts, and every case in the suite then
# fails with a probe verdict like "EXIT TRAP NOT CHECKED (the harness
# aborted)".
#
# That is a wall of misleading failures: the probe may be perfect and
# the harness broken, and the report cannot tell the two apart. So the
# harness is exercised ONCE here, before any case runs. If it cannot
# do its own job, the suite says so and stops, instead of blaming the
# probe for the harness's failure.
require_working_harness() {
  rwh_log="$WORK/harness-preflight.log"
  if ! env STRATUM_REPO="$REPO_ROOT" bash "$HARNESS" > "$rwh_log" 2>&1; then
    printf 'verify-probe: the harness under test could not run, so the suite\n' >&2
    printf 'verify-probe: proves nothing about the probe. The harness said:\n' >&2
    sed 's/^/  /' "$rwh_log" >&2
    exit 2
  fi
  # The preflight BUILT a CLI and left a scratch directory behind. The
  # harness was run in `executed` mode, which deliberately keeps its
  # fixture so env.sh stays usable - but nobody is going to use it, and
  # every suite run would otherwise leak a binary and a directory under
  # /tmp. The directory is removed here, through the same guarded
  # pattern the harness's own cleanup uses: only a mktemp directory
  # under TMPDIR, and never anything else.
  rwh_env="$(tail -1 "$rwh_log")"
  if [ -f "$rwh_env" ]; then
    rwh_run_dir="$(sed -n 's/^export RUN_DIR=//p' "$rwh_env" | tail -1)"
    # The value is shell-escaped by the harness, so it is read back by
    # the shell that wrote it, not by a pattern match.
    eval "rwh_run_dir=$rwh_run_dir"
    case "${rwh_run_dir:-}" in
      "${TMPDIR:-/tmp}"/stratum-verify-*) rm -rf -- "$rwh_run_dir" ;;
    esac
  fi
}

check() {
  # check <name> <condition-result> <detail>
  if [ "$2" -eq 0 ]; then
    PASS=$((PASS + 1))
    printf '  [PASS] %s\n' "$1"
  else
    FAIL=$((FAIL + 1))
    printf '  [FAIL] %s\n' "$1"
    printf '         %s\n' "$3"
  fi
}

# check_grep <name> <pattern> <file> <detail>
#
# Asserts that the file contains the pattern.
#
# The grep status has to be captured HERE, not by the caller. `check`
# ends in a printf, so the `$?` after a `check` call is that call's
# status - always 0 - and never the grep's. An assertion written as
#
#   grep -q PATTERN FILE
#   check 'name' "$?"
#
# therefore asserts on the PREVIOUS check's status and can never fail:
# the suite would still report [PASS] for a probe that had stopped
# printing its verdict entirely. This helper runs the grep and asserts
# on what it actually returned.
#
# The pattern is an EXTENDED regular expression, matched with grep -E.
# -E is POSIX and portable. The default Basic Regular Expression is
# not: POSIX BRE has no alternation operator at all, so `A\|B` is an
# undefined escape there and matches neither alternative on a strict
# implementation - the assertion would report a correct probe as a
# failure. run-all.sh already greps with -E, so this keeps the skill
# on one dialect.
check_grep() {
  if grep -qE -- "$2" "$3" 2>/dev/null; then
    check "$1" 0 "$4"
  else
    check "$1" 1 "$4"
  fi
}

# check_no_grep <name> <pattern> <file> <detail>
#
# Asserts that the file does NOT contain the pattern.
#
# ONLY exit status 1 counts as "no match". Exit status 2 is grep's own
# error - the file is missing, or the pattern is invalid - and status 0
# is a match. Treating every nonzero status as "no match" made this
# helper pass on a MISSING FILE, so an assertion about a file that was
# never there could never fail. check_grep already fails on any nonzero
# status; this one has to as well, for the same reason.
check_no_grep() {
  cng_rc=0
  grep -qE -- "$2" "$3" 2>/dev/null || cng_rc=$?
  if [ "$cng_rc" -eq 1 ]; then
    check "$1" 0 "$4"
  else
    check "$1" 1 "$4"
  fi
}
