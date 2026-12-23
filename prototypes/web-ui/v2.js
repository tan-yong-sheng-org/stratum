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
    scope: q.get("scope") || "",   /* the machine the Apps screen is looking at */
    sheet: null,
    provider: null,
    newMachineName: "",
    sessionKind: "terminal",
    made: {},   /* machines made in this session */
    added: {},  /* app -> machine, added in this session */
    live: {},   /* sessions started in this session */
    ssh: q.get("ssh") || "",     /* the machine whose terminal is open */
    watch: q.get("watch") || "", /* the session being watched */
    sshLines: [],               /* the terminal transcript, in this page only */
    step: 0,                    /* which frame of the watched session */
    playing: false,             /* is the replay running */
    opener: ""                  /* the control that opened the current overlay */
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

  /* The machine the Apps screen is looking at. The picker sets it. When it
   * is empty the first machine is the one you land on. */
  function scopeMachine() {
    var list = machines();
    if (!list.length) return null;
    for (var i = 0; i < list.length; i++) {
      if (list[i].name === S.scope) return list[i];
    }
    return list[0];
  }

  function machineByName(name) {
    var list = machines();
    for (var i = 0; i < list.length; i++) {
      if (list[i].name === name) return list[i];
    }
    return null;
  }

  function appByName(name) {
    var hit = null;
    MOCK.componentAxis.forEach(function (a) { if (a.name === name) hit = a; });
    return hit;
  }

  function onMachine(m, name) {
    return !!m && m.components.indexOf(name) >= 0;
  }

  /* A sentence starts with a capital letter. */
  function cap(s) {
    return s ? s.charAt(0).toUpperCase() + s.slice(1) : s;
  }

  /* What the session is looking at right now: the screen the agent sees,
   * with the last step of the sequence laid over it. The screens, the marked
   * line and the steps all come from the mock; nothing is invented here. */
  function liveView(s) {
    var out = {};
    var v = s.view || {};
    for (var k in v) if (Object.prototype.hasOwnProperty.call(v, k)) out[k] = v[k];
    var seq = s.seq || [];
    if (seq.length) {
      var st = seq[seq.length - 1];
      for (var j in st) {
        if (Object.prototype.hasOwnProperty.call(st, j) && j !== "act") out[j] = st[j];
      }
    }
    return out;
  }

  /* The line the agent is acting on. A page or a phone screen names it. A
   * shell or a transcript does not, so the last command is the mark. */
  function markIn(kind, view, lines) {
    if (kind === "terminal" || kind === "agent") {
      var re = kind === "terminal" ? /^\$ / : /^> /;
      for (var i = lines.length - 1; i >= 0; i--) {
        if (re.test(lines[i])) return i;
      }
      return lines.length - 1;
    }
    return typeof view.mark === "number" ? view.mark : lines.length - 1;
  }

  function liveMark(s, lines) {
    return markIn(s.kind, liveView(s), lines);
  }

  /* One plain sentence: what is happening in this session right now. */
  function sessionNow(s) {
    if (s.state !== "running") {
      var why = s.stop_reason ? cap(s.stop_reason) : "It ended";
      return "the session stopped. " + why;
    }
    var seq = s.seq || [];
    if (seq.length) return seq[seq.length - 1].act;
    var lines = liveView(s).screen || [];
    if (s.kind === "terminal") {
      for (var i = lines.length - 1; i >= 0; i--) {
        if (/^\$ /.test(lines[i])) return "the shell ran " + lines[i].slice(2);
      }
      return "the shell is waiting for a command";
    }
    if (s.kind === "agent") {
      for (var j = lines.length - 1; j >= 0; j--) {
        if (/^> /.test(lines[j])) return "the agent is running " + lines[j].slice(2);
      }
      return "the agent is working";
    }
    if (!lines.length) return "the stream is starting. nothing on the screen yet.";
    return "the agent is looking at the page";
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

  function whereOf(name, scope) {
    var live = machinesWith(name);
    if (!scope) {
      if (!live.length) return "Not on any machine yet.";
      if (live.length === 1) return "On 1 machine: " + live[0].name + ".";
      return "On " + live.length + " machines.";
    }
    var here = onMachine(scope, name);
    var others = live.filter(function (m) { return m.name !== scope.name; }).length;
    if (here) {
      return "On " + scope.name + "." +
        (others ? " Also on " + others + (others === 1 ? " other machine." : " other machines.") : "");
    }
    return "Not on " + scope.name + " yet." +
      (others ? " It is on " + others + (others === 1 ? " other machine." : " other machines.") : "");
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

  /* The order is the order of the work: you bring a machine before you can
   * put an app on it, and you open a session once both are there. */
  var NAV = [
    { id: "home", label: "Home", icon: "i-home" },
    { id: "machines", label: "Machines", icon: "i-machines" },
    { id: "apps", label: "Apps", icon: "i-apps" },
    { id: "sessions", label: "Sessions", icon: "i-terminal" }
  ];

  function navHtml() {
    var scope = scopeMachine();
    return NAV.map(function (n) {
      var count = n.id === "machines" ? machines().length
        : n.id === "sessions" ? sessions().length
        : n.id === "apps" ? (scope ? scope.components.length : 0) : 0;
      var badge = count ? '<span class="count">' + count + "</span>" : "";
      return '<button type="button" data-nav="' + n.id + '"' +
        (S.screen === n.id ? ' aria-current="true"' : "") + ">" +
        '<svg class="ic" aria-hidden="true"><use href="#' + n.icon + '"></use></svg>' +
        esc(n.label) + badge + "</button>";
    }).join("");
  }

  function machineRows(list, opts) {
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
      var tip = "Open the apps on " + m.name + ". It runs on " + p.name + " with " +
        n + (n === 1 ? " app" : " apps") + " on it.";
      var termBtn = opts && opts.terminal
        ? '<button type="button" class="btn small" data-ssh="' + esc(m.name) +
          '" title="Open a terminal on ' + esc(m.name) + '">Open terminal</button>'
        : "";
      return '<li class="mrow"><span class="dot ' + pw.dot + '" aria-hidden="true"></span>' +
        '<div class="mrow-main"><h3><button type="button" class="mname" data-scope-jump="' +
        esc(m.name) + '" title="' + esc(tip) + '">' + esc(m.name) +
        '<span class="mhint" aria-hidden="true">apps</span></button></h3>' +
        "<p>" + esc(sentence) + "</p></div>" +
        '<span class="side-note">' + esc(pw.text) + "</span>" + termBtn + "</li>";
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
    var scope = scopeMachine();
    var here = onMachine(scope, a.name);

    var action;
    if (!scope) {
      action = '<button type="button" class="btn primary" data-go="machine">Add a machine first</button>';
    } else if (here) {
      action = '<button type="button" class="btn" data-app="' + esc(a.name) + '">' +
        esc("On " + scope.name) + "</button>";
    } else {
      action = '<button type="button" class="btn primary" data-app="' + esc(a.name) +
        '">Add to ' + esc(scope.name) + "</button>";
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
      '<p class="where">' + esc(whereOf(a.name, scope)) + "</p>" +
      action + "</article>";
  }

  function appsHtml() {
    var ms = machines();
    var scope = scopeMachine();
    var cats = ["all"];
    Object.keys(CATS).forEach(function (n) {
      var c = CATS[n];
      if (cats.indexOf(c) < 0) cats.push(c);
    });

    function match(a) {
      if (S.cat !== "all" && CATS[a.name] !== S.cat) return false;
      if (S.term) {
        var hay = (a.name + " " + a.description + " " + CATS[a.name]).toLowerCase();
        if (hay.indexOf(S.term.toLowerCase()) < 0) return false;
      }
      return true;
    }

    /* Installed is what the chosen machine has. Discover is everything else
     * in the catalog, and the button on it says where the app goes. */
    var installedAll = [];
    var installed = [];
    var discover = [];
    MOCK.componentAxis.forEach(function (a) {
      if (onMachine(scope, a.name)) installedAll.push(a);
      if (!match(a)) return;
      if (onMachine(scope, a.name)) installed.push(a);
      else discover.push(a);
    });

    var filterHtml = cats.map(function (c) {
      return '<button type="button" class="filter" data-cat="' + esc(c) +
        '" aria-pressed="' + (S.cat === c ? "true" : "false") + '">' +
        (c === "all" ? "Everything" : esc(c)) + "</button>";
    }).join("");

    /* The picker is the one place where the relationship between a machine
     * and an app is decided, so it says what it is: a labelled row of
     * machines, each pill saying how many apps are on it and which provider
     * it runs on. */
    var picker = ms.length ? '<div class="picker-head">' +
      '<span class="picker-label" id="picker-label">Machines</span>' +
      '<span class="picker-hint">Pick the machine you are looking at. The number is how many apps are on it.</span>' +
      "</div>" +
      '<div class="picker" role="group" aria-labelledby="picker-label">' +
      ms.map(function (m) {
        var on = scope && scope.name === m.name;
        var p = providerOf(m);
        var n = m.components.length;
        var apps = n + (n === 1 ? " app" : " apps");
        var tip = m.name + " on " + p.name + ", " + apps + " on it";
        return '<button type="button" class="mpill' + (on ? " on" : "") + '" data-scope="' + esc(m.name) +
          '" aria-pressed="' + (on ? "true" : "false") + '" title="' + esc(tip) +
          '" aria-label="' + esc("Machine " + m.name + ", on " + p.name + ", " + apps + " on it") + '">' +
          '<svg class="ic mpill-i" aria-hidden="true"><use href="#i-machines"></use></svg>' +
          esc(m.name) + '<span class="mpill-n" aria-hidden="true">' + n + " apps</span></button>";
      }).join("") + "</div>" : "";

    var pickerNow = scope
      ? '<p class="picker-now">You are looking at <b>' + esc(scope.name) + "</b>. It runs on " +
        esc(providerOf(scope).name) + ".</p>"
      : "";

    var needMachine = scope ? "" :
      '<section class="block"><h2 class="block-title">Start with a machine</h2>' +
      "<p>You cannot put an app on anything until there is a machine to put it on.</p>" +
      '<button type="button" class="btn primary" data-go="machine">Add a machine</button></section>';

    var installedNote;
    if (!scope) {
      installedNote = "";
    } else if (!installedAll.length) {
      installedNote = "Nothing is on " + scope.name + " yet. Add one from Discover.";
    } else if (installed.length) {
      installedNote = installedAll.length + (installedAll.length === 1 ? " app is" : " apps are") +
        " on this machine.";
    } else {
      installedNote = installedAll.length + (installedAll.length === 1 ? " app is" : " apps are") +
        " on this machine. None of them match your search.";
    }

    var installedBlock = scope ?
      '<section class="block"><h2 class="block-title">Installed on ' + esc(scope.name) + "</h2>" +
      '<p class="block-note">' + esc(installedNote) + "</p>" +
      '<div class="cards">' + (installed.length
        ? installed.map(function (a) { return appCard(a); }).join("")
        : "") + "</div></section>" : "";

    var discoverNote = scope
      ? discover.length + (discover.length === 1 ? " app you can add to " : " apps you can add to ") +
        esc(scope.name) + "."
      : discover.length + (discover.length === 1 ? " app you can put on a machine." : " apps you can put on a machine.");

    return '<div class="page">' +
      '<header class="page-head"><div><h1 class="headline">Apps</h1>' +
      '<p class="lede">An app goes onto a machine. Pick the machine you are looking at, ' +
      "then see what is on it and what you can add.</p>" +
      "</div></header>" +
      picker +
      pickerNow +
      needMachine +
      '<div class="toolbar">' +
      '<input class="search" id="q" type="search" placeholder="Search apps" value="' + esc(S.term) + '" aria-label="Search apps">' +
      '<div class="filters">' + filterHtml + "</div></div>" +
      installedBlock +
      '<section class="block"><h2 class="block-title">Discover</h2>' +
      '<p class="block-note">' + esc(discoverNote) + "</p>" +
      '<div class="cards">' + (discover.length ? discover.map(function (a) { return appCard(a); }).join("")
        : '<div class="empty">Nothing matches that.</div>') + "</div></section>" +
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
      '<ul class="mlist">' + machineRows(ms, { terminal: true }) + "</ul></section>" +
      '<section class="block"><h2 class="block-title">Hosting providers</h2>' +
      '<ul class="plist">' + providerHtml + "</ul></section>" +
      "</div>";
  }

  function sessionsHtml() {
    var list = sessions();
    var rows = list.length ? list.map(function (s) {
      var alive = s.state === "running";
      var kindWord = { terminal: "terminal", browser: "browser", device: "device", agent: "coding agent" }[s.kind] || s.kind;
      var meta = "On " + s.machine + ".";
      if (typeof s.frames === "number" && s.frames > 0) meta += " " + s.frames + " frames.";
      if (s.kind === "terminal") meta += " It goes away when the session ends.";

      var lines = liveView(s).screen || [];
      var mark = lines.length ? liveMark(s, lines) : -1;
      var screen = lines.length
        ? '<div class="live-screen' + (alive ? "" : " dim") + '">' + lines.map(function (l, i) {
            return '<p class="live-line' + (i === mark ? " on" : "") + '">' + esc(l) + "</p>";
          }).join("") + "</div>"
        : "";

      return '<li class="scard">' +
        '<div class="scard-top"><span class="kind">' + esc(kindWord) + "</span>" +
        '<h3><button type="button" class="sname" data-watch="' + esc(s.id) + '" title="Watch ' +
        esc(s.title) + " on " + esc(s.machine) + '">' + esc(s.title) + "</button></h3>" +
        '<span class="side-note' + (alive ? " live" : "") + '">' +
        (alive ? "running" : "stopped") + "</span>" +
        '<button type="button" class="btn small" data-watch="' + esc(s.id) + '">Watch it</button></div>' +
        '<p class="scard-meta">' + esc(meta) + "</p>" +
        (s.hero ? '<p class="scard-hero">' + esc(s.hero) + "</p>" : "") +
        '<div class="live"><p class="live-cap"><span class="live-tag">' + (alive ? "Now" : "Last") + "</span> " +
        esc(cap(sessionNow(s))) + "</p>" + screen + "</div>" +
        "</li>";
    }).join("") : '<div class="empty">No sessions yet.</div>';

    return '<div class="page">' +
      '<header class="page-head"><div><h1 class="headline">Sessions</h1>' +
      '<p class="lede">What you have open on a machine: a terminal, a browser, a device or a coding agent. ' +
      "Each one shows what it is doing right now.</p>" +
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
    var a = appByName(name);
    if (!a) return "";
    var scope = scopeMachine();
    var already = onMachine(scope, a.name);
    var f = FACTS[a.name] || {};
    var need = [];
    if (f.secret) need.push("a key for " + a.name);
    if (f.after) need.push(f.after + " to be installed first");
    var lines = [];
    if (already) {
      lines.push("It is already on " + scope.name + ".");
      lines.push("Nothing to do.");
    } else {
      lines.push("It installs " + a.name + " on " + (scope ? scope.name : "the machine") + ".");
    }
    if (need.length) lines.push("It needs " + need.join(" and ") + ".");
    if (!already) {
      lines.push(f.agent && f.daemon === false
        ? "Afterwards you start it yourself, in a terminal."
        : "Afterwards it runs in the background.");
    }

    var action = already
      ? '<button type="button" class="btn" data-close="1">Close</button>'
      : '<button type="button" class="btn primary" data-confirm-app="' + esc(a.name) + '">Add it</button>';

    var heading = already
      ? esc(a.name) + " is on " + esc(scope.name)
      : "Add " + esc(a.name) + " to " + esc(scope ? scope.name : "a machine");

    return '<div class="sheet-back" data-close="1"><div class="sheet" role="dialog" aria-modal="true" aria-label="' + esc(a.name) + '">' +
      "<h2>" + heading + "</h2>" +
      "<ul>" + lines.map(function (l) { return "<li>" + esc(l) + "</li>"; }).join("") + "</ul>" +
      '<p class="hint" style="margin-top:12px">This is the flow we intend. The backend cannot add apps yet ' +
      "(issue #124), so this only changes the mock in this page.</p>" +
      '<div class="sheet-actions"><button type="button" class="btn" data-close="1">Close</button>' +
      action + "</div>" +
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

  /* ------------------------------------------------------------ terminal
   * A terminal on a machine. Stratum has no web backend yet, so this shell
   * is simulated: the answers come from the mock, nothing is sent anywhere
   * and nothing is saved. What it shows is the shape of the real thing: a
   * command runs on the machine with `exec <machine> -- <command>`, and the
   * provider hands out the ssh entry that reaches the same machine over
   * ssh. */

  /* Never put anything that looks like a secret back on the page. */
  function redact(cmd) {
    return String(cmd)
      .replace(/([A-Za-z0-9_.-]*(?:api[_-]?key|token|secret|password|passwd|authorization))([= :]+)([^\s'"`]+)/gi,
        "$1$2[hidden]")
      .replace(/\b(Bearer\s+)([^\s'"`]+)/gi, "$1[hidden]");
  }

  function termReply(m, cmd) {
    var c = cmd.trim();
    var low = c.toLowerCase();
    if (!c) return "";
    if (low === "hostname") return m.name;
    if (low === "whoami") return "stratum";
    if (low === "uname" || low === "uname -a") {
      return "Linux " + m.name + " 6.1.0 x86_64 GNU/Linux";
    }
    if (low === "ls" || low === "ls /") {
      return m.components.length
        ? m.components.join("  ")
        : "(nothing is installed on it yet)";
    }
    if (low === "stratum status") {
      return m.name + ": " + m.components.length + " apps, power " + m.power;
    }
    return "The prototype does not run commands. In the real tool this command runs on " +
      m.name + ".";
  }

  function sshHtml() {
    var m = machineByName(S.ssh);
    if (!m) return "";
    var p = providerOf(m);
    var lines = S.sshLines.map(function (l) {
      return '<p class="term-line' + (l.k === "cmd" ? " cmd" : "") + '">' + esc(l.t) + "</p>";
    }).join("");

    return '<div class="sheet-back full" data-close="1">' +
      '<div class="sheet full term" role="dialog" aria-modal="true" aria-label="Terminal on ' +
      esc(m.name) + '">' +
      '<header class="full-head"><div><h2>Terminal on ' + esc(m.name) + "</h2>" +
      '<p class="full-sub">' + esc(m.name) + " runs on " + esc(p.name) + ". Stratum asks the hosting " +
      "provider for this machine's ssh entry, so the same machine is reachable over ssh.</p></div>" +
      '<button type="button" class="btn" data-close="1">Close</button></header>' +
      '<p class="full-note">Prototype. Nothing you type is sent anywhere and nothing is saved. ' +
      "The answers below come from the mock.</p>" +
      '<div class="term-screen">' + lines + "</div>" +
      '<div class="term-row"><span class="term-prompt">' + esc(m.name) + " ~ $</span>" +
      '<input class="term-input" id="cmd" type="text" autocomplete="off" spellcheck="false" ' +
      'placeholder="ls" aria-label="Command to run on ' + esc(m.name) + '"></div>' +
      "</div></div>";
  }

  function runCommand(raw) {
    var m = machineByName(S.ssh);
    if (!m) return;
    var cmd = String(raw || "").trim();
    if (!cmd) return;
    S.sshLines.push({ t: m.name + " ~ $ " + redact(cmd), k: "cmd" });
    var out = termReply(m, cmd);
    if (out) {
      out.split("\n").forEach(function (l) {
        S.sshLines.push({ t: redact(l), k: "out" });
      });
    }
    render();
    var inp = document.getElementById("cmd");
    if (inp) inp.focus();
  }

  /* ---------------------------------------------------------- live replay
   * The session screen shows what each session is doing now. This is the
   * same session opened up: the frames the mock recorded, played back one
   * step at a time. It is a recording, not a live feed, and it says so. */

  function watchFrames(s) {
    var v = s.view || {};
    var seq = s.seq || [];
    if (!seq.length) return [{ act: sessionNow(s), view: v }];
    return seq.map(function (st) {
      var f = {};
      for (var k in v) if (Object.prototype.hasOwnProperty.call(v, k)) f[k] = v[k];
      if (st.screen) f.screen = st.screen;
      if (typeof st.mark === "number") f.mark = st.mark;
      return { act: st.act, view: f };
    });
  }

  function watchSession() {
    var hit = null;
    sessions().forEach(function (s) { if (s.id === S.watch) hit = s; });
    return hit;
  }

  function watchHtml() {
    var s = watchSession();
    if (!s) return "";
    var frames = watchFrames(s);
    var i = S.step;
    if (i < 0) i = 0;
    if (i > frames.length - 1) i = frames.length - 1;
    var f = frames[i];
    var lines = f.view.screen || [];
    var mark = lines.length ? markIn(s.kind, f.view, lines) : -1;
    var alive = s.state === "running";
    var kindWord = { terminal: "terminal", browser: "browser", device: "device", agent: "coding agent" }[s.kind] || s.kind;

    var screen = '<div class="live-screen big">' + lines.map(function (l, j) {
      return '<p class="live-line' + (j === mark ? " on" : "") + '">' + esc(l) + "</p>";
    }).join("") + "</div>";

    var where = f.view.device
      ? "On " + f.view.device + " (" + f.view.size + "), attached to " + s.machine + "."
      : "On " + s.machine + ".";

    var events = (s.events || []).map(function (e) {
      return "<li><span class=\"ev-t\">" + esc(e[0]) + "</span><span>" + esc(e[2]) + "</span></li>";
    }).join("");

    var ctl = frames.length > 1
      ? '<button type="button" class="btn" data-step="-1"' + (i === 0 ? " disabled" : "") +
        ">Previous step</button>" +
        '<button type="button" class="btn primary" data-play="1">' +
        (S.playing ? "Pause" : "Play") + "</button>" +
        '<button type="button" class="btn" data-step="1"' +
        (i === frames.length - 1 ? " disabled" : "") + ">Next step</button>" +
        '<span class="watch-count">Step ' + (i + 1) + " of " + frames.length + "</span>"
      : '<span class="watch-count">One recorded frame.</span>';

    return '<div class="sheet-back full" data-close="1">' +
      '<div class="sheet full" role="dialog" aria-modal="true" aria-label="' + esc(s.title) + '">' +
      '<header class="full-head"><div><h2>' + esc(s.title) + "</h2>" +
      '<p class="full-sub">' + esc(cap(kindWord)) + " session. " + esc(where) + " " +
      (alive ? "Running." : "Stopped.") + "</p></div>" +
      '<button type="button" class="btn" data-close="1">Close</button></header>' +
      '<p class="full-note">Recorded from the mock and played back here, one step at a time.</p>' +
      '<div class="watch-stage"><p class="watch-act">' + esc(cap(f.act)) + "</p>" + screen + "</div>" +
      '<div class="watch-ctl">' + ctl + "</div>" +
      (events
        ? '<details class="watch-events"><summary>What happened</summary><ul>' + events + "</ul></details>"
        : "") +
      "</div></div>";
  }

  var playTimer = null;

  function stopPlay() {
    if (playTimer) { clearInterval(playTimer); playTimer = null; }
    S.playing = false;
  }

  function startPlay() {
    stopPlay();
    var s = watchSession();
    if (!s) return;
    var frames = watchFrames(s);
    if (frames.length < 2) return;
    S.playing = true;
    if (S.step > frames.length - 2) S.step = 0;
    playTimer = setInterval(function () {
      var fr = watchFrames(watchSession());
      if (S.step >= fr.length - 1) {
        stopPlay();
        render();
        return;
      }
      S.step += 1;
      render();
    }, 1600);
  }

  /* --------------------------------------------------------------- draw */

  function render() {
    /* Remember where the cursor was: the page is rebuilt from scratch below. */
    var active = document.activeElement;
    var key = focusKey(active);
    var caret = active && typeof active.selectionStart === "number" ? active.selectionStart : -1;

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
    var overlay = "";
    if (S.ssh) overlay = sshHtml();
    else if (S.watch) overlay = watchHtml();
    else if (S.sheet === "machine") overlay = sheetMachine();
    else if (S.sheet === "session") overlay = sheetSession();
    else if (S.sheet) overlay = sheetApp(S.sheet);
    if (!overlay) { host.innerHTML = ""; host.hidden = true; }
    else { host.hidden = false; host.innerHTML = overlay; }

    var link = document.getElementById("newlink");
    if (link) {
      link.href = S.fresh ? "v2.html" : "v2.html?new=1";
      link.textContent = S.fresh ? "See the set-up fleet" : "See the first-run view";
    }

    Array.prototype.forEach.call(document.querySelectorAll("[data-dir]"), function (b) {
      b.setAttribute("aria-pressed", b.getAttribute("data-dir") === S.dir ? "true" : "false");
    });

    /* Put the cursor back, then hand it to the overlay if one just opened. */
    if (key) {
      var back = document.querySelector(key);
      if (back && back !== document.activeElement) {
        back.focus();
        if (caret >= 0 && typeof back.setSelectionRange === "function") {
          try { back.setSelectionRange(caret, caret); } catch (e) { /* not a text field */ }
        }
      }
    }
    if (pendingFocus) {
      var want = pendingFocus;
      pendingFocus = "";
      if (want === "cmd") takeFocus(document.getElementById("cmd"));
      else if (want === "close") takeFocus(host.querySelector(".full-head .btn"));
      else if (want === "name") takeFocus(document.getElementById("mn"));
      else takeFocus(host.querySelector("button, input, select"));
    }
  }

  /* The whole view is in the address bar, so a scoped Apps view can be
   * shared as a link. */
  function writeUrl() {
    var p = new URLSearchParams();
    p.set("screen", S.screen);
    p.set("dir", S.dir);
    if (S.fresh) p.set("new", "1");
    if (S.scope) p.set("scope", S.scope);
    if (S.ssh) p.set("ssh", S.ssh);
    if (S.watch) p.set("watch", S.watch);
    history.replaceState(null, "", "v2.html?" + p.toString());
  }

  function go(screen, extra) {
    S.screen = screen;
    /* Leaving a screen closes whatever was open on it and stops the replay. */
    S.sheet = null;
    S.ssh = "";
    S.watch = "";
    S.opener = "";
    stopPlay();
    if (extra) Object.keys(extra).forEach(function (k) { S[k] = extra[k]; });
    writeUrl();
    render();
  }

  /* Close whatever is on top: a sheet, a terminal or a session replay. */
  function closeOverlay() {
    var back = S.opener;
    S.sheet = null;
    S.ssh = "";
    S.watch = "";
    S.opener = "";
    stopPlay();
    writeUrl();
    render();
    /* Put the cursor back where the user left it. */
    if (back) {
      var el = document.querySelector(back);
      if (el) el.focus();
    }
  }

  /* -------------------------------------------------------------- focus
   * The page is rebuilt on every change, so the cursor has to be put back by
   * hand. Two things need it: the control the user was on, and the control
   * that should take it when an overlay opens. */

  var FOCUS_ATTRS = ["data-nav", "data-go", "data-cat", "data-app", "data-provider",
    "data-kind", "data-machine", "data-scope", "data-scope-jump", "data-confirm-app",
    "data-add-machine", "data-start-session", "data-dir", "data-ssh", "data-watch",
    "data-step", "data-play"];

  function focusKey(el) {
    if (!el || el === document.body) return "";
    var tag = el.tagName;
    if (tag !== "BUTTON" && tag !== "INPUT" && tag !== "SELECT" &&
        tag !== "TEXTAREA" && tag !== "A" && !el.hasAttribute("tabindex")) return "";
    if (el.id) return "#" + el.id;
    for (var i = 0; i < FOCUS_ATTRS.length; i++) {
      var a = FOCUS_ATTRS[i];
      if (el.hasAttribute(a)) {
        var v = el.getAttribute(a);
        return "[" + a + (v === null || v === "" ? "" : '="' + v + '"') + "]";
      }
    }
    return "";
  }

  /* The control that should get the cursor once the next render is done. */
  var pendingFocus = "";

  function takeFocus(el) {
    if (!el) return;
    el.focus();
    if (el.setSelectionRange && typeof el.selectionStart === "number") {
      var n = el.value.length;
      try { el.setSelectionRange(n, n); } catch (e) { /* not a text field */ }
    }
  }

  /* -------------------------------------------------------------- events */

  document.addEventListener("click", function (ev) {
    var t = ev.target.closest("[data-nav],[data-go],[data-close],[data-cat],[data-app],[data-provider],[data-kind],[data-machine],[data-scope],[data-scope-jump],[data-confirm-app],[data-add-machine],[data-start-session],[data-dir],[data-ssh],[data-watch],[data-step],[data-play]");
    if (!t) {
      if (ev.target.classList.contains("sheet-back")) {
        closeOverlay();
      }
      return;
    }

    if (t.hasAttribute("data-dir")) {
      S.dir = t.getAttribute("data-dir");
      writeUrl();
      render();
      return;
    }

    if (t.hasAttribute("data-nav")) return go(t.getAttribute("data-nav"));
    if (t.hasAttribute("data-close")) { closeOverlay(); return; }

    /* A terminal on a machine. */
    if (t.hasAttribute("data-ssh")) {
      var mn = t.getAttribute("data-ssh");
      var mm = machineByName(mn);
      if (!mm) return;
      S.sheet = null;
      S.watch = "";
      S.ssh = mn;
      S.sshLines = [{ t: mm.name + " is on " + providerOf(mm).name + ".", k: "out" }];
      S.opener = '[data-ssh="' + mn + '"]';
      pendingFocus = "cmd";
      writeUrl();
      render();
      return;
    }

    /* A session opened up, one recorded step at a time. */
    if (t.hasAttribute("data-watch")) {
      stopPlay();
      S.sheet = null;
      S.ssh = "";
      S.watch = t.getAttribute("data-watch");
      var wf = watchFrames(watchSession());
      S.step = Math.max(0, wf.length - 1);
      S.opener = '[data-watch="' + S.watch + '"]';
      pendingFocus = "close";
      writeUrl();
      render();
      return;
    }

    if (t.hasAttribute("data-step")) {
      var fr = watchFrames(watchSession());
      S.step += parseInt(t.getAttribute("data-step"), 10) || 0;
      if (S.step < 0) S.step = 0;
      if (S.step > fr.length - 1) S.step = fr.length - 1;
      render();
      return;
    }

    if (t.hasAttribute("data-play")) {
      if (S.playing) stopPlay(); else startPlay();
      render();
      return;
    }

    if (t.hasAttribute("data-go")) {
      var g = t.getAttribute("data-go");
      if (g === "machine") { S.sheet = "machine"; S.provider = null; S.opener = '[data-go="machine"]'; pendingFocus = "name"; render(); }
      else if (g === "session") { S.sheet = "session"; S.opener = '[data-go="session"]'; pendingFocus = "first"; render(); }
      else if (g === "apps") {
        S.cat = "Coding agent";
        var m = scopeMachine();
        S.scope = m ? m.name : "";
        go("apps");
      }
      return;
    }

    if (t.hasAttribute("data-cat")) { S.cat = t.getAttribute("data-cat"); render(); return; }

    /* The machine the Apps screen is looking at. */
    if (t.hasAttribute("data-scope")) {
      S.scope = t.getAttribute("data-scope");
      writeUrl();
      render();
      return;
    }

    /* A machine row on the Machines screen: go to the Apps of that machine. */
    if (t.hasAttribute("data-scope-jump")) {
      S.scope = t.getAttribute("data-scope-jump");
      S.cat = "all";
      go("apps");
      return;
    }

    if (t.hasAttribute("data-provider")) {
      S.provider = t.getAttribute("data-provider");
      S.newMachineName = "";
      render();
      return;
    }

    if (t.hasAttribute("data-app")) {
      S.sheet = t.getAttribute("data-app");
      S.opener = '[data-app="' + S.sheet + '"]';
      pendingFocus = "first";
      render();
      return;
    }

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
      var target = scopeMachine();
      if (target && target.components.indexOf(app) < 0) {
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
    if (ev.key === "Escape" && (S.sheet || S.ssh || S.watch)) {
      closeOverlay();
      return;
    }
    if (ev.key === "Enter" && ev.target && ev.target.id === "cmd") {
      ev.preventDefault();
      runCommand(ev.target.value);
    }
  });

  /* A deep link opens an overlay with no click behind it, so the cursor is
   * put inside the overlay right away. */
  if (S.ssh) pendingFocus = "cmd";
  else if (S.watch) pendingFocus = "close";

  render();
})();
