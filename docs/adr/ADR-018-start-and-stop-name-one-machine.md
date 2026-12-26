# ADR-018: start_machine and stop_machine name one machine

## Status

Accepted - 2026-12-25. The code lands with it: `internal/mcp/tools.go`
requires the `host` argument on both tools, and `internal/mcp/server_test.go`
holds the cases that prove it.

## Context

Spec #119 names seven machine tools. Two of them change the state of a
machine: `start_machine` and `stop_machine`. The spec says they "call the
existing lifecycle behavior for a single named machine".

The shipped tools took the `host` argument as optional. A call that left
it out started or stopped every machine the origin listed. That is a
fleet-wide power behind a field the agent could forget, and the failure
is silent: the tool answers "ok" and the fleet is down.

The recorded answers in issue #146 do not ask for this to change. Their
Q2 answers a different question - what a call that names no host may
reach - and their answer is the machines named in the config document,
which is what the operator consented to by starting the server with that
config. Q4 is stricter still: the agent starts and stops *declared*
machines and never creates or deletes one. "Machine-scoped" in those
answers means the authority stops at the machine, not that a call reaches
exactly one machine.

So the gap was narrow and it was in the two lifecycle tools: a start or a
stop should never be able to mean "the fleet".

## Decision

`start_machine` and `stop_machine` require `host`. A call without it is
refused with a "needs a host" error, the same way `exec_command`,
`read_file`, `write_file` and `port_url` refuse a missing argument.

The scope check still applies on top of it: the machine named has to be
one of the machines in the config document the server was started with.
Naming a machine the operator did not declare is refused, whether or not
the origin knows it.

The other five tools are unchanged. `list_machines` names no host and
lists the declared machines, which is what the recorded answer says it
may do.

## Consequences

- An agent can still stop a machine it was given the name of. It cannot
  stop a fleet by omission.
- The refusal is the tool's own error, so the agent sees what went
  wrong without the server guessing which machine was meant.
- The spec #119 text and the code now agree.

## Alternatives considered

- **Keep the host optional and refuse a fleet-wide call.** Rejected: the
  refusal would have to know the fleet size to be meaningful, and a
  single-machine fleet would make the two behaviours indistinguishable.
  A required argument cannot be forgotten.
- **Add a separate "all machines" tool.** Rejected: it adds a verb the
  recorded answer does not grant. The seven tools are the whole verb set.

## Open questions

None. The gap #146 flagged is settled here.
