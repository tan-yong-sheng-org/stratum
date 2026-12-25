# origins/ - machine origin plugins

An origin plugin knows how to **get a machine** and **reach it**. It is
the terraform half of the kit. `components/` is the ansible half: what to
put on the machine once you have it.

## The contract

```
origins/<plugin>/
  origin.toml    # manifest: verbs, capabilities, auth, settings
  origin.sh        # adapter: canonical verbs -> the vendor's CLI
```

The kit never talks to a vendor API or CLI directly. It calls:

```sh
origins/<plugin>/origin.sh <verb> [args...]
```

One code path in the kit, one adapter per vendor. Swapping origins
changes nothing about how components are deployed.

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
| `usage [--json]` | optional: the account's current usage, for the quota preflight |
| `desktop status\|ensure\|takeover\|handback\|stream\|revoke <name>` | the machine's screen: its state, a viewing link, and who holds control of it |
| `auth-check <instance>` | optional: is this instance's credential still accepted? Exit 0 accepted, 1 rejected (expired, revoked, wrong scope), any other code means the plugin could not tell. `stratum doctor` runs it and fails the check on a rejected credential. An instance with no credential is named in the details but not checked - `stratum apply` preflight is what stops a deploy there |

A plugin lists the verbs it implements in `origin.toml`. The kit
refuses a verb that is absent rather than calling a script that fails.

Sandscale's lifecycle is not the usual one. A sandbox is created
running and ends on its own when its time to live runs out; there is
no `start` and `stop` destroys the disk. The adapter maps `start` to
resume and `stop` to pause, so a stopped machine keeps its disk and
memory. `delete` is the verb that ends the sandbox and destroys its
disk. `--auto-suspend` is refused: the vendor has no idle timer, and
`ttl_seconds` is a maximum lifetime, not an idle timeout.

## Resolution order

Bare plugin names resolve to built-ins shipped with the kit. `source/name`
resolves through `[kit].origin_sources` in `config.toml`. A name found
in two sources is a config error, not a silent pick.

User plugins live in `~/.config/stratum/origins/<name>/`
and override a built-in of the same name.

## Instances vs plugins

A **plugin** is code: `origins/instabox/`. An **instance** is your
account on it: `[origins.work] type = "instabox"`. You need an instance
when you have two accounts on the same cloud, or when the plugin needs
settings (region, team, template).

```toml
[origins.work]
type = "instabox"
region = "auto"

[machines.dev-box]
origin = "work"        # references the instance, not the plugin
```

## Auth

`origin.toml [auth]` declares which environment variables the vendor
CLI accepts and which `auth.json` keys the plugin reads. Values come from
`auth.json` (`origins.<instance>.<key>`) or the environment - never
from argv, where they would show in the process table.

## Shipped plugins

| Plugin | Wraps | Verbs | Notes |
|---|---|---|---|
| `instabox` | `instabox` CLI 0.8.x | all | snapshots, secrets, gpu, metrics |
| `sandscale` | Sandscale REST API | all | no CLI; pause/resume not stop/start; delete destroys disk |
| `ssh` | nothing | exists, exec, push, pull, ssh-config | the default; no lifecycle |
| `local` | nothing | exists, list, exec, push, pull, info | the operator's own machine; no lifecycle, delete is refused |

## Adding an origin

1. Copy `origins/ssh/` - it is the smallest working example.
2. Write `origin.toml`: name, verbs, auth, settings.
3. Write `origin.sh`: a `case` over the verbs you claim.
4. Point a machine at it: `[origins.x] type = "<name>"`.

If the vendor ships an official CLI, wrap it. Do not reimplement its API
client - the kit's own `lib/api.sh` is the cautionary tale: it duplicated
482 releases of upstream fixes.
