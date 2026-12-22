/* PROTOTYPE - throwaway behaviour for the stratum surface mockup.
 *
 * No framework, no build step, no persistence. State lives in memory only.
 * One light layout, one screen at a time, switched from the tab strip or
 * ?screen=.
 */

var M = MOCK;

/* Severity order, worst first. Used to sort the fleet. */
var SEV = { missing: 1, blocked: 2, fail: 3, unreachable: 4, drift: 5, skipped: 6, ok: 7 };

var SCREENS = [
  { id: "fleet", label: "fleet", verb: "status" },
  { id: "machines", label: "machines", verb: "machines" },
  { id: "inventory", label: "inventory", verb: "inventory" },
  { id: "doctor", label: "doctor", verb: "doctor" },
  { id: "config", label: "config", verb: "config show" },
  { id: "diff", label: "diff", verb: "diff", soon: true },
  /* the live screen is not a CLI verb. it is fed by the machine-scoped MCP server. */
  { id: "live", label: "live", verb: "sessions", group: "streams" }
];

var S = { screen: "fleet", sel: null, session: null, live: true, hi: null, log: [], pendingDelete: null, mnew: null };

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
    power: m.power || "unknown",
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
    power: r.power,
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

/* ---------- fleet: one list, one row per machine ---------- */

/* A row is a button so the whole line opens the machine. The power chip rides
 * on the right so "is it even on" is answered before the probe state is read. */
function fleetRow(r) {
  var h = [];
  h.push('<button type="button" class="frow' + (S.sel === r.name ? " sel" : "") + '" data-act="machine" data-name="' + esc(r.name) + '">');
  h.push('<span class="frow-top"><span class="frow-name">' + esc(r.name) + "</span>" + stChip(r.state) + "</span>");
  h.push('<span class="frow-why">' + esc(why(r)) + "</span>");
  h.push('<span class="frow-meta">' + chip(r.origin) + chip(r.runtime) +
    (r.default_agent ? chip("agent " + r.default_agent, "accent") : "") +
    (r.clients.length ? chip(r.clients.length + " client" + (r.clients.length > 1 ? "s" : "")) : "") + "</span>");
  h.push('<span class="frow-strip">');
  r.components.forEach(function (c) {
    h.push('<i class="' + esc(r.component_states[c]) + '" title="' + esc(c) + ": " + esc(r.component_states[c]) + '"></i>');
  });
  h.push("</span>");
  h.push('<span class="frow-side"><span class="frow-power">' + powerChip(r.power) + "</span></span>");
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
  h.push('<div class="fleet-list">');
  rows().forEach(function (r) { h.push(fleetRow(r)); });
  h.push("</div>");
  return h.join("");
}

/* ---------- machine detail, shared by the fleet row and the drawer ---------- */

function detailInner(r) {
  var h = [];
  h.push('<dl class="kv">');
  h.push("<dt>power</dt><dd>" + powerChip(r.power) + "</dd>");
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

/* ---------- the other screens ---------- */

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

/* ---------- machines: power and lifecycle ---------- */

/* Power is what the origin reports about the machine itself. It is a
 * different axis from probe state: a machine can be on and failing, or
 * off and perfectly in sync. The chip colours say which axis they are on. */
function powerChip(p) {
  var cls = { on: "pw-on", off: "pw-off", gone: "pw-gone", unknown: "pw-unknown" }[p] || "pw-unknown";
  return '<span class="chip ' + cls + '">' + esc(p) + "</span>";
}

var POWER_ORDER = { on: 1, off: 2, gone: 3, unknown: 4 };

function machineByName(name) {
  var found = null;
  M.machines.forEach(function (m) { if (m.name === name) found = m; });
  return found;
}

/* The power button is disabled, with the reason on the title, when the
 * origin cannot carry a power request: adopted origins are not managed by
 * stratum, and an origin that did not answer cannot be asked. */
function powerCtl(r) {
  var o = originOf(r.origin);
  if (o && o.lifecycle === "adopted") {
    return '<button type="button" class="pbtn" disabled title="adopted origin: stratum does not manage this machine&#39;s lifetime">power</button>';
  }
  if (o && !o.reachable) {
    return '<button type="button" class="pbtn" disabled title="the origin did not answer; a power request cannot be delivered">power</button>';
  }
  if (r.power === "on") {
    return '<button type="button" class="pbtn" data-act="power" data-name="' + esc(r.name) + '" data-to="off">power off</button>';
  }
  return '<button type="button" class="pbtn" data-act="power" data-name="' + esc(r.name) + '" data-to="on">power on</button>';
}

/* Delete is two-step: the first click asks, the second removes. */
function deleteCtl(r) {
  if (S.pendingDelete === r.name) {
    return '<button type="button" class="pbtn danger" data-act="delete-machine" data-name="' + esc(r.name) + '">sure?</button>' +
      '<button type="button" class="pbtn" data-act="delete-cancel">cancel</button>';
  }
  return '<button type="button" class="pbtn" data-act="delete-machine" data-name="' + esc(r.name) + '">delete</button>';
}

function machinesBody() {
  var rs = rows().slice().sort(function (a, b) {
    var d = (POWER_ORDER[a.power] || 9) - (POWER_ORDER[b.power] || 9);
    return d !== 0 ? d : a.name.localeCompare(b.name);
  });
  var counts = { on: 0, off: 0, gone: 0, unknown: 0 };
  rs.forEach(function (r) { counts[r.power] = (counts[r.power] || 0) + 1; });

  var h = [];
  h.push('<h1 class="h1">machines</h1>');
  h.push('<p class="sub">What each origin reports about the machine itself, and the buttons to change it. Power is a different axis from probe state: a machine can be on and failing, or off and perfectly in sync.</p>');

  h.push('<div class="psum">' + ["on", "off", "gone", "unknown"].map(function (k) {
    return '<span class="psum-item">' + powerChip(k) + "<b>" + (counts[k] || 0) + "</b></span>";
  }).join("") + "</div>");

  /* create: name + origin + runtime. only owned origins can carry a new
   * machine; adopted ones are machines stratum found, not ones it made. */
  var owned = M.origins.filter(function (o) { return o.lifecycle === "owned"; });
  var nv = S.mnew || {};
  h.push('<form class="mnew" data-form="create-machine">');
  h.push('<input class="mono" name="name" placeholder="new machine name" autocomplete="off" value="' + esc(nv.name || "") + '" required>');
  h.push('<select name="origin" aria-label="origin">' + owned.map(function (o) {
    return '<option value="' + esc(o.name) + '"' + (nv.origin === o.name ? " selected" : "") + ">" + esc(o.name) + "</option>";
  }).join("") + "</select>");
  h.push('<select name="runtime" aria-label="runtime">' + ["podman", "bare"].map(function (rt) {
    return '<option value="' + rt + '"' + (nv.runtime === rt ? " selected" : "") + ">" + rt + "</option>";
  }).join("") + "</select>");
  h.push('<button type="submit" class="pbtn">create</button>');
  h.push('<span class="note">declares the machine and asks the origin for it; components stay unapplied until the next apply</span>');
  h.push("</form>");

  h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">origin</th><th>power</th><th class="mono">probe state</th><th class="mono">last seen</th><th></th></tr></thead><tbody>');
  rs.forEach(function (r) {
    h.push('<tr><td class="mono"><button type="button" class="mname" data-act="machine" data-name="' + esc(r.name) + '">' + esc(r.name) + "</button></td>");
    h.push('<td class="mono">' + esc(r.origin) + "</td>");
    h.push("<td>" + powerChip(r.power) + "</td>");
    h.push("<td>" + stChip(r.state) + "</td>");
    h.push('<td class="mono note">' + esc(r.last_seen || "never") + "</td>");
    h.push('<td class="acts">' + powerCtl(r) + deleteCtl(r) + "</td></tr>");
  });
  if (!rs.length) {
    h.push('<tr><td colspan="6" class="note">no machines yet - create one above</td></tr>');
  }
  h.push("</tbody></table>");

  h.push('<div class="infobox">Adopted origins and origins that did not answer cannot be powered from here; their buttons say why. Deleting a machine removes it from the config and from every stack that names it.</div>');
  return h.join("");
}

/* Power on/off changes what the origin reports about the machine. Probe
 * state is a separate axis: powering off does not fabricate a probe result,
 * it marks the last one as from before the shutdown. */
function powerMachine(name, to) {
  var m = machineByName(name);
  if (!m) return;
  var o = originOf(m.origin);
  if (o && o.lifecycle === "adopted") {
    log("power", name + " refused: adopted origin, stratum does not manage its lifetime");
    render();
    return;
  }
  if (o && !o.reachable) {
    log("power", name + " refused: " + m.origin + " did not answer");
    render();
    return;
  }
  m.power = to;
  /* Always the live record: m.cached is the last snapshot the origin
   * reported, a historical record a button press must not rewrite. In
   * cached mode the row keeps showing that snapshot; only the power chip
   * moves, which is the truth either way. */
  var src = m.live;
  if (to === "on" && src.state === "missing") {
    /* the origin reports the remote again; nothing has been applied yet */
    src.state = "skipped";
    src.notes = ["powered on; declared, never applied"];
  }
  if (to === "off") {
    src.notes = (src.notes || []).concat(["powered off; probe state is from before shutdown"]);
  }
  S.pendingDelete = null;
  log("power", name + " " + (to === "on" ? "powered on" : "powered off"));
  render();
}

function deleteMachine(name) {
  if (S.pendingDelete !== name) {
    S.pendingDelete = name;
    log("delete", name + " -> confirm?");
    render();
    return;
  }
  S.pendingDelete = null;
  M.machines = M.machines.filter(function (m) { return m.name !== name; });
  M.stacks.forEach(function (s) {
    s.members = s.members.filter(function (m) { return m !== name; });
  });
  if (S.sel === name) S.sel = null;
  log("delete", name + " removed from config and from stack membership");
  render();
}

function createMachine(form) {
  var fd = new FormData(form);
  var name = String(fd.get("name") || "").trim();
  var origin = String(fd.get("origin") || "");
  var runtime = String(fd.get("runtime") || "podman");
  if (!name) {
    log("create", "refused: name is empty");
    render();
    return;
  }
  var clash = M.machines.some(function (m) {
    return m.name.toLowerCase() === name.toLowerCase();
  });
  if (clash) {
    log("create", name + " refused: a machine with that name already exists");
    render();
    return;
  }
  var o = originOf(origin);
  var reachable = o && o.reachable;
  M.machines.push({
    name: name,
    short: name.slice(0, 4),
    power: reachable ? "on" : "unknown",
    origin: origin,
    runtime: runtime,
    components: [],
    clients: [],
    client_links: {},
    default_agent: null,
    secret_env: [],
    last_seen: null,
    component_states: {},
    drift: [],
    unapplied: [],
    missing_secrets: [],
    live: {
      state: reachable ? "skipped" : "unreachable",
      probes: [],
      notes: [reachable ? "created just now; declared, never applied" : "created just now; the origin did not answer"]
    },
    cached: {
      state: reachable ? "skipped" : "unreachable",
      probes: [],
      notes: ["never seen"]
    }
  });
  S.mnew = null;
  S.pendingDelete = null;
  log("create", name + " on " + origin + " (" + runtime + ")");
  render();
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
  if (S.screen === "fleet") body = boardFleet();
  else if (S.screen === "inventory") body = inventoryBody();
  else if (S.screen === "machines") body = machinesBody();
  else if (S.screen === "doctor") body = doctorBody();
  else if (S.screen === "config") body = configBody();
  else if (S.screen === "live") body = LIVE.body();
  else body = diffBody();
  var main = document.getElementById("main");
  /* The rebuild replaces the slab. The tick itself only repaints the parts
   * that move, so it never steals the focus or a click. The create form's
   * draft lives in S.mnew, kept current by the input listener below, so a
   * re-render never shows a stale copy of what you typed. */
  main.innerHTML = '<div class="wrap">' + body + "</div>";
  if (S.screen === "live") LIVE.paint(true);
}

function renderDrawer() {
  var d = document.getElementById("drawer");
  var scrim = document.getElementById("scrim");
  var r = S.sel ? rowByName(S.sel) : null;
  if (!r) {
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
  if (S.screen === "machines") {
    var counts = { on: 0, off: 0, gone: 0, unknown: 0 };
    M.machines.forEach(function (m) { counts[m.power] = (counts[m.power] || 0) + 1; });
    return {
      verb: "machines",
      power: "reported by the origin, separate from probe state",
      counts: counts,
      machines: M.machines.map(function (m) {
        var src = S.live ? m.live : m.cached;
        return {
          name: m.name, power: m.power, origin: m.origin, runtime: m.runtime,
          probe_state: src.state, last_seen: m.last_seen
        };
      })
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

function updateUrl() {
  var q = new URLSearchParams(location.search);
  if (S.screen === "fleet") q.delete("screen");
  else q.set("screen", S.screen);
  if (S.screen === "live" && S.session) q.set("session", S.session);
  else q.delete("session");
  history.replaceState(null, "", location.pathname + "?" + q.toString());
}

function render() {
  document.body.dataset.screen = S.screen;
  /* the dock is fleet chrome. on the live screen it is not rendered at all,
   * not even as an empty band. */
  document.getElementById("dock").hidden = S.screen === "live";
  LIVE.setSelected(S.session);
  LIVE.setScreen(S.screen);
  renderScreens();
  renderTopRight();
  renderMain();
  renderDrawer();
  renderInspector();
  renderContract();
  updateUrl();
}

/* ---------- interaction ---------- */

function onMachine(name) {
  S.sel = name;
  log("machine", name + " -> open");
  render();
}

document.addEventListener("click", function (ev) {
  var el = ev.target && ev.target.closest ? ev.target.closest("[data-act]") : null;
  if (!el) return;
  var act = el.getAttribute("data-act");
  /* The second click of a double-click lands after the first action
   * re-rendered and re-sorted the table, so it would strike whichever row
   * moved under the pointer. A multi-click on power or delete is never the
   * intent. */
  if ((act === "power" || act === "delete-machine") && ev.detail > 1) return;
  if (act === "machine") {
    onMachine(el.getAttribute("data-name"));
    return;
  }
  if (act === "screen") {
    S.screen = el.getAttribute("data-id");
    S.sel = null;
    log("screen", S.screen);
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
  } else if (act === "power") {
    powerMachine(el.getAttribute("data-name"), el.getAttribute("data-to"));
  } else if (act === "delete-machine") {
    deleteMachine(el.getAttribute("data-name"));
  } else if (act === "delete-cancel") {
    S.pendingDelete = null;
    log("delete", "cancelled");
  }
  render();
});

document.addEventListener("submit", function (ev) {
  var f = ev.target && ev.target.closest ? ev.target.closest("[data-form]") : null;
  if (!f) return;
  ev.preventDefault();
  if (f.getAttribute("data-form") === "create-machine") createMachine(f);
});

/* The create form's draft is captured as you type, not at render time:
 * a render-time read would lag one rebuild behind, and it would also
 * recapture the submitted values after a successful create cleared them. */
document.addEventListener("input", function (ev) {
  var f = ev.target && ev.target.closest ? ev.target.closest("[data-form='create-machine']") : null;
  if (!f) return;
  S.mnew = {
    name: f.elements.name.value,
    origin: f.elements.origin.value,
    runtime: f.elements.runtime.value
  };
});

document.addEventListener("keydown", function (ev) {
  /* a key typed into the agent's input is the agent's business */
  var t = ev.target;
  if (t && (t.tagName === "INPUT" || t.tagName === "TEXTAREA" || t.isContentEditable)) {
    if (ev.key === "Escape") t.blur();
    return;
  }
  if (ev.key === "Escape") S.sel = null;
  else return;
  ev.preventDefault();
  log("key", ev.key);
  render();
});

/* ---------- init ---------- */

(function init() {
  var q = new URLSearchParams(location.search);
  var s = q.get("screen");
  if (s && SCREENS.some(function (x) { return x.id === s; })) S.screen = s;

  document.getElementById("scrim").addEventListener("click", function () {
    S.sel = null;
    log("close", "detail closed");
    render();
  });

  log("opened", "screen " + S.screen + ", source " + (S.live ? "live probes" : "cached snapshot"));

  /* the live layer keeps its own clock. it only redraws the stage area. */
  LIVE.onTick = function () { if (S.screen === "live") LIVE.paint(); };
  LIVE.start();
  LIVE.setSelected(q.get("session"));
  S.session = LIVE.sel;

  render();
})();
