# t3-mcp-endpoint - design

Issue #64: register a linked T3 environment as an MCP server for the agents
stratum provisions on that machine.

## The shape of the gap

Stratum links a T3 environment so an agent on the operator's laptop can reach a
remote host. Upstream T3 Code exposes that same linked environment as an MCP
endpoint (`https://<environment-address>/mcp`), which any OAuth-capable MCP
client can drive. Stratum has no way to register that endpoint with the agents
it already provisions.

The gap is mechanical: `CapabilityMCP` and `ConfigPath` are declared in the
agent contract with no call sites.

## Where the endpoint lives, and what "the address" means

Two different T3 environments are in play, and conflating them is the trap:

- the **source** environment - the machine whose agents will drive the peer.
  Its `t3` CLI holds the linked-environment list (`t3 environment list`).
- the **peer** environment - the remote machine being linked TO.

`clients/t3` links a remote host INTO the operator's control plane. The
control plane's `t3 environment list` therefore describes the SOURCE side: its
entries carry the source's own `urls` (the addresses by which the source is
reachable), not the peer's.

So the control-plane link record's `url` field is the address of the machine
the kit linked (the peer), as seen by whoever minted the pairing token. That is
the address of the peer, and it IS the address the peer serves its MCP
endpoint on - but it lives on the control plane, not on the target.

The component, however, runs on the TARGET (the machine carrying the agents).
Two hard constraints follow:

1. **Ordering.** `internal/plan/plan.go` emits component steps before client
   steps for every machine. A component therefore cannot read the control
   plane's link record: at component time the record does not exist yet.
2. **Placement.** The link record lives under the control plane's state dir
   (`client-links/<client>/<machine>.json`), which the target does not have.

## Decision: the component runs on the SOURCE machine, not the target

This inverts the naive placement, and it is the only placement that works
without changing the kit's ordering.

The MCP endpoint is an OAuth-protected HTTP service on the peer. The client
that talks to it must be an agent **that can reach the peer** and **that holds
the peer's credential**. Both of those live on the source side:

- the source's agents are the ones that can reach the peer over the route the
  link was made on (tailnet, published port, T3 Connect);
- the peer's one-time pairing credential is minted on the source and consumed
  there.

And upstream's own instruction confirms the direction: `t3 environment link
<address> --pairing-code <code>` runs **on the source machine**, and the
source's `t3 environment list` is what shows the linked peer.

But the peer link is made by `clients/t3`, which runs on the control plane -
and in the fleet, the control plane IS the operator's laptop, which is also a
machine (`[machines.laptop]`, origin `here`, ADR-007).

So there are two distinct fleet configurations:

- **source == control plane** (the laptop links a remote host into its own
  T3 app). The linked peer is reachable from the laptop, and the laptop's
  agents are the ones that should get the MCP entry. The link record's `url`
  IS the peer's address, and the control plane already knows it.
- **source == a provisioned target** (a fleet host links another host). Then
  that host's own `t3 environment list` holds the peer addresses, and the
  address must be resolved from there, on that host.

The component must therefore support BOTH, and the rule is the same in both
cases:

> The address of a linked environment is read from the `t3 environment list`
> **of the machine that owns the agents**, never from a record on another
> machine.

On the laptop-as-machine, that list is the control plane's own `t3
environment list` - which `clients/t3` already populates and which
`internal/status/client_links.go` already parses. On a fleet host, it is that
host's own list.

This is exactly the rule upstream applies when it resolves a peer: probe the
candidates and keep the one that answers as the expected environment. Never
`urls[0]`.

## Address selection rule

For each linked environment, in order:

1. **Prefer an explicitly configured address.** `endpoint` in the component's
   `[config]`, overridable per machine. This is the escape hatch for a
   deployment whose address the kit cannot discover, and the way the fleet
   pins the published-port address (`https://3774-*.instabox.tech`).
2. Otherwise, take the candidates from the live list's `urls` and pick the
   first that (a) is `https://` or a loopback host, and (b) answers the
   descriptor with the expected `environmentId`. The probe is the same
   identity check upstream uses, so a reused LAN address or a moved hostname
   never receives the credential.
3. If no candidate is confirmed, **write no entry**. An entry pointing at the
   wrong host is worse than no entry: the agent would send a credential to a
   stranger.

Plain `http://` to a non-loopback host is rejected before it is probed: OAuth
cannot complete over it, so an entry built on it could never work.

## The credential

Upstream: "The first time an outside agent connects, approve its sign-in
page (via your T3 Connect account, an already-authorized browser, or a
one-time pairing code from `t3 auth pairing create`)."

Stratum already mints exactly this credential in
`config/clients/t3/remote-link.sh` (`t3 auth pairing create --json`). The MCP
path needs the same one-time code, not a new credential type. The credential
is minted **on the source**, consumed **on the source**, and it is short-lived
- so it is minted at apply time, not recorded in a secret registry.

After the first sign-in the agent holds an OAuth token, and the sign-in lasts
30 days (upstream: "Links expire after 30 days of inactivity"). That expiry is
upstream's, and it is the same shape of problem as issue #61's link expiry -
but a different mechanism (the agent's own token store, not the pair record).
It is out of scope here and recorded as a follow-up.

## Per-agent formats - not one shared code path

The issue is explicit: "`~/.pi/agent/mcp.json` is JSON, `~/.codex/config.toml`
is TOML, so the write cannot be one shared code path".

But both pi and codex ship a CLI that writes their own config correctly:

- pi: `pi mcp add <name> --url <url>`, `pi mcp remove <name>`,
  `pi mcp login <name>`
- codex: `codex mcp add <name> --url <url>`, `codex mcp remove <name>`,
  `codex mcp login <name> --no-browser`

(verified locally against pi 1.8.0 and codex-cli 0.174.0)

Using each agent's own CLI is strictly better than stratum writing the file:
the agent's own writer preserves fields stratum does not know about, and
`config_path` is then not needed for this component at all. The `mcp`
capability is still what selects the agents.

This is the same reasoning as `magpie-agent-routing`, which drives each
agent's own CLI rather than editing each agent's config file.

## Selecting the agents

`CapabilityMCP` has no call sites; `AgentCapableNames(m, "mcp")` exists and
returns exactly the agents that declare it. The component's `agents` config
carries the `"*"` wildcard, expanded by `ExpandAgentList` against the
machine's installed agents - so adding an agent does not require editing this
component.

The expansion must be narrowed by capability: the wildcard expands to every
installed agent, but only the ones declaring `mcp` can be given an MCP
server. An agent without the capability is skipped, not failed.

## Ordering against the agents themselves

The component must run after the agents it configures, or the agent's CLI
does not exist yet. `after_optional = ["pi"]` names pi explicitly, but the
wildcard means any agent may be in the list. The kit's `after`/`after_optional`
are static, so the component declares the agents it knows about today and the
script itself skips an agent whose CLI is absent (a machine with no codex is
a normal machine, not a failure - the same rule `magpie-agent-routing` uses).

## Headless hosts

`pi mcp login` and `codex mcp login` both open a browser. On a headless host
there is no browser. codex has `--no-browser` (prints the URL and accepts the
callback URL on stdin). pi has no such flag - it opens the authorization page
and waits, and accepts a pasted redirect URL on a terminal.

So on a headless host the component cannot complete the OAuth dance by
itself. What it CAN do, and what the issue asks for, is register the endpoint
with `--no-browser` semantics so a human (or a peer session) completes the
sign-in. The registration is the durable part; the sign-in is per-machine and
per-agent, and upstream itself splits it into two commands.

The component registers the endpoint. The sign-in is attempted only when a
browser is available or the operator asks for it, and its failure is a warning
rather than a failed install - because the next `apply` re-converges.

## Idempotency and uninstall

- Installing twice with the same address is a no-op: the agent's own `add`
  replaces the entry in place.
- The entry is identified by the server name (`server_name`, default `t3`),
  so a re-apply updates the URL rather than adding a second entry.
- Uninstall removes exactly the entry with that name, and only that one -
  `pi mcp remove <name>` / `codex mcp remove <name>` do this by name. Other
  MCP servers in the same file are untouched, which is the
  `magpie#8842` failure mode issue #50 is about.

## A limit worth stating plainly

Upstream: "Tools that act as a running T3 thread (`delegate_task`,
`create_threads`, `request_secret`, `html_render`, `preview_*`, `device_*`,
`t3_worktree_handoff`) only work for agents running **inside** T3 Code."

So registering the endpoint does not make every tool usable. The read-only
tools (projects, threads, providers, models) work over MCP; the tools that
act on a running thread need the agent to be inside T3 Code, which is
upstream's business, not stratum's. The component registers the endpoint; what
an agent can then do with it is upstream's contract.

This component is still worth building: the endpoint is what an agent needs to
read the peer's projects and threads and to launch work there, and stratum is
the only party that can set it up fleet-wide.

## What is NOT in this change

- The 30-day sign-in expiry repair path (upstream's mechanism, like #61 but
  a different store). Follow-up.
- A change to the kit's plan ordering. This design does not need one.
- Any write to an agent's config file. The agent's CLI writes it.

## Open questions carried forward

- Whether `config_path` should be consumed by a component that writes an
  agent's config directly. This component does not need it (the agent's CLI
  writes the file), but the field still has no reader.
- Whether the fleet wants the linked peer registered on the SOURCE machine's
  agents (this design) or on the PEER's agents. Upstream's model says source.

## As implemented

The mechanism differs from the sketch above in a few places, all for the
same reasons:

- **Agent selection** is a `agent_capability = "mcp"` key on the component's
  `[config]`, applied inside `ComponentConfig` to the expanded `agents` and
  `agent_clis` lists. It reuses `AgentContract.HasCapability` rather than a
  separate `AgentCapableNames`, so a component that does not declare the key
  is unaffected and one that does gets the same wildcard expansion every
  other component gets.
- **Per-agent commands** are four new contract fields - `mcp_add`,
  `mcp_remove`, `mcp_login`, `mcp_list` - passed to the component script as
  JSON in `STRATUM_COMPONENT_AGENT_MCP` together with each agent's name and
  CLI. Validation requires the `mcp` capability for any of them, requires
  `mcp_add` to come with `mcp_remove` and `mcp_list`, and refuses `mcp_login`
  or `mcp_list` without an add. pi and codex declare all four.
- **Naming** is `server_name` (default `t3`) for a single environment, and
  `t3-<slug(label)>` for several, so two linked environments cannot collide
  in one agent config.
- **Ownership** is a marker at
  `$XDG_STATE_HOME/stratum/t3-mcp-endpoint/entries.tsv`, keyed by agent and
  server name. An entry the component did not write is left alone unless
  `overwrite = true`; uninstall removes only what the marker names, falling
  back to the resolved target URLs when the marker is lost, and does not
  require the `t3` CLI at all.
- **Sign-in** runs `mcp_login` only for entries this apply changed, wrapped
  in `login_timeout` (default 20s), and a failure is a warning: the next
  apply converges again.
