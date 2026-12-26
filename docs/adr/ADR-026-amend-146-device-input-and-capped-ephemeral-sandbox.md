# ADR-026: amend #146 — device-input verbs and a capped ephemeral-sandbox create/delete

## Status

Draft — amendment to the #146 resolution (2026-12-22), approved by the owner
in chat on 2026-12-26. Not yet posted to GitHub or committed; holding for
confirmation of the exact wording below before either happens.

## Context

[#146](https://github.com/tan-yong-sheng/stratum/issues/146) resolved the
agent-facing authority question with a seven-tool surface — `list_machines`,
`exec_command`, `read_file`, `write_file`, `port_url`, `start_machine`,
`stop_machine` — and two hard lines: no create/update/delete/apply verb
reaches an agent, and machine creation and destruction stay on the human
surface, with their existing brakes (identity guard, pacing gate, cooldown
record, `[y/N]`, `--force`) unreachable from an agent call. It also named a
single reopening trigger: a hosted transport, where "who asked" stops being
settled by the stdio pipe's process boundary.

This amendment is not that trigger. The owner approved two specific
widenings directly, for two of the three capability pillars from the
delegation on #144 (device use, and a short-lived machine for stateless
work):

- device/browser use needs input verbs the seven tools don't cover —
  screenshot, click, type, tap, swipe;
- the ephemeral-sandbox leg needs the agent to create and tear down its own
  sandbox, which #146 Q1/Q4 put on the human surface without exception.

`docs/plan/cli-mcp.md` already records a verification run exercising these
same verbs and a Sandscale sandbox with a TTL — that is evidence the paths
work, not a record of the authority to ship them as agent-facing tools.
This ADR is that authority record.

## Decision

Two narrow additions to the #146 surface, everything else in that
resolution unchanged:

**1. Device-input verbs.** Five new tools — `screenshot`, `click`, `type`,
`tap`, `swipe` — join the agent-facing surface for the device/browser leg.
They follow the same per-machine scoping Q2 already set for
`exec_command`/`read_file`/`write_file`/`port_url`: each call names one
host, none defaults to every machine in scope. They are new tools, not a
widening of the seven the resolution counted — that count and its Q1 answer
(no re-converge, apply, update, create, delete, or fleet-config edit) still
hold.

**2. Capped ephemeral-sandbox create/delete.** For the sandbox-origin
machine kind only — the TTL'd, agent-usable kind Q4 already described as
"a short-lived machine with a TTL is operator-declared" — the agent may
now create a sandbox and delete only the sandbox it created. It still
cannot create or delete a machine declared in config, or one another
caller created; the identity guard, pacing gate and cooldown record keep
applying to every other create path exactly as Q4 left them. The new path
is capped at 4 hours per sandbox and 2 concurrent sandboxes per origin
account.

The cap is also the amendment to Q6: #146 said stratum has no spend, cost
or quota mechanism because the surface didn't create machines. This leg
does, so the 4h/2-per-account cap is that mechanism for this leg
specifically — it does not generalize to a budget system for the rest of
the surface.

Q3's reasoning (no agent-side confirmation, because the stdio pipe can't
ask the operator and wait) is unchanged and now also covers the sandbox
create/delete path: consent is the operator starting the server, same as
every other tool.

## Consequences

- The agent-facing surface is no longer closed at seven tools; it is seven
  plus five device-input verbs, plus a capped create/delete scoped to
  sandbox-kind machines only.
- #146's Q1/Q4 line — create and delete stay on the human surface — now
  has one named exception, not a reopening. Every other machine kind keeps
  the original line.
- #146's Q6 line — no spend mechanism — now has one named exception too,
  with the cap doing the job a price table would otherwise do.
- The reopening trigger #146 named (a hosted transport) is still
  untouched and still open; this amendment did not require it because the
  owner approved the change directly rather than the transport changing.

## Alternatives considered

- **Treat this as a full reopening of #146 Q1/Q4.** Rejected: the owner
  approved two specific, bounded widenings, not a re-grill of the whole
  authority question. Writing it as a full reopen would overstate what was
  decided.
- **Fold the sandbox cap into a general budget/quota mechanism.** Rejected
  for now: #146 Q6 was explicit that stratum has no such mechanism, and
  building one is a separate decision with its own tradeoffs, not a
  byproduct of unblocking one leg.

## Open questions

- Exact wording of the 4h/2-per-account cap and the five device-input verb
  names — carried over from the chat approval, not yet re-confirmed against
  a written owner decision on this ticket.
- Whether the device-input verbs need the same origin-verb-filter gating
  the existing seven get (`internal/mcp/tools.go:181-194`), so a host
  without the matching origin capability doesn't advertise them.
