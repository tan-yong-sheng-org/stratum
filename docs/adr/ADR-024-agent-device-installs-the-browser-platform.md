# ADR-024: the agent-device component installs the browser platform too

## Status

Accepted - 2026-12-25. The change lands with it:
`config/components/agent-device/install.sh` adds the web plugin, sets the
managed backend up and checks it.

## Context

The browser leg drives a browser through `agent-device --platform web` and
never calls `agent-browser` directly: agent-device owns the command
surface, and agent-browser is the backend it manages. Upstream documents
three steps before the first web command:

```
agent-device plugins add @agent-device/web
agent-device web setup
agent-device web doctor
```

The kit's `agent-device` component installed only the CLI. The plugin was
missing, so a machine the kit built could not run the browser leg at all:
the browser platform was something an operator had to install by hand,
and the leg only worked because the operator did.

Two more facts shaped the decision.

Web automation needs node 24 or newer. The device platform needs node
22.12, which is what the CLI declares, so the component's floor is 22.12
and the browser platform is not available on every node the component
accepts.

The web platform's setup downloads the backend and a Chrome for Testing
build. ADR-022 took that download out of the `agent-browser` component's
install, because the download host is often not in an origin's egress
allowlist and the machine usually has a browser already.

## Decision

The `agent-device` component installs the browser platform as part of its
own install.

The web plugin is pinned to the running CLI's version. Upstream takes the
CLI's version for a bare first-party plugin name, so one pin covers both
the CLI and the plugin. The plugin's version is compared with the CLI's
before anything is installed, so a re-run is a no-op.

A daemon that was running before the plugin landed is stopped first. It
keeps the old plugin set and refuses every web command with
`daemon-plugin-set-stale`; the next command starts a fresh daemon that
registers the plugin.

The setup and the check run on node 24 or newer. On an older node the
browser platform is skipped with a warning, and the device platform still
works.

A setup or a check that fails is a warning, not a failed install. The
install says what happened: the plugin version, whether the backend is
set up, and whether the check passed.

The `browser` capability stays with the `agent-browser` component
(ADR-022). The agent-device component keeps declaring only `device`,
because the browser platform it now installs can fail on a machine whose
egress does not carry the download host, and a capability the machine
cannot deliver is a claim the status must not make.

## Consequences

- A machine the kit builds can drive a browser through agent-device
  without an operator installing anything by hand.
- The device bridge survives a browser download that the origin's egress
  blocks. The browser platform is the add-on here, not the promise.
- The install output names a machine that could not set the backend up,
  instead of leaving the operator to find out from a failing command.
- The status surface still separates the two capabilities: `device` from
  agent-device, `browser` from agent-browser.
- The setup downloads a browser per machine. That is the web platform's
  own design; the alternative upstream offers is `AGENT_BROWSER_CDP`,
  which drives a browser the machine already runs with a debugging port.

## Alternatives considered

- **Fail the install when the browser setup fails.** Rejected: the
  component's first promise is the device bridge, and a blocked download
  host would take the device leg down with the browser leg.
- **Declare the `browser` capability on the agent-device component.**
  Rejected: the capability is a static claim and the browser platform is
  conditional (node 24, a reachable download host), so the claim can be
  false on a machine the kit built.
- **Use `AGENT_BROWSER_CDP` to drive the browser the agent-browser
  component already sets up.** Rejected for now: it needs a browser
  started with a debugging port and a daemon environment that carries it,
  which is more moving parts than the managed backend upstream ships. The
  open question below keeps it alive.
- **Leave the plugin out and let the operator install it.** Rejected: that
  is what the leg does today, and it is why the browser leg was blocked.

## Open questions

- Should the web platform drive the browser the machine already has
  (`AGENT_BROWSER_CDP`) instead of downloading one, the way ADR-022 does
  for the `agent-browser` component?
- Should the `browser` capability move to the agent-device component when
  the browser it drives is the machine's own?
