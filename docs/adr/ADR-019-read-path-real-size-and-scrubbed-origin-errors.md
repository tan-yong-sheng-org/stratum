# ADR-019: the read path reports the file's real size, and origin error text is scrubbed

## Status

Accepted - 2026-12-25. The code lands with it: `internal/mcp/tools.go`
(`runReadFile`) and `internal/apply/scrub.go`.

## Context

Two things reach an agent from a machine: the answer to a command, and
the text of a file. Both are shaped by the limits the kit puts on them,
and both limits can make a short answer look like a whole one.

`read_file` answers with at most 256 KiB of the file. The tool said only
that the answer was trimmed, so a caller could not tell a 200 byte file
from a 4 MiB file whose first 256 KiB came back. The caller had to guess:
was this file short, or was the read cut short?

The binary check made it worse. It ran over the whole file, so a file
that was text where the answer stopped and binary after it was refused
outright - the caller lost the text it had in order to learn about
bytes it could not see.

Separately, the text that comes back from an origin is not only the
command's output. An adapter that fails prints its own diagnostics, and
an adapter holds the operator's API key in its environment. If that text
reaches an agent, the credential reaches the agent's transcript, and the
transcript is exactly the thing the operator cannot redact afterwards.

## Decision

**The read path reports the file's real size.** `read_file` answers with
`bytes`, the file's own size, next to `truncated`, which says whether
the answer stopped at the limit. A short answer can now be told apart
from a short file.

**The checks run on the answer, not on the whole file.** The binary and
UTF-8 checks read the bytes that came back. A file that is text where the
answer stops and binary after it is still text to the caller, and the
caller gets the text it did get.

**The origin error text is scrubbed.** `internal/apply/scrub.go` builds a
set from the origin's own settings and the secret-shaped values in the
config, and replaces those values wherever they appear - in the
command's output, in the origin's diagnostics and in the text of an
error. The scrub runs before the answer is cut to the cap, so a value
that straddles the cap is replaced whole, and a replacement can never
grow the answer past the cap.

## Consequences

- An agent can tell a short file from a trimmed answer, without asking
  twice.
- A file that turns binary past the limit is no longer refused; the
  caller sees the text it has and the flag that says it does not have
  all of it.
- A failing origin call cannot print a credential, whether it failed in
  the middle of a command or before it started.
- The scrub is a replacement, not a removal: the answer keeps its shape,
  and the length of a secret does not leak through the length of the
  text around it.

## Alternatives considered

- **Refuse a file that is binary anywhere.** Rejected: the caller cannot
  act on a file it is not shown, and refusing throws away text that was
  readable.
- **Report the size of the answer only.** Rejected: that is the same
  number the caller already has. The point is the file's size.
- **Scrub at the MCP boundary only.** Rejected: the CLI and the web
  surface read the same answers, so the scrub belongs where the origin
  is called, not in one caller.

## Open questions

None.
