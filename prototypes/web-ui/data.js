/* PROTOTYPE - throwaway mock envelopes for the stratum surface mockup.
 *
 * Field names mirror the real Go envelope in internal/status/report.go:
 *   MachineRow { name, origin, runtime, components, state, remote,
 *                missing_secrets, drift, unapplied, probes, client_links,
 *                notes, clients, origin_capabilities }
 *   Probe      { subject, state, summary }
 *   Orphan     { origin, name, state }
 *   Check      { subject, state, summary, details }
 *
 * Provenance:
 *   - dev-box, build-runner, laptop: read from config/config.toml.
 *   - work1, work2, work3, work4, playground: synthetic. Added only to
 *     exercise states the live fleet does not currently have.
 *   - component kinds: read from config/components/<name>/component.toml.
 *   - the stack: read from config/stacks/example/stack.toml.
 *   - no secret VALUE appears in this file. Secret names only.
 */

var MOCK = {
  /* RFC3339 UTC, e.g. 2026-12-21T09:12:00Z */
  generated: "2026-12-21T09:41:00Z",

  origins: [
    {
      name: "work",
      type: "instabox",
      lifecycle: "owned",
      region: "auto",
      capabilities: ["snapshots", "exec", "ssh-config", "url"],
      reachable: true,
      detail: "region auto, snapshots enabled"
    },
    {
      name: "personal",
      type: "altare",
      lifecycle: "owned",
      team: "personal",
      location: "us-iad",
      capabilities: ["exec", "url"],
      reachable: false,
      detail: "did not answer on the last probe"
    },
    {
      name: "here",
      type: "local",
      lifecycle: "adopted",
      capabilities: ["exec"],
      reachable: true,
      detail: "adopted: stratum does not delete it"
    }
  ],

  machines: [
    {
      name: "dev-box",
      short: "dev",
      origin: "work",
      runtime: "podman",
      components: [
        "tailscale", "magpie", "magpie-hub-provider", "magpie-agent-routing",
        "pi", "pi-packages", "t3", "agent-browser"
      ],
      clients: ["t3"],
      client_links: { t3: "present" },
      default_agent: null,
      secret_env: ["GH_TOKEN"],
      last_seen: "2026-12-21T09:12:00Z",
      component_states: {
        tailscale: "ok", magpie: "ok", "magpie-hub-provider": "ok",
        "magpie-agent-routing": "drift", pi: "drift", "pi-packages": "ok",
        t3: "ok", "agent-browser": "ok"
      },
      drift: ["pi", "magpie-agent-routing"],
      unapplied: [],
      missing_secrets: [],
      live: {
        state: "drift",
        probes: [
          { subject: "pi", state: "drift", summary: "pi config changed since the last apply" },
          { subject: "magpie-agent-routing", state: "drift", summary: "route table differs from the lockfile" }
        ],
        notes: ["pi config changed since the last apply"]
      },
      cached: {
        state: "drift",
        probes: [],
        notes: ["last recorded run, 29 minutes ago"]
      }
    },
    {
      name: "build-runner",
      short: "bld",
      origin: "work",
      runtime: "bare",
      components: [
        "tailscale", "magpie", "magpie-agent-routing", "pi", "codex",
        "t3", "t3-transport", "herdr-core"
      ],
      clients: ["t3", "herdr-app"],
      client_links: { t3: "present", "herdr-app": "present" },
      default_agent: "pi",
      secret_env: ["GH_TOKEN"],
      last_seen: "2026-12-21T09:12:00Z",
      component_states: {
        tailscale: "ok", magpie: "ok", "magpie-agent-routing": "ok", pi: "ok",
        codex: "ok", t3: "ok", "t3-transport": "ok", "herdr-core": "ok"
      },
      drift: [],
      unapplied: [],
      missing_secrets: [],
      live: {
        state: "ok",
        probes: [
          { subject: "pi", state: "ok", summary: "pi 0.4.2" },
          { subject: "t3", state: "ok", summary: "t3 1.2.0" }
        ],
        notes: []
      },
      cached: {
        state: "ok",
        probes: [],
        notes: []
      }
    },
    {
      name: "laptop",
      short: "lap",
      origin: "here",
      runtime: "bare",
      components: ["pi", "codex"],
      clients: [],
      client_links: {},
      default_agent: "pi",
      secret_env: [],
      last_seen: "2026-12-21T09:38:00Z",
      component_states: { pi: "ok", codex: "ok" },
      drift: [],
      unapplied: [],
      missing_secrets: [],
      live: {
        state: "ok",
        probes: [{ subject: "pi", state: "ok", summary: "pi 0.4.2" }],
        notes: ["adopted origin: stratum does not manage this machine's lifetime"]
      },
      cached: {
        state: "ok",
        probes: [],
        notes: []
      }
    },
    {
      name: "work1",
      short: "w1",
      origin: "work",
      runtime: "podman",
      components: ["tailscale", "magpie", "pi", "t3"],
      clients: ["t3"],
      client_links: { t3: "not_linked" },
      default_agent: null,
      secret_env: ["GH_TOKEN"],
      last_seen: "2026-12-20T18:04:00Z",
      component_states: { tailscale: "ok", magpie: "blocked", pi: "blocked", t3: "blocked" },
      drift: [],
      unapplied: ["tailscale"],
      missing_secrets: ["github-token"],
      live: {
        state: "blocked",
        probes: [],
        notes: ["GH_TOKEN is not set, so the components that need it cannot be applied"]
      },
      cached: {
        state: "blocked",
        probes: [],
        notes: ["last recorded run, 15 hours ago"]
      }
    },
    {
      name: "work2",
      short: "w2",
      origin: "work",
      runtime: "podman",
      components: ["tailscale", "magpie", "magpie-hub-provider", "pi", "t3"],
      clients: ["t3"],
      client_links: { t3: "missing" },
      default_agent: null,
      secret_env: [],
      last_seen: "2026-12-20T17:55:00Z",
      component_states: {
        tailscale: "ok", magpie: "ok", "magpie-hub-provider": "fail",
        pi: "ok", t3: "ok"
      },
      drift: [],
      unapplied: [],
      missing_secrets: [],
      live: {
        state: "fail",
        probes: [
          { subject: "magpie-hub-provider", state: "fail", summary: "hub provider did not answer on port 3425" }
        ],
        notes: ["magpie-hub-provider probe failed"]
      },
      cached: {
        state: "fail",
        probes: [],
        notes: ["last recorded run, 16 hours ago"]
      }
    },
    {
      name: "work3",
      short: "w3",
      origin: "work",
      runtime: "podman",
      components: ["tailscale", "magpie", "pi"],
      clients: [],
      client_links: {},
      default_agent: null,
      secret_env: [],
      last_seen: "2026-12-19T08:22:00Z",
      component_states: { tailscale: "ok", magpie: "ok", pi: "ok" },
      drift: [],
      unapplied: [],
      missing_secrets: [],
      live: {
        state: "missing",
        probes: [],
        notes: ["the origin reports the remote does not exist"]
      },
      cached: {
        state: "missing",
        probes: [],
        notes: ["last recorded run, 2 days ago"]
      }
    },
    {
      name: "playground",
      short: "play",
      origin: "work",
      runtime: "podman",
      components: ["pi", "codex"],
      clients: [],
      client_links: {},
      default_agent: null,
      secret_env: [],
      last_seen: null,
      component_states: { pi: "skipped", codex: "skipped" },
      drift: [],
      unapplied: ["pi", "codex"],
      missing_secrets: [],
      live: {
        state: "skipped",
        probes: [],
        notes: ["declared in config, never applied: there is no baseline record"]
      },
      cached: {
        state: "skipped",
        probes: [],
        notes: ["never applied"]
      }
    },
    {
      name: "work4",
      short: "w4",
      origin: "personal",
      runtime: "podman",
      components: ["pi"],
      clients: ["t3"],
      client_links: { t3: "unknown" },
      default_agent: "pi",
      secret_env: [],
      last_seen: "2026-12-21T06:02:00Z",
      component_states: { pi: "ok" },
      drift: [],
      unapplied: [],
      missing_secrets: [],
      live: {
        state: "unreachable",
        probes: [],
        notes: ["the origin did not answer, so the machine was not inspected"]
      },
      cached: {
        state: "ok",
        probes: [],
        notes: ["last known state, cached from the last run that reached the origin"]
      }
    }
  ],

  orphans: [
    { origin: "work", name: "scratch-01", state: "ok", note: "the origin reports it running; stratum does not know it" },
    { origin: "work", name: "scratch-02", state: "skipped", note: "the origin reports it stopped; stratum never applied it" }
  ],

  checks: [
    {
      subject: "config",
      state: "ok",
      summary: "the config directory is valid",
      details: ["3 origins, 8 machines, 21 component instances"]
    },
    {
      subject: "secrets",
      state: "drift",
      summary: "1 secret value is not set",
      details: ["work1: GH_TOKEN (github-token) is not set"]
    },
    {
      subject: "probes",
      state: "fail",
      summary: "1 probe failed",
      details: ["work2: magpie-hub-provider did not answer on port 3425"]
    },
    {
      subject: "clients",
      state: "drift",
      summary: "1 client link is missing",
      details: ["work2: t3 is declared but not linked"]
    },
    {
      subject: "origins",
      state: "fail",
      summary: "1 origin did not answer",
      details: ["personal: did not answer on the last probe"]
    },
    {
      subject: "inventory",
      state: "drift",
      summary: "1 origin reports machines that stratum does not declare",
      details: ["work: scratch-01", "work: scratch-02"]
    },
    {
      subject: "tools",
      state: "ok",
      summary: "stratum, the origin drivers and the remote tools are present",
      details: []
    }
  ],

  /* The component axis, as read from config/components/. */
  componentAxis: [
    { name: "agent-browser", kind: "install" },
    { name: "codex", kind: "agent" },
    { name: "herdr-core", kind: "install" },
    { name: "magpie", kind: "install" },
    { name: "magpie-agent-routing", kind: "configure" },
    { name: "magpie-hub-provider", kind: "configure" },
    { name: "pi", kind: "agent" },
    { name: "pi-packages", kind: "package" },
    { name: "t3", kind: "install" },
    { name: "t3-transport", kind: "install" },
    { name: "tailscale", kind: "install" }
  ],

  /* The client axis, as read from config/clients/. */
  clientAxis: ["herdr-app", "t3"],

  /* The stack axis, as read from config/stacks/. */
  stacks: [
    {
      name: "example",
      version: "1.0.0",
      enabled: false,
      origin: "work",
      components: ["pi"],
      clients: ["t3"],
      default_agent: "pi",
      members: ["example-box-1", "example-box-2"]
    }
  ],

  /* Diff states, per issue 132. The diff verb does not exist yet. */
  diffStates: {
    laptop: "in_sync",
    "dev-box": "live_drift",
    "build-runner": "in_sync",
    work1: "behind",
    work2: "live_drift",
    work3: "not_inspected",
    playground: "no_baseline",
    work4: "not_inspected"
  },

  diffStateGlossary: [
    ["in_sync", "the lockfile and the machine agree"],
    ["live_drift", "the machine was applied, then reality changed"],
    ["behind", "config declares more than was ever applied"],
    ["no_baseline", "there is no run record, so there is nothing to compare against"],
    ["not_inspected", "the machine could not be looked at, so nothing is known"]
  ],

  /* What the surface needs from the binary, and what exists today. */
  contract: {
    ready: [
      ["stratum status --json", "yes", "the envelope the fleet screen renders"],
      ["stratum inventory --json", "yes", "machines, orphans and the next hint"],
      ["stratum doctor --json", "yes", "the checks screen"],
      ["stratum graph --json", "yes", "per-machine component order and edges"],
      ["stratum plan --json", "yes", "the planned steps per machine"]
    ],
    needed: [
      ["stratum config show --json", "no", "the surface needs origins, machines, components and clients as data; today it is a text dump"],
      ["a state for an origin that did not answer", "no", "status.State has no such value, so a machine on an unreachable origin renders as missing"],
      ["per-component state inside the status envelope", "no", "the envelope carries a component count only; the list lives in the graph envelope"],
      ["a last-seen time per machine", "no", "issue 130: needed to label a cached row honestly"],
      ["stratum diff", "no", "issue 132; rendering the diff is out of scope for v1"]
    ],
    later: [
      ["apply, update, delete", "later", "issue 124: the surface is read-only in v1"],
      ["a fleet-wide apply aggregate", "later", "apply aborts at the first failing machine, so there is no fleet result to render"],
      ["run history and rollback registry", "later", "issue 129: the CLI needs it first, the surface reads it later"],
      ["auth", "later", "issue 123: a local token, not a login"]
    ]
  }
};
