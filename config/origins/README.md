# origins/ - machine origin plugins

An origin plugin knows how to **get a machine** and **reach it**. It is
the terraform half of the kit; `components/` is the ansible half.

## The contract

```
origins/<plugin>/
  origin.toml    # manifest: verbs, capabilities, auth, settings
  origin.sh        # adapter: canonical verbs -> the vendor's CLI
```

The kit never talks to a vendor API or CLI directly. It calls
`origins/<plugin>/origin.sh <verb> [args...]`: one code path in the kit,
one adapter per vendor. Swapping origins changes nothing about how
components are deployed.

Credentials come from `auth.json` (`origins.<instance>.<key>`) or the
environment, never argv - a process table is not a secret store.

## Canonical verbs

| Verb | Meaning |
|---|---|
| `exists <name>` | exit 0 yes / 1 no / **2 unknown** (API failed - never treat as absent) |
| `list [--json]` | machines this instance can see |
| `create <name> [opts]` | create; prints the machine id |
| `start` / `stop` / `delete <name>` | lifecycle |
| `info <name>` | state, address, resources (`--json`) |
| `exec <name> -- <cmd...>` | run a command |
| `push` / `pull <name> <path> [path]` | file transfer |
| `ssh-config <name>` | print a `~/.ssh/config` Host block |
| `url <name> <port>` | public URL of a published port, publishing it first when missing (idempotent) |
| `snapshot save\|restore\|list` | optional capability |
| `secrets select <name> ...` | optional: origin-side secret delivery |

A plugin lists the verbs it implements in `origin.toml`. The kit
refuses a verb that is absent rather than calling a script that fails.
Four plugins ship (`ssh`, `local`, `instabox`, `altare`); each
`config/origins/<name>/origin.toml` lists its own verbs and, when
applicable, capabilities.

## Resolution order

Bare plugin names resolve to built-ins shipped with the kit. `source/name`
resolves through `[kit].origin_sources` in `config.toml`. A name found
in two sources is a config error, not a silent pick.

User plugins live in `~/.stratum/plugins/origins/<name>/` and are
registered as `user/<name>`, so they never collide with a built-in: the
config opts in by naming the namespaced key.

## Adding an origin

Copy `origins/ssh/` - the smallest working example - and write
`origin.toml` (name, verbs, auth, settings) plus `origin.sh` (a `case`
over the verbs you claim). If the vendor ships a CLI, wrap it; do not
reimplement its API client.
