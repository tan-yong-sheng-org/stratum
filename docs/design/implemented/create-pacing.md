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

Quota preflight (issue #87): when the origin declares a `usage` verb, apply
reads the account's usage before sending the create and refuses with a typed
`quotaErr` when the account is at its machine limit. The refusal defers the
machine (like a cooldown) so the fleet continues, but writes no cooldown
record - a quota does not expire on its own. An origin without the verb
skips the preflight, exactly like the create guard's `list` check.

## Cooldowns as state (2026-12-06)

A provider lock is a time, not an error message. A create that fails with
`machine_cooldown` / `abuse_lockstep` writes a cooldown record with
`retry_at` and the provider's line, and the next apply defers the machine
instead of sending a create that cannot succeed:

```
origin work is cooling down creation until 2026-12-07T10:51:08Z: idle
  the record is ~/.config/stratum/locks/cooldowns/work.toml; delete it to try sooner
```

A successful create clears the record. Only cooldown markers trigger this; a
quota refusal is a different fact (the account is full, not paused) and is
handled by the preflight above, not by a cooldown record, so a real config
mistake is never hidden behind a timer.

The local record can outlive the provider's lock (the vendor may lift it
early), which is why the message names the file: deleting it is the escape.

The record's scope follows the marker the provider sent, because the two
kinds of lock are not the same event:

- `STRATUM_INSTANCE_COOLDOWN` - the account is locked (`abuse_lockstep`).
  The record is `locks/cooldowns/<origin-instance>.toml`, and every
  machine on that instance defers.
- `STRATUM_COOLDOWN` - one sandbox is asleep (`machine_cooldown`). The
  record is `locks/cooldowns/.machines/<machine>.toml`, and only that
  machine defers.

The scope lives in the marker rather than in the record, because the
provider is the only party that knows which kind of lock it applied. A
machine-scoped record also carries machine wording in every message, so an
idle sandbox never reads as a locked account.

## A cooldown defers, it does not fail (2026-12-09)

A cooldown is not an error the operator has to clear by hand, so it does not
abort the run. One cooling-down machine defers itself; the fleet continues
to the next machine, and the run still exits non-zero and names what it did
not do, because a machine that was not applied was not applied. Ordinary
failures still abort immediately: a quota error or a bad config stops the
run at once.

The deferral is a decision made by the apply loop, not by the error
classifier. The classifier only says what kind of failure it was; the loop
decides what to record and which machine to hold back. That is why the
create path returns a typed `*cooldownErr` rather than an error whose text
happens to contain the provider's token: the wording of a provider's
message is not something to parse.

When one account is locked, every machine on it is held back for the rest of
the run, without another provider call: the first refusal tells the loop
that the instance is locked, and the loop defers the remaining machines on
that instance from that one answer.

## Cooldowns on push and exec (2026-12-09)

The create cooldown above covers the account being locked. A different
cooldown exists too: an idle sandbox answers a push or exec with HTTP 409
`machine_cooldown` ("this sandbox has been idle"), while the account is
fine. Before this change, one such machine aborted the whole fleet apply
with the raw JSON body.

Now the origin plugin reports the cooldown on a dedicated marker line
(`STRATUM_COOLDOWN <retryAfterSeconds>\t<wake time>`) and exits 3; the kit
reads the marker and defers the machine instead of failing the run:

- the fleet continues to the next machine;
- the run still exits non-zero and names the deferred machines, because a
  machine that was not applied was not applied;
- the cooldown is recorded at MACHINE scope,
  `locks/cooldowns/.machines/<machine>.toml`, so the report says "machine
  cold is cooling down until T" instead of implying the whole account is
  locked. The two scopes are separate on purpose: an idle sandbox must
  not make the operator think the account is locked.

`stratum doctor` reports active machine and instance cooldowns as DRIFT
(not a failure), with the wake time, so the operator learns when to come
back before running apply.
