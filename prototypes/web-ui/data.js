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
 *     exercise states the live home screen does not currently have.
 *   - component kinds: read from config/components/<name>/component.toml.
 *   - the stack: read from config/stacks/example/stack.toml.
 *   - no secret VALUE appears in this file. Secret names only.
 *   - power: synthetic axis, what the origin reports about the machine
 *     itself (on / off / gone / unknown). It is separate from probe state:
 *     a machine can be on and failing, or off and perfectly in sync.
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
      detail: "region auto, snapshots enabled",
      /* The hosting provider behind this origin. Homepage and the auth block
       * are read from config/origins/instabox/origin.toml. The key NAME is
       * here; no key VALUE ever is. */
      homepage: "https://instabox.sh",
      auth: { key: "api_key", env: ["INSTABOX_API_KEY", "IB_API_KEY"], login: "instabox login" }
    },
    {
      name: "personal",
      type: "altare",
      lifecycle: "owned",
      team: "personal",
      location: "us-iad",
      capabilities: ["exec", "url"],
      reachable: false,
      detail: "did not answer on the last probe",
      /* read from config/origins/altare/origin.toml */
      homepage: "https://altare.gg",
      auth: { key: "token", env: ["ALTARE_TOKEN"], login: "altr login" }
    },
    {
      name: "here",
      type: "local",
      lifecycle: "adopted",
      capabilities: ["exec"],
      reachable: true,
      detail: "adopted: stratum does not delete it",
      /* config/origins/local/origin.toml has no [auth] block: the local
       * origin is the operator's own machine and needs no key. */
      homepage: ""
    }
  ],

  machines: [
    {
      name: "dev-box",
      short: "dev",
      power: "on",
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
      power: "on",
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
      power: "on",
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
      power: "on",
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
      power: "on",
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
      power: "gone",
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
      power: "off",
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
      power: "unknown",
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

  /* The component axis, as read from config/components/. The description is
   * the component.toml description line. The source is where the thing
   * itself comes from: the upstream the install script fetches, or the
   * stratum repo when the component is shipped by stratum. */
  componentAxis: [
    { name: "agent-browser", kind: "install", source: "https://www.npmjs.com/package/agent-browser",
      description: "Headless Chromium over CDP for agents, plus the browser MCP server." },
    { name: "codex", kind: "agent", source: "https://github.com/openai/codex",
      description: "The codex coding agent CLI." },
    { name: "herdr-core", kind: "install", source: "https://releases.herdr.dev",
      description: "The herdr-core CLI (hc) and headless server." },
    { name: "magpie", kind: "install", source: "https://github.com/yetone/magpie",
      description: "Magpie AI gateway: one endpoint for every provider, with keys, routing and quota." },
    { name: "magpie-agent-routing", kind: "configure", source: "https://github.com/tan-yong-sheng/stratum/tree/main/config/components/magpie-agent-routing",
      description: "Points the coding agents at the gateway's routing group." },
    { name: "magpie-hub-provider", kind: "configure", source: "https://github.com/tan-yong-sheng/stratum/tree/main/config/components/magpie-hub-provider",
      description: "Registers the hub gateway as a provider inside magpie." },
    { name: "pi", kind: "agent", source: "https://pi.dev",
      description: "The pi coding agent CLI." },
    { name: "pi-packages", kind: "package", source: "https://github.com/tan-yong-sheng/pi-extensions",
      description: "Pi packages installed by Pi itself (git sources with their own postinstall)." },
    { name: "t3", kind: "install", source: "https://t3.codes",
      description: "T3 Code server, running as a systemd user service." },
    { name: "t3-transport", kind: "install", source: "https://github.com/tan-yong-sheng/stratum/tree/main/config/components/t3-transport",
      description: "Host-preserving reverse proxy that makes a loopback-bound t3 serve reachable through a sandbox's published port." },
    { name: "tailscale", kind: "install", source: "https://tailscale.com",
      description: "Tailscale mesh VPN: puts the machine on the tailnet." }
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

  /* Live sessions.
   *
   * A session is one stream somebody opened through the machine-scoped MCP
   * server: a browser, a device, an ephemeral terminal, or an agent. The
   * machine, origin and component names are real names from config/ and from
   * the home screen above. The sessions, the frames and the URLs are invented.
   *
   * head is the line that opened the session. events are [time, kind, text]
   * and the first event is always the head line.
   */
  /* A session is one stream somebody opened through the machine-scoped MCP
   * server: a browser, a device, an ephemeral terminal, or an agent.
   *
   * The screen is the payload. screen is the raw text the agent is looking
   * at, one line per element, in the order the agent reads it. mark is the
   * line the agent is acting on right now. A page or a phone screen names
   * that line; a transcript and a scrollback have no mark, and the newest
   * line is the mark.
   *
   * Nothing here is a secret. Where a real value would sit, the line says
   * so in words instead of showing the value.
   */
  sessions: [
    {
      id: "s-3f2a",
      kind: "browser",
      /* the first pointer handoff fails. it shows the failure state. */
      flaky: true,
      title: "checkout flow",
      machine: "dev-box",
      origin: "work",
      source: "component agent-browser; the GUI comes from the origin template agent-browser",
      started_by: "mcp",
      started_at: "2026-12-21T09:41:12Z",
      state: "running",
      frames: 148,
      head: "mcp: stratum.browser.navigate -> s-3f2a frame 148",
      hero: "Paying for the basket on shop.example.com, in a browser on dev-box.",
      events: [
        ["09:41:12", "agent", "the agent opened the checkout page"],
        ["09:41:13", "frame", "the browser drew the new screen"],
        ["09:41:16", "agent", "the agent asked for the pay button to be clicked"],
        ["09:41:16", "frame", "the browser drew the new screen"],
        ["09:41:19", "agent", "the agent clicked Pay now"]
      ],
      view: {
        screen: [
          "https://shop.example.com/checkout",
          "heading    Checkout",
          "text       Basket, 2 items",
          "text       Delivery, tomorrow",
          "field      card number",
          "button     Pay now"
        ],
        mark: 4
      },
      seq: [
        { act: "the checkout page is open and waiting for the agent", mark: 4 },
        { act: "the agent moved the pointer to the pay button", mark: 5 },
        {
          act: "the card field was filled in",
          mark: 4,
          screen: [
            "https://shop.example.com/checkout",
            "heading    Checkout",
            "text       Basket, 2 items",
            "text       Delivery, tomorrow",
            "field      card number, filled in",
            "button     Pay now"
          ]
        },
        {
          act: "pay now was clicked and the page is waiting for the receipt",
          mark: 4,
          screen: [
            "https://shop.example.com/checkout",
            "heading    Checkout",
            "text       Basket, 2 items",
            "text       Delivery, tomorrow",
            "text       Receipt, pending",
            "button     Pay now, sent"
          ]
        }
      ]
    },
    {
      id: "s-5b83",
      kind: "device",
      title: "android app, tap and swipe",
      machine: "laptop",
      origin: "here",
      source: "an android device attached to the laptop over adb; the laptop is the operator's own machine",
      started_by: "mcp",
      started_at: "2026-12-21T09:38:02Z",
      state: "running",
      frames: 42,
      head: "mcp: stratum.device.tap -> s-5b83 frame 42",
      hero: "Buying from the Example Shop app, on the pixel-7 attached to laptop.",
      events: [
        ["09:38:02", "agent", "the agent opened the app on the device"],
        ["09:38:05", "frame", "the device drew the new screen"],
        ["09:41:57", "input", "a tap at 412,88"],
        ["09:41:59", "frame", "the device drew the new screen"],
        ["09:42:03", "input", "a swipe from 180,600 to 180,220"]
      ],
      view: {
        device: "pixel-7",
        app: "com.example.shop",
        size: "360x780",
        screen: [
          "com.example.shop",
          "heading    Example Shop",
          "text       Basket, 2 items",
          "button     Checkout"
        ],
        mark: 2
      },
      seq: [
        { act: "the app is sitting on the basket screen", mark: 2 },
        { act: "the agent tapped the basket row", mark: 2 },
        {
          act: "the app scrolled down to the checkout button",
          mark: 4,
          screen: [
            "com.example.shop",
            "heading    Example Shop",
            "text       Basket, 2 items",
            "text       subtotal, 41.80",
            "button     Checkout"
          ]
        },
        {
          act: "the agent tapped checkout and the basket opened on the place order button",
          mark: 3,
          screen: [
            "com.example.shop",
            "heading    Checkout",
            "text       Basket, 2 items",
            "button     Place order"
          ]
        }
      ]
    },
    {
      id: "s-8e17",
      kind: "terminal",
      title: "ephemeral shell",
      machine: "scratch-01",
      origin: "work",
      source: "an orphan machine on the origin: it exists while the session does, and it is destroyed with it",
      started_by: "mcp",
      started_at: "2026-12-21T09:40:30Z",
      state: "running",
      ttl_seconds: 180,
      head: "mcp: stratum.shell.exec -> s-8e17 scratch-01",
      hero: "Running a shell on scratch-01, a machine that exists only while this session does.",
      events: [
        ["09:40:30", "agent", "a shell was opened on a temporary machine"],
        ["09:40:31", "system", "the machine is not in your config, it lives only while the session runs"],
        ["09:40:33", "output", "Linux scratch-01 6.1.0 #1 SMP x86_64 GNU/Linux"],
        ["09:41:02", "system", "the machine goes away when the session ends"]
      ],
      view: {
        shell: "bash",
        screen: [
          "$ stratum shell --machine scratch-01",
          "scratch-01 is not in config: the machine exists for this session only",
          "$ uname -a",
          "Linux scratch-01 6.1.0 #1 SMP x86_64 GNU/Linux",
          "$ go version",
          "go version go1.24.0 linux/amd64",
          "$ go build ./cmd/stratum",
          "$ ls -1",
          "README.md",
          "cmd",
          "config",
          "internal"
        ]
      }
    },
    {
      id: "s-4e6d",
      kind: "agent",
      /* the first message fails to send. it shows the failure state. */
      flaky: true,
      title: "pi updating the machine list",
      machine: "build-runner",
      origin: "work",
      source: "component pi, driven through the machine-scoped MCP server",
      started_by: "mcp",
      started_at: "2026-12-21T09:36:44Z",
      state: "running",
      frames: 0,
      head: "mcp: stratum.agent.run -> s-4e6d build-runner",
      hero: "pi is changing the status report, on build-runner.",
      events: [
        ["09:36:44", "agent", "pi started on build-runner"],
        ["09:36:45", "agent", "pi can send things between models, install packages and call tools"],
        ["09:37:20", "agent", "read cmd/stratum/main.go"],
        ["09:38:01", "agent", "ran go test ./internal/status: ok"]
      ],
      view: {
        agent: "pi",
        screen: [
          "pi  capabilities route, packages, mcp",
          "> read cmd/stratum/main.go",
          "  the CLI verbs live here",
          "i am changing the status report, so the home screen can show a machine that did not answer.",
          "> read internal/status/report.go",
          "  the report the home screen renders",
          "one report per machine, one state per provider.",
          "> run go test ./internal/status",
          "  ok",
          "> edit internal/status/report.go",
          "  add a state for a provider that did not answer"
        ]
      }
    },
    {
      id: "s-0c22",
      kind: "browser",
      title: "docs search",
      machine: "dev-box",
      origin: "work",
      source: "component agent-browser; the GUI comes from the origin template agent-browser",
      started_by: "mcp",
      started_at: "2026-12-21T09:33:04Z",
      stopped_at: "2026-12-21T09:41:44Z",
      state: "stopped",
      stop_reason: "the tool driving the browser disconnected at 09:41:44Z",
      frames: 96,
      head: "mcp: stratum.browser.navigate -> s-0c22 frame 96",
      hero: "Searching the docs for stratum, in a browser on dev-box.",
      events: [
        ["09:33:04", "agent", "the agent opened the docs search page"],
        ["09:33:06", "frame", "the browser drew the new screen"],
        ["09:41:44", "system", "the tool driving the browser disconnected"],
        ["09:41:44", "system", "the last screen is kept, but it is no longer changing"]
      ],
      view: {
        screen: [
          "https://docs.example.com/search?q=stratum",
          "heading    Search",
          "field      stratum",
          "result     a redacted term, 12 matches",
          "result     design/stacks.md, 3 matches"
        ],
        mark: 4
      }
    }
  ],

  /* What the surface needs from the binary, and what exists today. */
  contract: {
    ready: [
      ["stratum status --json", "yes", "the envelope the home screen renders"],
      ["stratum inventory --json", "yes", "machines, orphans and the next step"],
      ["stratum doctor --json", "yes", "the failing checks behind the home issue list"],
      ["stratum graph --json", "yes", "per-machine component order and edges"],
      ["stratum plan --json", "yes", "the planned steps per machine"]
    ],
    needed: [
      ["stratum config show --json", "no", "the surface needs origins, machines, components and clients as data; today it is a text dump"],
      ["a state for an origin that did not answer", "no", "status.State has no such value, so a machine on an unreachable origin renders as missing"],
      ["per-component state inside the status envelope", "no", "the envelope carries a component count only; the list lives in the graph envelope"],
      ["a last-seen time per machine", "no", "issue 130: needed to label a cached row honestly"],
      ["stratum diff", "no", "issue 132; rendering the diff is out of scope for v1"],
      ["stratum session list --json", "no", "the live screen needs the open sessions: kind, machine, origin, who started it, and whether it is still running"],
      ["a live event channel", "no", "the MCP server produces the events; the surface needs them over the local listener and token (issues 126 and 131)"],
      ["a typed event envelope", "no", "one envelope carries every stream kind, so the surface can add a renderer without a new endpoint"],
      ["the screen text of a stream", "no", "a browser or device session needs the page as text: what the agent is looking at, and which line it is acting on"],
      ["a session with a bounded lifetime", "no", "an ephemeral terminal ends on its own, so the surface needs to know when it will be destroyed"]
    ],
    later: [
      ["apply, update, delete", "later", "issue 124: the CLI verbs the apps screen's edit buttons stand in for"],
      ["an apply across every machine", "later", "apply aborts at the first failing machine, so there is no combined result to render"],
      ["run history and rollback registry", "later", "issue 129: the CLI needs it first, the surface reads it later"],
      ["the machine-scoped MCP server", "later", "issue 119: the live screen shows what the MCP server reports, so the server has to exist first"],
      ["auth", "later", "issue 123: a local token, not a login"]
    ]
  }
};
