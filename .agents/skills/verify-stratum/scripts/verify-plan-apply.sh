#!/usr/bin/env bash
# verify-plan-apply.sh - plan, apply, and the component side effect.
#
# Proves the operator can preview the deploy steps, run them, and see the
# component's real effect on the host, then re-apply and see it skipped.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=plan-apply

# plan prints the ordered steps and changes nothing.
expect_exit "$F" plan 0 -- "$STRATUM_BIN" plan "$FIXTURE"
expect_stdout "$F" plan "testbox"
expect_stdout "$F" plan "component  marker"
expect_no_file "$F" plan "$MARKER_DIR/marker.txt"

# plan --json gives the same steps as machine-readable output.
expect_exit "$F" plan-json 0 -- "$STRATUM_BIN" plan "$FIXTURE" --json
expect_stdout "$F" plan-json "\"kind\": \"component\""

# apply runs the steps; the marker component's install script really runs
# and leaves its file behind.
expect_exit "$F" apply 0 -- "$STRATUM_BIN" apply "$FIXTURE"
expect_stdout "$F" apply "\[ok\] component marker installed"
expect_file "$F" apply "$MARKER_DIR/marker.txt" "marker installed"

# A second apply skips the unchanged component (ADR-010).
expect_exit "$F" reapply 0 -- "$STRATUM_BIN" apply "$FIXTURE"
expect_stdout "$F" reapply "unchanged since last apply"

# --dry-run prints the plan and does not touch the host.
rm -f "$MARKER_DIR/marker.txt"
expect_exit "$F" apply-dry-run 0 -- "$STRATUM_BIN" apply "$FIXTURE" --dry-run
expect_no_file "$F" apply-dry-run "$MARKER_DIR/marker.txt"
# The dry run must actually PRINT the plan. Without this the check
# above would pass for a dry run that printed nothing at all, which is
# exactly the failure the operator would not notice.
expect_stdout "$F" apply-dry-run "marker"

# The dry run changed nothing on the host, and the lockfile still records
# the component as applied, so a plain apply still skips it.
expect_exit "$F" apply-after-dry 0 -- "$STRATUM_BIN" apply "$FIXTURE"
expect_stdout "$F" apply-after-dry "unchanged since last apply"
expect_no_file "$F" apply-after-dry "$MARKER_DIR/marker.txt"

# --force reinstalls it even though the lockfile says it is unchanged.
expect_exit "$F" apply-force 0 -- "$STRATUM_BIN" apply "$FIXTURE" --force
expect_file "$F" apply-force "$MARKER_DIR/marker.txt" "marker installed"

summary "$F"
