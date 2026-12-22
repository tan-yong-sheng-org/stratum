/* PROTOTYPE - throwaway behaviour for the stratum surface mockup.
 *
 * No framework, no build step, no persistence. State lives in memory only.
 * Three variants of the same route, switched from the floating bar or ?variant=.
 */

var M = MOCK;

/* Severity order, worst first. Used to sort the fleet. */
var SEV = { missing: 1, blocked: 2, fail: 3, unreachable: 4, drift: 5, skipped: 6, ok: 7 };

var SCREENS = [
  { id: "fleet", label: "fleet", verb: "status" },
  { id: "inventory", label: "inventory", verb: "inventory" },
  { id: "doctor", label: "doctor", verb: "doctor" },
  { id: "config", label: "config", verb: "config show" },
  { id: "diff", label: "diff", verb: "diff", soon: true },
  /* the live screen is not a CLI verb. it is fed by the machine-scoped MCP server. */
  { id: "live", label: "live", verb: "sessions", group: "streams" }
];

var VARIANTS = [
  { id: "board", label: "board", blurb: "machine first" },
  { id: "console", label: "console", blurb: "verb first" },
  { id: "topology", label: "topology", blurb: "relationship first" }
];

var S = { variant: "board", screen: "fleet", sel: null, session: null, live: true, hi: null, log: [] };

/* what you typed in the chat box, per session, so a redraw that swaps the
 * composer back in (opening the event log, switching sessions, changing the
 * source) does not throw the message away. a draft clears when the send
 * goes through, never on a redraw. */
var DRAFTS = {};

/* ---------- helpers ---------- */

function esc(s) {
  return String(s).replace(/[&<>"']/g, function (c) {
    return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
  });
}

function stChip(state) {
  return '<span class="st ' + esc(state) + '">' + esc(state) + "</span>";
}

function chip(text, cls) {
  return '<span class="chip ' + (cls || "") + '">' + esc(text) + "</span>";
}

/* Diff states are not status.State values, so they get their own mapping. */
function diffChip(st) {
  var map = { in_sync: "ok", live_drift: "drift", behind: "blocked", no_baseline: "skipped", not_inspected: "unreachable" };
  return '<span class="st ' + (map[st] || "skipped") + '">' + esc(st) + "</span>";
}

function originOf(name) {
  var found = null;
  M.origins.forEach(function (o) { if (o.name === name) found = o; });
  return found;
}

function originCapabilities(name) {
  var o = originOf(name);
  return o ? o.capabilities : [];
}

/* One machine as the surface sees it, for the current source (live or cached). */
function row(m) {
  var src = S.live ? m.live : m.cached;
  var r = {
    name: m.name,
    short: m.short,
    origin: m.origin,
    runtime: m.runtime,
    components: m.components,
    clients: m.clients,
    client_links: m.client_links,
    default_agent: m.default_agent,
    secret_env: m.secret_env,
    last_seen: m.last_seen,
    drift: m.drift,
    unapplied: m.unapplied,
    missing_secrets: m.missing_secrets,
    component_states: m.component_states,
    state: src.state,
    probes: src.probes,
    notes: src.notes
  };
  if (r.state === "unreachable") {
    /* The machine was not looked at. Nothing about it is known, so nothing may
     * be reported about it: not a component state, not drift, not a missing
     * secret. This is the case issue 130 is about. */
    var cs = {};
    r.components.forEach(function (c) { cs[c] = "unreachable"; });
    r.component_states = cs;
    r.probes = [];
    r.drift = [];
    r.unapplied = [];
    r.missing_secrets = [];
  }
  return r;
}

function rows() {
  var out = M.machines.map(row);
  out.sort(function (a, b) {
    var d = SEV[a.state] - SEV[b.state];
    return d !== 0 ? d : a.name.localeCompare(b.name);
  });
  return out;
}

function rowByName(name) {
  var found = null;
  rows().forEach(function (r) { if (r.name === name) found = r; });
  return found;
}

function why(r) {
  if (!S.live) {
    if (r.state === "ok") return "last known state, the origin was not re-checked";
    return r.notes[0] || "last recorded state";
  }
  switch (r.state) {
    case "unreachable":
      return "the origin did not answer, so nothing is known about this machine";
    case "missing":
      return "the origin reports the remote does not exist";
    case "blocked":
      return r.missing_secrets.length
        ? "missing secret: " + r.missing_secrets.join(", ")
        : "blocked by an unmet condition";
    case "fail":
      return r.probes.length ? r.probes[0].summary : "a probe failed";
    case "drift":
      return r.drift.length ? "drift on " + r.drift.join(", ") : "config changed since the last apply";
    case "skipped":
      return "declared in config, never applied";
    default:
      return "everything matches";
  }
}

/* The MachineRow shape from internal/status/report.go, for the inspector. */
function machineRow(r) {
  return {
    name: r.name,
    origin: r.origin,
    runtime: r.runtime,
    components: r.components.length,
    state: r.state,
    remote: r.origin + "/" + r.name,
    missing_secrets: r.missing_secrets,
    drift: r.drift,
    unapplied: r.unapplied,
    probes: r.probes,
    client_links: r.client_links,
    notes: r.notes,
    clients: r.clients,
    origin_capabilities: originCapabilities(r.origin)
  };
}

function log(action, msg) {
  S.log.push({ t: new Date().toISOString().slice(11, 19), a: action, m: msg || "" });
  while (S.log.length > 40) S.log.shift();
}

/* ---------- variant A: fleet board, machine first ---------- */

function boardCard(r) {
  var h = [];
  h.push('<button type="button" class="card s-' + esc(r.state) + (S.sel === r.name ? " sel" : "") + '" data-act="machine" data-name="' + esc(r.name) + '">');
  h.push('<span class="card-top"><span class="card-name">' + esc(r.name) + "</span>" + stChip(r.state) + "</span>");
  h.push('<span class="card-meta">' + chip(r.origin) + chip(r.runtime) +
    (r.default_agent ? chip("agent " + r.default_agent, "accent") : "") +
    (r.clients.length ? chip(r.clients.length + " client" + (r.clients.length > 1 ? "s" : "")) : "") + "</span>");
  h.push('<span class="strip">');
  r.components.forEach(function (c) {
    h.push('<i class="' + esc(r.component_states[c]) + '" title="' + esc(c) + ": " + esc(r.component_states[c]) + '"></i>');
  });
  h.push("</span>");
  h.push('<span class="card-why">' + esc(why(r)) + "</span>");
  h.push("</button>");
  return h.join("");
}

function attentionList() {
  var attn = rows().filter(function (r) { return r.state !== "ok"; });
  if (!attn.length) return '<div class="note">nothing. every machine matches its lockfile.</div>';
  var h = [];
  attn.forEach(function (r) {
    h.push('<div class="attn-row"><button type="button" class="nm" data-act="machine" data-name="' + esc(r.name) + '">' + esc(r.name) + "</button>" +
      stChip(r.state) + '<span class="why">' + esc(why(r)) + "</span></div>");
  });
  return h.join("");
}

function boardFleet() {
  var h = [];
  h.push('<h1 class="h1">fleet</h1>');
  h.push('<p class="sub">Every machine stratum knows about, worst first. The job of this screen is to answer "what needs me" in one glance, then to let one machine be opened without losing the rest of the fleet.</p>');
  h.push('<div class="attention"><h3>needs attention</h3>' + attentionList() + "</div>");
  h.push('<div class="grid">');
  rows().forEach(function (r) { h.push(boardCard(r)); });
  h.push("</div>");
  return h.join("");
}

/* ---------- variant B: operator console, verb first ---------- */

function consoleRail() {
  var h = [];
  h.push('<nav class="cnav">');
  h.push('<div class="grp">verbs</div>');
  SCREENS.filter(function (s) { return s.group !== "streams"; }).forEach(function (s) {
    var cur = S.screen === s.id ? ' aria-current="true"' : "";
    h.push('<button type="button" class="' + (s.soon ? "off" : "") + '" data-act="screen" data-id="' + s.id + '"' + cur + ">" + esc(s.verb) + "</button>");
  });
  h.push('<div class="grp">streams</div>');
  SCREENS.filter(function (s) { return s.group === "streams"; }).forEach(function (s) {
    var cur = S.screen === s.id ? ' aria-current="true"' : "";
    h.push('<button type="button" data-act="screen" data-id="' + s.id + '"' + cur + ">" + esc(s.verb) + "</button>");
  });
  h.push('<div class="cnav-note">the streams group is not a CLI verb. it is fed by the machine-scoped MCP server.</div>');
  h.push('<div class="grp">source</div>');
  h.push('<button type="button" class="verb" data-act="live">source: ' + (S.live ? "live" : "cached") + "</button>");
  h.push("</nav>");
  return h.join("");
}

/* the rail is the whole control surface of this variant, on every screen */
function consoleShell(inner) {
  return '<div class="console">' + consoleRail() + "<div>" + inner + "</div></div>";
}

function consoleFleet() {
  var h = [];
  h.push('<h1 class="h1">status</h1>');
  h.push('<p class="sub">The CLI columns, one row per machine. A row expands in place the way a CLI detail block does, so nothing is ever hidden behind a pane.</p>');
  h.push('<table class="ctable"><thead><tr><th>machine</th><th>origin</th><th>runtime</th><th>comp</th><th>state</th></tr></thead><tbody>');
  rows().forEach(function (r) {
    h.push('<tr class="mrow' + (S.sel === r.name ? " sel" : "") + '">');
    h.push('<td class="nm"><button type="button" data-act="machine" data-name="' + esc(r.name) + '">' + esc(r.name) + "</button></td>");
    h.push('<td class="dim">' + esc(r.origin) + "</td>");
    h.push('<td class="dim">' + esc(r.runtime) + "</td>");
    h.push('<td class="dim">' + r.components.length + "</td>");
    h.push("<td>" + stChip(r.state) + "</td>");
    h.push("</tr>");
    if (S.sel === r.name) h.push('<tr><td colspan="5">' + detailBlock(r) + "</td></tr>");
  });
  h.push("</tbody></table>");
  return consoleShell(h.join(""));
}

/* ---------- variant C: topology, relationship first ---------- */

function matrixHtml() {
  var rs = rows();
  var comps = {};
  rs.forEach(function (r) { r.components.forEach(function (c) { comps[c] = 1; }); });
  var names = Object.keys(comps).sort();
  var h = ['<table class="matrix"><thead><tr><th class="rowh"></th>'];
  rs.forEach(function (r) { h.push("<th>" + esc(r.short) + "</th>"); });
  h.push("</tr></thead><tbody>");
  names.forEach(function (c) {
    h.push('<tr><td class="rowh">' + esc(c) + "</td>");
    rs.forEach(function (r) {
      var st = r.component_states[c] || "absent";
      h.push('<td><span class="cell ' + esc(st) + '" title="' + esc(r.short) + " / " + esc(c) + ": " + esc(st) + '"></span></td>');
    });
    h.push("</tr>");
  });
  h.push("</tbody></table>");
  return h.join("");
}

function topologyFleet() {
  var rs = rows();
  var h = [];
  h.push('<h1 class="h1">fleet</h1>');
  h.push('<p class="sub">Origins own machines. A machine owns components. Read the shape first, then the state. An origin that did not answer is drawn as a box that says so, not as an empty box.</p>');
  h.push('<div class="topo"><div>');
  h.push('<div class="origins">');
  M.origins.forEach(function (o) {
    var mine = rs.filter(function (r) { return r.origin === o.name; });
    h.push('<div class="origin' + (o.reachable ? "" : " down") + '">');
    h.push('<header><span class="on">' + esc(o.name) + "</span>" + chip(o.type) +
      chip(o.lifecycle, o.lifecycle === "owned" ? "owned" : "adopted") +
      (o.reachable ? chip("reachable", "owned") : stChip("unreachable")) + "</header>");
    if (!o.reachable) {
      h.push('<div class="note">The origin did not answer. What it reports is unknown, not empty.</div>');
    }
    mine.forEach(function (r) {
      h.push('<div class="mnode' + (S.sel === r.name ? " sel" : "") + '">');
      h.push('<div class="top"><button type="button" class="mn" data-act="machine" data-name="' + esc(r.name) + '">' + esc(r.name) + "</button>" + stChip(r.state) + "</div>");
      h.push('<div class="comps">');
      r.components.forEach(function (c) {
        var hl = S.hi && S.hi.machine === r.name && S.hi.component === c;
        h.push('<button type="button" class="cchip ' + esc(r.component_states[c]) + (hl ? " hi" : "") + '" data-act="component" data-machine="' +
          esc(r.name) + '" data-component="' + esc(c) + '">' + esc(c) + "</button>");
      });
      h.push("</div></div>");
    });
    h.push("</div>");
  });
  h.push("</div></div>");
  h.push("<div>");
  h.push("<h2 class='h2'>component by machine</h2>");
  h.push(matrixHtml());
  h.push("<h2 class='h2'>needs attention</h2>");
  h.push(attentionList());
  h.push("</div></div>");
  return h.join("");
}

/* ---------- machine detail, shared by the console block and the drawer ---------- */

function detailInner(r) {
  var h = [];
  h.push('<dl class="kv">');
  h.push("<dt>origin</dt><dd>" + esc(r.origin) + "</dd>");
  h.push("<dt>runtime</dt><dd>" + esc(r.runtime) + "</dd>");
  h.push("<dt>components</dt><dd>" + r.components.length + "</dd>");
  h.push("<dt>clients</dt><dd>" + (r.clients.length ? r.clients.join(", ") : "none") + "</dd>");
  h.push("<dt>default agent</dt><dd>" + (r.default_agent || "none") + "</dd>");
  h.push("<dt>secrets</dt><dd>" + (r.secret_env.length ? r.secret_env.join(", ") : "none") + "</dd>");
  h.push("<dt>last seen</dt><dd>" + esc(r.last_seen || "never") + "</dd>");
  h.push("<dt>source</dt><dd>" + (S.live ? "live probe" : "cached snapshot") + "</dd>");
  h.push("</dl>");
  if (r.secret_env.length) {
    h.push('<div class="note">Secret names only. The surface never shows a secret value.</div>');
  }

  h.push('<h4 class="sec">components</h4><ul class="dlist">');
  r.components.forEach(function (c) {
    var hl = S.hi && S.hi.machine === r.name && S.hi.component === c;
    h.push('<li class="' + (hl ? "hi" : "") + '">');
    h.push('<button type="button" class="clink" data-act="component" data-machine="' + esc(r.name) + '" data-component="' + esc(c) + '">');
    h.push('<span class="cn">' + esc(c) + "</span>" + stChip(r.component_states[c]));
    h.push("</button></li>");
  });
  h.push("</ul>");

  h.push('<h4 class="sec">clients</h4>');
  if (!r.clients.length) {
    h.push('<div class="note">no client declared for this machine.</div>');
  } else {
    h.push('<ul class="dlist">');
    r.clients.forEach(function (c) {
      h.push("<li><span class='cn'>" + esc(c) + "</span>" + chip(r.client_links[c] || "unknown") + "</li>");
    });
    h.push("</ul>");
  }

  if (r.probes.length) {
    h.push('<h4 class="sec">probes</h4><ul class="dlist">');
    r.probes.forEach(function (p) {
      h.push("<li><span class='cn'>" + esc(p.subject) + "</span>" + stChip(p.state) + "<span class='ck'>" + esc(p.summary) + "</span></li>");
    });
    h.push("</ul>");
  }

  h.push('<h4 class="sec">drift</h4><div class="note">' + (r.drift.length ? r.drift.join(", ") : "none") + "</div>");
  h.push('<h4 class="sec">unapplied</h4><div class="note">' + (r.unapplied.length ? r.unapplied.join(", ") : "none") + "</div>");

  if (r.notes.length) {
    h.push('<h4 class="sec">notes</h4><ul class="dlist">');
    r.notes.forEach(function (n) { h.push("<li><span class='cn'>" + esc(n) + "</span></li>"); });
    h.push("</ul>");
  }
  return h.join("");
}

function detailBlock(r) {
  return '<div class="detail-block">' + detailInner(r) + "</div>";
}

/* ---------- the other screens, the same in every variant ---------- */

function inventoryBody() {
  var rs = rows();
  var h = [];
  h.push('<h1 class="h1">inventory</h1>');
  h.push('<p class="sub">What stratum declares against what the origins report. The gap between the two is the whole job of this screen.</p>');
  h.push("<h2 class='h2'>declared (" + rs.length + ")</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">origin</th><th class="mono">state</th><th>where it comes from</th></tr></thead><tbody>');
  rs.forEach(function (r) {
    h.push('<tr><td class="mono">' + esc(r.name) + "</td><td class='mono'>" + esc(r.origin) + "</td><td>" + stChip(r.state) + "</td><td class='note'>config/config.toml</td></tr>");
  });
  h.push("</tbody></table>");
  h.push("<h2 class='h2'>orphans (" + M.orphans.length + ")</h2>");
  h.push('<div class="warnbox">An orphan is a machine an origin reports that stratum does not declare. stratum will not touch it. It shows up here so it is not a surprise later.</div>');
  h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">origin</th><th class="mono">state</th><th>what the origin says</th></tr></thead><tbody>');
  M.orphans.forEach(function (o) {
    h.push('<tr><td class="mono">' + esc(o.name) + "</td><td class='mono'>" + esc(o.origin) + "</td><td>" + stChip(o.state) + "</td><td class='note'>" + esc(o.note) + "</td></tr>");
  });
  h.push("</tbody></table>");
  h.push("<h2 class='h2'>unknown</h2>");
  h.push('<div class="infobox">The personal origin did not answer, so its inventory is unknown. That is not the same as empty: an empty list would say "the origin has nothing", an unknown list says "stratum could not look". status.State has no value for this today, so the surface would have to render a machine on an unreachable origin as "missing", which is the wrong answer. See the contract panel.</div>');
  return h.join("");
}

function doctorBody() {
  var h = [];
  h.push('<h1 class="h1">doctor</h1>');
  h.push('<p class="sub">The checks stratum runs about itself. A check is about the config, not about a machine.</p>');
  h.push('<table class="ptable"><thead><tr><th class="mono">check</th><th class="mono">state</th><th>summary</th><th>details</th></tr></thead><tbody>');
  M.checks.forEach(function (c) {
    h.push('<tr><td class="mono">' + esc(c.subject) + "</td><td>" + stChip(c.state) + "</td><td>" + esc(c.summary) + "</td><td class='note'>");
    c.details.forEach(function (d) { h.push(esc(d) + "<br>"); });
    h.push("</td></tr>");
  });
  h.push("</tbody></table>");
  return h.join("");
}

function configBody() {
  var rs = rows();
  var h = [];
  h.push('<h1 class="h1">config</h1>');
  h.push('<p class="sub">The three plugin axes and the data-only stack axis. ADR-005 says a UI navigation should mirror the config nouns, so they are worth seeing side by side.</p>');
  h.push('<div class="gapbox">stratum config show is a text dump today. A surface cannot render a text dump, so this screen needs the config as data. That gap is in the contract panel on the right.</div>');

  h.push("<h2 class='h2'>origins</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">origin</th><th class="mono">type</th><th class="mono">lifecycle</th><th>capabilities</th><th>reachable</th></tr></thead><tbody>');
  M.origins.forEach(function (o) {
    h.push('<tr><td class="mono">' + esc(o.name) + "</td><td class='mono'>" + esc(o.type) + "</td><td>" +
      chip(o.lifecycle, o.lifecycle === "owned" ? "owned" : "adopted") + "</td><td class='note'>" +
      o.capabilities.map(function (c) { return esc(c); }).join(", ") + "</td><td>" +
      (o.reachable ? chip("yes", "owned") : stChip("unreachable")) + "</td></tr>");
  });
  h.push("</tbody></table>");

  h.push("<h2 class='h2'>components</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">component</th><th class="mono">kind</th><th>machines</th></tr></thead><tbody>');
  M.componentAxis.forEach(function (c) {
    var users = rs.filter(function (r) { return r.components.indexOf(c.name) >= 0; });
    h.push('<tr><td class="mono">' + esc(c.name) + "</td><td class='mono'>" + esc(c.kind) + "</td><td class='note'>" +
      (users.length ? users.map(function (r) { return esc(r.short); }).join(", ") : "unused") + "</td></tr>");
  });
  h.push("</tbody></table>");

  h.push("<h2 class='h2'>clients</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">client</th><th>declared by</th><th>link state</th></tr></thead><tbody>');
  M.clientAxis.forEach(function (c) {
    var decl = rs.filter(function (r) { return r.clients.indexOf(c) >= 0; });
    var links = decl.map(function (r) { return esc(r.short) + ": " + esc(r.client_links[c] || "unknown"); }).join(", ");
    h.push('<tr><td class="mono">' + esc(c) + "</td><td class='note'>" +
      (decl.length ? decl.map(function (r) { return esc(r.short); }).join(", ") : "unused") + "</td><td class='note'>" +
      (links || "-") + "</td></tr>");
  });
  h.push("</tbody></table>");

  h.push("<h2 class='h2'>stacks</h2>");
  h.push('<div class="note">The fourth axis is data only. A stack names its members explicitly, so deleting a machine does not silently renumber the fleet.</div>');
  h.push('<table class="ptable"><thead><tr><th class="mono">stack</th><th class="mono">version</th><th class="mono">enabled</th><th>members</th></tr></thead><tbody>');
  M.stacks.forEach(function (s) {
    h.push('<tr><td class="mono">' + esc(s.name) + "</td><td class='mono'>" + esc(s.version) + "</td><td>" +
      (s.enabled ? chip("yes", "owned") : chip("no")) + "</td><td class='note'>" +
      s.members.map(function (m) { return esc(m); }).join(", ") + "</td></tr>");
  });
  h.push("</tbody></table>");
  return h.join("");
}

function diffBody() {
  var rs = rows();
  var h = [];
  h.push('<h1 class="h1">diff</h1>');
  h.push('<div class="warnbox">diff does not exist yet. This screen is here so the scope boundary is visible: issue 132 settles the states and the records and says the rendering is out of scope for v1. The states below are the ones the issue names.</div>');
  h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">diff state</th><th>what it means</th></tr></thead><tbody>');
  rs.forEach(function (r) {
    var st = M.diffStates[r.name] || "not_inspected";
    var mean = "";
    M.diffStateGlossary.forEach(function (g) { if (g[0] === st) mean = g[1]; });
    h.push('<tr><td class="mono">' + esc(r.name) + "</td><td>" + diffChip(st) + "</td><td class='note'>" + esc(mean) + "</td></tr>");
  });
  h.push("</tbody></table>");
  h.push("<h2 class='h2'>the states, and what decides them</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">state</th><th>meaning</th></tr></thead><tbody>');
  M.diffStateGlossary.forEach(function (g) {
    h.push("<tr><td class='mono'>" + diffChip(g[0]) + "</td><td class='note'>" + esc(g[1]) + "</td></tr>");
  });
  h.push("</tbody></table>");
  h.push('<div class="infobox">work3 is shown as not_inspected, but its remote is gone, which is a different fact from "not inspected". The issue does not settle a state for "the remote is gone and there is nothing to compare against". The screen shows the gap rather than hiding it.</div>');
  return h.join("");
}

/* ---------- chrome ---------- */

function renderScreens() {
  var h = [];
  SCREENS.forEach(function (s) {
    var cur = S.screen === s.id ? ' aria-current="true"' : "";
    h.push('<button type="button" data-act="screen" data-id="' + s.id + '"' + cur + ">" + esc(s.label) +
      (s.soon ? '<span class="soon">soon</span>' : "") + "</button>");
  });
  document.getElementById("screens").innerHTML = h.join("");
}

/* The fleet counters, the probe toggle and the token chip belong to the fleet
 * screens. On the live screen they are cut, not hidden: the page then holds
 * the session and nothing else. */
function renderTopRight() {
  var el = document.getElementById("topRight");
  if (S.screen === "live") { el.innerHTML = ""; return; }
  var rs = rows();
  var c = {};
  rs.forEach(function (r) { c[r.state] = (c[r.state] || 0) + 1; });
  var parts = ["<b>" + rs.length + "</b> machines"];
  Object.keys(SEV).sort(function (a, b) { return SEV[a] - SEV[b]; }).forEach(function (k) {
    if (c[k]) parts.push("<b>" + c[k] + "</b> " + esc(k));
  });
  el.innerHTML =
    '<div class="summary">' + parts.join(" | ") + "</div>" +
    '<button type="button" class="toggle" data-act="live" aria-pressed="' + (S.live ? "true" : "false") + '">' +
      '<span class="dot"></span>' + (S.live ? "live probes" : "cached snapshot") + "</button>" +
    '<div class="token" title="Local token from the 127.0.0.1 listener">127.0.0.1 + local token</div>';
}

function renderMain() {
  var body;
  if (S.screen === "fleet") {
    if (S.variant === "board") body = boardFleet();
    else if (S.variant === "console") body = consoleFleet();
    else body = topologyFleet();
  } else if (S.screen === "inventory") body = inventoryBody();
  else if (S.screen === "doctor") body = doctorBody();
  else if (S.screen === "config") body = configBody();
  else if (S.screen === "live") body = LIVE.body();
  else body = diffBody();
  /* the live screen has one layout. the variant switcher does not apply to it. */
  var variant = S.screen === "live" ? "board" : S.variant;
  if (variant === "console" && S.screen !== "fleet") body = consoleShell(body);
  var main = document.getElementById("main");
  /* The rebuild replaces the slab. The tick itself only repaints the parts
   * that move, so it never steals the focus or a click. */
  main.innerHTML = '<div class="wrap wrap-' + variant + '">' + body + "</div>";
  if (S.screen === "live") LIVE.paint(true);
}

function renderDrawer() {
  var d = document.getElementById("drawer");
  var scrim = document.getElementById("scrim");
  var r = S.sel ? rowByName(S.sel) : null;
  if (S.variant === "console" || !r) {
    d.hidden = true;
    scrim.hidden = true;
    d.innerHTML = "";
    return;
  }
  d.hidden = false;
  scrim.hidden = false;
  d.innerHTML = '<button type="button" class="dclose" data-act="close">close</button>' +
    "<h2>" + esc(r.name) + "</h2>" +
    '<div class="drawer-state">' + stChip(r.state) + "<span>" + esc(why(r)) + "</span></div>" +
    detailInner(r);
}

function focusJson() {
  if (S.screen === "doctor") return { verb: "doctor", checks: M.checks };
  if (S.screen === "live") {
    return {
      verb: "sessions",
      source: "the machine-scoped MCP server, over the local listener and token",
      sessions: (M.sessions || []).map(function (s) {
        return {
          id: s.id, kind: s.kind, machine: s.machine, origin: s.origin,
          started_by: s.started_by, state: s.state, head: s.head
        };
      })
    };
  }
  if (S.screen === "config") {
    return {
      verb: "config show",
      origins: M.origins,
      components: M.componentAxis,
      clients: M.clientAxis,
      stacks: M.stacks,
      machines: M.machines.map(function (m) { return m.name; })
    };
  }
  if (S.screen === "inventory") {
    return {
      verb: "inventory",
      machines: rows().map(machineRow),
      orphans: M.orphans,
      next: "run stratum status for the per-machine state"
    };
  }
  if (S.screen === "diff") {
    return {
      verb: "diff",
      machines: rows().map(function (r) { return { name: r.name, state: M.diffStates[r.name] || "not_inspected" }; })
    };
  }
  if (S.sel) return { verb: "status", machine: machineRow(rowByName(S.sel)) };
  return {
    verb: "status",
    machines: rows().map(machineRow),
    orphans: M.orphans,
    checks: M.checks.map(function (c) { return { subject: c.subject, state: c.state, summary: c.summary }; })
  };
}

function logHtml() {
  if (!S.log.length) return '<div class="logline">no actions yet</div>';
  return S.log.slice(-8).reverse().map(function (l) {
    return '<div class="logline"><time>' + esc(l.t) + "</time> <b>" + esc(l.a) + "</b> " + esc(l.m) + "</div>";
  }).join("");
}

function renderInspector() {
  if (S.screen === "live") { document.getElementById("inspectorPanel").innerHTML = ""; return; }
  var j = focusJson();
  var what = j.verb + (S.screen === "fleet" && S.sel ? " / " + S.sel : "");
  document.getElementById("inspectorPanel").innerHTML =
    "<header>envelope<span class=\"hint\">" + esc(what) + (S.live ? "" : " (cached)") + "</span></header>" +
    '<div class="body"><pre>' + esc(JSON.stringify(j, null, 2)) + "</pre>" +
    '<div class="log">' + logHtml() + "</div></div>";
}

function renderContract() {
  if (S.screen === "live") { document.getElementById("contractPanel").innerHTML = ""; return; }
  var c = M.contract;
  var h = ['<header>backend contract<span class="hint">what the binary must give the surface</span></header><div class="body">'];
  h.push('<table class="ctable-mini"><thead><tr><th>need</th><th>today</th><th>note</th></tr></thead><tbody>');
  function group(label, cls, list) {
    h.push('<tr><td colspan="3" style="color:var(--' + cls + ')">' + label + "</td></tr>");
    list.forEach(function (row) {
      h.push("<tr><td>" + esc(row[0]) + '</td><td class="' + (row[1] === "yes" ? "yes" : "no") + '">' + esc(row[1]) + "</td><td>" + esc(row[2]) + "</td></tr>");
    });
  }
  group("ready", "ok", c.ready);
  group("needed", "drift", c.needed);
  group("later", "faint", c.later);
  h.push("</tbody></table></div>");
  document.getElementById("contractPanel").innerHTML = h.join("");
}

function renderVariantbar() {
  if (S.screen === "live") { document.getElementById("variantbar").innerHTML = ""; return; }
  var h = ['<span class="lbl">variant</span>'];
  VARIANTS.forEach(function (v, i) {
    var cur = S.variant === v.id ? ' aria-current="true"' : "";
    h.push('<button type="button" data-act="variant" data-id="' + v.id + '"' + cur + ' title="' + esc(v.blurb) + ' (key ' + (i + 1) + ')">' + esc(v.label) + "</button>");
  });
  h.push('<span class="lbl">keys 1 2 3</span>');
  document.getElementById("variantbar").innerHTML = h.join("");
}

function updateUrl() {
  var q = new URLSearchParams(location.search);
  q.set("variant", S.variant);
  if (S.screen === "fleet") q.delete("screen");
  else q.set("screen", S.screen);
  if (S.screen === "live" && S.session) q.set("session", S.session);
  else q.delete("session");
  history.replaceState(null, "", location.pathname + "?" + q.toString());
}

function render() {
  document.body.dataset.variant = S.screen === "live" ? "board" : S.variant;
  document.body.dataset.screen = S.screen;
  /* the dock and the variant switcher are fleet chrome. on the live screen
   * they are not rendered at all, not even as an empty band. */
  document.getElementById("dock").hidden = S.screen === "live";
  document.getElementById("variantbar").hidden = S.screen === "live";
  LIVE.setSelected(S.session);
  LIVE.setScreen(S.screen);
  renderScreens();
  renderTopRight();
  renderMain();
  renderDrawer();
  renderInspector();
  renderContract();
  renderVariantbar();
  updateUrl();
}

/* ---------- interaction ---------- */

function onMachine(name) {
  if (S.variant === "console") {
    S.sel = S.sel === name ? null : name;
  } else {
    S.sel = name;
  }
  log("machine", name + " -> " + (S.sel ? "open" : "closed"));
  render();
}

document.addEventListener("click", function (ev) {
  var el = ev.target && ev.target.closest ? ev.target.closest("[data-act]") : null;
  if (!el) return;
  var act = el.getAttribute("data-act");
  if (act === "machine") {
    onMachine(el.getAttribute("data-name"));
    return;
  }
  if (act === "screen") {
    S.screen = el.getAttribute("data-id");
    S.sel = null;
    log("screen", S.screen);
  } else if (act === "variant") {
    S.variant = el.getAttribute("data-id");
    S.sel = null;
    log("variant", S.variant + " (state re-rendered)");
  } else if (act === "component") {
    S.hi = { machine: el.getAttribute("data-machine"), component: el.getAttribute("data-component") };
    log("component", S.hi.machine + " / " + S.hi.component);
  } else if (act === "close") {
    S.sel = null;
    log("close", "detail closed");
  } else if (act === "session") {
    S.session = el.getAttribute("data-id");
    LIVE.pickerOpen = false;
    log("session", S.session);
  } else if (act === "picker") {
    LIVE.pickerOpen = !LIVE.pickerOpen;
    log("sessions", LIVE.pickerOpen ? "session list open" : "session list closed");
  } else if (act === "live") {
    S.live = !S.live;
    log("source", S.live ? "live probes" : "cached snapshot");
  } else if (act === "events") {
    LIVE.eventsOpen = !LIVE.eventsOpen;
    log("events", LIVE.eventsOpen ? "event list open" : "event list closed");
  } else if (act === "control") {
    /* take the pointer from the agent, or give it back. this one repaints
     * in place: a full render would throw away the message you were
     * typing to the cloud agent. */
    LIVE.toggleCtrl();
    LIVE.paint();
    return;
  }
  render();
});

document.addEventListener("keydown", function (ev) {
  /* a key typed into the agent's input is the agent's business */
  var t = ev.target;
  if (t && (t.tagName === "INPUT" || t.tagName === "TEXTAREA" || t.isContentEditable)) {
    if (ev.key === "Escape") t.blur();
    return;
  }
  if (ev.key === "1") S.variant = "board";
  else if (ev.key === "2") S.variant = "console";
  else if (ev.key === "3") S.variant = "topology";
  else if (ev.key === "Escape") S.sel = null;
  else return;
  ev.preventDefault();
  log("key", ev.key);
  render();
});

/* ---------- init ---------- */

(function init() {
  var q = new URLSearchParams(location.search);
  var v = q.get("variant");
  if (v && VARIANTS.some(function (x) { return x.id === v; })) S.variant = v;
  var s = q.get("screen");
  if (s && SCREENS.some(function (x) { return x.id === s; })) S.screen = s;

  document.getElementById("scrim").addEventListener("click", function () {
    S.sel = null;
    log("close", "detail closed");
    render();
  });

  log("opened", "variant " + S.variant + ", screen " + S.screen + ", source " + (S.live ? "live probes" : "cached snapshot"));

  /* the live layer keeps its own clock. it only redraws the stage area. */
  LIVE.onTick = function () { if (S.screen === "live") LIVE.paint(); };
  LIVE.start();
  LIVE.setSelected(q.get("session"));
  S.session = LIVE.sel;

  render();
})();
