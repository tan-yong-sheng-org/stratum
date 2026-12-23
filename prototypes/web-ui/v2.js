/* PROTOTYPE (v2) - throwaway first-run surface for stratum.
 *
 * The old prototype answered "what does the surface look like". This one
 * answers "can a first-time developer walk from nothing to a running agent
 * without reading a manual".
 *
 * Rules this file obeys:
 *   - the screen says what the user does, not what stratum does.
 *   - every fact on screen comes from MOCK (data.js) or from the per
 *     component manifest facts in FACTS below.
 *   - nothing is persisted. Reload and you are back to the mock.
 *   - the API key field is a mock field: the value is never stored, never
 *     logged, never echoed back into the DOM.
 */

(function () {
  "use strict";

  var q = new URLSearchParams(location.search);

  var S = {
    screen: q.get("screen") || "home",
    dir: q.get("dir") || "dev",
    fresh: q.get("new") === "1",
    cat: "all",
    term: "",
    sheet: null,
    provider: null,
    newMachineName: "",
    sessionKind: "terminal",
    made: {},   /* machines made in this session */
    added: {},  /* app -> machine, added in this session */
    live: {}    /* sessions started in this session */
  };

  /* ---------------------------------------------------------------- facts
   * Read from config/components/<name>/component.toml. `after` is a hard
   * dependency, `after_optional` is not one. `secret` means the manifest
   * has a real [secret_bindings.*] table. `agent` means the component
   * declares an agent contract (internal/config/agentcontract.go).
   */
  var FACTS = {
    "agent-browser":         { after: "pi",            daemon: false, secret: false, agent: false },
    "codex":                 { after: "",              daemon: false, secret: false, agent: true  },
    "herdr-core":            { after: "",              daemon: true,  secret: false, agent: false },
    "magpie":                { after: "tailscale",     daemon: true,  secret: true,  agent: false },
    "magpie-agent-routing":  { after: "magpie",        daemon: null,  secret: false, agent: false },
    "magpie-hub-provider":   { after: "magpie",        daemon: null,  secret: true,  agent: false },
    "pi":                    { after: "",              daemon: false, secret: false, agent: true  },
    "pi-packages":           { after: "pi",            daemon: null,  secret: false, agent: false },
    "t3":                    { after: "",              daemon: true,  secret: false, agent: false },
    "t3-transport":          { after: "t3",            daemon: true,  secret: false, agent: false },
    "tailscale":             { after: "",              daemon: true,  secret: true,  agent: false }
  };

  /* One plain category per app. The kind in the manifest (install, agent,
   * configure, package) is internal and never reaches the screen. */
  var CATS = {
    "pi": "Coding agent",
    "codex": "Coding agent",
    "agent-browser": "Browser tool",
    "magpie": "AI gateway",
    "magpie-agent-routing": "AI gateway setup",
    "magpie-hub-provider": "AI gateway setup",
    "pi-packages": "Agent extensions",
    "t3": "Web app",
    "t3-transport": "Network",
    "herdr-core": "Developer tools",
    "tailscale": "Network"
  };

  /* One plain sentence per app, taken from the manifest description but
   * without the product's own name in it. The card already shows the
   * name, and the category already says what kind of thing it is. */
  var DESCR = {
    "pi": "The coding agent you start yourself, in a terminal.",
    "codex": "A second coding agent, also started by you in a terminal.",
    "agent-browser": "A headless browser, so an agent can drive web pages.",
    "magpie": "One endpoint for every AI provider, with keys, routing and quota.",
    "magpie-agent-routing": "Points the coding agents at one gateway route.",
    "magpie-hub-provider": "Registers the gateway as a provider inside magpie.",
    "pi-packages": "Extra packages the pi agent installs for you.",
    "t3": "An app you open in the browser.",
    "t3-transport": "Makes that app reachable from outside the machine.",
    "herdr-core": "A command line tool that links a machine into a desktop app.",
    "tailscale": "Puts the machine on a private network you can reach from anywhere."
  };

  var PROVIDERS = {
    work:     { name: "instabox",      line: "Cloud machines.", key: "api_key",
                env: "INSTABOX_API_KEY or IB_API_KEY", login: "instabox login" },
    personal: { name: "altare",        line: "Cloud machines.", key: "token",
                env: "ALTARE_TOKEN", login: "altr login" },
    here:     { name: "this computer", line: "The machine you are on right now.", key: null }
  };

  var SESSION_KINDS = ["terminal", "browser", "device", "agent"];

  /* A new session says what it opens, so the row is readable on its own. */
  var SESSION_TITLES = {
    terminal: "new terminal",
    browser: "new browser",
    device: "new device",
    agent: "new coding agent"
  };

  /* ------------------------------------------------------------ helpers */

  function esc(s) {
    return String(s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }

  function machines() {
    var list = S.fresh ? [] : MOCK.machines.slice();
    Object.keys(S.made).forEach(function (k) { list.push(S.made[k]); });
    return list;
  }

  function sessions() {
    var list = S.fresh ? [] : MOCK.sessions.slice();
    Object.keys(S.live).forEach(function (k) { list.push(S.live[k]); });
    return list;
  }

  function providerOf(m) {
    var o = null;
    MOCK.origins.forEach(function (x) { if (x.name === m.origin) o = x; });
    return PROVIDERS[m.origin] || { name: m.origin, line: "" };
  }

  function isAgent(name) { return !!(FACTS[name] && FACTS[name].agent); }

  /* A short mark for the app: the initials of its words, at most two.
   * A single short word keeps its own letters, so t3 does not look like
   * tailscale. */
  function monogram(name) {
    var parts = name.split("-");
    if (parts.length === 1) {
      return parts[0].length <= 3 ? parts[0].toUpperCase() : parts[0].charAt(0).toUpperCase();
    }
    return parts.slice(0, 2).map(function (p) { return p.charAt(0); }).join("").toUpperCase();
  }

  /* The description minus the product's own name. The card already shows
   * the name, so the sentence should not open with it. */
  function plainDescription(name, desc) {
    var words = desc.split(" ");
    var i = 0;
    if (/^(The|A|An)$/i.test(words[0])) i = 1;
    var token = (words[i] || "").toLowerCase().replace(/[^a-z0-9]/g, "");
    var names = [name.toLowerCase(), name.split("-")[0].toLowerCase()];
    if (token && names.indexOf(token) >= 0) {
      var rest = words.slice(i + 1);
      if (rest[0]) rest[0] = rest[0].replace(/^:/, "");
      var out = rest.join(" ").trim();
      if (out) return out.charAt(0).toUpperCase() + out.slice(1);
    }
    return desc;
  }

  /* Up to three plain facts about how the app is driven. */
  function chips(name) {
    var f = FACTS[name] || {};
    var out = [];
    if (f.secret) out.push("needs a key");
    if (f.after) out.push("needs " + f.after + " first");
    if (f.agent && f.daemon === false) out.push("you run it in a terminal");
    if (f.daemon === true) out.push("runs in the background");
    return out.slice(0, 3);
  }

  function machinesWith(name) {
    return machines().filter(function (m) { return m.components.indexOf(name) >= 0; });
  }

  function whereOf(name) {
    var live = machinesWith(name);
    if (!live.length) return "Not on any machine yet.";
    if (live.length === 1) return "On 1 machine: " + live[0].name + ".";
    return "On " + live.length + " machines.";
  }

  function powerWord(p) {
    if (p === "on") return { text: "running", dot: "ok" };
    if (p === "off") return { text: "switched off", dot: "" };
    if (p === "gone") return { text: "removed", dot: "bad" };
    return { text: "did not answer", dot: "warn" };
  }

  /* ------------------------------------------------------------- issues
   * Only things that are actually wrong. The old home screen opened with a
   * status report; this one opens with a sentence and keeps the report in
   * the one place it is wanted.
   */
  function issues() {
    /* In the first-run view the only machines are the ones this session
     * added, so nothing in the mock fleet can be wrong yet. */
    if (S.fresh) return [];
    var out = [];
    MOCK.checks.forEach(function (c) {
      if (c.state === "ok") return;
      if (c.subject === "secrets") {
        out.push({ kind: "warn", text: "A machine is missing a key it needs.",
                   why: "work1 needs GH_TOKEN. Set it in the environment." });
      } else if (c.subject === "probes") {
        out.push({ kind: "bad", text: "magpie-hub-provider did not answer on work2.",
                   why: "It runs on port 3425 and nothing answered there." });
      } else if (c.subject === "clients") {
        out.push({ kind: "warn", text: "work2 is missing the link to t3.",
                   why: "t3 is set up on work2 but nothing points at it." });
      } else if (c.subject === "origins") {
        out.push({ kind: "bad", text: "The altare hosting provider did not answer.",
                   why: "Machines on altare cannot be checked right now." });
      } else if (c.subject === "inventory") {
        out.push({ kind: "warn", text: "instabox reports 2 machines that stratum does not know about.",
                   why: "scratch-01 and scratch-02." });
      }
    });
    return out;
  }

  /* -------------------------------------------------------------- steps
   * Add a machine, add a coding agent, open a session. Each one knows
   * whether it is done, whether it is next, or whether it can wait.
   */
  function stepState() {
    var ms = machines();
    var hasMachine = ms.length > 0;
    var hasAgent = ms.some(function (m) { return m.components.some(isAgent); });
    var hasSession = sessions().some(function (s) { return s.state === "running"; });
    var done = [hasMachine, hasAgent, hasSession];
    var first = done.indexOf(false);
    return done.map(function (d, i) {
      if (d) return "done";
      return i === first ? "next" : "later";
    });
  }

  /* --------------------------------------------------------------- html */

  var NAV = [
    { id: "home", label: "Home", icon: "i-home" },
    { id: "apps", label: "Apps", icon: "i-apps" },
    { id: "machines", label: "Machines", icon: "i-machines" },
    { id: "sessions", label: "Sessions", icon: "i-terminal" }
  ];

  function navHtml() {
    return NAV.map(function (n) {
      var count = n.id === "machines" ? machines().length
        : n.id === "sessions" ? sessions().length
        : n.id === "apps" ? MOCK.componentAxis.length : 0;
      var badge = count ? '<span class="count">' + count + "</span>" : "";
      return '<button type="button" data-nav="' + n.id + '"' +
        (S.screen === n.id ? ' aria-current="true"' : "") + ">" +
        '<svg class="ic" aria-hidden="true"><use href="#' + n.icon + '"></use></svg>' +
        esc(n.label) + badge + "</button>";
    }).join("");
  }

  function machineRows(list) {
    if (!list.length) {
      return '<div class="empty">No machines yet.</div>';
    }
    return list.map(function (m) {
      var pw = powerWord(m.power);
      var p = providerOf(m);
      var n = m.components.length;
      var sentence;
      if (m.power === "unknown") {
        sentence = "Runs on " + p.name + " and did not answer.";
      } else if (n === 0) {
        sentence = "Runs on " + p.name + ". Nothing is on it yet.";
      } else {
        sentence = "Runs on " + p.name + " with " + n + (n === 1 ? " app" : " apps") + " on it.";
      }
      return '<li class="mrow"><span class="dot ' + pw.dot + '" aria-hidden="true"></span>' +
        '<div class="mrow-main"><h3>' + esc(m.name) + "</h3><p>" + esc(sentence) + "</p></div>" +
        '<span class="side-note">' + esc(pw.text) + "</span></li>";
    }).join("");
  }

  function homeHtml() {
    var ms = machines();
    var states = stepState();
    var agentCount = ms.filter(function (m) { return m.components.some(isAgent); }).length;
    var running = sessions().filter(function (s) { return s.state === "running"; }).length;
    var iss = issues();

    var headline, lede;
    var one = ms.length === 1;
    if (!ms.length) {
      headline = "You have no machines yet.";
      lede = "Three steps and you have a coding agent running on a machine of your own.";
    } else if (iss.length) {
      headline = iss.length === 1 ? "One thing needs a look." : iss.length + " things need a look.";
      lede = ms.length + (one ? " machine is" : " machines are") +
        " set up. The rest of this page says what to do next.";
    } else if (!agentCount) {
      headline = one ? "Your machine is ready." : "Your machines are ready.";
      lede = "Now put a coding agent on one of them.";
    } else if (!running) {
      headline = "Your coding agent is ready.";
      lede = "Open a session to see it work.";
    } else {
      headline = "Everything is running.";
      lede = ms.length + (one ? " machine is" : " machines are") +
        " set up and nothing needs a look.";
    }

    var steps = [
      {
        title: "Add a machine",
        body: "Pick a hosting provider, or bring a computer you already have.",
        done: "Done. " + ms.length + (ms.length === 1 ? " machine is" : " machines are") + " set up.",
        action: "Add a machine",
        go: "machine"
      },
      {
        title: "Add a coding agent",
        body: "Put a coding agent on a machine so it can write code for you.",
        done: "Done. " + agentCount + (agentCount === 1 ? " machine has" : " machines have") + " a coding agent.",
        action: "Add a coding agent",
        go: "apps"
      },
      {
        title: "Open a session",
        body: "Open a terminal, a browser or a device and watch the agent work.",
        done: "Done. " + running + (running === 1 ? " session is" : " sessions are") + " running.",
        action: "Start a session",
        go: "session"
      }
    ];

    var stepHtml = steps.map(function (s, i) {
      var st = states[i];
      var right;
      if (st === "done") {
        right = '<div class="step-action">' + esc(s.done) + "</div>";
      } else if (st === "next") {
        right = '<div class="step-action"><button type="button" class="btn primary" data-go="' +
          s.go + '">' + esc(s.action) + "</button></div>";
      } else {
        right = '<div class="step-action"><span class="step-note">Later</span></div>';
      }
      return '<li class="step" data-state="' + st + '"><span class="step-n" aria-hidden="true">' +
        (i + 1) + "</span>" +
        '<div class="step-body"><h2>' + esc(s.title) + "</h2><p>" + esc(s.body) + "</p></div>" +
        right + "</li>";
    }).join("");

    var issueHtml = "";
    if (iss.length) {
      issueHtml = '<section class="block"><h2 class="block-title">Needs attention</h2><div class="issues">' +
        iss.map(function (i) {
          return '<div class="issue" data-kind="' + i.kind + '"><div class="issue-body"><p>' +
            esc(i.text) + '</p><p class="why">' + esc(i.why) + "</p></div></div>";
        }).join("") + "</div></section>";
    }

    return '<div class="page">' +
      '<header class="page-head"><div><h1 class="headline">' + esc(headline) + "</h1>" +
      '<p class="lede">' + esc(lede) + "</p></div></header>" +
      '<ol class="steps">' + stepHtml + "</ol>" +
      issueHtml +
      '<section class="block"><h2 class="block-title">Your machines</h2>' +
      '<ul class="mlist">' + machineRows(ms) + "</ul></section>" +
      "</div>";
  }

  /* The project link, shortened so it fits on a card: the host plus the
   * first two path segments. The full address stays in the href. */
  function shortUrl(url) {
    var u = String(url).replace(/^https:\/\//, "").replace(/\/$/, "");
    var parts = u.split("/");
    if (parts.length <= 3) return u;
    return parts.slice(0, 3).join("/") + "/...";
  }

  function appCard(a) {
    var cat = CATS[a.name] || "App";
    var facts = chips(a.name);
    var target = machines().filter(function (m) {
      return m.components.indexOf(a.name) < 0;
    })[0];
    var installed = S.added[a.name];

    var action;
    if (installed) {
      action = '<button type="button" class="btn" data-app="' + esc(a.name) + '">' +
        esc("On " + installed) + "</button>";
    } else if (!machines().length) {
      action = '<button type="button" class="btn primary" data-go="machine">Add a machine first</button>';
    } else if (!target) {
      action = '<button type="button" class="btn" disabled>Already on every machine</button>';
    } else {
      action = '<button type="button" class="btn primary" data-app="' + esc(a.name) +
        '">Add to ' + esc(target.name) + "</button>";
    }

    return '<article class="card">' +
      '<div class="card-top"><span class="tile" aria-hidden="true">' + esc(monogram(a.name)) + "</span>" +
      '<div><h3>' + esc(a.name) + '</h3><p class="cat">' + esc(cat) + "</p></div></div>" +
      '<p class="card-desc">' + esc(DESCR[a.name] || plainDescription(a.name, a.description)) + "</p>" +
      '<a class="card-src" href="' + esc(a.source) + '" target="_blank" rel="noreferrer" title="' +
      esc(a.source) + '">' + esc(shortUrl(a.source)) + "</a>" +
      (facts.length ? '<ul class="facts">' + facts.map(function (c) {
        return '<li class="fact">' + esc(c) + "</li>";
      }).join("") + "</ul>" : "") +
      '<p class="where">' + esc(whereOf(a.name)) + "</p>" +
      action + "</article>";
  }

  function appsHtml() {
    var cats = ["all"];
    Object.keys(CATS).forEach(function (n) {
      var c = CATS[n];
      if (cats.indexOf(c) < 0) cats.push(c);
    });

    var list = MOCK.componentAxis.filter(function (a) {
      if (S.cat !== "all" && CATS[a.name] !== S.cat) return false;
      if (S.term) {
        var hay = (a.name + " " + a.description + " " + CATS[a.name]).toLowerCase();
        if (hay.indexOf(S.term.toLowerCase()) < 0) return false;
      }
      return true;
    });

    var filterHtml = cats.map(function (c) {
      return '<button type="button" class="filter" data-cat="' + esc(c) +
        '" aria-pressed="' + (S.cat === c ? "true" : "false") + '">' +
        (c === "all" ? "Everything" : esc(c)) + "</button>";
    }).join("");

    return '<div class="page">' +
      '<header class="page-head"><div><h1 class="headline">Apps</h1>' +
      '<p class="lede">Things you can put on a machine. Pick one and it tells you what it needs first.</p>' +
      "</div></header>" +
      '<div class="toolbar">' +
      '<input class="search" id="q" type="search" placeholder="Search apps" value="' + esc(S.term) + '" aria-label="Search apps">' +
      '<div class="filters">' + filterHtml + "</div></div>" +
      '<p class="count-note">' + list.length + (list.length === 1 ? " app" : " apps") +
      (S.cat === "all" ? "" : " in " + esc(S.cat)) + "</p>" +
      '<div class="cards">' + (list.length ? list.map(appCard).join("")
        : '<div class="empty">Nothing matches that.</div>') + "</div>" +
      "</div>";
  }

  function machinesHtml() {
    var ms = machines();
    var providerHtml = Object.keys(PROVIDERS).map(function (k) {
      var p = PROVIDERS[k];
      var how = p.key
        ? "Key from " + p.env + ", or run " + p.login + "."
        : "No key needed.";
      return '<li class="prow"><div class="mrow-main"><h3>' + esc(p.name) + "</h3><p>" +
        esc(p.line + " " + how) + "</p></div></li>";
    }).join("");

    return '<div class="page">' +
      '<header class="page-head"><div><h1 class="headline">Machines</h1>' +
      '<p class="lede">Computers that run your apps. You can bring a new one or use one you already have.</p>' +
      '</div><button type="button" class="btn primary" data-go="machine">Add a machine</button></header>' +
      '<section class="block"><h2 class="block-title">Your machines</h2>' +
      '<ul class="mlist">' + machineRows(ms) + "</ul></section>" +
      '<section class="block"><h2 class="block-title">Hosting providers</h2>' +
      '<ul class="plist">' + providerHtml + "</ul></section>" +
      "</div>";
  }

  function sessionsHtml() {
    var list = sessions();
    var rows = list.length ? list.map(function (s) {
      var alive = s.state === "running";
      return '<li class="srow"><span class="kind">' + esc(s.kind) + "</span>" +
        '<div class="srow-main"><h3>' + esc(s.title) + "</h3><p>On " + esc(s.machine) +
        ".</p></div><span class=\"side-note" + (alive ? " live" : "") + '">' +
        (alive ? "running" : "stopped") + "</span></li>";
    }).join("") : '<div class="empty">No sessions yet.</div>';

    return '<div class="page">' +
      '<header class="page-head"><div><h1 class="headline">Sessions</h1>' +
      '<p class="lede">Terminals, browsers and devices you have open on a machine.</p>' +
      '</div><button type="button" class="btn primary" data-go="session">Start a session</button></header>' +
      '<ul class="slist">' + rows + "</ul></div>";
  }

  /* ------------------------------------------------------------- sheets */

  function sheetMachine() {
    var p = S.provider ? PROVIDERS[S.provider] : null;
    var picks = Object.keys(PROVIDERS).map(function (k) {
      return '<button type="button" class="pick" data-provider="' + k + '" aria-pressed="' +
        (S.provider === k ? "true" : "false") + '"><b>' + esc(PROVIDERS[k].name) + "</b><span>" +
        esc(PROVIDERS[k].line) + "</span></button>";
    }).join("");

    var keyField = "";
    if (p && p.key) {
      keyField = '<div class="field"><label for="k">API key</label>' +
        '<input id="k" type="password" autocomplete="off" spellcheck="false" placeholder="Paste the key">' +
        '<p class="hint">This is a mock field. The value is never stored, never logged and never shown again.</p></div>';
    }

    return '<div class="sheet-back" data-close="1"><div class="sheet" role="dialog" aria-modal="true" aria-label="Add a machine">' +
      "<h2>Add a machine</h2><p>Where should it run?</p>" +
      '<div class="pickers">' + picks + "</div>" +
      '<div class="field" style="margin-top:16px"><label for="mn">Name it</label>' +
      '<input id="mn" type="text" value="' + esc(S.newMachineName) + '" placeholder="work-1"></div>' +
      keyField +
      '<div class="sheet-actions"><button type="button" class="btn" data-close="1">Cancel</button>' +
      '<button type="button" class="btn primary" data-add-machine="1">Add the machine</button></div>' +
      "</div></div>";
  }

  function sheetApp(name) {
    var a = MOCK.componentAxis.filter(function (x) { return x.name === name; })[0];
    if (!a) return "";
    var target = machines().filter(function (m) {
      return m.components.indexOf(a.name) < 0;
    })[0];
    var f = FACTS[a.name] || {};
    var need = [];
    if (f.secret) need.push("a key for " + a.name);
    if (f.after) need.push(f.after + " to be installed first");
    var lines = [];
    lines.push("It installs " + a.name + " on " + (target ? target.name : "the machine") + ".");
    if (need.length) lines.push("It needs " + need.join(" and ") + ".");
    lines.push(f.agent && f.daemon === false
      ? "Afterwards you start it yourself, in a terminal."
      : "Afterwards it runs in the background.");

    return '<div class="sheet-back" data-close="1"><div class="sheet" role="dialog" aria-modal="true" aria-label="Add ' + esc(a.name) + '">' +
      "<h2>Add " + esc(a.name) + " to " + esc(target ? target.name : "a machine") + "</h2>" +
      "<ul>" + lines.map(function (l) { return "<li>" + esc(l) + "</li>"; }).join("") + "</ul>" +
      '<p class="hint" style="margin-top:12px">This is the flow we intend. The backend cannot add apps yet ' +
      "(issue #124), so this only changes the mock in this page.</p>" +
      '<div class="sheet-actions"><button type="button" class="btn" data-close="1">Close</button>' +
      '<button type="button" class="btn primary" data-confirm-app="' + esc(a.name) + '">Add it</button></div>' +
      "</div></div>";
  }

  function sheetSession() {
    var ms = machines();
    var picks = ms.length ? ms.map(function (m) {
      return '<button type="button" class="pick" data-machine="' + esc(m.name) + '" aria-pressed="false">' +
        "<b>" + esc(m.name) + "</b><span>" + esc(providerOf(m).name) + "</span></button>";
    }).join("") : '<div class="empty">Add a machine first.</div>';

    var kinds = SESSION_KINDS.map(function (k) {
      return '<button type="button" class="filter" data-kind="' + k + '" aria-pressed="' +
        (S.sessionKind === k ? "true" : "false") + '">' + esc(k) + "</button>";
    }).join("");

    return '<div class="sheet-back" data-close="1"><div class="sheet" role="dialog" aria-modal="true" aria-label="Start a session">' +
      "<h2>Start a session</h2><p>Pick a machine, then pick what you want to open.</p>" +
      '<div class="field"><label>What to open</label><div class="filters">' + kinds + "</div></div>" +
      '<div class="field"><label>On which machine</label><div class="pickers">' + picks + "</div></div>" +
      '<div class="sheet-actions"><button type="button" class="btn" data-close="1">Cancel</button>' +
      '<button type="button" class="btn primary" data-start-session="1">Start it</button></div>' +
      "</div></div>";
  }

  /* --------------------------------------------------------------- draw */

  function render() {
    document.body.setAttribute("data-dir", S.dir);
    document.getElementById("nav").innerHTML = navHtml();

    var main = document.getElementById("main");
    var html;
    if (S.screen === "apps") html = appsHtml();
    else if (S.screen === "machines") html = machinesHtml();
    else if (S.screen === "sessions") html = sessionsHtml();
    else html = homeHtml();
    main.innerHTML = html;

    var host = document.getElementById("sheet");
    if (!S.sheet) { host.innerHTML = ""; host.hidden = true; }
    else {
      host.hidden = false;
      host.innerHTML = S.sheet === "machine" ? sheetMachine()
        : S.sheet === "session" ? sheetSession()
        : sheetApp(S.sheet);
    }

    var link = document.getElementById("newlink");
    if (link) {
      link.href = S.fresh ? "v2.html" : "v2.html?new=1";
      link.textContent = S.fresh ? "See the set-up fleet" : "See the first-run view";
    }

    Array.prototype.forEach.call(document.querySelectorAll("[data-dir]"), function (b) {
      b.setAttribute("aria-pressed", b.getAttribute("data-dir") === S.dir ? "true" : "false");
    });
  }

  function go(screen, extra) {
    S.screen = screen;
    if (extra) Object.keys(extra).forEach(function (k) { S[k] = extra[k]; });
    var p = new URLSearchParams();
    p.set("screen", S.screen);
    p.set("dir", S.dir);
    if (S.fresh) p.set("new", "1");
    history.replaceState(null, "", "v2.html?" + p.toString());
    render();
  }

  /* -------------------------------------------------------------- events */

  document.addEventListener("click", function (ev) {
    var t = ev.target.closest("[data-nav],[data-go],[data-close],[data-cat],[data-app],[data-provider],[data-kind],[data-machine],[data-confirm-app],[data-add-machine],[data-start-session],[data-dir]");
    if (!t) {
      if (ev.target.classList.contains("sheet-back")) {
        S.sheet = null;
        render();
      }
      return;
    }

    if (t.hasAttribute("data-dir")) {
      S.dir = t.getAttribute("data-dir");
      var p = new URLSearchParams();
      p.set("screen", S.screen);
      p.set("dir", S.dir);
      if (S.fresh) p.set("new", "1");
      history.replaceState(null, "", "v2.html?" + p.toString());
      render();
      return;
    }

    if (t.hasAttribute("data-nav")) return go(t.getAttribute("data-nav"));
    if (t.hasAttribute("data-close")) { S.sheet = null; render(); return; }

    if (t.hasAttribute("data-go")) {
      var g = t.getAttribute("data-go");
      if (g === "machine") { S.sheet = "machine"; S.provider = null; render(); }
      else if (g === "session") { S.sheet = "session"; render(); }
      else if (g === "apps") { S.cat = "Coding agent"; go("apps"); }
      return;
    }

    if (t.hasAttribute("data-cat")) { S.cat = t.getAttribute("data-cat"); render(); return; }

    if (t.hasAttribute("data-provider")) {
      S.provider = t.getAttribute("data-provider");
      S.newMachineName = "";
      render();
      return;
    }

    if (t.hasAttribute("data-app")) { S.sheet = t.getAttribute("data-app"); render(); return; }

    if (t.hasAttribute("data-kind")) { S.sessionKind = t.getAttribute("data-kind"); render(); return; }

    if (t.hasAttribute("data-machine")) {
      var picks = document.querySelectorAll("[data-machine]");
      Array.prototype.forEach.call(picks, function (b) {
        b.setAttribute("aria-pressed", b === t ? "true" : "false");
      });
      t.dataset.chosen = "1";
      return;
    }

    if (t.hasAttribute("data-confirm-app")) {
      var app = t.getAttribute("data-confirm-app");
      var target = machines().filter(function (m) { return m.components.indexOf(app) < 0; })[0];
      if (target) {
        target.components = target.components.concat([app]);
        S.added[app] = target.name;
      }
      S.sheet = null;
      render();
      return;
    }

    if (t.hasAttribute("data-add-machine")) {
      var nameInput = document.getElementById("mn");
      var name = (nameInput && nameInput.value.trim()) || "work-1";
      var keyInput = document.getElementById("k");
      /* The key value is never read into a variable. The field is cleared and
       * the value is never stored, never logged, never written to the page. */
      if (keyInput) keyInput.value = "";
      var m = {
        name: name,
        short: name.slice(0, 3),
        power: "on",
        origin: S.provider || "work",
        runtime: "bare",
        components: [],
        clients: [],
        secret_env: [],
        last_seen: MOCK.generated,
        drift: [],
        unapplied: [],
        missing_secrets: []
      };
      S.made[name] = m;
      S.newMachineName = "";
      S.sheet = null;
      render();
      return;
    }

    if (t.hasAttribute("data-start-session")) {
      var chosen = document.querySelector("[data-machine][data-chosen]");
      var sname = chosen ? chosen.getAttribute("data-machine") : (machines()[0] || {}).name;
      if (!sname) return;
      var id = "s-" + Math.random().toString(36).slice(2, 6);
      S.live[id] = {
        id: id,
        kind: S.sessionKind,
        title: SESSION_TITLES[S.sessionKind] || "new session",
        machine: sname,
        state: "running",
        started_at: MOCK.generated
      };
      S.sheet = null;
      go("sessions");
      return;
    }
  });

  document.addEventListener("input", function (ev) {
    if (ev.target.id === "q") { S.term = ev.target.value; render(); }
    if (ev.target.id === "mn") { S.newMachineName = ev.target.value; }
  });

  document.addEventListener("keydown", function (ev) {
    if (ev.key === "Escape" && S.sheet) { S.sheet = null; render(); }
  });

  render();
})();
