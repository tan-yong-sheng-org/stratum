# A stdio MCP server, registered the same way

Issue #108: the `agent-browser` component installs a headless Chromium and
its MCP server (`agent-browser mcp`), and no agent on the machine could
reach it. The browser's server speaks MCP over stdin and stdout: there is
no URL to point at, no port to probe, and no endpoint to resolve. The only
way for an agent to use it is to be told to start the command.

The agent contract could not say that. Its only add template, `mcp_add`,
took a URL; the other MCP templates act on a server name or list the
servers, so a component that owns a local process had no way to express
itself.

## The contract gains one template

`mcp_add_command` is the stdio sibling of `mcp_add`:

```toml
mcp_add        = "pi mcp add {name} --url {url}"
mcp_add_command = "pi mcp add {name} -- {command}"
```

`{name}` is the server name; `{command}` is the command that starts the
server, with its arguments. An agent may declare either template or
both: `mcp_add` for a server that lives somewhere, `mcp_add_command` for
one the agent starts itself. The kit does not require an agent to offer
both - an agent that can only take a URL has nothing to offer a stdio
server, and one that can only take a command has nothing to offer a URL
server.

Validation follows the same set rule as before, with either add counting
as the add:

- any `mcp_*` template needs the `mcp` capability;
- an add template needs `mcp_remove` (the component could not take its
  own entry back out) and `mcp_list` (the component could not read the
  entry back, so it could not stay idempotent);
- `mcp_remove`, `mcp_login` and `mcp_list` need an add to hang off.

The templates reach a component script the same way they always did, as
JSON in `STRATUM_COMPONENT_AGENT_MCP`, now with a `command_add` key. The
component still never names an agent and never parses an agent's config
file: the agent's own CLI does the write, in the agent's own format.

## agent-browser registers itself

The `agent-browser` component declares `agents = ["*"]` and
`agent_capability = "mcp"`, so it targets every agent on the machine
whose contract declares the `mcp` capability. Its `mcp_register.py`
script then keeps only agents whose contract also offers a stdio add
template (`command_add`); an agent with only `mcp_add` has nothing to
offer a stdio server and is skipped. The script:

- asks each targeted agent for its servers, through that agent's
  `mcp_list`, and reads the current transport of the entry named
  `agent-browser`;
- registers `agent-browser mcp` through that agent's `command_add`
  template when the name is free;
- leaves an entry of that name alone when it points somewhere else: it
  was not written by this component, so it is not the component's to
  replace or to remove;
- removes the entry on uninstall, and only the entry it would have
  written.

The script skips an agent whose server list it cannot read, because such
an agent cannot say which entries are its own.

This is deliberately smaller than the `t3-mcp-endpoint` machinery: a stdio
server needs no OAuth sign-in, no marker file and no ownership ledger.
What it needs is to know what is already there and to stay out of the way
of what is not.
