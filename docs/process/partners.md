# Partners

stratum is open source and free. A partner is an organisation that wants
its address in this repository: a link in the README, a `homepage` in a
plugin manifest, or an entry under "Current partners" below.

## Who may add or change a partner address

Only a maintainer changes a partner address. Anyone else may open a pull
request that proposes one; a proposal is not an address until a maintainer
merges it.

The decision to add, change or remove a partner address is recorded in
the pull request that carries it, so the reason sits on the record with
the change.

## Adapter compatibility claims

An adapter that carries a partner's name may claim compatibility with a
stratum version. A claim says:

- the stratum version the adapter was tested against;
- the platforms it was tested on;
- the date of the test.

A claim with no date is not a claim. `min_kit_version` in a manifest is
not a compatibility claim: it says what the adapter needs, not what was
tested.

## Support boundary

stratum supports the kit: the config format, the schemas, the CLI verbs
and the plugin contract.

stratum does not support a partner's cloud account, its billing, its API
or its uptime. An adapter carries the partner's `homepage` and, where the
partner supplied one, a `signup_url` in its origin manifest, so an
operator who is missing a credential is told where to get it.

## Upkeep terms and price

The price of an upkeep arrangement is set by the maintainers. No price is
set yet, and no partner may quote a price until this section carries a
number.

The upkeep an arrangement covers is:

- keeping the adapter working in this repository, at the partner's cost;
- keeping the docs that name the partner accurate;
- removing the partner's address when the agreement ends.

It does not cover upstream API or SDK changes on the partner's side, and
it does not cover the partner's own product cost.

## Removing a partner address

A partner address is removed when the agreement ends, when the partner
asks for it, or when the adapter stops working and the partner does not
fix it. Removal is a normal pull request, not an incident.

## Current partners

None yet.
