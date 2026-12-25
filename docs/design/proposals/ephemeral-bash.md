# Ephemeral bash: a short-lived owned machine, run through exec

Status: the Sandscale half has shipped and is live-proven; the InstaBox
half is still blocked. The design is settled. On 2026-12-24 the vendor leg
of the live free-plan test ran against Sandscale and the vendor did honour
the TTL: the box ended by itself (section 4.1). On 2026-12-26 the same
test ran again through stratum's own CLI, with the shipping adapter and a
SANDSCALE_API_KEY from the operator's credential store, and that closed
the adapter gap: `stratum apply` created the machine, `stratum exec
--json` ran a command on it, the vendor ended it at its TTL, and
`stratum inventory --json` then reported it as missing. The Sandscale
origin plugin landed in `12a397a` and it ships `ttl_seconds` on the
vendor's create body (`config/origins/sandscale/origin.toml`,
`verbs/lifecycle.sh`). The InstaBox half of section 3.1 is untouched:
that adapter has no `ttl_seconds`, so ADR-015 (proposed in #160, still
open) still holds for it. "What is blocked" names the exact missing
condition for each candidate vendor.

The wedge is an agent that runs code somewhere cheap and then throws the
machine away. The tool that runs the code is `stratum exec` and it
already ships. What does not exist is the lifetime: a machine the vendor
deletes when its time is up, so the operator does not have to.

## 1. The spec

### 1.1 What `ttl_seconds` means

`ttl_seconds` is the maximum lifetime of a machine, counted by the
vendor from the moment it is created, in seconds. The machine exists for
at most that long and the vendor deletes it.

It is not an idle timer. The idle knob is `auto_suspend`, and the two
must not be confused: a lifetime ends the machine while it may still be
in use, an idle timer does not. The shipped Sandscale adapter refuses
`--auto-suspend` for exactly this reason and says so in
`config/origins/sandscale/verbs/lifecycle.sh:117-122`;
`config/origins/README.md` records that `ttl_seconds` is a maximum
lifetime, not an idle timeout.

The clock is the vendor's. stratum does not poll, does not schedule a
delete and does not promise cleanup: the vendor enforces the number it
was handed. If the vendor ignores the number, the machine outlives its
TTL and the operator still has `stratum delete` (section 1.4).

### 1.2 Where it lives

It lives as an origin setting, next to every other origin-specific knob:

```toml
[origins.ib]
type = "instabox"

[origins.ib.settings]
ttl_seconds = "900"          # every machine on this origin instance

[machines.scratch]
origin = "ib"

[machines.scratch.origin_settings]
ttl_seconds = "300"          # this machine only; the machine wins
```

The seam already exists. `origin_settings` on a machine is "passed to the
origin adapter as STRATUM_ORIGIN_<KEY>. Merge order: [origins.<instance>]
settings <- these (machine wins). ... The adapter decides what each key
means" (`config/schema/config.schema.json:231`).
`internal/config/config.go:190` merges the two and
`internal/apply/origin.go:87` hands the result to the adapter as
`STRATUM_ORIGIN_<KEY>`. The shipped Sandscale origin already does this
for a TTL: `config/origins/sandscale/origin.toml:80` sets
`ttl_seconds = "3600"`, and
`config/origins/sandscale/verbs/lifecycle.sh:138` puts the number in the
create body.

Both halves of that merge were exercised end to end through the shipped
kit and the `local` origin on 2026-12-23: a config carrying
`ttl_seconds` validates, an instance-level `ttl_seconds = "900"` reaches
the adapter as `STRATUM_ORIGIN_TTL_SECONDS=900`, and a machine-level
`ttl_seconds = "300"` on the same instance arrives as 300. What is
missing is a vendor adapter that spends that number.

Why not a first-class `ttl_seconds` on the machine block:

- The unit and the meaning belong to the vendor. Sandscale's
  `ttl_seconds` is how long the sandbox stays awake (max 86400).
  InstaBox's equivalent is `deleteAfterSeconds` (60-86400), which sets
  `deleteAt`: "the sandbox is deleted at that time". A stratum-level
  field would have to carry a per-vendor range, a per-vendor error and a
  per-vendor meaning, which is the adapter's job by contract.
- The plan for the positioning chose it: "Ephemeral is a lifetime,
  expressed as an origin-instance setting `ttl_seconds` (precedent
  config/origins/sandscale/origin.toml:80)".

The cost of this choice, stated plainly: stratum does not know that a
machine has a lifetime, so once the vendor has deleted it, `stratum
status` reports it as `missing`
(`internal/status/inventory.go:173`) and `stratum inventory` counts it
as missing. Neither can say "expired, as designed". That gap is listed
under follow-ups in section 3.2, not solved here.

### 1.3 What "owned origin machine" means

ADR-008's `owned` lifecycle, and nothing else. "Owned" already means
stratum may create, configure, update and delete the machine. An
ephemeral machine is an owned machine with a lifetime; it is not a third
lifecycle state, and the positioning plan is explicit about it: "NO
third lifecycle state". A machine with a TTL on an `adopted` origin is
still adopted, and stratum still refuses to delete it without `--force`.

The lifetime and the lifecycle are orthogonal: a lifetime says how long
the machine may live, the lifecycle says who may destroy it.

### 1.4 How it is created and torn down

Created on the human surface, by the kit, through the origin's `create`
verb. The kit already forwards the merged origin settings to the
adapter, so a TTL needs no new flag on the create path and no new verb.
The gates that run before a create keep running and keep their order:
`guardCreate` (ADR-011, refuses a create when the origin holds a
machine the config does not name, `internal/apply/machine.go:487`),
`checkQuota` (issue #87, refuses before the create when the account is
at its machine limit, `internal/apply/machine.go:496`), and
`acquireCreate` (`internal/apply/machine.go:501`).

An agent never creates the machine. Creating and destroying machines
stays on the human surface (#146): the seven machine-use tools are the
whole verb set an agent gets, and they do not include create or delete.

Torn down two ways, and the vendor does the first:

1. The vendor's own expiry. The TTL elapses, the vendor deletes the
   machine, stratum does nothing. This is the default and the reason
   the feature exists.
2. Early teardown, on the human surface: `stratum delete --yes`. The
   destroy path is interactive unless `--yes` is given
   (`internal/apply/delete.go:89`), and an adopted origin additionally
   needs `--force`. The dispose half is not added to the agent surface.

### 1.5 How `stratum exec` runs against it

Unchanged. `stratum exec [dir] --host NAME [--cwd DIR] [--timeout
SECONDS] -- COMMAND [ARG...]` runs a command on one machine over the
origin's `exec` verb and passes on its stdout, stderr and exit code
(`cmd/stratum/main.go:161`). The ephemeral machine differs from a
persistent one only in that it disappears on its own.

The two bounds are different and both are wanted. `--timeout` bounds one
command; the TTL bounds the machine. An agent that gets a timeout knows
the command was too slow; an agent that gets a missing machine knows the
lifetime ran out. The exec surface does not need to know about the TTL
at all.

## 2. The shape

The whole feature is one setting on an origin instance, an optional
override on a machine, and one adapter that knows what the vendor calls
it. The InstaBox origin is the one that cannot express it today:

```toml
# config/origins/instabox/verbs/lifecycle.sh, verb_create, today
if template: d["templateId"] = template
if snapshot: d["snapshotId"] = snapshot
if vcpus: d["vcpus"] = int(vcpus)
if mem_mib: d["memMiB"] = int(mem_mib)
if autosuspend: d["autoSuspendAfterSeconds"] = int(autosuspend)
```

There is no lifetime in that body, and `config/origins/instabox/origin.toml`
has no `ttl_seconds` in its `[settings]` block (it declares `region` and
`template`). The vendor's API does have the field: `deleteAfterSeconds`
on `CreateMachineRequest`, 60 to 86400, "Sets `deleteAt` to now plus this
many seconds (60-86400, else 400): the sandbox is then deleted, whatever
its state".

Note the mapping: a lifetime maps to `deleteAfterSeconds`, not to
`maxRunMinutes`. A run cap and a lifetime are different things, and the
free plan cannot set a run cap at all.

## 3. What has to change

### 3.1 Gated by ADR-015 (lands in config/, needs the live test)

1. `config/origins/instabox/verbs/lifecycle.sh` - `verb_create` reads
   `STRATUM_ORIGIN_TTL_SECONDS`, validates it against the vendor's
   60-86400 range, and puts it in the create body as
   `deleteAfterSeconds`. A value outside the range must fail before the
   POST, with the vendor's own rule quoted, so the operator does not
   learn it from a 400.
2. `config/origins/instabox/origin.toml` - declare `ttl_seconds` in the
   `[settings]` block so the manifest says what the adapter reads.
3. `config/origins/README.md` - a line next to the Sandscale TTL note
   saying that the two vendors' TTLs are not the same thing: Sandscale
   ends the run at the vendor, InstaBox schedules a delete.

### 3.2 Follow-ups, not needed for the first version

4. `internal/status/inventory.go:173` - report a machine that expired
   as expired rather than as missing. This needs stratum to know that
   the machine had a lifetime, and today it does not (the TTL is an
   origin setting the kit never reads). It wants the first-class field
   this design deliberately does not add, or a way for the origin to
   report "I deleted it", which a vendor cannot do after the fact.
5. `internal/apply/createguard.go:94` - on a one-machine free plan an
   ephemeral machine cannot coexist with a persistent one. The guard
   refuses the second create, and that is the quota talking, not a kit
   bug. The operator's way past it is `--allow-unlisted INSTANCE:NAME`,
   which asserts the machine the origin holds is disposable.

## 4. The live free-plan test

This is the test ADR-015 asks for, written down so it can be run the
moment it is unblocked. It must be run with the shipping adapter from
the branch, on the vendor's free plan, without touching billing.

Preconditions: an InstaBox free-plan credential whose workspace has an
unused machine slot (the free plan allows one machine in any state).

| Step | Command | Assertion |
|---|---|---|
| 1 | `stratum config validate config` | a config carrying `ttl_seconds` validates |
| 2 | `stratum apply` (kit create path) | the vendor's create succeeds, and the machine it made carries a `deleteAt` about the TTL from now (read it from the vendor's response or its `info`) |
| 3 | `stratum status` / the origin's `list` | the machine appears |
| 4 | `stratum exec --host NAME -- echo hello` | the command runs on the machine |
| 5 | `stratum push` / `stratum pull` of one file | both directions work |
| 6 | wait for the TTL, or `stratum delete --yes` | the machine is gone from `list` |
| 7 | the vendor's usage endpoint | the account cost is still 0 and the overage is 0 |

Steps 2 to 6 are the create, list, exec, push, pull and delete list in
ADR-015. Step 2's `deleteAt` assertion is the part that makes this a
TTL test rather than a create test, and step 7 is the part that makes it
a free-plan test.

### 4.1 What the live run showed (2026-12-24)

The vendor leg of this test ran live on the Sandscale free plan, against
the same API and the same body the shipping adapter builds
(`config/origins/sandscale/verbs/lifecycle.sh`, `verb_create`, sends
`ttl_seconds` on POST /sandbox/instances).

A box was created with `ttl_seconds` 120, 1 vcpu, 512 MiB, 2048 MB of
disk and no network, and a command ran on it:

    exit code 0
    stratum-ephemeral-bash-ok
    uid=0(root)
    Alpine Linux
    Thu Dec 24 10:09:42 UTC 2026

The vendor owns the clock, which is the claim in section 1.1. The run
ended with the vendor's own notice:

    {"kind":"session_ending","reason":"time_to_live","limit_seconds":120,
     "ends_at":"2026-12-24T10:11:30Z"}

and the box then ended by itself. The vendor's own listing reports it
after the fact:

    status "terminated"
    end_reason "time_to_live_reached"
    end_summary "Ended: time limit reached (2 minutes)"

No polling, no scheduled delete, no stratum code involved. The account
cost stayed 0: the free plan had 99.48 of 100 vCPU-hours left before the
run.

What this did not prove: the shipping adapter was not the caller. The
call went through the vendor API with a credential held in an MCP
configuration, not through `config/origins/sandscale/origin.sh` with a
`SANDSCALE_API_KEY` in `auth.json`. Steps 1, 3, 5 and 7 of the table
above were open then, and the InstaBox leg is still untouched.

That gap closed on 2026-12-26: the live free-plan test ran again through
stratum's own CLI, with the shipping adapter and a SANDSCALE_API_KEY from
the operator's credential store, and a 120s TTL. `stratum apply` created
the machine, `stratum exec --json` ran a command on it and printed its
stdout, the vendor ended the machine at the TTL, and `stratum inventory
--json` then reported it as missing while a further `stratum exec` on it
failed at the vendor. The transcript is in
[docs/verification/cli-mcp.md](../../verification/cli-mcp.md) and
[docs/quickstart/ephemeral-bash.md](../../quickstart/ephemeral-bash.md).

## 5. What is blocked

The rule is that an origin or component may not land in `config/` before
this test passes, so nothing in section 3.1 has been written. Three
vendors were checked for a free-plan credential that can carry a TTL.

### 5.1 InstaBox: a free slot frees up, the TTL leg is untested

The TTL field exists on the vendor's API, and nothing on the pricing or
limits pages that were checked says the field is plan-gated, so it is
probably free-plan-safe.

- The three credentials that authenticate reach three different personal
  free workspaces, each reporting `limits.maxMachines = 1` and a machine
  already in the account.
- A create against one of them was refused by the vendor with HTTP 429
  `quota_exceeded`: "sandbox limit reached (1 of 1) ... on the free plan:
  delete a sandbox first, or upgrade to a paid plan for more". Nothing
  was created and nothing was charged.
- On 2026-12-24 the workspace `tan-yong-sheng` did have a free slot, and
  two free machines were created and deleted there (the agent-browser
  template, then the android template). The account still reports
  `costUSD 0` and `running 0`. So the slot was not the hard blocker this
  section used to say it was.

What the TTL leg still lacks: no create was made with
`deleteAfterSeconds`, so the vendor's TTL on the free plan is unproven
for InstaBox. The create that would carry it is the one in
`config/origins/instabox/verbs/lifecycle.sh`, which does not send the
field yet.

Missing condition: one free-plan create with `deleteAfterSeconds` set,
against a free slot.

### 5.2 Sandscale: the free plan does carry the setting

The shipped adapter already reads `STRATUM_ORIGIN_TTL_SECONDS` and puts
it in the create body, so the code side is done.

- The account is on the free plan (`plan.code` is `free` on the vendor's
  capabilities endpoint, `limits.max_ttl_seconds` is 14400).
- The vendor's plan table marks "Sandbox run time setting" as not
  available on the free plan. The live run contradicts that table: the
  free-plan create with `ttl_seconds` 120 was accepted and the TTL was
  honoured (section 4.1). The table is not what the API does.
- The live create ran on 2026-12-24 and the box ended itself at the TTL,
  at no cost.

What was still missing: the caller was the vendor API with a credential
held in an MCP configuration, not `config/origins/sandscale/origin.sh`
with a `SANDSCALE_API_KEY` from `auth.json`. ADR-015 asks for the
shipping adapter, so the adapter leg was open.

That leg closed on 2026-12-26: the shipping adapter was the caller, with
a SANDSCALE_API_KEY from the operator's credential store, on a free-plan
Sandscale account, with a 120s TTL. The machine was created by `stratum
apply`, ran a command through `stratum exec --json`, and the vendor ended
it at the TTL; `stratum inventory --json` then reported it as missing and
a further `stratum exec` on it failed at the vendor.

Missing condition: none for Sandscale. The InstaBox half still needs a
create with `deleteAfterSeconds` on a free slot and the shipping adapter
that carries it.

### 5.3 E2B: no credential

E2B is the vendor the positioning plan names for the ephemeral slice.
There is no E2B credential in the operator's credential store or the
environment, and the vendor issues its free plan only after a card
check. Signing up is out of scope for this task.

Missing condition: an E2B free-plan API key.

## 6. Non-goals

- No third lifecycle state and no `ephemeral = true` field.
- No `stratum ephemeral` command and no new CLI verb. The surface stays
  `stratum apply`, `stratum exec` and `stratum delete`.
- No agent-side create or delete (#146).
- No idle timer. `auto_suspend` is the idle knob; where the vendor has
  none, the adapter says so rather than mapping a TTL onto it.
- No first-class stratum-level `ttl_seconds` field (section 1.2).
- Nothing in `config/` before the free-plan test passes.

## 7. Open questions

- Should a first-class machine field exist after all, so that `stratum
  status` can say "expired"? It would move the vendor's ranges and
  errors into the kit. Answered here as no, and revisited if a second
  vendor ships a TTL.
- Should an expired machine stay in the config as a declared machine that
  is expected to be missing, or should the kit stop declaring it once
  the vendor has deleted it? The create guard already treats a vanished
  machine as a normal leftover, so the config drifts on every ephemeral
  machine. That is the "dispose half" the positioning plan leaves out of
  the run half.
