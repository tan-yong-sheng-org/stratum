# ADR-013: Components declare capabilities, so a non-agent component can be asked for by name

## Status

Accepted - implemented in `internal/config/componentcapabilities.go`,
`internal/config/validate_component.go` and `internal/status/status.go`.

## Context

ADR-009 gave capabilities a carrier: the agent contract's
`[agent] capabilities`. That carrier only exists on a component of
`kind = "agent"`. A component of any other kind - install, sync,
configure, package - has no way to say "this machine now has device
access" or "this machine now has a browser".

Without a carrier, the only options are the ones ADR-009 removed for
agents: name a program and hope it is installed, or add a kit-level
concept per feature and make every new capability a kit release. A
component that brings a device bridge should be findable by what it
brings, the same way an agent that can be routed to is findable by
`route`.

## Decision

A component declares its capabilities in a top-level `capabilities`
array in `component.toml`:

```toml
name = "agent-device"
kind = "install"
install = "install.sh"
capabilities = ["device"]
```

The names are free-form, exactly as in ADR-009. The kit carries an
unknown name through unchanged, so a plugin can add a capability of its
own without a kit change. Validation checks only what a free-form set can
get wrong: a name that is empty after trimming says nothing, and two
names that differ only in case are the same capability written twice.
There is no closed set of names.

The report is kept apart from the agent capability report.
`stratum status` prints a `component_caps` line next to the agent
`capabilities` line, and the report JSON carries
`component_capabilities`. The agent capability field keeps its meaning:
it is still only what the machine's agents can be asked to do.

A component's capabilities are what it offers, not what it needs. This
ADR does not add a "requires" field: a component that wants to use a
capability finds the component that offers it by name, and ordering
between components stays with `after`. What a component needs is a
separate question and a separate change.

## Consequences

- A machine's components can be asked for by what they offer rather than
  by the program they install.
- The two capability lists may name the same thing. That is allowed: the
  agent list says what an agent can be asked to do, the component list
  says what the machine has.
- Nothing consumes the names yet. This ADR ships the carrier and the
  report; the first consumer is the device component that ships with it.
- A component that declares a capability the kit has never heard of is
  still valid. The kit does not interpret names it does not know.

## Alternatives considered

**Reuse the agent-scoped `[config] agent_capability` key.** Rejected:
that key is a setting of a configure component, an instruction handed to
a program, not a declaration made by the component. Putting the
declaration there would mean a component's own manifest cannot say what
it brings, and the vocabulary would sit in the agent contract, which is
the wrong place for a non-agent component.

**A fixed enum of component capabilities in the kit.** Rejected for the
same reason as ADR-009: it makes the kit the arbiter of what a component
can offer, and every new capability becomes a kit release.

**Keep the capability list in the kit, not in the component.** Rejected:
a capability is a property of the component that brings it. A kit-side
registry would be a parallel list to keep in step with the manifests, and
it would go stale.

## Open questions

- ~~Should `stratum status` show the component capability report?~~
  Resolved: yes, as its own field, so the agent capability line keeps
  the meaning it has today.
- Should a component be able to declare a capability it needs? Open. It
  is a dependency between components, and the kit already orders them
  with `after`; a `requires` list would need a rule for a machine that
  has the consumer but not the provider.
