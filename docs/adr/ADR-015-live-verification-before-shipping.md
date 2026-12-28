# ADR-015: an origin or a component ships only after a live test on the free plan

## Status

Accepted - 2026-12-22. No code change: the policy is stated here and
carried out by what the kit ships.

## Context

The kit ships two kinds of promise.

An origin says: a machine of this kind can be created, listed and
reached with this vendor's API key. A component says: this program
will be on the host after `stratum apply`.

Both promises are cheap to write and expensive to be wrong about. An
origin adapter written from documentation alone can be plausible and
still call the wrong endpoint, ask for a plan the account does not
have, or bill a card nobody meant to charge. A component that names an
upstream app can name a version that does not install on Linux, or an
install script that only ever ran on the author's laptop.

Until now the kit has shipped adapters and components whose behaviour
was checked against vendor documentation, and in the case of the ego
lite browser, against the fact that upstream publishes no Linux build
(ADR-014). Documentation is not a run.

The kit had no rule about what evidence is required before a plugin
lands in `config/`, so each agent decided for itself, and the decisions
did not agree with each other. The rule belongs in the repo, not in the
head of whoever is doing the work.

## Decision

No origin and no component is added to the kit until it has been
verified live, on the free plan, with the code that is about to ship.

For an origin, a hosting provider:

1. Open the vendor's site with the magpie-browser MCP and sign up or
   sign in. An existing account is preferred over a new one.
2. Take the API key from the vendor's own console. The billing side of
   the console is never touched. The free plan is the only plan used.
3. Run the adapter that is about to ship against that key, on the free
   plan: create a machine, list it, exec a command in it, push and pull
   a file, delete it.
4. If the key does not work on the free plan, that provider is delayed.
   Nothing of it lands in `config/origins/` first, not even a draft
   adapter, and the delay is recorded.

For a component and for a package, the install script runs on Linux,
against the upstream's Linux build, on a real host, and the app is
shown to work afterwards. An app that does not install, or does not run
on Linux, is not added. An app already in `config/` that stops
installing or running is removed or fixed.

The same live test applies to the plugins already in `config/`. The
existing origins and components are not grandfathered. Each one is
verified on the free plan the same way, and the ones that fail are
removed or fixed rather than left in place on the strength of an old
commit. That sweep has not run yet: the plugins in `config/` today
carry no live-test record, and the sweep starts with the next plugin
that is added or changed.

Evidence is recorded next to the plugin: what was run, against which
endpoint, on which plan, and what came back. A PR that adds an origin
says which live test ran. A plugin with no live test says so plainly,
in the PR body and in the plugin's manifest comment.

An agent that cannot finish the live test, because the vendor sends a
verification code to an inbox the agent cannot read, or the free plan
asks for a card, does not work around it. The agent asks the human for
the key, or asks the human to run the signup, and waits. The vendor's
own guidance for agents says the same thing: an agent that needs an
account asks the human for it.

## Consequences

- Adding an origin takes longer than writing one: signup, key, live
  run, evidence. The kit's origin count grows slowly, and each origin
  that ships is known to work.
- A vendor whose free plan cannot be verified is not supported, even
  if its paid plan would work. That is the point. stratum ships what a
  person can try for free.
- The signup step can stall on an email verification code. The human
  owns the account and the agent asks. This is the normal path, not an
  exception.
- The rule reaches what is already shipped, so it produces removals as
  well as additions. An existing origin whose free-plan path no longer
  works is on the list to fix or remove.
- An origin that cannot be live tested right now does not land in
  `config/origins/` yet. The adapter can be written and reviewed, but
  the vendor's plan gate comes first.
- Verifying a component against a real host costs a real host. The
  local origin and the `verify-stratum` skill cover the kit's own
  plumbing, not a vendor's account.

## Alternatives considered

**State the rule and leave it to the reader.** Rejected: ADR-014
already showed that a policy nobody checks is a policy nobody follows.
This one names the tool (magpie-browser), the plan (free), and the
gate (a live run before the code lands).

**Let each PR decide what evidence is enough.** Rejected: that is what
produced the current inconsistent state, where one plugin was checked
against documentation and another against a live vendor account.

**Test on the paid plan when the free plan is not enough.** Rejected:
the operator does not want a card touched, and a paid-plan test proves
a thing most people using the kit will not have.

**Ship the adapter first and verify it afterwards.** Rejected: this
inverts the rule and leaves unverified code in the repo, which is the
state this decision exists to end.

## Open questions

- Where should the live-test evidence live? A section in the plugin's
  manifest comment, a file under `docs/`, or the PR body alone? Open.
- Should the kit ship a command that runs the free-plan check for
  every origin, so "verified" is a command rather than a habit? Open.
- Which existing origins are past due for their live test? Open, and
  the first ones to check are the ones whose vendors have changed
  their free tier.
