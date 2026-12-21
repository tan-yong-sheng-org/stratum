/* PROTOTYPE - the live session layer of the stratum surface mockup.
 *
 * The fleet screens answer "what is the state of my machines". This layer
 * answers "what is happening right now": a browser, a device, an ephemeral
 * terminal or an agent, driven through the machine-scoped MCP server and
 * rendered as it runs. This is the stitch shape: the MCP server is the
 * source, the surface is the viewer of what the MCP did.
 *
 * Nothing here talks to a socket. The frames and the events are scripted, so
 * the shape of the UI can be argued about without a backend.
 *
 * Load order matters. This file is loaded before app.js, so esc() and the
 * other helpers from app.js do not exist yet. They are used at render time
 * only, never while this file is loading.
 */

var LIVE = {
  sel: null,          /* the session the stage is showing */
  frames: {},         /* id -> frame counter as it advances */
  extra: {},          /* id -> events appended by the scripted player */
  out: {},            /* id -> terminal lines appended by the scripted player */
  steps: {},          /* id -> agent steps appended by the scripted player */
  ttl: {},            /* id -> seconds left before the machine is destroyed */
  ended: {},          /* id -> true once the session ended during the mock */
  clock: 34125,       /* 09:42:05 in seconds: a scripted clock, not the wall clock */
  tickCount: 0,
  timer: null,
  onTick: null
};

var LIVE_TICK_MS = 1600;
var LIVE_MAX_EVENTS = 24;

/* the extra lines the scripted player adds to the ephemeral shell */
var LIVE_TERM_EXTRA = [
  "$ go test ./internal/status: ok",
  "$ stratum status --json | head -c 120",
  "$ echo $STRATUM_SESSION",
  "s-8e17"
];

/* the extra steps the scripted player adds to the agent */
var LIVE_AGENT_EXTRA = [
  ["run", "go test ./internal/plan", "ok"],
  ["read", "docs/design/stacks.md", "the vm-fleet-browser stack"],
  ["edit", "internal/status/report.go", "add the state the issue asks for"],
  ["run", "go build ./...", "ok"]
];

/* ---------- helpers ---------- */

function liveSessions() {
  return (MOCK && MOCK.sessions) || [];
}

function liveSession(id) {
  var all = liveSessions();
  for (var i = 0; i < all.length; i++) if (all[i].id === id) return all[i];
  return null;
}

function liveState(s) {
  if (LIVE.ended[s.id]) return "stopped";
  return s.state || "running";
}

function liveStopReason(s) {
  if (LIVE.ended[s.id]) return "the session ended and the machine was destroyed with it";
  return s.stop_reason || "";
}

function liveEvents(s) {
  var out = (s.events || []).slice();
  var extra = LIVE.extra[s.id] || [];
  for (var i = 0; i < extra.length; i++) out.push(extra[i]);
  return out;
}

function livePush(s, time, kind, text) {
  var e = LIVE.extra[s.id] || (LIVE.extra[s.id] = []);
  e.push([time, kind, text]);
  while (e.length > LIVE_MAX_EVENTS) e.shift();
}

function livePad(n) {
  return (n < 10 ? "0" : "") + n;
}

function liveClock(sec) {
  var h = Math.floor(sec / 3600) % 24;
  var m = Math.floor(sec / 60) % 60;
  return livePad(h) + ":" + livePad(m) + ":" + livePad(sec % 60);
}

function liveDur(sec) {
  var m = Math.floor(sec / 60);
  return m + "m " + livePad(sec % 60) + "s";
}

/* ---------- the scripted player ---------- */

function liveTick() {
  LIVE.clock += 2;
  LIVE.tickCount += 1;
  var now = liveClock(LIVE.clock);
  liveSessions().forEach(function (s) {
    if (liveState(s) !== "running") return;
    if (s.kind === "browser" || s.kind === "device") {
      LIVE.frames[s.id] = (LIVE.frames[s.id] || 0) + 1;
      if (LIVE.tickCount % 3 === 0) livePush(s, now, "frame", "frame " + LIVE.frames[s.id] + " delivered");
      if (LIVE.tickCount % 5 === 0) {
        livePush(s, now, "mcp", "mcp: stratum." + s.kind + ".act -> " + s.id + " frame " + LIVE.frames[s.id]);
      }
      return;
    }
    if (s.kind === "terminal") {
      LIVE.ttl[s.id] = Math.max(0, (LIVE.ttl[s.id] || 0) - 2);
      if (LIVE.ttl[s.id] === 0) {
        LIVE.ended[s.id] = true;
        livePush(s, now, "system", "the session ended and the machine was destroyed with it");
        livePush(s, now, "system", "the machine is gone. the fleet screen keeps it as an orphan until the next status run");
        return;
      }
      if (LIVE.tickCount % 2 === 0) {
        var line = LIVE_TERM_EXTRA[Math.floor(LIVE.tickCount / 2) % LIVE_TERM_EXTRA.length];
        LIVE.out[s.id].push(line);
        livePush(s, now, "output", line);
      }
      return;
    }
    if (s.kind === "agent" && LIVE.tickCount % 2 === 0) {
      var st = LIVE_AGENT_EXTRA[Math.floor(LIVE.tickCount / 2) % LIVE_AGENT_EXTRA.length];
      LIVE.steps[s.id].push(st);
      livePush(s, now, "agent", st[0] + " " + st[1]);
    }
  });
  if (LIVE.onTick) LIVE.onTick();
}

/* ---------- the three columns ---------- */

function liveHead() {
  var pillars = [
    ["cloud agent", "the agent on the machine, driven through the MCP server"],
    ["device", "a device attached to a machine, tapped and swiped"],
    ["browser", "the GUI desktop of the origin template, frame by frame"],
    ["ephemeral terminal", "a machine that exists while the session does"]
  ];
  var h = ['<div class="livehead">'];
  h.push('<h1 class="h1">live sessions</h1>');
  h.push('<p class="sub">Every stream the machine-scoped MCP server is running, rendered as it happens. The MCP server is the source; this surface is the viewer. Scripted mock: no socket, no backend.</p>');
  h.push('<div class="pillars">');
  pillars.forEach(function (p) {
    h.push('<div class="pillar"><b>' + esc(p[0]) + "</b><span>" + esc(p[1]) + "</span></div>");
  });
  h.push("</div></div>");
  return h.join("");
}

function liveRail(all, cur) {
  var h = ['<nav class="srail" aria-label="sessions">'];
  h.push('<div class="grp">sessions</div>');
  all.forEach(function (s) {
    var st = liveState(s);
    var on = cur && cur.id === s.id;
    h.push('<button type="button" class="srow' + (on ? " cur" : "") + '" data-act="session" data-id="' + esc(s.id) + '"' + (on ? ' aria-current="true"' : "") + ">");
    h.push('<span class="kind k-' + esc(s.kind) + '">' + esc(s.kind) + "</span>");
    h.push('<span class="mono sid">' + esc(s.id) + "</span>");
    h.push('<span class="sst ' + esc(st) + '">' + esc(st) + "</span>");
    h.push('<span class="srow-title">' + esc(s.title) + "</span>");
    h.push('<span class="mono srow-meta">' + esc(s.machine) + " | " + esc(s.origin) + "</span>");
    h.push('<span class="srow-meta">by ' + esc(s.started_by) + " | " + esc(s.elapsed) + "</span>");
    h.push("</button>");
  });
  h.push("</nav>");
  return h.join("");
}

function liveStageHead(s, st) {
  var fr = LIVE.frames[s.id] || 0;
  var h = ['<header class="stage-head">'];
  h.push('<span class="kind k-' + esc(s.kind) + '">' + esc(s.kind) + "</span>");
  h.push('<span class="mono sid">' + esc(s.id) + "</span>");
  h.push('<span class="stitle">' + esc(s.title) + "</span>");
  h.push('<span class="sst ' + esc(st) + '">' + esc(st) + "</span>");
  if (s.kind === "browser" || s.kind === "device") h.push('<span class="mono framec">frame ' + fr + "</span>");
  h.push('<span class="who">started by ' + esc(s.started_by) + " on " + esc(s.machine) + " | origin " + esc(s.origin) + "</span>");
  h.push("</header>");
  return h.join("");
}

function liveBlocks(blocks) {
  var h = [];
  (blocks || []).forEach(function (b) {
    if (b[0] === "title") h.push('<div class="blk blk-title">' + esc(b[1]) + "</div>");
    else if (b[0] === "row") h.push('<div class="blk blk-row"><span>' + esc(b[1]) + "</span><span>" + esc(b[2] || "") + "</span></div>");
    else if (b[0] === "input") h.push('<div class="blk blk-input">' + esc(b[1]) + "</div>");
    else if (b[0] === "button") h.push('<div class="blk blk-btn">' + esc(b[1]) + "</div>");
  });
  return h.join("");
}

function liveBrowserView(s) {
  var v = s.view || {};
  var c = v.cursor || { x: 50, y: 50 };
  var h = ['<div class="bwin">'];
  h.push('<div class="bchrome"><span class="dots"><i></i><i></i><i></i></span><span class="burl mono">' + esc(v.url || "") + "</span></div>");
  h.push('<div class="bpage">');
  h.push('<div class="btitlebar">' + esc(v.title || "") + "</div>");
  h.push(liveBlocks(v.blocks));
  h.push('<span class="cursor" style="left:' + Number(c.x) + "%;top:" + Number(c.y) + '%"></span>');
  h.push("</div></div>");
  return h.join("");
}

function liveDeviceView(s) {
  var v = s.view || {};
  var t = v.tap || { x: 50, y: 50 };
  var inputs = liveEvents(s).filter(function (e) { return e[1] === "input"; });
  var h = ['<div class="devwrap">'];
  h.push('<div class="phone">');
  h.push('<div class="phone-bar"><span class="mono">' + esc(v.device || "") + "</span><span class='mono'>" + esc(v.screen || "") + "</span></div>");
  h.push('<div class="phone-screen">');
  h.push(liveBlocks(v.blocks));
  h.push('<span class="tapmark" style="left:' + Number(t.x) + "%;top:" + Number(t.y) + '%"></span>');
  h.push("</div></div>");
  h.push('<div class="devside">');
  h.push('<div class="h2">the input that produced this frame</div>');
  h.push('<ul class="dlist">');
  if (!inputs.length) h.push('<li class="note">no input yet</li>');
  inputs.slice(-4).forEach(function (e) {
    h.push('<li class="hi"><span class="mono">' + esc(e[0]) + "</span><span>" + esc(e[2]) + "</span></li>");
  });
  h.push("</ul>");
  h.push('<div class="note">' + esc(v.app || "") + "</div>");
  h.push("</div></div>");
  return h.join("");
}

function liveTerminalView(s) {
  var v = s.view || {};
  var ttl = LIVE.ttl[s.id] || 0;
  var total = s.ttl_seconds || 1;
  var pct = Math.max(0, Math.min(100, Math.round((ttl / total) * 100)));
  var ended = LIVE.ended[s.id];
  var h = ['<div class="term' + (ended ? " ended" : "") + '">'];
  h.push('<div class="term-top"><span class="chip">ephemeral</span><span class="mono">' + esc(s.machine) + "</span><span class='mono'>origin " + esc(s.origin) + "</span>");
  h.push(ended ? '<span class="sst stopped">stopped</span>' : '<span class="ttl mono">destroyed in ' + liveDur(ttl) + "</span>");
  h.push("</div>");
  var lines = (v.lines || []).concat(LIVE.out[s.id] || []);
  h.push('<pre class="term-body">' + esc(lines.join("\n")) + "</pre>");
  h.push('<div class="ttlbar"><i style="width:' + pct + '%"></i></div>');
  h.push("</div>");
  return h.join("");
}

function liveAgentView(s) {
  var v = s.view || {};
  var steps = (v.steps || []).concat(LIVE.steps[s.id] || []);
  var h = ['<div class="agentpane">'];
  h.push('<div class="agent-head"><span class="mono">' + esc(v.agent || "") + "</span><span>on " + esc(s.machine) + " | origin " + esc(s.origin) + "</span></div>");
  h.push('<ol class="steps">');
  steps.forEach(function (st) {
    h.push('<li><span class="sk">' + esc(st[0]) + '</span><span class="sp mono">' + esc(st[1]) + '</span><span class="sn">' + esc(st[2] || "") + "</span></li>");
  });
  h.push("</ol></div>");
  return h.join("");
}

function liveStage(s) {
  var st = liveState(s);
  var h = ['<section class="stage k-' + esc(s.kind) + (st === "stopped" ? " stopped" : "") + '">'];
  h.push(liveStageHead(s, st));
  if (st === "stopped") {
    h.push('<div class="stopbanner"><b>the stream stopped.</b> ' + esc(liveStopReason(s)) + ". the last frame is kept, and it is stale.</div>");
  }
  h.push('<div class="stage-body">');
  if (s.kind === "browser") h.push(liveBrowserView(s));
  else if (s.kind === "device") h.push(liveDeviceView(s));
  else if (s.kind === "terminal") h.push(liveTerminalView(s));
  else h.push(liveAgentView(s));
  h.push("</div>");
  h.push('<footer class="stage-foot"><span class="src">source</span> ' + esc(s.source) + "</footer>");
  h.push("</section>");
  return h.join("");
}

function liveLog(s) {
  var evs = liveEvents(s);
  var h = ['<aside class="logpane">'];
  h.push('<header class="log-head">events<span class="hint">the top line is the call that opened the session</span></header>');
  h.push('<ol class="events">');
  evs.forEach(function (e, i) {
    h.push('<li class="ev k-' + esc(e[1]) + (i === 0 ? " head" : "") + '"><time class="mono">' + esc(e[0]) + '</time><span class="evtext">' + esc(e[2]) + "</span></li>");
  });
  h.push("</ol></aside>");
  return h.join("");
}

/* ---------- the public surface ---------- */

LIVE.start = function () {
  liveSessions().forEach(function (s) {
    LIVE.frames[s.id] = s.frames || 0;
    LIVE.extra[s.id] = [];
    LIVE.out[s.id] = [];
    LIVE.steps[s.id] = [];
    LIVE.ttl[s.id] = s.ttl_seconds || 0;
    LIVE.ended[s.id] = false;
  });
  if (!LIVE.sel) LIVE.sel = liveSessions().length ? liveSessions()[0].id : null;
};

LIVE.setSelected = function (id) {
  if (!id) return;
  if (!liveSession(id)) return; /* an id we do not know keeps the current one */
  LIVE.sel = id;
};

LIVE.setScreen = function (screen) {
  if (screen === "live" && !LIVE.timer) {
    LIVE.timer = setInterval(liveTick, LIVE_TICK_MS);
  } else if (screen !== "live" && LIVE.timer) {
    clearInterval(LIVE.timer);
    LIVE.timer = null;
  }
};

LIVE.body = function () {
  var all = liveSessions();
  var cur = liveSession(LIVE.sel) || all[0] || null;
  var h = ['<div class="livewrap">'];
  h.push(liveHead());
  h.push('<div class="livegrid">');
  h.push(liveRail(all, cur));
  if (cur) {
    h.push(liveStage(cur));
    h.push(liveLog(cur));
  } else {
    h.push('<section class="stage"><div class="stage-body"><div class="note">no sessions</div></div></section>');
  }
  h.push("</div></div>");
  return h.join("");
};
