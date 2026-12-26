# The MCP server

`stratum mcp` serves stratum's machine tools to an MCP client over stdio.
It speaks newline-delimited JSON-RPC 2.0: the client writes one request
per line on stdin, the server answers one JSON object per line on
stdout, in the order the requests arrived. stdout is the protocol
channel and carries nothing else - every diagnostic, including a config
that cannot be served, goes to stderr.

The server is hand-rolled (`internal/mcp`), not built on the official MCP
SDK. The tool list is filtered by the origin verbs the fleet actually
declares: a tool the fleet cannot run is left out of the list, not
answered with an error. There is no tool that creates or deletes a
machine - the surface is the machine-use verbs (list, exec, read,
write, url, start, stop) and nothing else.

Every check in this feature runs against the fixture's `local` origin:
`testbox` is the operator's own machine, so an exec, a read and a write
really happen on this host. A second pass in the same script builds a
fleet whose origin declares create, start, stop and url, to prove the
tool list widens; it lists the tools and never calls start or stop,
because those would reach a vendor API.

## Sub-features

- `mcp-initialize` answers `initialize` with a protocol version and the
  server's own name and version. (fake)
- `mcp-tools-list` answers `tools/list` with only the tools the origins
  in scope can run: four on the fixture, seven on the vendor-origin
  fleet. (fake)
- `mcp-tool-annotations` marks the two reads `readOnlyHint` and the
  tools that can take something away `destructiveHint`. (fake)
- `mcp-exec-read` runs a command through `tools/call` and returns its
  stdout, stderr and exit code, in the text and in the typed content.
  (fake)
- `mcp-write-read-roundtrip` writes a file with `write_file` and reads
  the same bytes back with `read_file`; the file really lands on disk.
  (fake)
- `mcp-out-of-scope-refusal` refuses a call for a machine the server
  does not serve, naming the machine and the machines that are allowed,
  and never echoing the call's body. (fake)
- `mcp-secret-scrub` a refused write's content - the fixture's stand-in
  secret - never appears in any answer, on stdout or anywhere else the
  script checks. (fake)
- `mcp-timeout` a command that runs past its `timeout_seconds` comes
  back marked `timed_out`, not as an unexplained failure. (fake)
- `mcp-trim` a command whose output passes the 65536-byte cap is cut and
  the answer says `truncated`. (fake)
- `mcp-protocol-error` a call missing a required argument is a
  `-32602` protocol error naming the argument. (fake)
- `mcp-no-create-delete` the server has no tool that creates or deletes
  a machine, on either fleet. (not built - by design; there is nothing
  to drive, and the check proves the absence)
- `mcp-live` the same surface against a real provider account: `live`
  has no script and no fixture origin that is not `local`, so this is
  `not built` as a check.

## How to get to it (user POV)

- `stratum mcp [dir] [--host NAME]`
- `stratum mcp <dir> --host <name> --host <other>` (the flag repeats)
- `stratum mcp <dir>` (no `--host`: every machine in the config is in
  scope)

The config directory is the positional `[dir]`; there is no `--config`
flag. The server validates the config before it serves: an invalid
config exits non-zero and prints the problems on stderr. A `--host`
that names no machine in the config is refused before the server
starts (`no machine named ...`).

A client configures it as an MCP server over stdio, for example
`"command": "stratum", "args": ["mcp", "/path/to/config"]`.

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run and the fixture is at `$FIXTURE`. The
  fixture's `testbox` machine sits on the `local` origin, which runs
  exec, pull and push - so the served tool list is the four tools that
  need no start, stop or url verb.
- `STRATUM_BIN` points at the built binary.

Recipe (`scripts/verify-mcp.sh`):

- **Handshake.** Send one JSON-RPC line per request on stdin:
  `initialize`, `tools/list`, then `tools/call` requests. Expected:
  the server exits `0`; stdout carries exactly one JSON line per
  request (10 requests, 10 lines); stderr stays empty.
- **initialize.** Expected: the answer carries `"protocolVersion"`.
- **tools/list on the fixture.** Expected: exactly 4 tools -
  `list_machines`, `exec_command`, `read_file`, `write_file`.
  `start_machine`, `stop_machine` and `port_url` are absent from the
  list (left out, not error answers). Exactly 2 tools carry
  `"readOnlyHint":true` (the two reads) and exactly 2 carry
  `"destructiveHint":true` (`exec_command`, `write_file`).
- **tools/call exec (read).** `exec_command` with
  `{"host":"testbox","command":"echo hello-mcp"}`. Expected: the text
  answer contains `hello-mcp` and `exit code: 0`; the typed content
  carries `"exit_code":0` and `"stdout":"hello-mcp\n"`.
- **tools/call write then read (write).** `write_file` to
  `$RUN_DIR/mcp-roundtrip.txt` with `round trip\n`, then `read_file` of
  the same path. Expected: the write answer says `wrote 11 bytes to`
  and `"bytes_written":11`; the read answer contains `round trip` and
  `"content":"round trip\n"`. After the session, the file exists on
  disk - the side effect is observed, not taken from the answer.
- **Refusal.** `exec_command` and `write_file` for host `third`, a
  machine the server does not serve. Expected: each answer is an error
  tool result (`"isError":true`) containing `outside this server`, the
  refused name `third` and `allowed: testbox`. The refused write's
  content (`stratum-secret-9f3a`, the script's stand-in secret) appears
  nowhere in stdout, and no `mcp-refused.txt` file is created.
- **Timeout.** `exec_command` with `command: "sleep 5"` and
  `timeout_seconds: 1`. Expected: the answer says `timed out after 1s`
  and `"timed_out":true`.
- **Trim.** `exec_command` with `yes x | head -c 100000`. Expected: the
  answer says `output truncated at 65536 bytes` and `"truncated":true`.
- **Protocol error.** `exec_command` with no `host` argument. Expected:
  a JSON-RPC error with `"code":-32602` and a message naming `host`.
- **Vendor-origin fleet.** A second config dir (`$RUN_DIR/fleet7`) is
  built in the script with the `instabox` origin copied from
  `config/origins/` and one `cloudbox` machine. `tools/list` against it
  returns all 7 tools (`list_machines`, `exec_command`, `read_file`,
  `write_file`, `port_url`, `start_machine`, `stop_machine`), and 3 of
  them carry `destructiveHint`. Nothing is called: start and stop would
  reach the vendor API.

## Gotchas

- stdout is the JSON-RPC channel. A diagnostic printed there breaks
  every client; the check asserts one line per request and an empty
  stderr, so a stray `fmt.Println` in the server fails the recipe.
- The tool list is filtered by what the origins declare, not by what
  the config names. The fixture's `local` origin runs exec, pull and
  push, so `start_machine`, `stop_machine` and `port_url` never appear
  on it - their absence is the pass condition, not a missing feature.
- There is no machine-create or machine-delete tool on any fleet; the
  surface is machine-use only. Do not invent one in a recipe.
- The refusal names the machine and the allowed set, and nothing else:
  the refused call's arguments (including any file body) must not come
  back in the answer. This is the secret-scrubbing contract at the MCP
  boundary - a recipe that prints the request body to debug a refusal
  would be proving the leak, not the fix.
- `timeout_seconds` defaults to 120 and is capped at 600; a recipe that
  needs a longer command must pass the flag or it will be clamped.
- `read_file` returns at most 256 KiB and says so when it trims; a
  recipe that expects the whole file fails on a large one by design.
- `--host` is repeatable and deduplicated; `--host=` with an empty value
  or a value that looks like a flag is refused at parse time. A host
  that names no machine fails before the server starts.
- The `live` label has no coverage: every case here is `fake` - the
  `local` origin proves stratum's plumbing (JSON-RPC framing, tool
  gating, scoping, refusal, scrub, timeout, trim) but says nothing
  about a real provider's verbs. Do not report a `fake` pass as
  vendor-verified.
