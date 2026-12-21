# Stratum glossary

The shared vocabulary for stratum's fleet state. Work in flight, not yet shipped: **Run record**, **Diff**, **Baseline record**, **Behind**, **No baseline**. **Observed** names the vocabulary stratum does not report yet, though the probes behind it run today.

## Fleet state

| Term | Meaning | Not |
|---|---|---|
| **Machine** | Fleet member named in the config | Host, node, server, instance |
| **Origin** | Where a **Machine** lives | Provider, backend, platform |
| **Component** | Software the fleet manages | plugin, service |
| **Probe** | A **Component**'s command that exits 0 when it is healthy; only pass/fail matters, never its output | Health check, inspection, version check |
| **Step** | One action a **Plan** takes on a **Machine** | Task, action, command |
| **Plan** | The **Steps** a config implies, computed without touching a **Machine** | Diff, recipe, manifest |
| **Apply** | Carrying out a **Plan** on **Machines** in order, stopping at the first failure | Deploy, install, run |
| **Lockfile** | The per-**Machine** record of the **Components** last successfully applied, with each component record carrying a hash of its merged configuration | State file, cache, manifest |
| **Snapshot** | An origin-scoped capture of a prepared machine's state, used when a machine is created from it. There is no restore | Backup, restore point, rollback point, image |
| **Observed** | What stratum knows about a **Machine** from direct contact, as opposed to what the config says or what was last applied. One of four: not probed, observed, unreachable, probe failed | Health, liveness, availability, live state |
| **Drift** | The config and the **Current record** disagree. A component the config names that was never applied is not drift: `status` reports it as unapplied | Live drift, change, mismatch, config drift |
| **Live drift** | A **Component** whose **Probe** no longer passes; live checks cover only components with a probe and **Machines** with an **Origin** | Drift, mismatch, failure, reality drift |

## Diffing

**Run record**:
The record of one **Apply**: the **Plan** it followed and the state it left on each **Machine**.
_Avoid_: History, log, journal

**Diff**:
The fleet-state comparison: the **Baseline record** against the **Current record**, or the **Current record** against reality. Not `stratum plugin diff`, which compares a local plugin against the built-in one.
_Avoid_: Drift, change log, status

**Baseline record**:
The applied state as recorded in the last **Run record** that touched a **Machine**.
_Avoid_: Baseline, base, previous state

**Current record**:
What a **Machine**'s **Lockfile** says is applied to it.
_Avoid_: Live state, actual state, reality

**Behind**:
A **Machine** whose **Current record** has not caught up with its **Baseline record**.
_Avoid_: Stale, lagging, partial

**No baseline**:
A **Machine** with no **Baseline record**.
_Avoid_: Untracked, unknown, new machine
