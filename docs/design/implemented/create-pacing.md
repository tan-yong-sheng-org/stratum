# What is implemented: create pacing and provider cooldowns

Machine creation is the only apply step an origin provider can see, and the
only one it polices. This entry records the limits that follow from that, and
the cooldown state that keeps a locked provider from being retried blindly.

## Create pacing (2026-12-06)

On 2026-12-06 five accounts of one provider created
identical sandboxes at the same instant and the provider locked all five for
24h (`machine_cooldown` / `abuse_lockstep`, retryable). Installs were never
the problem: they are invisible to the vendor.

So the limits apply to creates, never to applies, and they scope by provider
type rather than by account:

```toml
[deploy]
max_parallel_creates = 1     # per provider type, across its accounts
create_interval = "2m"       # minimum spacing between two creates
```

- `max_parallel_creates` defaults to 1, which makes the incident impossible:
  creates are serial unless the operator raises the number on purpose.
- `create_interval` is a fixed, declared gap. Not jitter: random timing would
  only be a guess at the provider's heuristic, and would look worse if the
  provider ever asked what the fleet is doing.
- The slot is held only around the create call, so installs still run in
  parallel once the machine exists.
- `internal/apply/creategate.go` implements the gate as a counting semaphore
  of `flock`ed slot files under `locks/creates/<provider-type>.<n>.lock`, so
  it holds across processes: two `stratum apply --host` runs at once still
  create at most the configured number for one provider type. Spacing is
  stamped in `locks/creates/<provider-type>.last`, read and written under
  its own lock.

Accounts get no separate rule, and need none. A provider caps machines per
account itself (instabox: `maxMachines`), so one account is serial anyway;
the only parallelism a provider can observe is across accounts, which is
exactly what the per-type slot count limits. "Two creates at once, but only
from different keys" is therefore not a special case to code: it is what
`max_parallel_creates = 2` does, with the per-account cap coming from the
provider's own quota.

Cooldowns are state, not an error message. A create that fails with
`machine_cooldown` / `abuse_lockstep` writes
`locks/cooldowns/<origin-instance>.toml` with `retry_at` and the provider's
line, and a later apply refuses early with the time and the path to delete
instead of sending a create that cannot succeed. A successful create clears
the record. Only cooldown markers trigger this; a quota error still fails
with the provider's message and records nothing.

Known gap, deliberately left: the gate counts creates, it does not read the
provider's quota first. A quota preflight (`/v1/usage` per account) would make
"would exceed maxMachines" a refusal before the call rather than an error
after it. Deferred until a usage verb exists in the origin plugin.

## Cooldowns as state (2026-12-06)

A provider lock is a time, not an error message. A create that fails with
`machine_cooldown` / `abuse_lockstep` writes
`locks/cooldowns/<origin-instance>.toml` with `retry_at` and the provider's
line, and the next apply refuses early:

```
origin work3 is cooling down creation until 2026-12-07T10:51:08Z: {"error":"machine_cooldown",...}
  the record is ~/.config/stratum/locks/cooldowns/work3.toml; delete it to try sooner
```

A successful create clears the record. Only cooldown markers trigger this; a
quota error still fails with the provider's message and records nothing, so a
real config mistake is never hidden behind a timer.

The local record can outlive the provider's lock (the vendor may lift it
early), which is why the message names the file: deleting it is the escape.
