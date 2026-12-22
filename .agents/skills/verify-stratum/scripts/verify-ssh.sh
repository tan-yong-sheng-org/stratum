#!/usr/bin/env bash
# verify-ssh.sh - the `stratum ssh` verb, driven end to end.
#
# The fixture gains a second origin: the ssh origin, whose ssh-config verb
# prints a block out of the machine's own settings and never touches the
# network. The testbox machine stays on the local origin, which declares
# no ssh-config verb, so the refusal path is driven by the same fixture.
#
# The contract:
#   --print -> the block on stdout, exit 0, nothing on stderr
#   an origin without the ssh-config verb -> exit 1, "stratum:" line
#   a machine that is not in the fleet -> exit 1, "stratum:" line
#   ssh's own exit code -> stratum's exit code
#   the operator's options after "--" reach ssh

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=ssh
SKIP=0

# skip <name> <reason>
#
# A case that CANNOT run on this machine is reported, not silently
# dropped and not counted as a pass. The tally carries the count, so
# passed + failed + skipped adds up to the number of checks.
skip() {
  SKIP=$((SKIP + 1))
  printf '  [SKIP] %s\n' "$1"
  printf '         %s\n' "$2"
}

# The ssh origin prints its ssh_config block from the machine's settings
# alone, so the check needs no host and no vendor account.
cp -R "$STRATUM_REPO/config/origins/ssh" "$FIXTURE/origins/" \
  || { printf 'cannot copy config/origins/ssh into the fixture\n' >&2; exit 1; }
cat >> "$FIXTURE/config.toml" <<'EOF' || { printf 'cannot extend the fixture config\n' >&2; exit 1; }

[origins.remote]
type = "ssh"

[machines.remotebox]
origin = "remote"
EOF

# --print hands out the block without connecting.
expect_exit "$F" print 0 -- "$STRATUM_BIN" ssh "$FIXTURE" --host remotebox --print
expect_stdout "$F" print "^Host remotebox$"
expect_stdout "$F" print "HostName remotebox"
expect_no_stderr "$F" print "stratum:"

# An origin that declares no ssh-config verb is refused by name: the
# local origin has no ssh entry point and stratum does not invent one.
expect_exit "$F" no-verb 1 -- "$STRATUM_BIN" ssh "$FIXTURE" --host testbox --print
expect_stderr "$F" no-verb 'does not support the "ssh-config" verb'
expect_no_stdout "$F" no-verb "^Host "

# A machine that is not in the fleet is refused before any origin runs.
expect_exit "$F" no-machine 1 -- "$STRATUM_BIN" ssh "$FIXTURE" --host nope --print
expect_stderr "$F" no-machine "no machine named"

# A flag without a value is refused before any origin runs.
expect_exit "$F" bad-flags 1 -- "$STRATUM_BIN" ssh "$FIXTURE" --host
expect_stderr "$F" bad-flags "--host needs a value"

# The session itself: ssh is asked to connect to a host that is not
# there. Its exit code is stratum's exit code, and its own stderr says
# why it ended.
if command -v ssh >/dev/null 2>&1; then
  expect_exit "$F" session 255 -- "$STRATUM_BIN" ssh "$FIXTURE" --host remotebox \
    -- -o BatchMode=yes -o ConnectTimeout=5
  expect_stderr "$F" session "^ssh: "
  expect_no_stdout "$F" session "^Host "
else
  skip "session" "there is no ssh client on PATH, so the session cannot be driven"
fi

printf '\n%s: %s passed, %s failed' "$F" "$PASS" "$FAIL"
[ "$SKIP" -gt 0 ] && printf ', %s skipped' "$SKIP"
printf '\n'
[ "$FAIL" -eq 0 ]
