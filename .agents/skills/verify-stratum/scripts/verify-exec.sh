#!/usr/bin/env bash
# verify-exec.sh - the `stratum exec` verb, driven end to end.
#
# The fixture's testbox machine sits on the local origin, so every exec
# here really runs on this host: the CLI parses the flags, apply.Exec
# shapes the origin call, the local origin.sh runs the command, and the
# CLI passes on stdout, stderr and the exit code.
#
# The contract:
#   stdout -> stdout, stderr -> stderr, exit code -> exit code
#   timeout -> exit 124, one "stratum: remote command timed out" line
#   local error (no such machine, bad flags) -> exit 1, "stratum:" line
#   no exit status at all (killed by a signal) -> exit 1, "stratum:" line
#   a failed remote command adds no "stratum:" line of its own
#   the command's input reaches the remote command, over the local
#     origin and over ssh

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=exec

# The ssh origin, so the input can be carried over a real transport and
# not only over the local one. The fixture gains the origin and a machine
# on it; the fake ssh client stands in for OpenSSH.
cp -R "$STRATUM_REPO/config/origins/ssh" "$FIXTURE/origins/" \
  || { printf 'cannot copy config/origins/ssh into the fixture\n' >&2; exit 1; }

cat >> "$FIXTURE/config.toml" <<'EOF' || { printf 'cannot extend the fixture config\n' >&2; exit 1; }

[origins.remote]
type = "ssh"

[machines.remotebox]
origin = "remote"
EOF

# The fake ssh client. It stands in for OpenSSH in the three ways these
# cases depend on: it runs the remote command with its own stdin, it
# replaces that stdin with the null device when the effective StdinNull
# setting says yes, and it answers the -G probe the adapter uses to ask
# whether the client knows the option. A command-line -o wins over the
# user ssh config, which is the precedence the case is about.
#
# With FAKE_SSH_OLD=1 it behaves like a client from before OpenSSH 8.7:
# it refuses an option it does not know, on the probe and on the exec
# alike, and it cannot read StdinNull out of a config file either.
FAKE_SSH_DIR="$RUN_DIR/fake-ssh"
mkdir -p "$FAKE_SSH_DIR"
cat > "$FAKE_SSH_DIR/ssh" <<'EOF' || exit 1
#!/usr/bin/env bash
if [ "${FAKE_SSH_OLD:-}" = 1 ]; then
  for arg in "$@"; do
    case "$arg" in
      StdinNull=*)
        echo "command-line: line 0: Bad configuration option: stdinnull" >&2
        exit 255
        ;;
    esac
  done
fi

# ssh -G prints the effective configuration and connects to nothing. Every
# invocation is recorded, probe and exec apart, so a case can check what the
# adapter put on the command line.
for arg in "$@"; do
  if [ "$arg" = "-G" ]; then
    printf 'probe %s\n' "$*" >> "${FAKE_SSH_ARGS_LOG:-/dev/null}"
    echo "stinnul no"
    exit 0
  fi
done
printf 'exec %s\n' "$*" >> "${FAKE_SSH_ARGS_LOG:-/dev/null}"

# The remote command is the last argument: the kit joins the argv into
# one shell string and hands it over as the command to run.
cmd=""
for arg in "$@"; do cmd="$arg"; done

effective=no
if [ "${FAKE_SSH_OLD:-}" != 1 ] && [ -f "$HOME/.ssh/config" ]; then
  found="$(sed -n 's/^[[:space:]]*StdinNull[[:space:]][[:space:]]*\([a-z]*\).*/\1/p' "$HOME/.ssh/config" | head -1)"
  [ -n "$found" ] && effective="$found"
fi
for arg in "$@"; do
  case "$arg" in
    StdinNull=*) effective="${arg#StdinNull=}" ;;
  esac
done

if [ "$effective" = yes ]; then
  exec 0</dev/null
fi
exec bash -c "$cmd"
EOF
chmod +x "$FAKE_SSH_DIR/ssh"

# A user ssh config that asks for the null device, so the pin on the
# adapter's command line has something to overrule. The home is a
# scratch one: the operator's own ssh config is never written to.
SSH_HOME="$RUN_DIR/ssh-home"
mkdir -p "$SSH_HOME/.ssh" "$SSH_HOME/.stratum"
cat > "$SSH_HOME/.ssh/config" <<'EOF' || exit 1
Host *
  StdinNull yes
EOF

# The scratch home of a client that is too old to know StdinNull: its
# config cannot carry the setting either, so it has none.
SSH_HOME_OLD="$RUN_DIR/ssh-home-old"
mkdir -p "$SSH_HOME_OLD/.ssh" "$SSH_HOME_OLD/.stratum"
cat > "$SSH_HOME_OLD/.ssh/config" <<'EOF' || exit 1
Host *
  ServerAliveInterval 30
EOF

# A clean command: stdout arrives on stdout, nothing on stderr.
expect_exit "$F" stdout 0 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox -- echo hello-exec
expect_stdout "$F" stdout "^hello-exec$"
expect_no_stderr "$F" stdout "stratum:"

# Stderr stays on stderr and does not leak into stdout.
expect_exit "$F" stderr 0 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox -- sh -c "echo remote-error >&2"
expect_stderr "$F" stderr "^remote-error$"
expect_no_stdout "$F" stderr "remote-error"

# A failing remote command: its exit code comes back, and stratum does not
# add a line of its own (the output is already the explanation).
expect_exit "$F" exit-code 7 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox -- sh -c "exit 7"
expect_no_stderr "$F" exit-code "stratum:"

# A remote command killed by a signal has no exit status (go reports -1).
# stratum exits 1 with a line of its own instead of passing a negative code on.
expect_exit "$F" no-status 1 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox -- sh -c 'kill -TERM $$'
expect_stderr "$F" no-status "remote command on testbox ended without an exit status"
expect_no_stdout "$F" no-status "stratum:"

# A timeout is its own outcome: 124, a stratum line naming the limit, and
# the output produced before the cut is kept.
expect_exit "$F" timeout 124 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox --timeout 1 -- sh -c "echo before-timeout; sleep 5"
expect_stdout "$F" timeout "^before-timeout$"
expect_stderr "$F" timeout "remote command timed out after 1s"

# A timeout line starts on a line of its own even when the remote's last
# stderr byte was not a newline; the remote's own bytes stay unchanged.
expect_exit "$F" timeout-no-newline 124 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox --timeout 1 -- sh -c "printf partial-stderr >&2; sleep 5"
expect_stderr "$F" timeout-no-newline "^partial-stderr$"
expect_stderr "$F" timeout-no-newline "^stratum: remote command timed out after 1s$"

# The stderr is byte-exact: the remote's own bytes, then the separator
# newline, then the stratum line, and nothing else. Build the same bytes
# independently and compare; then prove the comparison can fail by
# changing one byte of a copy.
expected="$RUN_DIR/timeout-no-newline-expected"
printf 'partial-stderr\nstratum: remote command timed out after 1s\n' > "$expected"
if cmp -s "$expected" "$EVIDENCE_DIR/$F/timeout-no-newline.stderr"; then
  ok "$F" timeout-no-newline-exact "the remote bytes then the timeout line, byte for byte"
else
  bad "$F" timeout-no-newline-exact "differs from the remote bytes then the timeout line"
fi
printf x >> "$expected"
if cmp -s "$expected" "$EVIDENCE_DIR/$F/timeout-no-newline.stderr"; then
  bad "$F" timeout-no-newline-control "a one-byte change still matched"
else
  ok "$F" timeout-no-newline-control "a one-byte change is caught"
fi

# --cwd changes the working directory; a missing one fails on the remote
# side, with the cd error on stderr and exit code 1 (the shell's).
expect_exit "$F" cwd 0 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox --cwd /tmp -- pwd
expect_stdout "$F" cwd "^/tmp$"
expect_exit "$F" cwd-missing 1 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox --cwd /nope-not-here -- echo hi
expect_stderr "$F" cwd-missing "cd:"

# Arguments reach the remote command intact: quoting is stratum's job, not
# the caller's. The remote shell must see the two words, not run a second
# command.
expect_exit "$F" quoting 0 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox -- printf '%s\n' "a b" '; echo injected'
expect_stdout "$F" quoting "^a b$"
expect_stdout "$F" quoting "^; echo injected$"
expect_no_stdout "$F" quoting "^injected$"

# The command's input reaches the remote command. The local origin declares
# the exec-stdin capability, so a line piped into the CLI comes back out of
# the remote cat.
expect_exit "$F" stdin 0 -- bash -c "printf 'a line of input\n' | '$STRATUM_BIN' exec '$FIXTURE' --host testbox -- cat"
expect_stdout "$F" stdin "^a line of input$"

# The input reaches a remote command over ssh, even though the user's
# ssh config asks for the null device: the adapter pins StdinNull=no on
# the command line, and a command-line option wins over the config file.
expect_exit "$F" ssh-stdin 0 -- bash -c "printf 'a line of input\n' | env HOME='$SSH_HOME' PATH='$FAKE_SSH_DIR:$PATH' FAKE_SSH_ARGS_LOG='$RUN_DIR/fake-ssh-args.log' '$STRATUM_BIN' exec '$FIXTURE' --host remotebox -- cat"
expect_stdout "$F" ssh-stdin "^a line of input$"

# A client from before OpenSSH 8.7 does not know the option the adapter
# pins, and refuses a command line it cannot parse. The pin is skipped
# for such a client, not forced: the command still runs and still gets
# its input.
expect_exit "$F" ssh-stdin-old 0 -- bash -c "printf 'a line of input\n' | env HOME='$SSH_HOME_OLD' PATH='$FAKE_SSH_DIR:$PATH' FAKE_SSH_OLD=1 FAKE_SSH_ARGS_LOG='$RUN_DIR/fake-ssh-args.log' '$STRATUM_BIN' exec '$FIXTURE' --host remotebox -- cat"
expect_stdout "$F" ssh-stdin-old "^a line of input$"

# exec is one-shot command execution, not an interactive session: the
# adapter passes -T, so a user ssh config that forces a pty cannot make the
# remote side process the forwarded input as terminal bytes. The fake
# client records its arguments; every exec invocation must carry the flag.
#
# The two ssh cases above each run one remote command, so the client must
# have been called twice. A case that never reached the client would leave
# the log short, and a check that only asks whether every recorded call
# carries -T would pass on one call that should have been two.
exec_count="$(grep -c '^exec ' "$RUN_DIR/fake-ssh-args.log" 2>/dev/null || true)"
exec_args="$(grep '^exec ' "$RUN_DIR/fake-ssh-args.log" 2>/dev/null || true)"
exec_count="${exec_count:-0}"
if [ "$exec_count" -ne 2 ]; then
  bad "$F" ssh-no-pty "the ssh client was called $exec_count times, not the 2 the two ssh cases make"
elif ! printf '%s\n' "$exec_args" | grep -v ' -T ' | grep -q .; then
  ok "$F" ssh-no-pty "every exec invocation carries -T"
else
  bad "$F" ssh-no-pty "an exec invocation is missing -T"
fi

# Local errors: bad flags, unknown machine. Each exits 1 with a stratum line.
expect_exit "$F" unknown-host 1 -- "$STRATUM_BIN" exec "$FIXTURE" --host nope -- echo hi
expect_stderr "$F" unknown-host 'no machine named "nope"'
expect_exit "$F" no-host 1 -- "$STRATUM_BIN" exec "$FIXTURE" -- echo hi
expect_stderr "$F" no-host "exec needs --host NAME"
expect_exit "$F" no-command 1 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox
expect_stderr "$F" no-command "exec needs a command after --"
expect_exit "$F" bad-timeout 1 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox --timeout 0 -- echo hi
expect_stderr "$F" bad-timeout "timeout needs whole seconds greater than 0"

# Bounded output: 2000 lines of 41 bytes is about 80 KiB, over the 64 KiB
# per-stream cap, so stdout is cut and carries the marker on the same
# stream. Pure bash so the case depends on nothing but the shell.
expect_exit "$F" truncated 0 -- "$STRATUM_BIN" exec "$FIXTURE" --host testbox -- bash -c 'i=0; while [ "$i" -lt 2000 ]; do echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa; i=$((i+1)); done'
expect_stdout "$F" truncated "output truncated at 65536 bytes"

# The cut is exact: the first 65536 bytes and nothing else, then the marker.
# Build the same bytes independently and compare; then prove the comparison
# can fail by changing one byte of a copy.
payload="$RUN_DIR/truncated-payload"
expected="$RUN_DIR/truncated-expected"
i=0
while [ "$i" -lt 2000 ]; do
  echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
  i=$((i + 1))
done > "$payload"
head -c 65536 "$payload" > "$expected"
printf '\n[stratum: output truncated at 65536 bytes]\n' >> "$expected"
if cmp -s "$expected" "$EVIDENCE_DIR/$F/truncated.stdout"; then
  ok "$F" truncated-exact "the first 65536 bytes plus the marker, byte for byte"
else
  bad "$F" truncated-exact "differs from the first 65536 bytes plus the marker"
fi
printf x >> "$expected"
if cmp -s "$expected" "$EVIDENCE_DIR/$F/truncated.stdout"; then
  bad "$F" truncated-control "a one-byte change still matched"
else
  ok "$F" truncated-control "a one-byte change is caught"
fi

summary "$F"
