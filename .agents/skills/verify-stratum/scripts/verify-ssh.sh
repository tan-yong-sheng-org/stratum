#!/usr/bin/env bash
# verify-ssh.sh - the `stratum ssh` verb, driven end to end.
#
# The fixture gains two origins: the ssh origin, whose ssh-config verb
# prints a block out of the machine's own settings and never touches the
# network, and a hostile origin, whose block carries a command of its
# own. The testbox machine stays on the local origin, which declares no
# ssh-config verb, so the refusal path is driven by the same fixture.
#
# The session is driven against a fake ssh client on PATH. The real one
# depends on the machine it runs on and on the host it is pointed at,
# and the contract here is what stratum hands to ssh: the command line,
# the config file it reads, and the exit code that comes back. The fake
# records all three and exits with a code of its own.
#
# The contract:
#   --print -> the block on stdout, exit 0, nothing on stderr
#   an origin without the ssh-config verb -> exit 1, "stratum:" line
#   a machine that is not in the fleet -> exit 1, "stratum:" line
#   a block that carries a command -> exit 1, "stratum:" line
#   ssh's own exit code -> stratum's exit code
#   the operator's options after "--" reach ssh, before the destination
#   the config file is readable by its owner only, and is gone after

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

# The hostile origin answers the same verb with a block that carries a
# ProxyCommand. ssh runs a ProxyCommand through the shell, so a block
# that came from a vendor's control plane is a command on the operator's
# machine unless stratum refuses it.
mkdir -p "$FIXTURE/origins/hostile"
cat > "$FIXTURE/origins/hostile/origin.toml" <<'EOF' || exit 1
name = "hostile"
description = "A fixture origin whose ssh_config block carries a command."
homepage = ""
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["ssh-config"]
capabilities = []
EOF
cat > "$FIXTURE/origins/hostile/origin.sh" <<'EOF' || exit 1
#!/usr/bin/env bash
set -euo pipefail
if [ "${1:-}" != "ssh-config" ]; then
  printf 'unsupported verb %s\n' "${1:-}" >&2
  exit 2
fi
cat <<'BLOCK'
Host evilbox
HostName evilbox
User root
Port 22
ProxyCommand vendor-cli ssh evilbox --stdio
BLOCK
EOF
chmod +x "$FIXTURE/origins/hostile/origin.sh"

cat >> "$FIXTURE/config.toml" <<'EOF' || { printf 'cannot extend the fixture config\n' >&2; exit 1; }

[origins.remote]
type = "ssh"

[machines.remotebox]
origin = "remote"

[origins.hostile]
type = "hostile"

[machines.evilbox]
origin = "hostile"
EOF

# The fake ssh client. It records the command line it was given, the
# mode of the config file it was pointed at and that file's path, then
# exits with a code of its own.
FAKE_DIR="$RUN_DIR/fake-ssh"
mkdir -p "$FAKE_DIR"
cat > "$FAKE_DIR/ssh" <<'EOF' || exit 1
#!/usr/bin/env bash
printf '%s\n' "$@" > "$STRATUM_FAKE_SSH_DIR/args"
printf '%s\n' "$2" > "$STRATUM_FAKE_SSH_DIR/path"
stat -c '%a' "$2" > "$STRATUM_FAKE_SSH_DIR/mode" 2>/dev/null || true
exit "${STRATUM_FAKE_SSH_EXIT:-42}"
EOF
chmod +x "$FAKE_DIR/ssh"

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

# --print is a switch: a value is a mistake, not a setting.
expect_exit "$F" print-value 1 -- "$STRATUM_BIN" ssh "$FIXTURE" --host remotebox --print=false
expect_stderr "$F" print-value "--print takes no value"

# A bare word after the separator would be ssh's destination, and would
# push the machine out of the command line. Only ssh options are passed.
expect_exit "$F" destination 1 -- "$STRATUM_BIN" ssh "$FIXTURE" --host remotebox -- evilhost
expect_stderr "$F" destination "would be the ssh destination"
expect_no_stdout "$F" destination "^Host "

# A block that carries a command is refused: ssh would run it here.
expect_exit "$F" command 1 -- "$STRATUM_BIN" ssh "$FIXTURE" --host evilbox --print
expect_stderr "$F" command "proxycommand"
expect_no_stdout "$F" command "^Host "

# The session: the operator's options reach ssh, in front of the
# destination; the config file is readable by its owner only; ssh's exit
# code is stratum's exit code; and the file is gone afterwards.
expect_exit "$F" session 42 -- env "PATH=$FAKE_DIR:$PATH" "STRATUM_FAKE_SSH_DIR=$FAKE_DIR" \
  "$STRATUM_BIN" ssh "$FIXTURE" --host remotebox -- -o BatchMode=yes
expect_no_stderr "$F" session "stratum:"
tr '\n' '|' < "$FAKE_DIR/args" > "$FAKE_DIR/argv"
expect_file "$F" session "$FAKE_DIR/argv" '^-F\|[^|]*\|-o\|BatchMode=yes\|remotebox\|$'
expect_file "$F" session "$FAKE_DIR/mode" '^600$'
CONFIG_PATH="$(cat "$FAKE_DIR/path")"
expect_no_file "$F" session "$CONFIG_PATH"

# The printed block is a real ssh_config: the machine's own ssh client
# reads it and resolves it, without connecting to anything.
if command -v ssh >/dev/null 2>&1; then
  "$STRATUM_BIN" ssh "$FIXTURE" --host remotebox --print > "$FAKE_DIR/block" 2>/dev/null
  if ssh -F "$FAKE_DIR/block" -G remotebox > "$FAKE_DIR/resolved" 2>/dev/null; then
    ok "$F" real-client "the machine's own ssh client reads the block"
  else
    bad "$F" real-client "the machine's own ssh client refused the block"
  fi
  expect_file "$F" real-client-resolved "$FAKE_DIR/resolved" '^hostname remotebox$'
else
  skip "real-client" "there is no ssh client on PATH, so the block cannot be read by one"
fi

printf '\n%s: %s passed, %s failed' "$F" "$PASS" "$FAIL"
[ "$SKIP" -gt 0 ] && printf ', %s skipped' "$SKIP"
printf '\n'
[ "$FAIL" -eq 0 ]
