# Plugin contract and runtime sessions

**Status:** Current plugin behavior is implemented as described below. Runtime sessions and external plugin distribution are proposals; neither is an implemented Stratum contract.

This document records the existing extension boundary and the smallest direction that can support independently published plugins and runtime work. It does not change the schemas or runtime behavior.

## Current plugin model

What the code does today is recorded in [the implemented kit and plugin notes](../implemented/kit-and-plugins.md). The summary below is the part the contract depends on.

The kit contains three executable plugin axes and one data-only preset axis:

- **Origins** (`origins/<name>/`) create and reach machines. `origin.toml` declares canonical verbs; `origin.sh` adapts them to a provider or transport.
- **Components** (`components/<name>/`) install or configure programs on a target. `component.toml` selects an existing component kind and names the scripts and settings used by that kind.
- **Clients** (`clients/<name>/`) connect an operator-side application to a machine. `client.toml` declares link verbs and scripts for control-plane and remote work.
- **Stacks** (`stacks/<name>/`) are configuration presets, not executable plugins.

Each plugin manifest uses the shared envelope fields `name`, `version`, and `min_kit_version`. The axis schema defines additional fields and constrains the verbs or component kinds. `min_kit_version` is a compatibility floor: a kit older than the declared minimum refuses the plugin.

Plugin code is bundle-based. Scripts and other plugin files live beside their manifest. Origin scripts receive a verb and verb-specific arguments; component scripts run on the target as part of apply; client scripts can run on the control plane or, for `remote_*` scripts, on the target. There is no general-purpose plugin process, SDK, runtime loader, or cross-axis capability interface today.

The kit source is currently a directory. `stratum kit sync` mirrors its plugins into the kit home and reports per-plugin content hashes. This is useful for local kit drift, but it is not a source registry, a lockfile for external plugin dependencies, or an authenticity check. A plugin manifest's `homepage` is descriptive metadata, not verified publisher identity.

## Contract principles for future work

1. Keep the existing axes distinct by where their code runs and what lifecycle they own. Do not turn stacks into executable plugins.
2. Treat schemas and canonical verbs as the contract. An adapter may translate a canonical operation to vendor-specific calls, but callers must not depend on vendor CLI details.
3. Keep capabilities explicit and machine-readable. A capability declaration must say what operation the plugin supports; an undeclared optional operation must not be invoked.
4. Preserve clear provenance. Built-in, user-authored, and third-party sources must remain distinguishable in resolved configuration and diagnostic output.
5. Version the host contract separately from plugin content. Keep `min_kit_version` as the minimum host version unless and until an explicit compatibility range is added.
6. Treat executable plugins as trusted code with the permissions of the process or remote account that runs them. Discovery, hashes, or signatures alone do not make code safe.

## Proposed runtime session boundary

**Proposal only.** Current origins provide one-shot machine operations such as `exec`; current component and client contracts do not define sessions. A runtime session should be a separate lifecycle from machine provisioning and component installation, rather than another component kind.

A future session contract should let the core:

1. Create a session from an explicitly selected origin and runtime profile.
2. Return an opaque session ID and declared capabilities.
3. Send input and receive ordered output events while the session is active.
4. Enforce an explicit deadline and resource policy, and report termination reason.
5. Close a session idempotently; reconcile or expire abandoned sessions after the core or transport disconnects.

The origin adapter is the likely boundary for provider-backed session lifecycle and transport, because it owns machine creation and reachability. A separate runtime plugin axis is not justified until a concrete backend cannot fit an origin adapter without leaking runtime-specific logic into the core. The core should own the session lifecycle contract and policy; the origin should implement the provider-specific operations.

The session protocol still needs design decisions before implementation:

- **Identity and scope:** who owns a session, which machine or sandbox it belongs to, and whether an agent or user can access it.
- **Input/output:** byte stream versus typed events, ordering, encoding, resize, signal delivery, reconnect, and backpressure.
- **Lifecycle:** creation failure, disconnect behavior, expiry, explicit close, orphan cleanup, and idempotency.
- **Limits:** deadline, CPU, memory, disk, process count, network access, and output/storage quotas. A command timeout alone is not execution isolation.
- **Secrets:** how credentials are granted to a session, their scope and lifetime, and how to prevent them from appearing in argv, logs, or retained output.
- **Audit:** session creator, selected plugin versions, start/stop times, termination reason, and permitted output retention.

Browser and device access should first be evaluated as session capabilities with explicit ownership and limits. Existing browser and device components can install tools, but installing a tool does not provide a session, authorization, or remote-control channel.

## Proposed external plugin distribution

**Proposal only.** A separate first-party plugin repository can later publish the built-in origins, components, and clients on an independent release cadence. It should consume a versioned core contract and declare the compatible minimum core version in each plugin manifest. The core repository should continue to own the schemas, canonical verbs, compatibility rules, and validation behavior.

Before external plugins are discoverable as installable, define these source rules:

- A configured external source resolves to an immutable revision or content digest. A moving branch or tag may be used for discovery, but must not silently replace the version selected by a deployment.
- The resolved plugin identity includes its axis, name, source, plugin version, and content digest. Conflicting names from different sources require explicit selection; source precedence must not silently choose executable code.
- Core reports whether a plugin is built-in, user-authored, or external, and displays its source and pinned revision before installation or execution.
- Changing a pin is an explicit configuration change. Updating must show the old and new identity and support review before the new code runs.
- Signatures or curated listing can establish provenance and review history, but cannot prove a shell script is harmless. The operator still grants that code the privileges of its execution context.

A GitHub-topic discovery page or small catalog can be added after these rules and the manifest contract are stable. Discovery should return source metadata and a pinned revision; it should not itself imply that a plugin has been audited or is safe.

## Compatibility and release rules

Current rules:

- `version` describes the plugin manifest's own version.
- `min_kit_version` is the oldest kit version that can run it.
- Axis schemas reject unsupported fields and verbs during validation.
- The core and kit schemas travel together today; external compatibility ranges, dependency resolution, signature verification, and automatic source updates are not implemented.

Proposed rules for a future external ecosystem:

- Continue to reject plugins whose minimum core version exceeds the running core version.
- Pin plugin content by immutable digest or revision in deployment configuration or a generated lock record.
- Make incompatible contract changes explicit through a core contract version or schema version; do not infer compatibility from plugin version alone.
- Test each official plugin release against the supported core versions before publishing it.
- Keep discovery metadata separate from runtime authority. A catalog can list a plugin; only explicit configuration can select and run it.

## Acceptance checks before implementing the session or marketplace contract

- A reader can tell from this document which features exist now and which are proposals.
- Every proposed session operation has a named owner and failure/lifecycle behavior before a provider implements it.
- A plugin resolved from an external source has an explicit identity and immutable selected content before any plugin script runs.
- A plugin's compatibility declaration is checked against the core contract before execution.
- Diagnostics show plugin source and selected revision without exposing credentials.
- The runtime/session design has explicit authorization, isolation, secret, audit, and cleanup decisions before deployment to multiple users.

## Order of work

The external distribution proposal above lands in two steps. The second
repository is not opened before the first step ships.

1. Resolve every plugin source to an immutable revision or a content digest.
   A `git:` source today clones a branch shallowly into the user cache, reuses
   that clone as-is, and records neither the commit it fetched nor a digest of
   the content (`internal/config/sources.go`).
2. Give a resolved plugin an explicit identity - axis, name, source, plugin
   version and content digest - and turn a name conflict into an explicit
   selection instead of a silent winner.
3. Show the source and the selected revision before any plugin is installed or
   run, so the operator sees what a step will fetch.

Then the split itself:

4. Move the built-in origins, components and clients into the separate
   first-party plugin repository. The core keeps the schemas, the canonical
   verbs, the compatibility rules and the validation behavior.
5. Make core CI validate the plugin repository at a pinned digest.

Moving the plugins out also moves the core repository's own fixture: the
shipped `config/` directory is what `config validate config` checks and what
`TestShippedPluginFilesStayWithinBudget` (`internal/kit/budget_test.go`)
measures. Core CI needs a pinned sibling-repository fixture to keep that
coverage.

Steps 1 to 3 cover the identity, immutability and diagnostics acceptance
checks above, and they are worth doing on their own before the split. The
split itself gets an ADR once it is approved.

## Related documents

- [Configuration and plugin layout](../../../config/README.md)
- [ADR-001: three-axis config model](../../adr/ADR-001-three-axis-config-model.md)
- [ADR-004: plugin override workflow](../../adr/ADR-004-plugin-override-workflow.md)
- [Implemented kit and plugin management](../implemented/kit-and-plugins.md)
- [Runtime secrets fetch proposal](runtime-secrets.md)
