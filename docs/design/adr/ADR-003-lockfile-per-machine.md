# ADR-003: Lock applied state per machine and component

## Status

Proposed — captured in the Stratum CLI/config artifact v4/v5; approval and implementation pending.

## Context

`apply` currently reconciles desired config to a host, but there is no durable record of what was actually applied. That makes drift detection, cheap planning, and safe updates harder than they need to be.

## Decision

Write a per-machine `stratum.lock.toml` on successful apply, recording at least:

- machine name
- plugin / component key
- axis
- source
- manifest version
- config hash
- applied timestamp
- kit version

`status` should distinguish config drift from reality drift.

## Consequences

- `plan` can get cheaper and more accurate.
- `status` can tell "config changed" apart from "host drifted".
- Updates and repairs have a concrete baseline.
