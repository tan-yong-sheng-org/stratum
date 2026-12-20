# Peer fleet tool web UI landscape

Status: resolved
Type: research

## Question

Which operator job dominates the comparable products, and does any of them justify a UI by way of their MCP surface?

Primary sources only: vendor docs, product and pricing pages, API references, official repositories, changelogs, vendor-hosted issue threads.

## Comments

### Resolution

Research ticket, resolved AFK. Findings file: `docs/research/web-ui-peer-landscape.md` on branch `research/web-ui-peers` (commit a425fec). 18 products covered.

Headline answers:

- The dominating operator job is "see and steer the resources running right now", not approval and not multi-user. Ranked buckets: live-state visibility console 12 of 18 products (Fleet.dev, Anyscale, Runpod, Vast.ai, Nomad, Fly.io, Datadog, Home Assistant, Cockpit, Talos Omni, MeshCentral, Sentry); drive one compute in the browser with a web terminal 7 (Daytona, Codespaces, Gitpod, Anyscale, Runpod, Cockpit, Home Assistant); approve and observe infrastructure changes 4 (HCP Terraform, Pulumi ESC, AWX, Sentry); administer accounts, users and templates 5 (Coder, Runpod, Vast.ai, Fleet.dev, Cockpit).
- The approval bucket exists for a specific reason: the executing client cannot ask a second human without a TTY. HCP Terraform gates apply behind "Confirm & Apply"; Pulumi ESC has "Require review before modifying an environment"; Terraform issue 23405 records that CLI approval "requires a TTY present (not always possible in certain orchestration environments)". For a single operator, that gate degrades to a confirmation dialog.
- Daytona is the closest shape to stratum. Its dashboard IS a control surface for individual sandboxes (browser app at app.daytona.io/dashboard, Playground with Sandbox/Terminal/VNC tabs, "Click Create Sandbox", an org-scoped audit log with actor, action and timestamp), but it carries no plan, diff or approval surface at all; its MCP server was added later as the agent-facing surface, with the motive in ADR 0007 of daytona/clients: "An MCP client without a shell needs tools it can call directly". Its MCP surface is hosted at mcp.daytona.com/mcp with OAuth or a project API key, plus `daytona mcp` over stdio, and `daytona mcp serve` as stateless Streamable HTTP where every request supplies its own API key or hosted OAuth token, listening on 127.0.0.1:8080 by default, with sandbox-scoped MCP carrying scopes toolbox:exec and toolbox:fs, and a one-sandbox mode that limits the model's tool surface rather than the client's credential. That is the concrete precedent for a future hosted stratum MCP endpoint.
- 10-11 products ship both an MCP surface and a UI. In every case the MCP surface came second and serves a different audience: the agent, not the operator. No product was found where the MCP surface was the reason the UI was built.
- Evidence against the candidates: against approval, only 4 of 18 ship any plan or diff gate, Fleet routes approval to the customer's CI via GitOps mode, and Daytona's dashboard carries no plan or approval gate, so its approval job is not there; against visibility, the obvious version of this UI died, since the official Kubernetes Dashboard is "deprecated and unmaintained and archived"; against multi-user, the CLI/API-first successes (terraform core, pulumi, kubectl) show a single operator rarely needs a browser.
- Fly.io hosts mcp.fly.io with browser sign-in, org selection and per-tool scopes, but no audit log. Fleet.dev is the exact visibility analogue: it "talks to the server via the REST API" and "Fleet only stores the current state of your hosts". Gitpod is dead (Ona, shut down 2026-10-31).

The layer between the evidence and this map's destination: Fleet.dev stores current state only, so visibility has no persistence cost; stratum has no server, so its equivalent is live probes against origins.
