# Stratum

Stratum manages fleets of coding-agent hosts: it decides what should be on a machine, applies it, and reports what is actually there. This glossary is the shared vocabulary for that domain.

## Language

### Fleet state

**Machine**:
One host in the fleet, identified by its machine identity and reached through an **Origin**.
_Avoid_: Host, node, server, instance

**Origin**:
The owned or adopted provider a **Machine** lives on, such as instabox, altare, ssh or local. Every remote action a **Machine** takes goes through its **Origin**.
_Avoid_: Provider, backend, platform

**Component**:
A piece of software the fleet manages, such as a runtime or an agent.
_Avoid_: Package, plugin, service

**Plan**:
The set of **Steps** that a config implies, computed without touching any **Machine**.
_Avoid_: Diff, recipe, manifest

**Apply**:
The act of carrying out a **Plan** on **Machines**, one after another, stopping at the first failure.
_Avoid_: Deploy, install, run

**Lockfile**:
The per-**Machine** record of what was last successfully applied to it.
_Avoid_: State file, cache, manifest

**Run record**:
The record of one **Apply**: the **Plan**, the per-**Machine** result, the **Snapshot** taken before the change, and the timestamps.
_Avoid_: History, log, journal

**Snapshot**:
An origin-scoped image of the vendor state taken before a change, used to roll back. It belongs to the account, not to a **Machine**.
_Avoid_: Backup, restore point, image

### Diffing

**Diff**:
What changed since the last **Run record** that touched a **Machine**: the **Baseline record** against the **Current record**, and under `--live` the **Current record** against reality.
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
A **Component** that the **Current record** says is present but that reality no longer agrees with: its probe fails, or its config hash no longer matches.
_Avoid_: Drift, mismatch, failure

**Drift**:
A **Component** whose configured state differs from the **Current record**, meaning a re-apply would change something. This is what `status` reports.
_Avoid_: Live drift, change, mismatch
