# T3 host services

What the `t3` component and its companions do on a machine that serves a
T3 environment: the MCP endpoint its agents reach, and - in its own page
- the host support the built-in browser's sandbox needs.

## T3 browser host setup (2026-12)

Moved to [`t3-browser-host-setup.md`](t3-browser-host-setup.md): the
browser's host support, the bounded `t3 browser setup` step, the launch
check that proves the sandbox starts, and the status probe's blocked
states. Split out because this file is at the per-file size budget.

## MCP endpoint registration for agents (2026-12)

Issue #64: a machine linked to a T3 environment gave its agents no way to
reach that environment's MCP server. `clients/t3` pairs the environment
into the control plane, but the address an agent needs is the one its own
host reports in `t3 environment list` - and a component cannot read the
control plane's link record, because components apply before the machine
is linked and the record carries an environment id, not a reachable URL.

The `t3-mcp-endpoint` component therefore runs on the machine that hosts
the agents. It is `per_machine`, and declares `agent_capability = "mcp"`,
which narrows its `agents` wildcard to the agents whose contract lists
that capability. Agent registration goes through the agent's own CLI,
described by four new contract fields - `mcp_add`, `mcp_remove`,
`mcp_login` and `mcp_list` - passed to the script as JSON in
`STRATUM_COMPONENT_AGENT_MCP`, so a component never names an agent or
parses an agent's config file. Validation requires the `mcp` capability
for any of them, requires `mcp_add` to come with `mcp_remove` and
`mcp_list`, and refuses `mcp_login` or `mcp_list` without an add. pi and
codex declare all four.

The endpoint comes from this machine's live `t3 environment list`, and a
candidate address is used only when its own
`/.well-known/t3/environment` descriptor reports the environment id the
list entry carries. An `endpoint` override must be https, or http on a
loopback host. One environment registers as `server_name`; several as
`t3-<slug(label)>` so they cannot collide.

The script records what it wrote in
`$XDG_STATE_HOME/stratum/t3-mcp-endpoint/entries.tsv`. An entry it did not
write is left alone unless `overwrite` is set, `mcp login` runs only for
entries this apply changed, and uninstall removes exactly the entries the
marker names - without requiring the `t3` CLI, so removing a machine's
agents still works after the environment is gone. Uninstall now receives
the same merged component configuration install did; it previously got
only `STRATUM_PURGE`, so a script could not know what its own config had
named.

The full design, including the address-selection rules and the ownership
marker, is in `docs/design/t3-mcp-endpoint.md`.
