# T3 host services

What the `t3` component and its companions do on a machine that serves a
T3 environment: the browser the server runs, and the MCP endpoint its
agents reach.

## T3 browser host setup (2026-12)

The server's built-in browser downloads a headless Chromium on first use,
and Chrome's sandbox needs the host to allow it. On Ubuntu 23.10+ and
minimal containers the kernel restricts unprivileged user namespaces, so
the browser cannot start until an AppArmor profile is installed. Upstream
provides `sudo t3 browser setup` for exactly this; it is a one-time,
passwordless-sudo host step that stratum's model must run for the operator.

`config/components/t3/install.sh` runs `sudo -n env "PATH=$PATH" t3 browser
setup` right after `t3 service install`. It is best-effort: a host without
passwordless sudo still gets a working T3 server, just without the browser,
and the script says so with a `[WARN]` rather than failing the apply. The
`env "PATH=$PATH"` prefix keeps the user's PATH so the setup finds the t3
the kit installed rather than a different one in root's PATH.

The step is bounded. `t3 browser setup` runs `apt-get update` and
`apt-get install` for the browser's libraries and fonts, which on a fresh
host with a slow mirror can outlive the origin exec timeout
(STRATUM_ORIGIN_EXEC_TIMEOUT, 600s by default); a timeout there kills the
exec and the whole apply with it. The command therefore gets its own
ceiling, derived from that timeout rather than hard-coded: half the
configured budget, capped at 300 seconds, so a fixed ceiling can never sit
above the exec timeout and let the outer timeout fire first. A slow host
loses the browser and not the deploy. The step is idempotent, so an
operator can re-run it.

`config/components/t3/uninstall.sh` undoes the security-relevant part of
the setup: it removes the AppArmor profile at
`/etc/apparmor.d/t3-chrome-headless-shell` and unloads it, because the
profile relaxes the host's user-namespace restriction and leaving it
behind means an uninstalled host is not the host the operator had before
the deploy. The apt packages the setup installed are shared system
libraries that other software may use, so they are left in place.

`stratum status --live` reports the state per machine. The component's own
probe covers `t3 --version`; a second probe, `t3 browser sandbox`, mirrors
upstream's detection - blocked only when the kernel restricts unprivileged
user namespaces AND `/etc/apparmor.d/t3-chrome-headless-shell` is missing.
The opt-out is read from every place an operator may have put it:
upstream's `{T3CODE_HOME}/service.env` (which upstream reads as
`~/.t3/service.env`), the `~/.t3/userdata/service.env` this kit's install
script writes, and a systemd drop-in under the unit's `.d` directory - the
user, system and vendor directories systemd itself reads, matching the
opt-out anywhere on an `Environment=` line, because systemd allows several
assignments on one line.

The check's script is ONE line, by requirement rather than by taste. An
origin adapter joins argv into one shell command with bash's
`printf ' %q'`, which renders an argument containing a newline as
`$'...\n...'` ANSI-C quoting; a POSIX shell on the far side does not
understand that form and collapses the newline, so a multi-line script
arrives as one mangled word and every host reads as blocked. A single line
survives the join under every shell.

The sandbox probe is ADVISORY when it CONFIRMS the sandbox is blocked, not
when it fails to run. The setup is best-effort by contract, so a host
without passwordless sudo still gets a working T3 server, just without
the browser: reporting that as a failed probe would call a
successfully-deployed host broken, and the operator could not clear it
without passwordless sudo. A blocked sandbox is a Note
("degraded: t3 browser sandbox ...") that names the remedy, so the gap is
visible before a user opens a browser tab, and the machine's own state and
the report's Problems stay clean. An advisory note is a claim that the
host is healthy and one capability is missing, so a probe that could not
RUN at all (the host unreachable, the origin misconfigured) is an
ordinary failure instead - it proves no such thing about the host.
`stratum doctor` stays config-level and does not reach the host; the
kit-version check already flags a host applied before this step existed as
behind.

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
