# Who is the user: one operator, a team, or other devices

Status: open
Type: grilling
Blocked by: 03-grilling-human-surface.md

## Question

Who is the user: one operator on one laptop, a team, or other devices?

The repository assumes one operator with ~/.config/stratum and auth.json on their machine. Decide the real audience and count, because it decides whether a server is needed at all, whether auth is a login or just a token, whether credentials move server-side, and whether per-user scope and roles exist.

Ground the answer in evidence, not assumption:

- One config dir and one `auth.json` (`cmd/stratum/main.go:127`); no user, role or session concept anywhere in `cmd/` or `internal/`.
- ADR-008's ownership gate is per-origin-instance, not per-user.
- The only service ever sketched stays on the operator's own laptop and is marked "Design proposal, not built" (`docs/design/runtime-secrets.md:67-70`).
- Issue 119 excludes "remote hosting, OAuth, or per-client tokens. Stdio only."
- Peer products: Fleet.dev, Coder and Runpod all ship user and role models; the CLI-first tools (terraform core, pulumi, kubectl) ship none.

Facts are the agent's job; the decision is yours.
