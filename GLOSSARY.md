# Stratum

Stratum manages fleets of coding-agent machines: it decides what should be on a machine, applies it, and reports what is actually there. This glossary is the shared vocabulary for that domain, including work in flight: **Run record**, **Diff**, **Baseline record**, **Behind** and **No baseline** name capabilities stratum has not shipped yet. **Observed** names the vocabulary stratum does not report yet, though the probes behind it run today.

## Language

### Fleet state

**Machine**:
One member of the fleet, named in the config. It is reached through its **Origin**, or by address when it has none.
_Avoid_: Host, node, server, instance

**Origin**:
Where a **Machine** lives, such as an instabox or sandscale account. An origin is named by instance, not by plugin: the instance is the account, the machine is the role it plays. Its lifecycle says whether stratum owns the machines it makes or adopts the ones that already exist.
_Avoid_: Provider, backend, platform

**Component**:
A piece of software the fleet manages, such as an agent or a dotfiles tree. The kinds are install, agent, sync, configure and package.
_Avoid_: plugin, service

**Probe**:
The command a **Component** declares to say it is present and healthy: it exits 0 when the component is healthy. A probe's result is pass or fail, never a version - its output is not read.
_Avoid_: Health check, inspection, version check

**Step**:
One action a **Plan** would take on a **Machine**: make it exist or reach it, change a **Component** on it, or link a client to it.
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
An origin-scoped capture of a prepared machine's state, taken on demand and referenced when a machine is created from it. It belongs to the account, not to a **Machine**. There is no restore: a snapshot is only used when creating a machine.
_Avoid_: Backup, restore point, rollback point, image

**Observed**:
What stratum knows about a **Machine** from direct contact, as opposed to what the config says or what was last applied. It is one of four things: not probed (nothing was tried), observed (we reached it and no **Probe** failed), unreachable (contact could not be established), or probe failed (we reached it but a **Probe** did not pass).
_Avoid_: Health, liveness, availability, live state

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
A **Component** whose **Probe** no longer passes, so the machine no longer matches what was applied. The live check reaches only the components that declare a probe, and only on machines that have an **Origin**.
_Avoid_: Drift, mismatch, failure, reality drift

**Drift**:
A **Component** where the config and the **Current record** disagree: the config no longer matches what was applied, or it is applied but no longer in the config. A re-apply settles the first and leaves the second unmanaged; this is what `status` reports. A component the config names that was never applied is not drift: `status` reports it as unapplied.
_Avoid_: Live drift, change, mismatch, config drift
