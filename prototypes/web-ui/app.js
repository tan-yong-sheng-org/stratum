/* PROTOTYPE - throwaway behaviour for the stratum surface mockup.
 *
 * No framework, no build step, no persistence. State lives in memory only.
 * One light layout, one screen at a time, switched from the sidebar or
 * ?screen=.
 */

var M = MOCK;

/* Severity order, worst first. Used to sort the fleet. */
var SEV = { missing: 1, blocked: 2, fail: 3, unreachable: 4, drift: 5, skipped: 6, ok: 7 };

/* Four destinations. The old inventory, doctor and diff reports are not
 * screens of their own any more: their useful half lives in the fleet
 * screen (orphans, issues) and the other half (the component catalog, the
 * stacks) lives in config, where it can be edited. */
var SCREENS = [
  { id: "fleet", label: "fleet", icon: "fleet", verb: "status" },
  { id: "machines", label: "machines", icon: "machines", verb: "machines" },
  { id: "config", label: "config", icon: "config", verb: "config show" },
  /* the live screen is not a CLI verb. it is fed by the machine-scoped MCP server. */
  { id: "live", label: "live", icon: "live", verb: "sessions", group: "streams" }
];

var S = { screen: "fleet", sel: null, session: null, live: true, hi: null, log: [], pendingDelete: null, mnew: null, focus: null, cnew: null, snew: null, memnew: {} };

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

/* One icon per view, drawn from the sprite in index.html. */
function icon(name) {
  return '<svg class="ic" aria-hidden="true" focusable="false"><use href="#i-' + esc(name) + '"></use></svg>';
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

/* An origin stratum owns: stratum makes machines there and manages their
 * lifetime. An adopted origin is one stratum found, so it gets neither. */
function originOwned(name) {
  var o = originOf(name);
  return !!(o && o.lifecycle === "owned");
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
    if (r.state === "ok") return "not re-checked";
    return r.notes[0] || "last recorded";
  }
  switch (r.state) {
    case "unreachable":
      return "origin did not answer";
    case "missing":
      return "remote does not exist";
    case "blocked":
      return r.missing_secrets.length
        ? "needs secret: " + r.missing_secrets.join(", ")
        : "unmet condition";
    case "fail":
      return r.probes.length ? r.probes[0].summary : "a probe failed";
    case "drift":
      return r.drift.length ? "drift on " + r.drift.join(", ") : "changed since the last apply";
    case "skipped":
      return "in config, never applied";
    default:
      return "matches the lockfile";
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

/* The report envelope carries a summary and a next step. Both are computed
 * from the fleet as it stands, so neither can drift away from what the screen
 * shows, and neither is a CLI string the user has to translate. */
function fleetSummary() {
  var rs = rows();
  var origins = {};
  rs.forEach(function (r) { origins[r.origin] = true; });
  var nOrigins = Object.keys(origins).length;
  var bad = 0;
  var unknown = 0;
  rs.forEach(function (r) {
    if (r.state === "unreachable") unknown++;
    else if (r.state !== "ok") bad++;
  });
  var parts = [rs.length + (rs.length === 1 ? " machine" : " machines") +
    " on " + nOrigins + (nOrigins === 1 ? " origin" : " origins") + "."];
  if (bad) parts.push(bad + (bad === 1 ? " is" : " are") + " not in the state the config asks for.");
  if (unknown) parts.push(unknown + " could not be checked: the origin did not answer.");
  if (!bad && !unknown) parts.push("All of them match the config.");
  if (M.orphans.length) {
    parts.push(M.orphans.length + (M.orphans.length === 1 ? " is" : " are") +
      " reported by an origin but not declared.");
  }
  return parts.join(" ");
}

/* A button that opens a machine. */
function machineBtn(name, label) {
  return '<button type="button" class="pbtn" data-act="machine" data-name="' + esc(name) + '">' + esc(label) + "</button>";
}

/* A button that goes to another screen and points at the thing there. */
function gotoBtn(screen, focus, label) {
  return '<button type="button" class="pbtn" data-act="goto" data-screen="' + esc(screen) +
    '" data-focus="' + esc(focus) + '">' + esc(label) + "</button>";
}

/* The next step is the worst thing in the fleet, said in the user's words,
 * with the control that moves it along. A machine that is not there is fixed
 * from the machines screen; a machine that is wrong is opened; an origin that
 * did not answer is a config problem. */
function fleetNext() {
  var rs = rows();
  for (var i = 0; i < rs.length; i++) {
    var r = rs[i];
    if (r.state === "missing") {
      return {
        text: r.name + " is declared, but the remote does not exist.",
        action: gotoBtn("machines", "machine-" + r.name, "open machines")
      };
    }
    if (r.state === "blocked") {
      return { text: r.name + " is blocked: " + why(r) + ".", action: machineBtn(r.name, "open " + r.name) };
    }
    if (r.state === "fail") {
      return { text: r.name + " failed: " + why(r) + ".", action: machineBtn(r.name, "open " + r.name) };
    }
    if (r.state === "unreachable") {
      return {
        text: r.name + " could not be checked: the " + r.origin + " origin did not answer.",
        action: gotoBtn("config", "origin-" + r.origin, "open config")
      };
    }
    if (r.state === "drift") {
      return { text: r.name + " changed since the last apply: " + why(r) + ".", action: machineBtn(r.name, "open " + r.name) };
    }
    if (r.state === "skipped") {
      return { text: r.name + " is in the config, but it was never applied.", action: machineBtn(r.name, "open " + r.name) };
    }
  }
  if (M.orphans.length) {
    return {
      text: M.orphans.length + (M.orphans.length === 1 ? " machine is" : " machines are") +
        " reported by an origin but not declared.",
      action: gotoBtn("fleet", "orphans", "see the orphans")
    };
  }
  return { text: "Nothing to do. Every machine matches the config.", action: "" };
}

/* The checks that failed, worked out from the fleet now rather than read off
 * a fixed list, so the list cannot go stale after an edit. Each one says what
 * is wrong and where to go about it. */
function fleetIssues() {
  var rs = rows();
  var out = [];

  /* The word for the state comes from the check, the words for the problem
   * come from the fleet. */
  function state(subject, fallback) {
    var s = fallback;
    M.checks.forEach(function (c) { if (c.subject === subject && c.state !== "ok") s = c.state; });
    return s;
  }

  var short = rs.filter(function (r) { return r.missing_secrets.length; });
  if (short.length) {
    out.push({
      subject: "secrets",
      state: state("secrets", "drift"),
      summary: short.length + (short.length === 1 ? " secret value is" : " secret values are") + " not set.",
      detail: short.map(function (r) {
        return r.name + ": " + r.missing_secrets.join(", ") + " is not set";
      }).join("; "),
      action: machineBtn(short[0].name, "open " + short[0].name)
    });
  }

  var failed = rs.filter(function (r) { return r.state === "fail"; });
  if (failed.length) {
    out.push({
      subject: "probes",
      state: state("probes", "fail"),
      summary: failed.length + (failed.length === 1 ? " probe failed" : " probes failed") + ".",
      detail: failed.map(function (r) {
        return r.name + ": " + (r.probes.length ? r.probes[0].summary : "a probe failed");
      }).join("; "),
      action: machineBtn(failed[0].name, "open " + failed[0].name)
    });
  }

  /* A link that is unknown is not a broken link, so it is not counted here. */
  var LINK_WORDS = { missing: "is missing", not_linked: "is declared but not linked" };
  var links = [];
  rs.forEach(function (r) {
    Object.keys(r.client_links).forEach(function (c) {
      if (LINK_WORDS[r.client_links[c]]) links.push(r.name + ": " + c + " " + LINK_WORDS[r.client_links[c]]);
    });
  });
  if (links.length) {
    out.push({
      subject: "clients",
      state: state("clients", "drift"),
      summary: links.length + (links.length === 1 ? " client link is" : " client links are") + " not linked.",
      detail: links.join("; "),
      action: machineBtn(links[0].split(":")[0], "open " + links[0].split(":")[0])
    });
  }

  var dead = M.origins.filter(function (o) { return !o.reachable; });
  if (dead.length) {
    out.push({
      subject: "origins",
      state: state("origins", "fail"),
      summary: dead.length + (dead.length === 1 ? " origin did" : " origins did") + " not answer.",
      detail: dead.map(function (o) {
        return o.name + ": " + (o.note || "did not answer on the last probe");
      }).join("; "),
      action: gotoBtn("config", "origin-" + dead[0].name, "open config")
    });
  }

  if (M.orphans.length) {
    out.push({
      subject: "inventory",
      state: state("inventory", "drift"),
      summary: M.orphans.length + (M.orphans.length === 1 ? " machine is" : " machines are") +
        " reported by an origin but not declared.",
      detail: M.orphans.map(function (o) { return o.origin + ": " + o.name; }).join("; "),
      action: gotoBtn("fleet", "orphans", "see the orphans")
    });
  }

  out.sort(function (a, b) { return SEV[a.state] - SEV[b.state]; });
  return out;
}

/* The same checks as the report carries, but each one takes the state the
 * fleet is in now, so the envelope cannot show a check as ok while the fleet
 * screen lists it as failing. */
function fleetChecks() {
  var issues = fleetIssues();
  return M.checks.map(function (c) {
    var hit = null;
    issues.forEach(function (i) { if (i.subject === c.subject) hit = i; });
    if (!hit) return { subject: c.subject, state: "ok", summary: c.summary };
    return { subject: c.subject, state: hit.state, summary: hit.summary };
  });
}

function boardFleet() {
  var h = [];
  h.push('<div class="shead"><h1 class="h1">fleet</h1></div>');

  var nx = fleetNext();
  h.push('<div class="card report">');
  h.push('<p class="rep-sum">' + esc(fleetSummary()) + "</p>");
  h.push('<div class="next"><span class="next-k">next</span><span class="next-t">' + esc(nx.text) + "</span>" +
    (nx.action ? nx.action : "") + "</div>");
  h.push("</div>");

  var issues = fleetIssues();
  if (issues.length) {
    h.push('<div class="card issues"><h2 class="h2">issues</h2><ul class="issuelist">');
    issues.forEach(function (i) {
      h.push('<li class="issue">' + stChip(i.state) + '<span class="issue-sum">' + esc(i.summary) + "</span>" +
        '<span class="issue-detail">' + esc(i.detail) + "</span>" + (i.action || "") + "</li>");
    });
    h.push("</ul></div>");
  }

  h.push('<div class="fleet-list">');
  rows().forEach(function (r) { h.push(fleetRow(r)); });
  h.push("</div>");

  if (M.orphans.length) {
    h.push('<div id="orphans">');
    h.push("<h2 class='h2'>orphans (" + M.orphans.length + ")</h2>");
    h.push('<div class="warnbox">An orphan is a machine an origin reports that stratum does not declare. stratum will not touch it. It is here so it is not a surprise later.</div>');
    h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">origin</th><th class="mono">state</th><th>what the origin says</th></tr></thead><tbody>');
    M.orphans.forEach(function (o) {
      h.push('<tr><td class="mono">' + esc(o.name) + "</td><td class='mono'>" + esc(o.origin) + "</td><td>" + stChip(o.state) + "</td><td class='note'>" + esc(o.note) + "</td></tr>");
    });
    h.push("</tbody></table></div>");
  }

  var dead = M.origins.filter(function (o) { return !o.reachable; });
  if (dead.length) {
    h.push('<div id="unknown">');
    h.push("<h2 class='h2'>unknown</h2>");
    h.push('<div class="infobox">The ' + dead.map(function (o) { return esc(o.name); }).join(", ") +
      " origin did not answer, so what it holds is unknown. That is not the same as empty: an empty list would say \"the origin has nothing\", an unknown list says \"stratum could not look\". status.State has no value for this today, so the surface would have to render a machine on an unreachable origin as \"missing\", which is the wrong answer. See the contract panel.</div>");
    h.push("</div>");
  }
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
  h.push("<dt>clients</dt><dd>" + (r.clients.length ? esc(r.clients.join(", ")) : "none") + "</dd>");
  h.push("<dt>default agent</dt><dd>" + esc(r.default_agent || "none") + "</dd>");
  h.push("<dt>secrets</dt><dd>" + (r.secret_env.length ? esc(r.secret_env.join(", ")) : "none") + "</dd>");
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

  h.push('<h4 class="sec">drift</h4><div class="note">' + (r.drift.length ? esc(r.drift.join(", ")) : "none") + "</div>");
  h.push('<h4 class="sec">unapplied</h4><div class="note">' + (r.unapplied.length ? esc(r.unapplied.join(", ")) : "none") + "</div>");

  if (r.notes.length) {
    h.push('<h4 class="sec">notes</h4><ul class="dlist">');
    r.notes.forEach(function (n) { h.push("<li><span class='cn'>" + esc(n) + "</span></li>"); });
    h.push("</ul>");
  }
  return h.join("");
}

/* ---------- config: the axes, and the ones you can edit ---------- */

var COMPONENT_KINDS = ["install", "agent", "sync", "configure", "package"];

/* Where a component is used: by a machine, or named by a stack. */
function componentUsers(name) {
  var users = [];
  M.machines.forEach(function (m) {
    if (m.components.indexOf(name) >= 0) users.push(m.name);
  });
  M.stacks.forEach(function (s) {
    if (s.components.indexOf(name) >= 0) users.push("stack " + s.name);
  });
  return users;
}

function kindOptions(kind) {
  var h = [];
  COMPONENT_KINDS.forEach(function (k) {
    h.push('<option value="' + k + '"' + (k === kind ? " selected" : "") + ">" + k + "</option>");
  });
  return h.join("");
}

/* A chip with a remove button in it. */
function chipX(label, attrs, title) {
  return '<span class="chip">' + esc(label) +
    '<button type="button" class="x" ' + attrs + ' title="' + esc(title) + '">' + icon("x") + "</button></span>";
}

function configBody() {
  var rs = rows();
  var h = [];
  h.push('<h1 class="h1">config</h1>');
  h.push('<p class="sub">Origins, components, clients and stacks. Components and stacks are editable here.</p>');
  h.push('<div class="infobox">Edits on this screen change the local mock state only. Nothing is written back to a config file.</div>');

  h.push("<h2 class='h2'>origins</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">origin</th><th class="mono">type</th><th class="mono">lifecycle</th><th>capabilities</th><th>reachable</th></tr></thead><tbody>');
  M.origins.forEach(function (o) {
    h.push('<tr id="origin-' + esc(o.name) + '"><td class="mono">' + esc(o.name) + "</td><td class='mono'>" + esc(o.type) + "</td><td>" +
      chip(o.lifecycle, o.lifecycle === "owned" ? "owned" : "adopted") + "</td><td class='note'>" +
      o.capabilities.map(function (c) { return esc(c); }).join(", ") + "</td><td>" +
      (o.reachable ? chip("yes", "owned") : stChip("unreachable")) + "</td></tr>");
  });
  h.push("</tbody></table>");

  h.push("<h2 class='h2'>components</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">component</th><th class="mono">kind</th><th>used by</th><th class="mono">remove</th></tr></thead><tbody>');
  M.componentAxis.forEach(function (c) {
    var users = componentUsers(c.name);
    h.push('<tr id="component-' + esc(c.name) + '"><td class="mono">' + esc(c.name) + "</td><td>");
    h.push('<select class="sel" data-change="component-kind" data-component="' + esc(c.name) +
      '" aria-label="kind of ' + esc(c.name) + '">' + kindOptions(c.kind) + "</select>");
    h.push("</td><td class='note'>" + (users.length ? users.map(function (u) { return esc(u); }).join(", ") : "unused") + "</td><td>");
    if (users.length) {
      h.push('<button type="button" class="pbtn" disabled title="in use by ' + esc(users.join(", ")) + '">remove</button>');
    } else {
      h.push('<button type="button" class="pbtn danger" data-act="component-remove" data-component="' + esc(c.name) + '">remove</button>');
    }
    h.push("</td></tr>");
  });
  h.push("</tbody></table>");
  h.push('<form class="mnew" data-form="add-component">');
  h.push('<input name="name" aria-label="component name" placeholder="component name" value="' + esc((S.cnew && S.cnew.name) || "") + '">');
  h.push('<select name="kind" aria-label="kind of the component">' + kindOptions((S.cnew && S.cnew.kind) || "install") + "</select>");
  h.push('<button type="submit" class="pbtn">add component</button>');
  h.push("</form>");

  h.push("<h2 class='h2'>clients</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">client</th><th>declared by</th><th>link state</th></tr></thead><tbody>');
  M.clientAxis.forEach(function (c) {
    var decl = rs.filter(function (r) { return r.clients.indexOf(c) >= 0; });
    var links = decl.map(function (r) { return esc(r.name) + ": " + esc(r.client_links[c] || "unknown"); }).join(", ");
    h.push('<tr><td class="mono">' + esc(c) + "</td><td class='note'>" +
      (decl.length ? decl.map(function (r) { return esc(r.name); }).join(", ") : "unused") + "</td><td class='note'>" +
      (links || "-") + "</td></tr>");
  });
  h.push("</tbody></table>");

  h.push("<h2 class='h2'>stacks</h2>");
  h.push('<div class="note">A stack names its members. Turning a stack on creates the machines it names. Turning it off removes the ones it created.</div>');
  M.stacks.forEach(function (s) { h.push(stackCard(s)); });
  h.push('<form class="mnew" data-form="add-stack">');
  h.push('<input name="name" aria-label="stack name" placeholder="stack name" value="' + esc((S.snew && S.snew.name) || "") + '">');
  h.push('<input name="version" aria-label="version of the stack" placeholder="version" value="' + esc((S.snew && S.snew.version) || "") + '">');
  h.push('<select name="origin" aria-label="origin of the stack">');
  /* a stack can make machines, so it needs an origin stratum owns */
  M.origins.filter(function (o) { return o.lifecycle === "owned"; }).forEach(function (o) {
    h.push('<option value="' + esc(o.name) + '"' + ((S.snew && S.snew.origin) === o.name ? " selected" : "") + ">" + esc(o.name) + "</option>");
  });
  h.push("</select>");
  h.push('<button type="submit" class="pbtn">add stack</button>');
  h.push("</form>");
  return h.join("");
}

function stackCard(s) {
  var h = [];
  var agents = M.componentAxis.filter(function (c) { return c.kind === "agent"; });
  h.push('<div class="card stack" id="stack-' + esc(s.name) + '">');
  h.push('<div class="stack-head"><span class="mono stack-name">' + esc(s.name) + "</span>");
  h.push('<span class="note">version ' + esc(s.version) + " on " + esc(s.origin) + "</span>");
  h.push(s.enabled ? chip("on", "owned") : chip("off"));
  h.push('<span class="stack-acts">');
  h.push('<button type="button" class="pbtn" data-act="stack-toggle" data-stack="' + esc(s.name) + '">' + (s.enabled ? "turn off" : "turn on") + "</button>");
  if (s.enabled) {
    h.push('<button type="button" class="pbtn danger" disabled title="turn it off first">remove</button>');
  } else {
    h.push('<button type="button" class="pbtn danger" data-act="stack-remove" data-stack="' + esc(s.name) + '">remove</button>');
  }
  h.push("</span></div>");

  h.push('<div class="stack-row"><span class="stack-label">components</span><div class="chips">');
  s.components.forEach(function (c) {
    h.push(chipX(c, 'data-act="stack-component-remove" data-stack="' + esc(s.name) + '" data-component="' + esc(c) + '"', "remove " + c));
  });
  var spare = M.componentAxis.filter(function (c) { return s.components.indexOf(c.name) < 0; });
  h.push('<select class="sel" data-change="stack-add-component" data-stack="' + esc(s.name) +
    '" aria-label="add a component to ' + esc(s.name) + '"><option value="">add a component</option>');
  spare.forEach(function (c) { h.push('<option value="' + esc(c.name) + '">' + esc(c.name) + "</option>"); });
  h.push("</select></div></div>");

  h.push('<div class="stack-row"><span class="stack-label">clients</span><div class="chips">');
  s.clients.forEach(function (c) {
    h.push(chipX(c, 'data-act="stack-client-remove" data-stack="' + esc(s.name) + '" data-client="' + esc(c) + '"', "remove " + c));
  });
  var spareClients = M.clientAxis.filter(function (c) { return s.clients.indexOf(c) < 0; });
  h.push('<select class="sel" data-change="stack-add-client" data-stack="' + esc(s.name) +
    '" aria-label="add a client to ' + esc(s.name) + '"><option value="">add a client</option>');
  spareClients.forEach(function (c) { h.push('<option value="' + esc(c) + '">' + esc(c) + "</option>"); });
  h.push("</select></div></div>");

  h.push('<div class="stack-row"><span class="stack-label">default agent</span><div class="chips">');
  h.push('<select class="sel" data-change="stack-agent" data-stack="' + esc(s.name) +
    '" aria-label="default agent of ' + esc(s.name) + '"><option value="">none</option>');
  agents.forEach(function (c) {
    var inStack = s.components.indexOf(c.name) >= 0;
    h.push('<option value="' + esc(c.name) + '"' + (s.default_agent === c.name ? " selected" : "") +
      (inStack ? "" : " disabled") + ">" + esc(c.name) + "</option>");
  });
  h.push("</select></div></div>");

  h.push('<div class="stack-row"><span class="stack-label">members</span><div class="chips">');
  s.members.forEach(function (m) {
    h.push(chipX(m, 'data-act="stack-member-remove" data-stack="' + esc(s.name) + '" data-member="' + esc(m) + '"', "remove " + m));
  });
  h.push("</div>");
  h.push('<form class="mnew" data-form="add-stack-member" data-stack="' + esc(s.name) + '">');
  h.push('<input name="member" list="names-' + esc(s.name) + '" aria-label="machine to add to ' + esc(s.name) + '" placeholder="machine name" value="' + esc(S.memnew[s.name] || "") + '">');
  h.push('<datalist id="names-' + esc(s.name) + '">');
  M.machines.forEach(function (m) { h.push('<option value="' + esc(m.name) + '">'); });
  h.push("</datalist>");
  h.push('<button type="submit" class="pbtn">add member</button>');
  h.push("</form></div>");

  h.push("</div>");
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

/* A machine is found by its name in any case, so "DEV-BOX" names the same
 * machine as "dev-box" and cannot become a second one. */
function machineByName(name) {
  var found = null;
  var want = String(name).toLowerCase();
  M.machines.forEach(function (m) { if (String(m.name).toLowerCase() === want) found = m; });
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
    return '<button type="button" class="pbtn" data-act="power" data-name="' + esc(r.name) + '" data-to="off">' + icon("power") + "power off</button>";
  }
  return '<button type="button" class="pbtn" data-act="power" data-name="' + esc(r.name) + '" data-to="on">' + icon("power") + "power on</button>";
}

/* Delete is two-step: the first click asks, the second removes. */
function deleteCtl(r) {
  if (S.pendingDelete === r.name) {
    return '<button type="button" class="pbtn danger" data-act="delete-machine" data-name="' + esc(r.name) + '">sure?</button>' +
      '<button type="button" class="pbtn" data-act="delete-cancel">cancel</button>';
  }
  return '<button type="button" class="pbtn" data-act="delete-machine" data-name="' + esc(r.name) + '">' + icon("trash") + "delete</button>";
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
  h.push('<p class="sub">Power is a separate axis from probe state: a machine can be on and failing, or off and in sync.</p>');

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
  h.push('<button type="submit" class="pbtn">' + icon("plus") + "create</button>");
  h.push('<span class="note">declares the machine and asks the origin for it; components stay unapplied until the next apply</span>');
  h.push("</form>");

  h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">origin</th><th>power</th><th class="mono">probe state</th><th class="mono">last seen</th><th></th></tr></thead><tbody>');
  rs.forEach(function (r) {
    h.push('<tr id="machine-' + esc(r.name) + '"><td class="mono"><button type="button" class="mname" data-act="machine" data-name="' + esc(r.name) + '">' + esc(r.name) + "</button></td>");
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

/* A machine record as the fleet holds it. The create form and a stack that
 * turns on both make one, so they share the same shape. */
function newMachine(name, origin, runtime, opts) {
  var o = opts || {};
  var org = originOf(origin);
  var reachable = org && org.reachable;
  var components = o.components || [];
  var clients = o.clients || [];
  var states = {};
  var links = {};
  components.forEach(function (c) { states[c] = "skipped"; });
  clients.forEach(function (c) { links[c] = "not_linked"; });
  var m = {
    name: name,
    short: name.slice(0, 4),
    power: reachable ? "on" : "unknown",
    origin: origin,
    runtime: runtime || "podman",
    components: components.slice(),
    clients: clients.slice(),
    client_links: links,
    default_agent: o.default_agent || null,
    secret_env: [],
    last_seen: null,
    component_states: states,
    drift: [],
    unapplied: components.slice(),
    missing_secrets: [],
    live: {
      state: reachable ? "skipped" : "unreachable",
      probes: [],
      notes: [o.note || (reachable ? "created just now; declared, never applied" : "created just now; the origin did not answer")]
    },
    cached: {
      state: reachable ? "skipped" : "unreachable",
      probes: [],
      notes: ["never seen"]
    }
  };
  /* only a stack says this. a machine made by hand has no such owner. */
  if (o.from_stack) m.from_stack = o.from_stack;
  return m;
}

/* Take a machine out of the fleet without touching the stacks that name it.
 * Turning a stack off has to keep the declaration. */
function dropMachine(name) {
  M.machines = M.machines.filter(function (m) { return m.name !== name; });
  if (S.sel === name) S.sel = null;
  if (S.pendingDelete === name) S.pendingDelete = null;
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
  M.machines.push(newMachine(name, origin, runtime));
  S.mnew = null;
  S.pendingDelete = null;
  log("create", name + " on " + origin + " (" + runtime + ")");
  render();
}

/* ---------- config: the component catalog and the stacks ---------- */

function stackByName(name) {
  var found = null;
  M.stacks.forEach(function (s) { if (s.name === name) found = s; });
  return found;
}

/* A stack names machines. Turning it on makes the ones that are not there
 * yet; turning it off removes the ones it made. A machine that was already
 * there is claimed by the stack, not owned by it, so it stays. */
function stackToggle(s) {
  if (s.enabled) {
    s.enabled = false;
    M.machines.slice().forEach(function (m) {
      if (m.from_stack !== s.name) return;
      /* Another stack that is still on also names this machine, so the
       * machine moves to that stack instead of going away. */
      var owner = stackClaiming(m.name, s.name);
      if (!owner) {
        dropMachine(m.name);
        return;
      }
      stackRehome(m, owner);
    });
    log("stack", s.name + " turned off");
  } else {
    s.enabled = true;
    /* The names are settled before anything is made, so a stack that says
     * "DEV-BOX" for a machine called "dev-box" does not make a second one. */
    s.members = canonicalMembers(s.members);
    s.members.forEach(function (name) {
      if (machineByName(name)) return;
      if (!originOwned(s.origin)) {
        log("stack", s.name + " names " + name + ", but " + s.origin + " is adopted: stratum does not make machines there");
        return;
      }
      M.machines.push(newMachine(name, s.origin, "podman", {
        components: s.components,
        clients: s.clients,
        default_agent: s.default_agent,
        from_stack: s.name,
        note: "declared by stack " + s.name + "; never applied"
      }));
    });
    log("stack", s.name + " turned on");
  }
}

/* The names a stack holds, each one the name the machine already has and
 * each one only once, so the same machine is not named twice. */
function canonicalMembers(names) {
  var out = [];
  names.forEach(function (n) {
    var ex = machineByName(n);
    var canon = ex ? ex.name : n;
    var there = false;
    out.forEach(function (o) { if (o.toLowerCase() === canon.toLowerCase()) there = true; });
    if (!there) out.push(canon);
  });
  return out;
}

/* The stack, other than the one named, that is on and names this machine. */
function stackClaiming(machine, except) {
  var owner = null;
  M.stacks.forEach(function (s) {
    if (owner) return;
    if (!s.enabled || s.name === except) return;
    if (s.members.indexOf(machine) >= 0) owner = s;
  });
  return owner;
}

/* Hand a machine to the stack that now names it. What that stack asks for
 * becomes what the machine is declared to have, and none of it is applied. */
function stackRehome(m, s) {
  var moved = m.origin !== s.origin;
  m.from_stack = s.name;
  m.origin = s.origin;
  m.components = s.components.slice();
  m.clients = s.clients.slice();
  m.client_links = declaredLinks(m.client_links || {}, s.clients);
  m.default_agent = s.default_agent;
  m.component_states = {};
  m.unapplied = [];
  s.components.forEach(function (c) {
    m.component_states[c] = "skipped";
    m.unapplied.push(c);
  });
  /* The new origin has not been asked about this machine, so what the old
   * origin said does not carry over. */
  if (moved) resetOriginState(m);
  restateStack(m, s);
}

/* What is known about a machine now that it sits on a different origin. The
 * origin has not answered about it, so the power is unknown until it does and
 * no probe result stands. The last seen snapshot stays: that is history. */
function resetOriginState(m) {
  var org = originOf(m.origin);
  var reachable = !!(org && org.reachable);
  m.power = reachable ? "on" : "unknown";
  m.live.state = reachable ? "skipped" : "unreachable";
  m.live.probes = [];
}

/* The links of the clients the new stack declares. A client the machine
 * already had keeps its link; a new one is declared but not linked. The
 * clients the old stack declared are no longer part of the declaration. */
function declaredLinks(old, clients) {
  var links = {};
  clients.forEach(function (c) { links[c] = old[c] || "not_linked"; });
  return links;
}

/* The live note names the stack that declares the machine, so it has to name
 * the new one. */
function restateStack(m, s) {
  var decl = "declared by stack " + s.name;
  var notes = (m.live && m.live.notes) || [];
  var named = notes.some(function (n) { return n.indexOf("declared by stack") >= 0; });
  if (named) {
    m.live.notes = notes.map(function (n) {
      return n.replace(/declared by stack [^;]*/, decl);
    });
  } else {
    m.live.notes = notes.concat([decl + "; never applied"]);
  }
}

/* A component added to a stack that is already on reaches the machines the
 * stack made, as something declared and not applied. */
function stackAddComponent(s, c) {
  if (s.components.indexOf(c) < 0) s.components.push(c);
  if (!s.enabled) return;
  M.machines.forEach(function (m) {
    if (m.from_stack !== s.name) return;
    if (m.components.indexOf(c) < 0) {
      m.components.push(c);
      m.component_states[c] = "skipped";
      if (m.unapplied.indexOf(c) < 0) m.unapplied.push(c);
    }
  });
}

function stackRemoveComponent(s, c) {
  s.components = s.components.filter(function (x) { return x !== c; });
  if (s.default_agent === c) s.default_agent = null;
  M.machines.forEach(function (m) {
    if (m.from_stack !== s.name) return;
    m.components = m.components.filter(function (x) { return x !== c; });
    delete m.component_states[c];
    m.unapplied = m.unapplied.filter(function (x) { return x !== c; });
    if (m.default_agent === c) m.default_agent = null;
  });
}

function stackAddClient(s, c) {
  if (s.clients.indexOf(c) < 0) s.clients.push(c);
  M.machines.forEach(function (m) {
    if (m.from_stack !== s.name) return;
    if (m.clients.indexOf(c) < 0) m.clients.push(c);
    if (!m.client_links[c]) m.client_links[c] = "not_linked";
  });
}

function stackRemoveClient(s, c) {
  s.clients = s.clients.filter(function (x) { return x !== c; });
  M.machines.forEach(function (m) {
    if (m.from_stack !== s.name) return;
    m.clients = m.clients.filter(function (x) { return x !== c; });
    delete m.client_links[c];
  });
}

/* The stack's default agent reaches the machines the stack made, the same
 * way its components and clients do. */
function stackSetAgent(s, agent) {
  s.default_agent = agent || null;
  M.machines.forEach(function (m) {
    if (m.from_stack !== s.name) return;
    m.default_agent = s.default_agent;
  });
}

/* Naming a machine in a stack that is on makes it, the same way the stack
 * makes the members it already named. The stack keeps the name the machine
 * already has, so the same machine is not made twice. */
function stackAddMember(s, name) {
  var ex = machineByName(name);
  var canon = ex ? ex.name : name;
  var there = false;
  s.members.forEach(function (x) { if (x.toLowerCase() === canon.toLowerCase()) there = true; });
  if (!there) s.members.push(canon);
  if (s.enabled && !ex) {
    if (!originOwned(s.origin)) {
      log("stack", s.name + " names " + canon + ", but " + s.origin + " is adopted: stratum does not make machines there");
      return canon;
    }
    M.machines.push(newMachine(canon, s.origin, "podman", {
      components: s.components,
      clients: s.clients,
      default_agent: s.default_agent,
      from_stack: s.name,
      note: "declared by stack " + s.name + "; never applied"
    }));
  }
  return canon;
}

/* Dropping a member drops the machine too, if the stack is the one that
 * made it and no other stack that is on still names it. A machine that was
 * there before is only un-declared. */
function stackRemoveMember(s, name) {
  s.members = s.members.filter(function (x) { return x !== name; });
  var m = machineByName(name);
  if (!m || m.from_stack !== s.name) return;
  var owner = stackClaiming(name, s.name);
  if (owner) stackRehome(m, owner);
  else dropMachine(name);
}

/* A component that is in the catalog and in use cannot be taken out. The
 * button is disabled when it is in use, and the guard is repeated here so
 * the rule holds however the click arrives. */
function removeComponent(name) {
  var users = componentUsers(name);
  if (users.length) {
    log("config", name + " kept: it is used by " + users.join(", "));
    return;
  }
  M.componentAxis = M.componentAxis.filter(function (c) { return c.name !== name; });
  M.stacks.forEach(function (s) { stackRemoveComponent(s, name); });
  log("config", name + " removed from the catalog");
}

/* A stack that is on holds machines, so it cannot be taken away until it is
 * turned off. The button is disabled while it is on; the guard is repeated
 * here too. */
function removeStack(s) {
  if (s.enabled) {
    log("stack", s.name + " kept: turn it off first");
    return;
  }
  M.stacks = M.stacks.filter(function (x) { return x.name !== s.name; });
  log("stack", s.name + " removed");
}

function addComponent(form) {
  var name = String(form.elements.name.value || "").trim();
  var kind = String(form.elements.kind.value || "install");
  if (!name) {
    log("config", "refused: the component has no name");
    render();
    return;
  }
  if (M.componentAxis.some(function (c) { return c.name === name; })) {
    log("config", name + " kept: it is already in the catalog");
    render();
    return;
  }
  M.componentAxis.push({ name: name, kind: kind });
  S.cnew = null;
  log("config", name + " added as a " + kind + " component");
  render();
}

function addStack(form) {
  var name = String(form.elements.name.value || "").trim();
  var version = String(form.elements.version.value || "").trim();
  var origin = String(form.elements.origin.value || "");
  if (!name) {
    log("config", "refused: the stack has no name");
    render();
    return;
  }
  if (stackByName(name)) {
    log("config", name + " kept: a stack with that name already exists");
    render();
    return;
  }
  /* a stack makes machines, so it can only sit on an origin stratum owns */
  if (!originOwned(origin)) {
    log("config", name + " kept: a stack needs an origin stratum owns");
    render();
    return;
  }
  M.stacks.push({
    name: name, version: version || "0.0.0", enabled: false, origin: origin,
    components: [], clients: [], default_agent: null, members: []
  });
  S.snew = null;
  log("config", "stack " + name + " added");
  render();
}

function addStackMember(form) {
  var s = stackByName(form.getAttribute("data-stack"));
  if (!s) return;
  var name = String(form.elements.member.value || "").trim();
  if (!name) {
    log("stack", s.name + " kept: the member has no name");
    render();
    return;
  }
  var held = stackAddMember(s, name);
  delete S.memnew[s.name];
  log("stack", s.name + " now names " + held);
  render();
}

/* ---------- chrome ---------- */

function renderScreens() {
  var h = [];
  SCREENS.forEach(function (s) {
    var cur = S.screen === s.id ? ' aria-current="true"' : "";
    h.push('<button type="button" data-act="screen" data-id="' + s.id + '"' + cur +
      ' aria-label="' + esc(s.label) + '">' + icon(s.icon) +
      '<span class="lbl">' + esc(s.label) + "</span>" +
      (s.soon ? '<span class="soon">soon</span>' : "") + "</button>");
  });
  document.getElementById("screens").innerHTML = h.join("");
}

/* The sidebar footer carries the two chrome controls that are not about the
 * fleet itself: whether the probes are live, and where the local token is.
 * The fleet counts live in the fleet screen header, next to the rows they
 * count. */
function renderTopRight() {
  var el = document.getElementById("topRight");
  var mode = S.live ? "live probes" : "cached snapshot";
  el.innerHTML =
    '<button type="button" class="toggle" data-act="live" aria-pressed="' + (S.live ? "true" : "false") +
      '" aria-label="' + mode + '">' +
      '<span class="dot"></span><span class="tgl-lbl">' + mode + "</span></button>" +
    '<div class="token" title="Local token from the 127.0.0.1 listener">127.0.0.1 + local token</div>';
}

function renderMain() {
  var body;
  if (S.screen === "machines") body = machinesBody();
  else if (S.screen === "config") body = configBody();
  else if (S.screen === "live") body = LIVE.body();
  else body = boardFleet();
  var main = document.getElementById("main");
  /* The rebuild replaces the slab. The tick itself only repaints the parts
   * that move, so it never steals the focus or a click. The create form's
   * draft lives in S.mnew, kept current by the input listener below, so a
   * re-render never shows a stale copy of what you typed. */
  main.innerHTML = '<div class="wrap">' + body + "</div>";
  if (S.screen === "live") LIVE.paint(true);
  /* A jump names the thing it points at. The target is marked and brought
   * into view once, so the eye lands on it and the mark does not linger. */
  if (S.focus) {
    var t = document.getElementById(S.focus);
    if (t) {
      t.classList.add("focus");
      t.scrollIntoView({ block: "center" });
    }
    S.focus = null;
  }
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
  d.innerHTML = '<button type="button" class="dclose" data-act="close" aria-label="close">' + icon("x") + "</button>" +
    "<h2>" + esc(r.name) + "</h2>" +
    '<div class="drawer-state">' + stChip(r.state) + "<span>" + esc(why(r)) + "</span></div>" +
    detailInner(r);
}

function focusJson() {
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
  if (S.sel) return { verb: "status", machine: machineRow(rowByName(S.sel)) };
  return {
    verb: "status",
    /* the same two sentences the fleet screen shows, so the envelope and
     * the screen cannot tell the user different stories */
    summary: fleetSummary(),
    next: fleetNext().text,
    machines: rows().map(machineRow),
    orphans: M.orphans,
    checks: fleetChecks()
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
  /* the live region lives in the shell, so the line it holds has to go when
   * the live screen does. an empty region still counts as present, so the
   * next line that lands in it is a change, and a screen reader speaks it. */
  if (S.screen !== "live") {
    var st = document.querySelector('[data-live="chatstatus"]');
    if (st) st.textContent = "";
  }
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
  if (act === "goto") {
    /* A jump names the thing it points at. The target is marked once, so
     * the eye lands on it and the mark does not linger. */
    S.screen = el.getAttribute("data-screen");
    S.sel = null;
    S.focus = el.getAttribute("data-focus");
    log("go", S.screen + (S.focus ? " / " + S.focus : ""));
  } else if (act === "screen") {
    S.screen = el.getAttribute("data-id");
    S.sel = null;
    S.focus = null;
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
  } else if (act === "component-remove") {
    removeComponent(el.getAttribute("data-component"));
  } else if (act === "stack-toggle") {
    var st = stackByName(el.getAttribute("data-stack"));
    if (st) stackToggle(st);
  } else if (act === "stack-remove") {
    var sr = stackByName(el.getAttribute("data-stack"));
    if (sr) removeStack(sr);
  } else if (act === "stack-component-remove") {
    var sc = stackByName(el.getAttribute("data-stack"));
    if (sc) stackRemoveComponent(sc, el.getAttribute("data-component"));
  } else if (act === "stack-client-remove") {
    var scl = stackByName(el.getAttribute("data-stack"));
    if (scl) stackRemoveClient(scl, el.getAttribute("data-client"));
  } else if (act === "stack-member-remove") {
    var sm = stackByName(el.getAttribute("data-stack"));
    if (sm) stackRemoveMember(sm, el.getAttribute("data-member"));
  }
  render();
});

document.addEventListener("submit", function (ev) {
  var f = ev.target && ev.target.closest ? ev.target.closest("[data-form]") : null;
  if (!f) return;
  ev.preventDefault();
  var kind = f.getAttribute("data-form");
  if (kind === "create-machine") createMachine(f);
  else if (kind === "add-component") addComponent(f);
  else if (kind === "add-stack") addStack(f);
  else if (kind === "add-stack-member") addStackMember(f);
});

/* A form's draft is captured as you type, not at render time: a render-time
 * read would lag one rebuild behind, and it would also recapture the
 * submitted values after a successful submit cleared them. */
function syncDraft(f) {
  var kind = f.getAttribute("data-form");
  if (kind === "create-machine") {
    S.mnew = {
      name: f.elements.name.value,
      origin: f.elements.origin.value,
      runtime: f.elements.runtime.value
    };
  } else if (kind === "add-component") {
    S.cnew = { name: f.elements.name.value, kind: f.elements.kind.value };
  } else if (kind === "add-stack") {
    S.snew = {
      name: f.elements.name.value,
      version: f.elements.version.value,
      origin: f.elements.origin.value
    };
  } else if (kind === "add-stack-member") {
    S.memnew[f.getAttribute("data-stack")] = f.elements.member.value;
  }
}

document.addEventListener("input", function (ev) {
  var f = ev.target && ev.target.closest ? ev.target.closest("[data-form]") : null;
  if (!f) return;
  syncDraft(f);
});

/* A dropdown that changes the config. The change event is the one that
 * carries a select, so the draft is read from here too. */
document.addEventListener("change", function (ev) {
  var form = ev.target && ev.target.closest ? ev.target.closest("[data-form]") : null;
  if (form) syncDraft(form);
  var el = ev.target && ev.target.closest ? ev.target.closest("[data-change]") : null;
  if (!el) return;
  var what = el.getAttribute("data-change");
  if (what === "component-kind") {
    var name = el.getAttribute("data-component");
    M.componentAxis.forEach(function (c) { if (c.name === name) c.kind = el.value; });
    /* A stack can only name an agent as its default agent, so a component
     * that stops being one leaves the stacks that used it with no agent. */
    if (el.value !== "agent") {
      M.stacks.forEach(function (s) {
        if (s.default_agent === name) stackSetAgent(s, null);
      });
      /* A machine that stands on its own keeps its own default agent, so it
       * loses it too when the component stops being an agent. */
      M.machines.forEach(function (m) {
        if (m.default_agent === name) m.default_agent = null;
      });
    }
    log("config", name + " is now a " + el.value + " component");
  } else if (what === "stack-add-component") {
    var sa = stackByName(el.getAttribute("data-stack"));
    if (sa && el.value) {
      stackAddComponent(sa, el.value);
      log("stack", sa.name + " now asks for " + el.value);
    }
  } else if (what === "stack-add-client") {
    var sb = stackByName(el.getAttribute("data-stack"));
    if (sb && el.value) {
      stackAddClient(sb, el.value);
      log("stack", sb.name + " now names the client " + el.value);
    }
  } else if (what === "stack-agent") {
    var sg = stackByName(el.getAttribute("data-stack"));
    if (sg) {
      stackSetAgent(sg, el.value);
      log("stack", sg.name + " default agent is " + (el.value || "none"));
    }
  } else {
    return;
  }
  var back = focusSelector(el);
  render();
  /* The render replaces the whole surface, so the control that was just
   * changed loses the keyboard focus. Put it back where it was. */
  if (back) {
    var again = document.querySelector(back);
    if (again) again.focus();
  }
});

/* A selector that finds the same control again after a render. */
function focusSelector(el) {
  if (!el) return null;
  var attrs = ["data-change", "data-act", "data-component", "data-stack", "data-client",
    "data-member", "data-name", "data-machine", "data-to", "data-id"];
  var sel = attrs.filter(function (a) { return el.getAttribute(a) !== null; })
    .map(function (a) {
      var v = el.getAttribute(a).replace(/\\/g, "\\\\").replace(/"/g, '\\"');
      return "[" + a + '="' + v + '"]';
    });
  return sel.length ? sel.join("") : null;
}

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
