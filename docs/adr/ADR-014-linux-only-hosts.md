# ADR-014: stratum supports Linux hosts only, and the kit ships only apps that run on Linux

## Status

Accepted - 2026-12-22. No code change: the policy is stated here and
carried out by what the kit does and does not ship.

## Context

A component in the kit is a promise: this program will be on the host
after `stratum apply`. The program is an upstream app, and an upstream
app decides which operating systems it publishes a build for. The kit
cannot install what upstream does not publish.

That promise ran into a real case. The ego lite browser
(`citrolabs/ego-lite`) publishes a macOS disk image and a Windows
PowerShell installer and no Linux build, so its browser skill could not
be installed on any host stratum is meant to serve. The component that
would have shipped it was removed before it was committed or pushed.
Ego lite stays what the operator said it is: a reference for the web
UI prototype of browser use, not a component of the kit.

The direction the product is going makes the platform question simpler
rather than harder. The fleet stratum wants to serve is cloud agents,
Linux VMs, Android devices reached over adb from a Linux host, and
ephemeral sandboxes that run bash. Every one of them is a Linux host, or
is reached from one.

Nothing in the kit had stated a platform policy. Script here that
worked on macOS did so because it was written that way, not because
macOS was supported.

## Decision

stratum supports Linux hosts only. The kit does not adapt to macOS or
Windows, and a host on either is out of scope.

The kit ships only apps that run on Linux. A component whose upstream
app has no Linux build is not shipped, whatever else it offers.

A component's install script is expected to pick the Linux asset for
the host's architecture and to fail by name when upstream publishes
none. That is the pattern the `orca` component follows.

Two things this decision does not say:

- The secret `when` predicate language still accepts other platform
  names (`macos:>=15`, `!linux:nixos`). The field is parsed and
  carried, but stratum does not evaluate it yet: a secret with a
  `when` is delivered to every machine, like one without. The
  predicate names where a value is meant to apply, not a platform
  stratum supports, and stratum's own configs do not use the other
  names.
- An Android device reached over adb is not a host. The device is what
  the Linux host controls; the host is where the agents run and where
  the kit installs.

## Consequences

- A component whose upstream has no Linux build does not get shipped.
  The first question to ask of a candidate app is whether it has a
  Linux build, before anything else about it.
- The browser capability is carried by components that run on Linux.
  `agent-browser` (headless Chromium over CDP) is the one in the kit
  today. Ego lite is not a component and will not become one.
- The fleet the product is built for - cloud agents, Linux VMs, Android
  over adb, ephemeral sandboxes - needs no second platform's worth of
  work.
- Existing code that happens to work on BSD keeps working. It is not
  removed, and no new compatibility work is required. It is not
  evidence of support.
- A non-Linux host fails somewhere in a script rather than at the front
  door. The kit does not yet refuse a non-Linux host by name.
- A secret's `when` predicate does not gate delivery today. The schema
  and `config/README.md` describe it as a filter; the code carries the
  field and never reads it. Closing that gap is its own change.

## Alternatives considered

**Support macOS and Windows hosts too.** Rejected: every install
script, every origin and every sync target path would need a second
platform's worth of work, and the fleet the product serves is Linux.
The cost is certain and the benefit unproven.

**Ship the ego lite browser skill as a reference-only component.**
Rejected: a component the kit cannot install is a promise the kit
cannot keep. A reference belongs in the docs, not in
`config/components/`.

**Keep the component and mark it macOS-only in its manifest.**
Rejected: there is no per-component platform field in the schema, and
adding one for a component that would never install on a supported host
is scaffolding.

## Open questions

- Should the kit refuse a non-Linux host by name, at the start of
  apply, rather than letting the first Linux-shaped script fail? Open.
  The failure is honest today but arrives late.
- Should the secret `when` predicate language keep the platform names
  stratum does not support? Open. Keeping them lets a config ported
  from elsewhere survive; dropping them makes the kit say one thing
  only.
