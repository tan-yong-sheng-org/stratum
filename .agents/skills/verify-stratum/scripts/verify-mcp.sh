#!/usr/bin/env bash
# verify-mcp.sh - the MCP server, driven over stdio.
#
# The server speaks newline-delimited JSON-RPC 2.0: the requests go in on
# stdin, the answers come out on stdout, one JSON object per line. This
# script drives it with raw JSON-RPC, the way a client would: no client
# library, no node, just the bytes on the wire.
#
# The contract:
#   initialize  -> a result that names a protocol version
#   tools/list  -> only the tools the origins in scope can actually run
#   tools/call  -> the answer, the typed content beside it, and the
#                  failure mode: a refusal, a timeout, a trimmed answer
#
# The fixture's testbox machine sits on the local origin, so every exec,
# read and write here really runs on this host.
#
# Nothing here starts or stops a machine. The fleet whose origin declares
# the create/start/stop verbs is listed and never called: calling it would
# reach a vendor API and cost money.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=mcp

# The file the write and the read share.
ROUNDTRIP="$RUN_DIR/mcp-roundtrip.txt"
# The body of the out-of-scope write. No answer may carry it: a refusal
# says what was refused, never what the body held.
SECRET="stratum-secret-9f3a"

# mcp_session <step> <config-dir> [args...] - reads JSON-RPC requests from
# stdin, runs the server over them and leaves the answers in the evidence.
#
# The server answers one request at a time, so the answers come back in
# the order the requests were sent.
mcp_session() {
  local step="$1"; shift
  local dir="$1"; shift
  local req="$RUN_DIR/mcp-$step.req.jsonl"
  cat > "$req"
  local code=0
  run "$F" "$step" -- "$STRATUM_BIN" mcp "$dir" "$@" < "$req" > /dev/null || code=$?
  return "$code"
}

# reply <step> <n> - the nth answer of a session.
reply() {
  sed -n "${2}p" "$(step_dir "$F")/$1.stdout"
}

# mcp_has <step> <n> <text> <label> - the answer must carry the text.
mcp_has() {
  if reply "$1" "$2" | grep -qF -- "$3"; then
    ok "$F" "$1" "$4"
  else
    bad "$F" "$1" "$4"
  fi
  return 0
}

# mcp_lacks <step> <n> <text> <label> - the answer must not carry the text.
mcp_lacks() {
  if reply "$1" "$2" | grep -qF -- "$3"; then
    bad "$F" "$1" "$4"
  else
    ok "$F" "$1" "$4"
  fi
  return 0
}

# tool_count <step> <n> - how many tools the tools/list answer holds.
# Every tool carries an input schema, so the schemas count the tools.
tool_count() {
  reply "$1" "$2" | grep -o '"inputSchema"' | wc -l
}

# count_hints <step> <n> <hint> - how many tools state the hint as true.
count_hints() {
  reply "$1" "$2" | grep -o "\"$3\":true" | wc -l
}

# The local fleet: one machine on the local origin, scoped to it.
local_code=0
mcp_session local "$FIXTURE" --host testbox <<EOF || local_code=$?
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"verify-mcp","version":"1"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"testbox","command":"echo hello-mcp"}}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"testbox","path":"$ROUNDTRIP","content":"round trip\n"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"testbox","path":"$ROUNDTRIP"}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"third","command":"echo nope"}}}
{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"third","path":"$RUN_DIR/mcp-refused.txt","content":"$SECRET"}}}
{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"testbox","command":"sleep 5","timeout_seconds":1}}}
{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"testbox","command":"yes x | head -c 100000"}}}
{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"exec_command","arguments":{"command":"echo hi"}}}
EOF

# The server has to answer every request and say nothing else: stdout is
# the JSON-RPC channel, so a line that is not an answer would break a
# client that reads one object per line.
if [ "$local_code" = 0 ]; then
  ok "$F" local "the server exited 0"
else
  bad "$F" local "the server exited $local_code, expected 0"
fi

local_lines="$(wc -l < "$(step_dir "$F")/local.stdout" | tr -d ' ')"
if [ "$local_lines" = 10 ]; then
  ok "$F" local "stdout carries exactly one line per request (10)"
else
  bad "$F" local "stdout carries $local_lines lines, expected 10"
fi

if [ ! -s "$(step_dir "$F")/local.stderr" ]; then
  ok "$F" local "nothing leaked onto stderr"
else
  bad "$F" local "stderr is not empty"
fi

# The handshake.
mcp_has local 1 '"protocolVersion"' "initialize answers with a protocol version"

# The tool list: the local origin runs exec, push and pull, so the tools
# that need those verbs are listed and the ones that need start, stop or
# url are not. A gated tool is left out of the list, not answered with an
# error.
if [ "$(tool_count local 2)" = 4 ]; then
  ok "$F" local "the tool list holds exactly the four tools the local origin can run"
else
  bad "$F" local "the tool list holds $(tool_count local 2) tools, expected 4"
fi
mcp_has local 2 '"name":"list_machines"' "list_machines is listed"
mcp_has local 2 '"name":"exec_command"' "exec_command is listed"
mcp_has local 2 '"name":"read_file"' "read_file is listed"
mcp_has local 2 '"name":"write_file"' "write_file is listed"
mcp_lacks local 2 '"name":"start_machine"' "start_machine is left out, not answered with an error"
mcp_lacks local 2 '"name":"stop_machine"' "stop_machine is left out, not answered with an error"
mcp_lacks local 2 '"name":"port_url"' "port_url is left out, not answered with an error"

# The annotations a client reads before it calls. The two reads are
# read-only, and the two tools that can take something away - a command
# that runs anything, a write that overwrites what was there - say they
# are destructive, so a client that trusts the hint asks first.
if [ "$(count_hints local 2 readOnlyHint)" = 2 ]; then
  ok "$F" local "the two read-only tools say so"
else
  bad "$F" local "$(count_hints local 2 readOnlyHint) tools are read-only, expected 2"
fi
if [ "$(count_hints local 2 destructiveHint)" = 2 ]; then
  ok "$F" local "exec_command and write_file say they are destructive"
else
  bad "$F" local "$(count_hints local 2 destructiveHint) tools are destructive, expected 2"
fi

# A command: the stdout and the exit code come back, in the text and in
# the typed content.
mcp_has local 3 'hello-mcp' "the command's stdout comes back"
mcp_has local 3 'exit code: 0' "the exit code comes back in the text"
mcp_has local 3 '"exit_code":0' "the exit code comes back in the typed content"
mcp_has local 3 '"stdout":"hello-mcp\n"' "the stdout comes back in the typed content"

# A write and then a read of the same file.
mcp_has local 4 'wrote 11 bytes to' "the write says how much it wrote"
mcp_has local 4 '"bytes_written":11' "the write says how much it wrote in the typed content"
mcp_has local 5 'round trip' "the read hands back what the write wrote"
mcp_has local 5 '"content":"round trip\n"' "the read hands back the content in the typed content"

# A machine the server does not serve: the refusal names the machine, the
# machines that are allowed, and nothing else.
mcp_has local 6 'outside this server' "an out-of-scope machine is refused"
mcp_has local 6 'third' "the refusal names the machine that was refused"
mcp_has local 6 'allowed: testbox' "the refusal names the machines that are allowed"
mcp_has local 6 '"isError":true' "the refusal is an error tool result"
mcp_has local 7 'outside this server' "an out-of-scope write is refused"
mcp_lacks local 7 "$SECRET" "the refusal does not carry the body that was refused"
if grep -qF -- "$SECRET" "$(step_dir "$F")/local.stdout"; then
  bad "$F" local "the body of a refused write leaked into the answers"
else
  ok "$F" local "the body of a refused write leaked nowhere"
fi

# A command that runs past its timeout is reported as timed out, not as a
# failure the caller has to guess at.
mcp_has local 8 'timed out after 1s' "a command that runs too long is reported as timed out"
mcp_has local 8 '"timed_out":true' "the timeout is in the typed content"

# A command that writes more than the cap is trimmed, and the answer says
# so.
mcp_has local 9 'output truncated at 65536 bytes' "a long output is marked as trimmed"
mcp_has local 9 '"truncated":true' "the trim is in the typed content"

# A call without the argument the tool needs is a protocol error, and the
# error says which argument is missing.
mcp_has local 10 '"code":-32602' "a call without a host is a protocol error"
mcp_has local 10 'needs a host argument' "the error names the missing argument"

# The write really landed on this host, and the refused write did not.
if [ -f "$ROUNDTRIP" ]; then
  ok "$F" local "the file the write claimed is really on disk"
else
  bad "$F" local "the file the write claimed is not on disk"
fi
if [ -f "$RUN_DIR/mcp-refused.txt" ]; then
  bad "$F" local "the refused write wrote a file anyway"
else
  ok "$F" local "the refused write wrote nothing"
fi

# The fleet with a vendor origin. The origin declares create, start, stop
# and url, so all seven tools are listed. The list is all this script
# checks: calling start or stop would reach the vendor API.
FLEET7="$RUN_DIR/fleet7"
mkdir -p "$FLEET7/origins" "$FLEET7/schema"
cp -R "$STRATUM_REPO/config/schema/." "$FLEET7/schema/"
cp -R "$STRATUM_REPO/config/origins/instabox" "$FLEET7/origins/"
cat > "$FLEET7/config.toml" <<'EOF'
[kit]
version = 1
default_runtime = "bare"

[origins.cloud]
type = "instabox"

[machines.cloudbox]
origin = "cloud"

[secrets]
EOF

fleet7_code=0
mcp_session fleet7 "$FLEET7" <<EOF || fleet7_code=$?
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"verify-mcp","version":"1"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
EOF

if [ "$fleet7_code" = 0 ]; then
  ok "$F" fleet7 "the server exited 0"
else
  bad "$F" fleet7 "the server exited $fleet7_code, expected 0"
fi

if [ "$(tool_count fleet7 2)" = 7 ]; then
  ok "$F" fleet7 "an origin with create, start, stop and url lists all seven tools"
else
  bad "$F" fleet7 "the tool list holds $(tool_count fleet7 2) tools, expected 7"
fi
mcp_has fleet7 2 '"name":"list_machines"' "list_machines is listed"
mcp_has fleet7 2 '"name":"exec_command"' "exec_command is listed"
mcp_has fleet7 2 '"name":"read_file"' "read_file is listed"
mcp_has fleet7 2 '"name":"write_file"' "write_file is listed"
mcp_has fleet7 2 '"name":"port_url"' "port_url is listed"
mcp_has fleet7 2 '"name":"start_machine"' "start_machine is listed"
mcp_has fleet7 2 '"name":"stop_machine"' "stop_machine is listed"

# Three of the seven are destructive: the command, the write and the
# stop. The other four only add or only read.
if [ "$(count_hints fleet7 2 destructiveHint)" = 3 ]; then
  ok "$F" fleet7 "the command, the write and the stop say they are destructive"
else
  bad "$F" fleet7 "$(count_hints fleet7 2 destructiveHint) tools are destructive, expected 3"
fi

summary "$F"
