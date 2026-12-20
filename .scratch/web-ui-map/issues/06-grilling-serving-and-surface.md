# How the surface is served, and how it reaches stratum

Status: open
Type: grilling
Blocked by: 03-grilling-human-surface.md, 04-grilling-admin-verbs.md, 05-grilling-who-is-the-user.md

## Question

How is the human surface served, and how does it reach stratum?

Decide whether it ships inside the stratum binary as a server verb, as a separate process or service, or as a static UI talking to a local or remote API. Then decide the surface it reads: the shared machine-operation layer and the existing verbs directly, a new HTTP API, or something else.

This decides the trust boundary, where credentials live, whether apply progress can be streamed, and how the surface stays in step with the CLI without duplicating behaviour.

Constraints to honour:

- Config is the single source of truth (`docs/design/cli-surface.md:99-101`), so a second source of truth is out.
- Go code never calls a vendor API directly; every remote action goes through `bash origin.sh`.
- One binary is the standing preference; a separate process is a real cost.
- If the answer is a local-only surface, the "multi-device" reason from the original idea drops out, and the map should say so.

Facts are the agent's job; the decision is yours.
