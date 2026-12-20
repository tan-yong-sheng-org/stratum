# Stratum

Stratum manages fleets of coding-agent machines: it decides what should be on a machine, applies it, and reports what is actually there. This glossary is the shared vocabulary for that domain, including work in flight: **Run record**, **Diff**, **Baseline record**, **Behind** and **No baseline** name capabilities stratum has not shipped yet.

## Language

### Fleet state

**Machine**:
One member of the fleet, named in the config and reached through an **Origin**.
_Avoid_: Host, node, server, instance

**Origin**:
The owned or adopted provider a **Machine** lives on, such as instabox, altare, ssh or local. Every remote action a **Machine** takes goes through its **Origin**.
_Avoid_: Provider, backend, platform

**Component**:
A piece of software the fleet manages, such as a runtime or an agent.
_Avoid_: Package, plugin, service

**Probe**:
The command a **Component** declares to say it is present and healthy: it exits 0 when the component is healthy. A probe's result is pass or fail, never a version - its output is not read.
_Avoid_: Health check, inspection, version check

**Step**:
One action a **Plan** would take on a **Machine**: reach it, change a **Component** on it, or link a client to it.
_Avoid_: Task, action, command

**Plan**:
The set of **Steps** that a config implies, computed without touching any **Machine**.
_Avoid_: Diff, recipe, manifest

**Apply**:
The act of carrying out a **Plan** on **Machines**, one after another, stopping at the first failure.
_Avoid_: Deploy, install, run

**Lockfile**:
The per-**Machine** record of the **Components** last successfully applied to it; each component's record carries a hash of the merged configuration that was applied.
_Avoid_: State file, cache, manifest

**Run record**:
The record of one **Apply**: the **Plan** it followed, the state it left on each **Machine**, and when it ran.
_Avoid_: History, log, journal

**Snapshot**:
An origin-scoped capture of a prepared machine's state, taken on demand and referenced when a machine is created from it. It belongs to the account, not to a **Machine**.
_Avoid_: Backup, restore point, rollback point, image

### Diffing

**Diff**:
The fleet-state comparison: what changed on a **Machine** since the last **Run record** that touched it, as the **Baseline record** against the **Current record**, or the **Current record** against reality. Not `stratum plugin diff`, which compares a local plugin against the built-in one.
_Avoid_: Drift, change log, status

**Baseline record**:
The applied state as recorded in the **Run record** of the last run that touched a **Machine**.
_Avoid_: Baseline, base, previous state

**Current record**:
What a **Machine**'s **Lockfile** says is applied to it right now.
_Avoid_: Live state, actual state, reality

**Behind**:
The state of a **Machine** whose **Current record** has not caught up with its **Baseline record**, because a run stopped before it landed.
_Avoid_: Stale, lagging, partial

**No baseline**:
The state of a **Machine** with no **Baseline record**, because no run has ever been recorded for it.
_Avoid_: Untracked, unknown, new machine

**Live drift**:
A **Component** that the **Current record** says is applied but whose **Probe** no longer passes, so the machine no longer matches what was applied.
_Avoid_: Drift, mismatch, failure, reality drift

**Drift**:
A **Component** where the config and the **Current record** disagree: the config no longer matches what was applied, the component was never applied, or it is applied but no longer in the config. A re-apply settles the first two and leaves the third unmanaged; this is what `status` reports.
_Avoid_: Live drift, change, mismatch, config drift
