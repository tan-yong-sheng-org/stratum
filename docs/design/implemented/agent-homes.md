# Agent homes and T3 isolation

An agent's configuration lives in its home: the directory its contract
calls `config_dir`. Stratum may also target its `dotfiles_dir` and other
agent-owned paths. T3 can launch a provider with a separate home under its
own state directory, making configuration stratum wrote to the user's home
invisible to that provider.

## What the kit knows

The agent declares `client_home` in its `[agent]` contract: the fully
resolved absolute path the client uses as the isolated home. Empty means
the agent reads the user's real home. For T3's default state directory,
a Pi provider instance can use a path like
`/home/user/.t3/userdata/providers/pi/default`.

The T3 component's `enable_providers` config lists the default provider
instances Stratum enables. `stratum doctor` reports a gap when T3 enables
an agent with `client_home` set and another component on the same machine
configures that agent. `stratum plan` puts the same paths on the T3
component step. The check only covers provider instances declared through
Stratum's `enable_providers`; it does not inspect T3's live settings or
custom instances created outside Stratum.

The report is drift, not a failure: the agent reads a different home from
the one stratum configured. It names both paths so the operator can decide
which side to move. The kit does not write into T3-managed state.

`client_home` must be the fully resolved absolute path to the isolated
home. T3's `enable_providers` entries use provider names that match agent
component names.

## What upstream T3 Code does

Verified against the upstream sources on 2026-12-08:

- **Antigravity** isolates `GEMINI_HOME` per profile under
  `<state>/providers/antigravity/<key>/` and links only part of
  `~/.gemini`. Upstream issues #41138 and #47341 report missing global
  instructions and MCP configuration.
- **Claude** isolates only when the instance sets `homePath`
  (`CLAUDE_CONFIG_DIR`); the default instance uses the user's home.
- **Codex** uses a shadow home for non-default instances
  (`<state>/providers/codex/<instance>/shadow`); the default `codex`
  instance shares the user's home.
- **Pi** honors `PI_CODING_AGENT_DIR` from the provider instance
  environment. The driver does not set this value by default, so absent an
  environment override, Pi uses its normal `~/.pi/agent` home. The scanner
  test fixture sets a temporary value to keep tests away from the
  developer's real Pi home; that fixture is not the production default.

Stratum currently enables the default `pi` provider instance. The default
T3 Pi instance and Stratum's Pi component both use the user's home, so the
shipped config has no gap to report. The detector becomes active when a
provider with a declared `client_home` is added to `enable_providers` and
Stratum also configures that agent.

## Non-goals

- The kit does not write into T3's state directory or change T3. It
  reports the mismatch for the operator to resolve.
- The kit does not read T3's live settings. Reports use the declared
  component config, so `doctor` and `plan` remain config-driven.
