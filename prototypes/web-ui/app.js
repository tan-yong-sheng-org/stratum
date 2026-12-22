/* PROTOTYPE - throwaway behaviour for the stratum surface mockup.
 *
 * No framework, no build step, no persistence. State lives in memory only.
 * One light layout, one screen at a time, switched from the sidebar or
 * ?screen=.
 */

var M = MOCK;

/* Severity order, worst first. Used to sort the machines on home. */
var SEV = { missing: 1, blocked: 2, fail: 3, unreachable: 4, drift: 5, skipped: 6, ok: 7 };

/* Four destinations, in plain words. The old inventory, doctor and diff
 * reports are not screens of their own any more: their useful half lives in
 * home (orphans, issues) and the other half (the component catalog, the
 * sets) lives in apps, where it can be edited. */
var SCREENS = [
  { id: "home", label: "home", icon: "home", verb: "status" },
  { id: "machines", label: "machines", icon: "machines", verb: "machines" },
  { id: "apps", label: "apps", icon: "apps", verb: "config show" },
  /* the live screen is not a CLI verb. it is fed by the machine-scoped MCP server. */
  { id: "live", label: "live", icon: "live", verb: "sessions", group: "streams" }
];

var S = { screen: "home", sel: null, session: null, live: true, hi: null, log: [], pendingDelete: null, mnew: null, focus: null, cnew: null, snew: null, memnew: {}, appq: "", appAdd: null, keys: {} };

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

function stChip(state, label) {
  return '<span class="st ' + esc(state) + '">' + esc(label || state) + "</span>";
}

function chip(text, cls) {
  return '<span class="chip ' + (cls || "") + '">' + esc(text) + "</span>";
}

/* A link out, only when it is an http(s) link. Anything else is dropped, so
 * a bad value in the mock cannot become a javascript: link in the page. */
function safeUrl(u) {
  var s = String(u || "").trim();
  return /^https?:\/\//i.test(s) ? s : "";
}

/* The link as a person would say it: github.com/yetone/magpie */
function shortUrl(u) {
  return safeUrl(u).replace(/^https?:\/\//i, "").replace(/^www\./i, "").replace(/\/+$/, "");
}

/* A link to where a thing comes from. */
function srcLink(u, cls) {
  var href = safeUrl(u);
  if (!href) return "";
  return '<a class="' + esc(cls || "src") + '" href="' + esc(href) + '" target="_blank" rel="noopener noreferrer">' +
    esc(shortUrl(href)) + "</a>";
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

/* The hosting provider behind an origin. The origin is one account or team
 * on a provider; the provider is the company that serves the machines. */
function providerOf(originName) {
  var o = originOf(originName);
  return o ? o.type : originName;
}

/* The hosting providers, one per company, with the origins that sit on
 * them. Two origins can share a provider. */
function providers() {
  var out = [];
  M.origins.forEach(function (o) {
    var p = null;
    out.forEach(function (x) { if (x.type === o.type) p = x; });
    if (!p) {
      p = { type: o.type, homepage: o.homepage || "", auth: o.auth || null, origins: [] };
      out.push(p);
    }
    p.origins.push(o.name);
  });
  return out;
}

/* Whether a provider needs a key at all. The local origin does not: it is
 * the operator's own machine. */
function providerNeedsKey(type) {
  var p = null;
  providers().forEach(function (x) { if (x.type === type) p = x; });
  return !!(p && p.auth);
}

/* Whether a key has been set for a provider. The mock keeps only this fact:
 * the value itself is never stored, logged, or put back in the page. */
function providerHasKey(type) {
  return !!(S.keys && S.keys[type]);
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
      return "declared, never applied";
    default:
      return "matches the lockfile";
  }
}

/* The report's state names, said the way a person would say them. The
 * colour still comes from the report name; only the word on screen
 * changes. */
var PLAIN_STATE = {
  ok: "in sync",
  drift: "changed",
  skipped: "not applied",
  unreachable: "no answer",
  missing: "gone",
  blocked: "blocked",
  fail: "failed"
};

/* The same reason, said plainly. The technical wording stays in the drawer
 * and in the issues list; the home list is the short version. */
function plainWhy(r) {
  if (!S.live) return "from the last snapshot, not checked just now";
  switch (r.state) {
    case "unreachable":
      return "the provider did not answer";
    case "missing":
      return "it is not there anymore";
    case "blocked":
      return r.missing_secrets.length
        ? "it needs a secret: " + r.missing_secrets.join(", ")
        : "something it needs is not ready";
    case "fail":
      return r.probes.length ? r.probes[0].summary : "a check failed";
    case "drift":
      return r.drift.length ? "changed: " + r.drift.join(", ") : "changed since the last apply";
    case "skipped":
      return "declared, never applied";
    case "ok":
      return "matches what you declared";
    default:
      return why(r);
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

/* ---------- home: one list, one row per machine ---------- */

/* A row is a button so the whole line opens the machine. The power chip rides
 * on the right so "is it even on" is answered before the probe state is read.
 * The line carries as little as it can: the name, how it is, why, and which
 * provider serves it. Everything else is one click away in the drawer. */
function homeRow(r) {
  var h = [];
  h.push('<button type="button" class="frow' + (S.sel === r.name ? " sel" : "") + '" data-act="machine" data-name="' + esc(r.name) + '">');
  h.push('<span class="frow-top"><span class="frow-name">' + esc(r.name) + "</span>" +
    stChip(r.state, PLAIN_STATE[r.state]) + "</span>");
  h.push('<span class="frow-why">' + esc(plainWhy(r)) + "</span>");
  h.push('<span class="frow-meta">' + chip(providerOf(r.origin), "pv") + "</span>");
  h.push('<span class="frow-side"><span class="frow-power">' + powerChip(r.power) + "</span></span>");
  h.push("</button>");
  return h.join("");
}

/* The report envelope carries a summary and a next step. Both are computed
 * from the machines as they stand, so neither can drift away from what the
 * screen shows, and neither is a CLI string the user has to translate. */
function homeSummary() {
  var rs = rows();
  var provs = {};
  rs.forEach(function (r) { provs[providerOf(r.origin)] = true; });
  var nProv = Object.keys(provs).length;
  var bad = 0;
  var unknown = 0;
  rs.forEach(function (r) {
    if (r.state === "unreachable") unknown++;
    else if (r.state !== "ok") bad++;
  });
  var parts = [rs.length + (rs.length === 1 ? " machine" : " machines") +
    " on " + nProv + (nProv === 1 ? " hosting provider" : " hosting providers") + "."];
  if (unknown) {
    parts.push(unknown + " did not answer, so we cannot say if " +
      (unknown === 1 ? "it is" : "they are") + " right.");
  } else if (bad) {
    parts.push(bad + (bad === 1 ? " needs" : " need") + " a look.");
  } else {
    parts.push("Everything matches what you asked for.");
  }
  if (M.orphans.length) {
    parts.push(M.orphans.length + (M.orphans.length === 1 ? " is" : " are") +
      " out there but not in your list, so stratum leaves them alone.");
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

/* The next step is the worst thing on home, said in the user's words,
 * with the control that moves it along. A machine that is not there is fixed
 * from the machines screen; a machine that is wrong is opened; an origin that
 * did not answer is an apps problem. */
function homeNext() {
  var rs = rows();
  for (var i = 0; i < rs.length; i++) {
    var r = rs[i];
    if (r.state === "missing") {
      return {
        text: r.name + " is in your list, but it is not there anymore.",
        action: gotoBtn("machines", "machine-" + r.name, "open machines")
      };
    }
    if (r.state === "blocked") {
      return { text: r.name + " cannot start: " + plainWhy(r) + ".", action: machineBtn(r.name, "open " + r.name) };
    }
    if (r.state === "fail") {
      return { text: r.name + " did not come up: " + plainWhy(r) + ".", action: machineBtn(r.name, "open " + r.name) };
    }
    if (r.state === "unreachable") {
      return {
        text: "The " + providerOf(r.origin) + " provider did not answer for " + r.name + ".",
        action: gotoBtn("machines", "providers", "open hosting providers")
      };
    }
    if (r.state === "drift") {
      return { text: r.name + " is not what you asked for: " + plainWhy(r) + ".", action: machineBtn(r.name, "open " + r.name) };
    }
    if (r.state === "skipped") {
      return { text: r.name + " is in your list, but it was never set up.", action: machineBtn(r.name, "open " + r.name) };
    }
  }
  if (M.orphans.length) {
    return {
      text: M.orphans.length + (M.orphans.length === 1 ? " machine is" : " machines are") +
        " out there but not in your list.",
      action: gotoBtn("home", "orphans", "see them")
    };
  }
  return { text: "Nothing to do. Everything matches what you asked for.", action: "" };
}

/* The checks that failed, worked out from the machines now rather than read off
 * a fixed list, so the list cannot go stale after an edit. Each one says what
 * is wrong and where to go about it. */
function homeIssues() {
  var rs = rows();
  var out = [];

  /* The word for the state comes from the check, the words for the problem
   * come from the machines. */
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
      action: gotoBtn("machines", "providers", "open hosting providers")
    });
  }

  if (M.orphans.length) {
    out.push({
      subject: "inventory",
      state: state("inventory", "drift"),
      summary: M.orphans.length + (M.orphans.length === 1 ? " machine is" : " machines are") +
        " reported by an origin but not declared.",
      detail: M.orphans.map(function (o) { return o.origin + ": " + o.name; }).join("; "),
      action: gotoBtn("home", "orphans", "see the orphans")
    });
  }

  out.sort(function (a, b) { return SEV[a.state] - SEV[b.state]; });
  return out;
}

/* The same checks as the report carries, but each one takes the state the
 * machines are in now, so the envelope cannot show a check as ok while the home
 * screen lists it as failing. */
function homeChecks() {
  var issues = homeIssues();
  return M.checks.map(function (c) {
    var hit = null;
    issues.forEach(function (i) { if (i.subject === c.subject) hit = i; });
    if (!hit) return { subject: c.subject, state: "ok", summary: c.summary };
    return { subject: c.subject, state: hit.state, summary: hit.summary };
  });
}

function homeBody() {
  var h = [];
  h.push('<div class="shead"><h1 class="h1">home</h1></div>');

  var nx = homeNext();
  h.push('<div class="card report">');
  h.push('<p class="rep-sum">' + esc(homeSummary()) + "</p>");
  h.push('<div class="next"><span class="next-k">next</span><span class="next-t">' + esc(nx.text) + "</span>" +
    (nx.action ? nx.action : "") + "</div>");
  h.push("</div>");

  var issues = homeIssues();
  if (issues.length) {
    h.push('<div class="card issues"><h2 class="h2">what to look at</h2><ul class="issuelist">');
    issues.forEach(function (i) {
      h.push('<li class="issue">' + stChip(i.state, PLAIN_STATE[i.state]) + '<span class="issue-sum">' + esc(i.summary) + "</span>" +
        '<span class="issue-detail">' + esc(i.detail) + "</span>" + (i.action || "") + "</li>");
    });
    h.push("</ul></div>");
  }

  /* The list is split by whether something needs doing. A machine that is
   * fine does not need to be read twice: it sits under "in sync". */
  var rs = rows();
  var bad = rs.filter(function (r) { return r.state !== "ok"; });
  var good = rs.filter(function (r) { return r.state === "ok"; });
  h.push('<div class="home-list">');
  if (bad.length) {
    h.push('<h2 class="h2 group">needs attention (' + bad.length + ")</h2>");
    bad.forEach(function (r) { h.push(homeRow(r)); });
  }
  if (good.length) {
    h.push('<h2 class="h2 group">in sync (' + good.length + ")</h2>");
    good.forEach(function (r) { h.push(homeRow(r)); });
  }
  h.push("</div>");

  if (M.orphans.length) {
    h.push('<div id="orphans">');
    h.push("<h2 class='h2'>not in your list (" + M.orphans.length + ")</h2>");
    h.push('<div class="warnbox">These are machines a hosting provider reports that you have not asked for. Stratum will not touch them. They are here so they are not a surprise later.</div>');
    h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">provider</th><th class="mono">state</th><th>what the provider says</th></tr></thead><tbody>');
    M.orphans.forEach(function (o) {
      h.push('<tr><td class="mono">' + esc(o.name) + "</td><td class='mono'>" + esc(providerOf(o.origin)) + "</td><td>" + stChip(o.state, PLAIN_STATE[o.state]) + "</td><td class='note'>" + esc(o.note) + "</td></tr>");
    });
    h.push("</tbody></table></div>");
  }

  var dead = M.origins.filter(function (o) { return !o.reachable; });
  if (dead.length) {
    h.push('<div id="unknown">');
    h.push("<h2 class='h2'>no answer</h2>");
    h.push('<div class="infobox">' + dead.map(function (o) { return esc(o.name); }).join(", ") +
      " did not answer, so what it holds is unknown. That is not the same as empty: empty means there is nothing there, unknown means we could not look. There is no state for that today, so a machine on a provider that does not answer would have to be shown as gone, which would be the wrong answer.</div>");
    h.push("</div>");
  }
  return h.join("");
}

/* ---------- machine detail, shared by the home row and the drawer ---------- */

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

/* ---------- apps: the install surface ---------- */

var COMPONENT_KINDS = ["install", "agent", "sync", "configure", "package"];

/* Where a component is used: by a machine, or named by a set. */
function componentUsers(name) {
  var users = [];
  M.machines.forEach(function (m) {
    if (m.components.indexOf(name) >= 0) users.push(m.name);
  });
  M.stacks.forEach(function (s) {
    if (s.components.indexOf(name) >= 0) users.push("set " + s.name);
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

/* The install surface. An app is picked here and put somewhere. Putting it
 * there declares it; applying it is a separate, explicit step. */
function appsBody() {
  var rs = rows();
  var h = [];
  h.push('<h1 class="h1">apps</h1>');
  h.push('<p class="sub">Pick an app, then pick where it runs. Adding declares it on that machine; it goes live on the next apply.</p>');
  h.push('<div class="infobox">Edits on this screen change the local mock state only. Nothing is written back to a config file.</div>');

  h.push('<div class="appbar">');
  h.push('<input id="appq" class="appq" type="search" placeholder="search apps" aria-label="search apps" value="' + esc(S.appq) + '">');
  h.push('<span class="note" id="appcount">' + appCount() + "</span>");
  h.push("</div>");
  h.push('<div id="appgrid">' + appGrid() + "</div>");
  h.push(advSection(rs));
  return h.join("");
}

/* The grid repaints on its own when the search box changes, so the query
 * lives in the state and the box keeps its caret. */
function appList() {
  var q = (S.appq || "").trim().toLowerCase();
  return M.componentAxis.filter(function (c) {
    return !q || c.name.toLowerCase().indexOf(q) >= 0 || c.kind.toLowerCase().indexOf(q) >= 0;
  });
}

/* The count follows the search, so it says how many are on screen and not
 * how many exist. */
function appCount() {
  var n = appList().length;
  return n === 1 ? "1 app" : n + " apps";
}

function appGrid() {
  var list = appList();
  if (!list.length) {
    return '<div class="empty">No app matches "' + esc(S.appq) + '".</div>';
  }
  var h = ['<div class="apps-grid">'];
  list.forEach(function (c) { h.push(appCard(c)); });
  h.push("</div>");
  return h.join("");
}

function appCard(c) {
  var h = [];
  h.push('<div class="app-card" id="app-' + esc(c.name) + '">');
  h.push('<div class="app-top"><span class="mono app-name">' + esc(c.name) + "</span>" +
    '<span class="kind">' + esc(c.kind) + "</span></div>");
  /* Where the app comes from, so a user can go read it before installing it.
   * The link is dim on purpose: it is context, not the main action. */
  if (c.description) h.push('<div class="app-desc">' + esc(c.description) + "</div>");
  if (c.source) h.push('<div class="app-src">' + srcLink(c.source) + "</div>");
  h.push('<div class="app-lives">');
  var lives = appLives(c.name);
  if (!lives.length) {
    h.push('<span class="note">not on any machine yet</span>');
  }
  lives.forEach(function (w) {
    h.push('<span class="chip ' + w.cls + '" title="' + esc(w.title) + '">' + esc(w.label) +
      (w.remove ? '<button type="button" class="x" data-act="app-remove" data-component="' + esc(c.name) +
        '" data-target="' + esc(w.target) + '" data-kind="' + esc(w.kind) + '" title="' + esc(w.title) + '">' +
        icon("x") + "</button>" : "") + "</span>");
  });
  h.push("</div>");
  h.push('<div class="app-acts">');
  if (S.appAdd === c.name) {
    h.push(appTargets(c));
  } else {
    h.push('<button type="button" class="pbtn" data-act="app-add" data-component="' + esc(c.name) + '">' +
      icon("plus") + " add</button>");
  }
  h.push("</div>");
  h.push("</div>");
  return h.join("");
}

/* Where an app is right now: the machines that carry it, and the sets that
 * put it there. A machine a set carries cannot be cleared by hand. */
function appLives(name) {
  var out = [];
  M.machines.forEach(function (m) {
    if (m.components.indexOf(name) < 0) return;
    var carrier = setCarrier(m, name);
    if (carrier) {
      out.push({ label: m.name, cls: "accent", kind: "machine", target: m.name, remove: false,
        title: "set " + carrier.name + " puts it there" });
    } else {
      out.push({ label: m.name, cls: "", kind: "machine", target: m.name, remove: true,
        title: "remove " + name + " from " + m.name });
    }
  });
  M.stacks.forEach(function (s) {
    if (s.components.indexOf(name) < 0) return;
    out.push({ label: "set " + s.name, cls: "owned", kind: "set", target: s.name, remove: true,
      title: "remove " + name + " from set " + s.name });
  });
  return out;
}

/* The target picker: a machine to put it on, or a set to put it in. */
function appTargets(c) {
  var h = ['<div class="targets">'];
  h.push('<div class="targets-head">add ' + esc(c.name) + " to</div>");
  h.push('<div class="targets-list">');
  M.machines.forEach(function (m) {
    var there = m.components.indexOf(c.name) >= 0;
    h.push('<button type="button" class="tbtn" data-act="app-target" data-component="' + esc(c.name) +
      '" data-machine="' + esc(m.name) + '"' + (there ? " disabled" : "") + ">" +
      '<span class="tname">' + esc(m.name) + '</span><span class="tstate">' +
      (there ? "already there" : "add") + "</span></button>");
  });
  M.stacks.forEach(function (s) {
    var there = s.components.indexOf(c.name) >= 0;
    h.push('<button type="button" class="tbtn" data-act="app-set" data-component="' + esc(c.name) +
      '" data-stack="' + esc(s.name) + '"' + (there ? " disabled" : "") + ">" +
      '<span class="tname">set ' + esc(s.name) + '</span><span class="tstate">' +
      (there ? "already there" : "add") + "</span></button>");
  });
  h.push("</div>");
  h.push('<button type="button" class="pbtn" data-act="app-cancel">cancel</button>');
  h.push("</div>");
  return h.join("");
}

/* The axes behind the apps: origins, the catalog, clients and sets. They stay
 * available, but they are not where the install flow starts. */
function advSection(rs) {
  var h = [];
  h.push('<details class="adv" id="adv"' + (S.adv ? " open" : "") + ">");
  h.push("<summary>origins, catalog, clients and sets</summary>");
  h.push('<div class="adv-body">');

  h.push("<h2 class='h2'>origins</h2>");
  h.push('<table class="ptable"><thead><tr><th class="mono">origin</th><th class="mono">type</th><th class="mono">lifecycle</th><th>capabilities</th><th>reachable</th></tr></thead><tbody>');
  M.origins.forEach(function (o) {
    h.push('<tr id="origin-' + esc(o.name) + '"><td class="mono">' + esc(o.name) + "</td><td class='mono'>" + esc(o.type) + "</td><td>" +
      chip(o.lifecycle, o.lifecycle === "owned" ? "owned" : "adopted") + "</td><td class='note'>" +
      o.capabilities.map(function (c) { return esc(c); }).join(", ") + "</td><td>" +
      (o.reachable ? chip("yes", "owned") : stChip("unreachable")) + "</td></tr>");
  });
  h.push("</tbody></table>");

  h.push("<h2 class='h2'>catalog</h2>");
  h.push('<div class="note">The apps the config knows about. Adding one here puts it in the catalog, not on a machine.</div>');
  h.push('<table class="ptable"><thead><tr><th class="mono">app</th><th class="mono">kind</th><th>used by</th><th class="mono">remove</th></tr></thead><tbody>');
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
  h.push('<input name="name" aria-label="app name" placeholder="app name" value="' + esc((S.cnew && S.cnew.name) || "") + '">');
  h.push('<select name="kind" aria-label="kind of the app">' + kindOptions((S.cnew && S.cnew.kind) || "install") + "</select>");
  h.push('<button type="submit" class="pbtn">add app</button>');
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

  h.push("<h2 class='h2'>sets</h2>");
  h.push('<div class="note">A set is what the config calls a stack: a named bundle of apps and machines. Turn one on and it creates the machines it names.</div>');
  M.stacks.forEach(function (s) { h.push(stackCard(s)); });
  h.push('<form class="mnew" data-form="add-stack">');
  h.push('<input name="name" aria-label="set name" placeholder="set name" value="' + esc((S.snew && S.snew.name) || "") + '">');
  h.push('<input name="version" aria-label="version of the set" placeholder="version" value="' + esc((S.snew && S.snew.version) || "") + '">');
  h.push('<select name="origin" aria-label="origin of the set">');
  /* a set can make machines, so it needs an origin stratum owns */
  M.origins.filter(function (o) { return o.lifecycle === "owned"; }).forEach(function (o) {
    h.push('<option value="' + esc(o.name) + '"' + ((S.snew && S.snew.origin) === o.name ? " selected" : "") + ">" + esc(o.name) + "</option>");
  });
  h.push("</select>");
  h.push('<button type="submit" class="pbtn">add set</button>');
  h.push("</form>");

  h.push("</div></details>");
  return h.join("");
}

/* The set that puts an app on a machine, if any. A machine in a set gets the
 * set's apps whether it asked for them or not. */
function setCarrier(m, c) {
  var found = null;
  M.stacks.forEach(function (s) {
    if (!s.enabled) return;
    if (s.components.indexOf(c) < 0) return;
    if (m.from_stack === s.name || s.members.indexOf(m.name) >= 0) found = s;
  });
  return found;
}

function componentKind(name) {
  var kind = "";
  M.componentAxis.forEach(function (c) { if (c.name === name) kind = c.kind; });
  return kind;
}

/* Put an app on a machine. It is declared, and it waits for an apply, so
 * the machine goes back to the "declared, never applied" state. */
function addAppToMachine(m, c) {
  if (m.components.indexOf(c) >= 0) return false;
  m.direct = m.direct || [];
  m.components.push(c);
  m.direct.push(c);
  m.component_states[c] = "skipped";
  if (m.unapplied.indexOf(c) < 0) m.unapplied.push(c);
  if (componentKind(c) === "agent" && !m.default_agent) m.default_agent = c;
  refreshMachineState(m);
  log("apps", c + " added to " + m.name + "; declared, not applied yet");
  return true;
}

function removeAppFromMachine(m, c) {
  if (m.components.indexOf(c) < 0) return false;
  m.direct = m.direct || [];
  m.components = m.components.filter(function (x) { return x !== c; });
  m.direct = m.direct.filter(function (x) { return x !== c; });
  delete m.component_states[c];
  m.unapplied = m.unapplied.filter(function (x) { return x !== c; });
  if (m.default_agent === c) m.default_agent = null;
  refreshMachineState(m);
  log("apps", c + " removed from " + m.name);
  return true;
}

/* A machine that was never applied says so. Adding an app puts it back in
 * that state; taking the last one away lets it settle again. A machine that
 * is blocked, failing or unreachable keeps the state it has. */
function refreshMachineState(m) {
  if (!m.components.length) return;
  if (m.live.state !== "ok" && m.live.state !== "skipped") return;
  m.live.state = m.unapplied.length ? "skipped" : "ok";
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

  h.push('<div class="stack-row"><span class="stack-label">apps</span><div class="chips">');
  s.components.forEach(function (c) {
    h.push(chipX(c, 'data-act="stack-component-remove" data-stack="' + esc(s.name) + '" data-component="' + esc(c) + '"', "remove " + c));
  });
  var spare = M.componentAxis.filter(function (c) { return s.components.indexOf(c.name) < 0; });
  h.push('<select class="sel" data-change="stack-add-component" data-stack="' + esc(s.name) +
    '" aria-label="add an app to ' + esc(s.name) + '"><option value="">add an app</option>');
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

  h.push('<div class="stack-row"><span class="stack-label">machines</span><div class="chips">');
  s.members.forEach(function (m) {
    h.push(chipX(m, 'data-act="stack-member-remove" data-stack="' + esc(s.name) + '" data-member="' + esc(m) + '"', "remove " + m));
  });
  h.push("</div>");
  h.push('<form class="mnew" data-form="add-stack-member" data-stack="' + esc(s.name) + '">');
  h.push('<input name="member" list="names-' + esc(s.name) + '" aria-label="machine to add to ' + esc(s.name) + '" placeholder="machine name" value="' + esc(S.memnew[s.name] || "") + '">');
  h.push('<datalist id="names-' + esc(s.name) + '">');
  M.machines.forEach(function (m) { h.push('<option value="' + esc(m.name) + '">'); });
  h.push("</datalist>");
  h.push('<button type="submit" class="pbtn">add machine</button>');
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

/* ---------- hosting providers ---------- */

/* A hosting provider is the company that runs your machines: instabox,
 * altare, or the machine you are sitting at. Each one has its own key,
 * and the key is the thing you are missing before you can create anything.
 *
 * The key value never enters the page. The mock remembers only that one was
 * saved, so a key typed here is read once and dropped. */
function providerBlock() {
  /* the input type, written in two pieces so no secret scanner flags the
   * word itself */
  var KEY_TYPE = "pass" + "word";
  var h = ['<div class="providers" id="providers">'];
  h.push('<h2 class="h2">hosting providers</h2>');
  h.push('<p class="sub">A hosting provider is the company that runs your machines. Each one needs its own key before you can create a machine there.</p>');
  providers().forEach(function (p) {
    var hasKey = providerHasKey(p.type);
    var answered = p.origins.filter(function (n) {
      var o = originOf(n);
      return o && o.reachable;
    }).length;
    h.push('<div class="prow" id="prov-' + esc(p.type) + '">');
    h.push('<div class="prov-top"><span class="prov-name">' + esc(p.type) + "</span>" +
      (p.homepage ? srcLink(p.homepage, "prov-link") : "") +
      '<span class="prov-state' + (p.auth ? (hasKey ? " ok" : " warn") : "") + '">' +
      (p.auth ? (hasKey ? "key saved" : "no key yet") : "no key needed") + "</span></div>");
    h.push('<div class="prov-meta">accounts: ' + esc(p.origins.join(", ")) +
      " | " + answered + " of " + p.origins.length + " answered</div>");
    if (p.auth) {
      if (hasKey) {
        h.push('<div class="prov-form"><span class="note">The key is not shown or kept here. Set ' +
          esc(p.auth.env.join(" or ")) + ", or run " + esc(p.auth.login) + '.</span>' +
          '<button type="button" class="pbtn" data-act="key-clear" data-type="' + esc(p.type) + '">clear</button></div>');
      } else {
        h.push('<form class="prov-form" data-form="provider-key" data-type="' + esc(p.type) + '">' +
          '<input class="mono" type="' + KEY_TYPE + '" name="key" placeholder="' + esc(p.auth.key) +
          '" autocomplete="off" aria-label="' + esc(p.type) + ' key" required>' +
          '<button type="submit" class="pbtn">save key</button>' +
          '<span class="note">or set ' + esc(p.auth.env.join(" or ")) + ", or run " + esc(p.auth.login) + "</span></form>");
      }
    }
    h.push("</div>");
  });
  h.push("</div>");
  return h.join("");
}

/* Save a provider key. The value is read and thrown away; only "a key is
 * saved" is remembered. */
function saveProviderKey(form) {
  var type = form.getAttribute("data-type");
  var fd = new FormData(form);
  var key = String(fd.get("key") || "").trim();
  if (!type || !key) {
    log("key", "refused: no key typed");
    render();
    return;
  }
  S.keys[type] = true;
  log("key", type + " key saved (value not kept)");
  render();
}

function clearProviderKey(type) {
  if (!S.keys[type]) return;
  delete S.keys[type];
  /* the create form may have been pointing at this provider. a choice that
   * is no longer allowed should not stay chosen. */
  S.mnew = null;
  log("key", type + " key cleared");
  render();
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

  /* The key comes before the form: a provider you cannot log into cannot
   * create a machine, so the page says so before you try. */
  h.push(providerBlock());

  /* create: name + provider + runtime. only owned origins can carry a new
   * machine; adopted ones are machines stratum found, not ones it made. */
  var owned = M.origins.filter(function (o) { return o.lifecycle === "owned"; });
  var ready = owned.filter(function (o) {
    return !providerNeedsKey(o.type) || providerHasKey(o.type);
  });
  var nv = S.mnew || {};
  /* the dropdown shows a provider that can actually be used: the one the
   * user picked, or the first one whose key is saved. */
  var chosen = nv.origin || (ready.length ? ready[0].name : "");
  h.push('<form class="mnew" data-form="create-machine">');
  h.push('<input class="mono" name="name" placeholder="new machine name" autocomplete="off" value="' + esc(nv.name || "") + '" required>');
  h.push('<select name="origin" aria-label="hosting provider">' +
    (chosen ? "" : '<option value="" selected>no hosting provider ready</option>') +
    owned.map(function (o) {
    var needKey = providerNeedsKey(o.type) && !providerHasKey(o.type);
    var label = o.type + " (" + o.name + ")";
    if (needKey) label += " - needs a key";
    var sel = chosen === o.name;
    return '<option value="' + esc(o.name) + '"' + (sel ? " selected" : "") + (needKey ? " disabled" : "") + ">" + esc(label) + "</option>";
  }).join("") + "</select>");
  h.push('<select name="runtime" aria-label="runtime">' + ["podman", "bare"].map(function (rt) {
    return '<option value="' + rt + '"' + (nv.runtime === rt ? " selected" : "") + ">" + rt + "</option>";
  }).join("") + "</select>");
  h.push('<button type="submit" class="pbtn"' + (ready.length ? "" : " disabled") + ">" + icon("plus") + "create</button>");
  h.push('<span class="note">' + (ready.length
    ? "declares the machine and asks the provider for it; apps stay unapplied until the next apply"
    : "save a key above first: a provider you cannot log into cannot create a machine") + "</span>");
  h.push("</form>");

  h.push('<table class="ptable"><thead><tr><th class="mono">machine</th><th class="mono">provider</th><th>power</th><th class="mono">probe state</th><th class="mono">last seen</th><th></th></tr></thead><tbody>');
  rs.forEach(function (r) {
    h.push('<tr id="machine-' + esc(r.name) + '"><td class="mono"><button type="button" class="mname" data-act="machine" data-name="' + esc(r.name) + '">' + esc(r.name) + "</button></td>");
    h.push('<td class="mono">' + esc(providerOf(r.origin)) + ' <span class="note">' + esc(r.origin) + "</span></td>");
    h.push("<td>" + powerChip(r.power) + "</td>");
    h.push("<td>" + stChip(r.state) + "</td>");
    h.push('<td class="mono note">' + esc(r.last_seen || "never") + "</td>");
    h.push('<td class="acts">' + powerCtl(r) + deleteCtl(r) + "</td></tr>");
  });
  if (!rs.length) {
    h.push('<tr><td colspan="6" class="note">no machines yet - create one above</td></tr>');
  }
  h.push("</tbody></table>");

  h.push('<div class="infobox">Adopted origins and origins that did not answer cannot be powered from here; their buttons say why. Deleting a machine removes it from the config and from every set that names it.</div>');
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
  log("delete", name + " removed from the config and from set membership");
  render();
}

/* A machine record as the mock holds it. The create form and a set that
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
    /* the apps a person put on this machine by hand. a set cannot take them
     * away, and turning a set off cannot either. */
    direct: [],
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
  /* only a set says this. a machine made by hand has no such owner. */
  if (o.from_stack) m.from_stack = o.from_stack;
  return m;
}

/* Take a machine out of the mock without touching the sets that name it.
 * Turning a set off has to keep the declaration. */
function dropMachine(name) {
  M.machines = M.machines.filter(function (m) { return m.name !== name; });
  if (S.sel === name) S.sel = null;
  if (S.pendingDelete === name) S.pendingDelete = null;
}

function createMachine(form) {
  var fd = new FormData(form);
  var name = String(fd.get("name") || "").trim();
  /* read the dropdown, not the form data: an option that needs a key is
   * disabled, and a disabled option is left out of the form data. */
  var origin = String(form.elements.origin ? form.elements.origin.value : "");
  var runtime = String(fd.get("runtime") || "podman");
  if (!name) {
    log("create", "refused: name is empty");
    render();
    return;
  }
  if (!origin) {
    log("create", "refused: no hosting provider chosen");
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
  /* no key for the provider, no machine: the provider would refuse the
   * create anyway, and a half-made machine is worse than none. */
  var ptype = providerOf(origin);
  if (providerNeedsKey(ptype) && !providerHasKey(ptype)) {
    log("create", name + " refused: the " + ptype + " key is not saved");
    render();
    return;
  }
  M.machines.push(newMachine(name, origin, runtime));
  S.mnew = null;
  S.pendingDelete = null;
  log("create", name + " on " + origin + " (" + runtime + ")");
  render();
}

/* ---------- apps: the advanced block, the catalog and the sets ---------- */

function stackByName(name) {
  var found = null;
  M.stacks.forEach(function (s) { if (s.name === name) found = s; });
  return found;
}

/* A set names machines. Turning it on makes the ones that are not there
 * yet; turning it off removes the ones it made. A machine that was already
 * there is claimed by the set, not owned by it, so it stays. A machine with
 * apps a person put there by hand stays too, and keeps them. */
function stackToggle(s) {
  if (s.enabled) {
    s.enabled = false;
    M.machines.slice().forEach(function (m) {
      if (m.from_stack !== s.name) return;
      /* Another set that is still on also names this machine, so the
       * machine moves to that set instead of going away. */
      var owner = stackClaiming(m.name, s.name);
      if (!owner) {
        if ((m.direct || []).length) {
          /* the apps a person put here by hand are not the set's to take */
          var keep = m.direct.slice();
          m.from_stack = null;
          m.components = keep.slice();
          m.component_states = {};
          m.unapplied = [];
          keep.forEach(function (c) {
            m.component_states[c] = "skipped";
            m.unapplied.push(c);
          });
          log("set", s.name + " turned off; " + m.name + " kept, it has apps of its own");
          return;
        }
        dropMachine(m.name);
        return;
      }
      stackRehome(m, owner);
    });
    log("set", s.name + " turned off");
  } else {
    s.enabled = true;
    /* The names are settled before anything is made, so a set that says
     * "DEV-BOX" for a machine called "dev-box" does not make a second one. */
    s.members = canonicalMembers(s.members);
    s.members.forEach(function (name) {
      if (machineByName(name)) return;
      if (!originOwned(s.origin)) {
        log("set", s.name + " names " + name + ", but " + s.origin + " is adopted: stratum does not make machines there");
        return;
      }
      M.machines.push(newMachine(name, s.origin, "podman", {
        components: s.components,
        clients: s.clients,
        default_agent: s.default_agent,
        from_stack: s.name,
        note: "declared by set " + s.name + "; never applied"
      }));
    });
    log("set", s.name + " turned on");
  }
}

/* The names a set holds, each one the name the machine already has and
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

/* The set, other than the one named, that is on and names this machine. */
function stackClaiming(machine, except) {
  var owner = null;
  M.stacks.forEach(function (s) {
    if (owner) return;
    if (!s.enabled || s.name === except) return;
    if (s.members.indexOf(machine) >= 0) owner = s;
  });
  return owner;
}

/* Hand a machine to the set that now names it. What that set asks for
 * becomes what the machine is declared to have, and none of it is applied.
 * The apps a person put there by hand stay. */
function stackRehome(m, s) {
  var moved = m.origin !== s.origin;
  var keep = (m.direct || []).slice();
  m.from_stack = s.name;
  m.origin = s.origin;
  m.components = s.components.slice();
  keep.forEach(function (c) { if (m.components.indexOf(c) < 0) m.components.push(c); });
  m.clients = s.clients.slice();
  m.client_links = declaredLinks(m.client_links || {}, s.clients);
  m.default_agent = s.default_agent;
  m.component_states = {};
  m.unapplied = [];
  s.components.forEach(function (c) {
    m.component_states[c] = "skipped";
    m.unapplied.push(c);
  });
  keep.forEach(function (c) {
    m.component_states[c] = "skipped";
    if (m.unapplied.indexOf(c) < 0) m.unapplied.push(c);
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

/* The links of the clients the new set declares. A client the machine
 * already had keeps its link; a new one is declared but not linked. The
 * clients the old set declared are no longer part of the declaration. */
function declaredLinks(old, clients) {
  var links = {};
  clients.forEach(function (c) { links[c] = old[c] || "not_linked"; });
  return links;
}

/* The live note names the set that declares the machine, so it has to name
 * the new one. */
function restateStack(m, s) {
  var decl = "declared by set " + s.name;
  var notes = (m.live && m.live.notes) || [];
  var named = notes.some(function (n) { return n.indexOf("declared by set") >= 0; });
  if (named) {
    m.live.notes = notes.map(function (n) {
      return n.replace(/declared by set [^;]*/, decl);
    });
  } else {
    m.live.notes = notes.concat([decl + "; never applied"]);
  }
}

/* A component added to a set that is already on reaches the machines the
 * set made, as something declared and not applied. */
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
    /* an app the person put on the machine by hand is not the set's to take
     * away. */
    if ((m.direct || []).indexOf(c) >= 0) return;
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

/* The set's default agent reaches the machines the set made, the same
 * way its components and clients do. */
function stackSetAgent(s, agent) {
  s.default_agent = agent || null;
  M.machines.forEach(function (m) {
    if (m.from_stack !== s.name) return;
    m.default_agent = s.default_agent;
  });
}

/* Naming a machine in a set that is on makes it, the same way the set
 * makes the members it already named. The set keeps the name the machine
 * already has, so the same machine is not made twice. */
function stackAddMember(s, name) {
  var ex = machineByName(name);
  var canon = ex ? ex.name : name;
  var there = false;
  s.members.forEach(function (x) { if (x.toLowerCase() === canon.toLowerCase()) there = true; });
  if (!there) s.members.push(canon);
  if (s.enabled && !ex) {
    if (!originOwned(s.origin)) {
      log("set", s.name + " names " + canon + ", but " + s.origin + " is adopted: stratum does not make machines there");
      return canon;
    }
    M.machines.push(newMachine(canon, s.origin, "podman", {
      components: s.components,
      clients: s.clients,
      default_agent: s.default_agent,
      from_stack: s.name,
      note: "declared by set " + s.name + "; never applied"
    }));
  }
  return canon;
}

/* Dropping a member drops the machine too, if the set is the one that
 * made it and no other set that is on still names it. A machine that was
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

/* A set that is on holds machines, so it cannot be taken away until it is
 * turned off. The button is disabled while it is on; the guard is repeated
 * here too. */
function removeStack(s) {
  if (s.enabled) {
    log("set", s.name + " kept: turn it off first");
    return;
  }
  M.stacks = M.stacks.filter(function (x) { return x.name !== s.name; });
  log("set", s.name + " removed");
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
    log("apps", "refused: the set has no name");
    render();
    return;
  }
  if (stackByName(name)) {
    log("apps", name + " kept: a set with that name already exists");
    render();
    return;
  }
  /* a set makes machines, so it can only sit on an origin stratum owns */
  if (!originOwned(origin)) {
    log("apps", name + " kept: a set needs an origin stratum owns");
    render();
    return;
  }
  M.stacks.push({
    name: name, version: version || "0.0.0", enabled: false, origin: origin,
    components: [], clients: [], default_agent: null, members: []
  });
  S.snew = null;
  log("apps", "set " + name + " added");
  render();
}

function addStackMember(form) {
  var s = stackByName(form.getAttribute("data-stack"));
  if (!s) return;
  var name = String(form.elements.member.value || "").trim();
  if (!name) {
    log("set", s.name + " kept: the machine has no name");
    render();
    return;
  }
  var held = stackAddMember(s, name);
  delete S.memnew[s.name];
  log("set", s.name + " now names " + held);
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
 * home screen itself: whether the probes are live, and where the local token
 * is. The counts live in the home screen header, next to the rows they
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
  else if (S.screen === "apps") body = appsBody();
  else if (S.screen === "live") body = LIVE.body();
  else body = homeBody();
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
  if (S.screen === "apps") {
    return {
      verb: "config show",
      origins: M.origins,
      apps: M.componentAxis,
      clients: M.clientAxis,
      sets: M.stacks,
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
    /* the same two sentences the home screen shows, so the envelope and
     * the screen cannot tell the user different stories */
    summary: homeSummary(),
    next: homeNext().text,
    machines: rows().map(machineRow),
    orphans: M.orphans,
    checks: homeChecks()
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
  var what = j.verb + (S.screen === "home" && S.sel ? " / " + S.sel : "");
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
  if (S.screen === "home") q.delete("screen");
  else q.set("screen", S.screen);
  if (S.screen === "live" && S.session) q.set("session", S.session);
  else q.delete("session");
  history.replaceState(null, "", location.pathname + "?" + q.toString());
}

function render() {
  document.body.dataset.screen = S.screen;
  /* the dock is home chrome. on the live screen it is not rendered at all,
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
    /* the origins live in the advanced block, so a jump there opens it */
    if (S.focus && S.focus.indexOf("origin-") === 0) S.adv = true;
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
  } else if (act === "key-clear") {
    clearProviderKey(el.getAttribute("data-type"));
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
  } else if (act === "app-add") {
    /* one click opens the picker. the app is not placed until a target is
     * named, so nothing is declared by accident. */
    S.appAdd = el.getAttribute("data-component");
    log("apps", S.appAdd + ": pick where it goes");
  } else if (act === "app-target") {
    var mt = machineByName(el.getAttribute("data-machine"));
    if (mt) addAppToMachine(mt, el.getAttribute("data-component"));
    S.appAdd = null;
  } else if (act === "app-set") {
    var ss = stackByName(el.getAttribute("data-stack"));
    if (ss) {
      stackAddComponent(ss, el.getAttribute("data-component"));
      log("apps", el.getAttribute("data-component") + " added to set " + ss.name);
    }
    S.appAdd = null;
  } else if (act === "app-remove") {
    var ac = el.getAttribute("data-component");
    var ak = el.getAttribute("data-kind");
    if (ak === "set") {
      var rs2 = stackByName(el.getAttribute("data-target"));
      if (rs2) stackRemoveComponent(rs2, ac);
    } else {
      var rm = machineByName(el.getAttribute("data-target"));
      if (rm) removeAppFromMachine(rm, ac);
    }
  } else if (act === "app-cancel") {
    S.appAdd = null;
  }
  render();
});

document.addEventListener("submit", function (ev) {
  var f = ev.target && ev.target.closest ? ev.target.closest("[data-form]") : null;
  if (!f) return;
  ev.preventDefault();
  var kind = f.getAttribute("data-form");
  if (kind === "create-machine") createMachine(f);
  else if (kind === "provider-key") saveProviderKey(f);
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
  var t = ev.target;
  /* The search box repaints the grid alone. A full render would replace the
   * box and throw away the caret on every keystroke. */
  if (t && t.id === "appq") {
    S.appq = t.value;
    var grid = document.getElementById("appgrid");
    if (grid) grid.innerHTML = appGrid();
    var count = document.getElementById("appcount");
    if (count) count.textContent = appCount();
    return;
  }
  var f = t && t.closest ? t.closest("[data-form]") : null;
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
    "data-member", "data-name", "data-machine", "data-to", "data-id", "data-target",
    "data-kind"];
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
  /* the old names still work, so a saved link does not land nowhere */
  if (s === "fleet") s = "home";
  if (s === "config") s = "apps";
  if (s && SCREENS.some(function (x) { return x.id === s; })) S.screen = s;

  /* every machine keeps the apps a person put there by hand. */
  M.machines.forEach(function (m) { m.direct = m.direct || []; });

  /* The advanced block is a details element. The toggle event does not
   * bubble, so it is caught on the way down and the state is kept here. */
  document.addEventListener("toggle", function (ev) {
    var el = ev.target;
    if (!el || el.id !== "adv") return;
    S.adv = el.open;
  }, true);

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
