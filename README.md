# stratum

Manage a fleet of coding-agent hosts from one configuration.

`stratum` describes what should be on each machine and makes it so.

## The shape

Three plugin axes, named for **where the code runs**:

| Axis | Directory | Question it answers |
|---|---|---|
| Origins | `config/origins/` | How does a machine come to exist, and how do I reach it? |
| Components | `config/components/` | What is on the target host? |
| Clients | `config/clients/` | What on my laptop points at a host? |

A fourth, data-only axis sits beside them: **stacks** (`config/stacks/`), a
named preset that expands into ordinary machine declarations at load time.
See [stacks.md](docs/design/stacks.md).

Five component kinds, discriminated by `kind` in `component.toml`:

| Kind | Meaning | Example |
|---|---|---|
| `install` | Put a program on the host | `magpie`, `t3`, `tailscale` |
| `agent` | An install that also declares an agent contract | `pi` |
| `sync` | Make a tree on the host match a source | `dotfiles` |
| `configure` | Mutate another program's settings | `magpie-agent-routing` |
| `package` | Declare an artifact an agent installs into itself | `pi-packages` |

## Verbs

```
stratum config validate|show           check the config, print the fleet
stratum kit status|sync                compare the kit with its source, copy its plugins
stratum plugin list|eject|diff|reset   work on the ejected (user-owned) plugins
stratum plan|apply|update              plan, execute or upgrade the deploy steps
stratum delete                         delete a remote machine
stratum graph|status|inventory|doctor  report on the fleet
stratum start|stop                     power machines on and off
stratum snapshot save|list             capture and list machine snapshots
stratum version                        print the version
```

`stratum help` prints the full syntax.

The reporting verbs - `plan`, `graph`, `status`, `inventory`, `doctor` - take
`--json` (the report as data) and `-q` (summary only). `status` adds `--live`
to probe each machine over its origin; `graph`, `status`, `inventory` and
`doctor` add `--wide`; `inventory` adds `--orphans`.

## Where the config lives

`config.toml` says which machines exist and what is on them. Secret **values**
live in `auth.json` (or another source); `config.toml` only says where each
value comes from.

The config directory is the positional `[dir]`, then `$STRATUM_CONFIG_DIR`,
then `$XDG_CONFIG_HOME/stratum`, then `~/.config/stratum`.

## Design record

- [open-questions.md](docs/design/open-questions.md) - questions raised and not
  yet answered
- [cli-surface.md](docs/design/cli-surface.md) - why the CLI looks the way it
  does
- [accounts-and-origins.md](docs/design/accounts-and-origins.md) - how a
  machine resolves to its origin
- [runtime-secrets.md](docs/design/runtime-secrets.md) - fetching secrets at run
  time, proposed not built
