/* PROTOTYPE - the live session layer of the stratum surface mockup.
 *
 * The fleet screens answer "what is the state of my machines". This layer
 * answers "what is happening right now": a browser, a device, an ephemeral
 * terminal or an agent, driven through the machine-scoped MCP server and
 * rendered as it runs.
 *
 * One screen, one column. Everything that was not the active session was
 * cut: the session rail, the pillar legend, the prose, the event column,
 * the fleet counters, the dock. What is left is the session strip (every
 * session, one click), the stage (the active session, full width), one line
 * saying what is happening right now, and the events one click away.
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
  seq: {},            /* id -> index into the session's seq array */
  ended: {},          /* id -> true once the session ended during the mock */
  eventsOpen: false,  /* the event list stays closed until it is asked for */
  clock: 34925,       /* 09:42:05: the newest seeded event plus two seconds */
  tickCount: 0,
  timer: null,
  onTick: null
};

var LIVE_TICK_MS = 1600;
var LIVE_MAX_EVENTS = 24;
var LIVE_MAX_STEPS = 12;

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
  if (s.stop_reason) return s.stop_reason;
  /* the cause is the first system event the stream recorded */
  var evs = s.events || [];
  for (var i = 0; i < evs.length; i++) if (evs[i][1] === "system") return evs[i][2];
  return "the stream was closed";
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

/* The scripted clock has one origin: the newest seeded event plus two
 * seconds. Every time in this layer is derived from it, so nothing can
 * drift against anything else. */

function liveSec(stamp) {
  var m = String(stamp || "").match(/(\d\d):(\d\d):(\d\d)/);
  if (!m) return 0;
  return Number(m[1]) * 3600 + Number(m[2]) * 60 + Number(m[3]);
}

function liveElapsed(s) {
  var start = liveSec(s.started_at);
  var frozen = (LIVE.ended[s.id] || s.state === "stopped") && s.stopped_at;
  var end = frozen ? liveSec(s.stopped_at) : LIVE.clock;
  return Math.max(0, end - start);
}

/* seconds of life left, for the sessions that have a bounded lifetime */
function liveLeft(s) {
  if (!s.ttl_seconds) return null;
  return Math.max(0, s.ttl_seconds - liveElapsed(s));
}

/* The current view of a session: the base view plus the state the scripted
 * player has moved it to. */
function liveView(s) {
  var v = s.view || {};
  var seq = s.seq || [];
  if (!seq.length) return v;
  var st = seq[LIVE.seq[s.id] || 0];
  if (!st) return v;
  var out = {};
  Object.keys(v).forEach(function (k) { out[k] = v[k]; });
  Object.keys(st).forEach(function (k) { if (k !== "act") out[k] = st[k]; });
  return out;
}

/* the past tense of a step verb, so the sentence reads as English */
function liveVerb(v) {
  if (v === "run") return "ran";
  if (v === "edit") return "edited";
  return v;
}

/* One clause: what is happening right now. */
function liveAct(s) {
  if (liveState(s) !== "running") return "the stream stopped";
  var seq = s.seq || [];
  if (seq.length) return seq[LIVE.seq[s.id] || 0].act;
  if (s.kind === "terminal") {
    var out = LIVE.out[s.id] || [];
    return out.length ? out[out.length - 1] : "the shell is waiting for a command";
  }
  if (s.kind === "agent") {
    var steps = LIVE.steps[s.id] || [];
    if (steps.length) {
      var last = steps[steps.length - 1];
      return "the agent just " + liveVerb(last[0]) + " " + last[1];
    }
    return "the agent is reading the repository";
  }
  return "running";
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
      if (LIVE.tickCount % 3 === 0) {
        var seq = s.seq || [];
        if (seq.length) {
          LIVE.seq[s.id] = ((LIVE.seq[s.id] || 0) + 1) % seq.length;
          livePush(s, now, "frame", "frame " + LIVE.frames[s.id] + " delivered: " + seq[LIVE.seq[s.id]].act);
        } else {
          livePush(s, now, "frame", "frame " + LIVE.frames[s.id] + " delivered");
        }
      }
      if (LIVE.tickCount % 5 === 0) {
        livePush(s, now, "mcp", "mcp: stratum." + s.kind + ".act -> " + s.id + " frame " + LIVE.frames[s.id]);
      }
      return;
    }
    if (s.kind === "terminal") {
      if (liveLeft(s) <= 0) {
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

/* ---------- the screen ---------- */

function liveHead() {
  /* no prose here. the strip below carries the sessions, and the stage below
     that carries the one that is active. */
  return '<div class="livehead">' +
    '<h1 class="h1">live sessions</h1>' +
    "</div>";
}

/* the strip: every session, one click, with the pillar it belongs to */
function liveStrip(cur) {
  var h = ['<nav class="sstrip" aria-label="Live sessions">'];
  liveSessions().forEach(function (s) {
    var st = liveState(s);
    var on = cur && cur.id === s.id;
    h.push('<button type="button" class="schip' + (on ? " cur" : "") + '" data-act="session" data-id="' + esc(s.id) + '"' +
      (on ? ' aria-current="true"' : "") + ">" +
      '<span class="ldot ' + (st === "running" ? "on" : "off") + '" aria-hidden="true"></span>' +
      '<span class="kind k-' + esc(s.kind) + '">' + esc(s.kind) + "</span>" +
      '<span class="schip-t">' + esc(s.title) + "</span>" +
      (st === "stopped" ? '<span class="chipstop">stopped</span>' : "") +
      "</button>");
  });
  h.push("</nav>");
  return h.join("");
}

/* The stage head: the session's name and state on one line, the one sentence
 * that says what is happening right now under it, then the fields the pillar's
 * own mock does not already carry. */
function liveStageHead(s, st) {
  var stopped = st !== "running";
  var h = ['<div class="stage-head">'];
  h.push('<span class="stitle">' + esc(s.title) + "</span>");
  h.push('<span class="sst ' + esc(st) + '">' + esc(st) + "</span>");
  h.push("</div>");
  h.push('<div class="stage-act' + (stopped ? " stopped" : "") + '">' +
    esc(stopped
      ? "the stream stopped. " + liveStopReason(s) + ". the last frame is kept, and it is stale."
      : liveAct(s)) + "</div>");
  h.push('<div class="shrow">');
  /* the caption carries a field only when the pillar's own mock does not already
     carry it. the terminal mock shows the machine in its own top bar. */
  if (s.kind !== "terminal") h.push('<span class="wmach mono" title="the machine this session runs on">machine ' + esc(s.machine) + "</span>");
  h.push('<span class="wmeta" title="the origin this machine came from">origin ' + esc(s.origin) + "</span>");
  h.push('<span class="wmeta" title="who started the session">by ' + esc(s.started_by) + "</span>");
  h.push('<span class="wmeta" title="how long the session has been running">for ' + liveDur(liveElapsed(s)) + "</span>");
  h.push("</div>");
  return h.join("");
}

function liveBlocks(blocks) {
  var h = [];
  (blocks || []).forEach(function (b) {
    var kind = b[0];
    if (kind === "row") {
      h.push('<div class="blk blk-row"><span>' + esc(b[1]) + "</span><span>" + esc(b[2]) + "</span></div>");
    } else {
      h.push('<div class="blk blk-' + esc(kind) + '">' + esc(b[1]) + "</div>");
    }
  });
  return h.join("");
}

function liveBrowserView(s) {
  var v = liveView(s);
  var c = v.cursor || { x: 50, y: 50 };
  var running = liveState(s) === "running";
  var h = ['<div class="bwin">'];
  h.push('<div class="bchrome"><span class="dots"><i></i><i></i><i></i></span><span class="burl mono">' + esc(v.url || "") + "</span></div>");
  h.push('<div class="bpage">');
  h.push('<div class="btitlebar">' + esc(v.title || "") + "</div>");
  h.push(liveBlocks(v.blocks));
  /* a stale frame must not look live: the ring only moves while the stream runs */
  if (running) h.push('<span class="cursor" style="left:' + Number(c.x) + "%;top:" + Number(c.y) + '%"></span>');
  h.push("</div></div>");
  if (running) h.push('<div class="mocknote">the red ring marks where the agent is pointing.</div>');
  return h.join("");
}

function liveDeviceView(s) {
  var v = liveView(s);
  var t = v.tap || { x: 50, y: 50 };
  var running = liveState(s) === "running";
  var h = ['<div class="devwrap">'];
  h.push('<div class="phone">');
  h.push('<div class="phone-bar"><span class="mono">' + esc(v.device || "") + "</span><span class='mono'>" + esc(v.app || "") + "</span></div>");
  h.push('<div class="phone-screen">');
  h.push(liveBlocks(v.blocks));
  if (running) h.push('<span class="tapmark" style="left:' + Number(t.x) + "%;top:" + Number(t.y) + '%"></span>');
  h.push("</div></div>");
  h.push("</div>");
  if (running) h.push('<div class="mocknote">the red ring marks where the agent last tapped.</div>');
  return h.join("");
}

function liveTerminalView(s) {
  var v = liveView(s);
  var left = liveLeft(s);
  var total = s.ttl_seconds || 1;
  var pct = Math.max(0, Math.min(100, Math.round((left / total) * 100)));
  var ended = liveState(s) === "stopped";
  var h = ['<div class="term' + (ended ? " ended" : "") + '">'];
  h.push('<div class="term-top"><span class="chip">ephemeral</span><span class="mono" title="the machine this shell runs on">machine ' + esc(s.machine) + "</span>");
  h.push(ended ? '<span class="sst stopped">stopped</span>' : '<span class="ttl mono">' + liveDur(left) + " left</span>");
  h.push("</div>");
  var lines = (v.lines || []).concat(LIVE.out[s.id] || []);
  h.push('<pre class="term-body">' + esc(lines.join("\n")) + "</pre>");
  h.push('<div class="ttlbar"><i style="width:' + pct + '%"></i></div>');
  h.push("</div>");
  return h.join("");
}

function liveAgentView(s) {
  var v = liveView(s);
  var all = (v.steps || []).concat(LIVE.steps[s.id] || []);
  var total = all.length;
  /* the trace is a window into the history, not the history: the newest step
     is on top and the card stops growing. */
  var steps = all.slice(total > LIVE_MAX_STEPS ? total - LIVE_MAX_STEPS : 0).reverse();
  var h = ['<div class="agentpane">'];
  h.push('<div class="agent-head"><span class="mono">' + esc(v.agent || "") + "</span>" +
    '<span class="anote">recent steps, newest first. showing ' + steps.length + " of " + total + ".</span></div>");
  h.push('<ol class="steps">');
  steps.forEach(function (st, i) {
    h.push('<li><span class="snum mono">' + (total - i) + '</span><span class="sk">' + esc(st[0]) + '</span><span class="sp mono">' + esc(st[1]) + '</span><span class="sn">' + esc(st[2] || "") + "</span></li>");
  });
  h.push("</ol></div>");
  return h.join("");
}

function liveStage(s) {
  var st = liveState(s);
  var h = ['<section class="stage k-' + esc(s.kind) + (st === "stopped" ? " stopped" : "") + '">'];
  h.push(liveStageHead(s, st));
  h.push('<div class="stage-body">');
  if (s.kind === "browser") h.push(liveBrowserView(s));
  else if (s.kind === "device") h.push(liveDeviceView(s));
  else if (s.kind === "terminal") h.push(liveTerminalView(s));
  else h.push(liveAgentView(s));
  h.push("</div>");
  h.push('<div class="stage-foot"><span class="src">source</span>' + esc(s.source) + "</div>");
  h.push("</section>");
  return h.join("");
}

/* the door to the log. the sentence saying what is happening now is the stage
   headline, so this row carries only the count and the toggle. */
function liveTicker(s) {
  var n = liveEvents(s).length;
  var h = ['<div class="ticker">'];
  h.push('<button type="button" class="tk-btn" data-act="events" aria-expanded="' + (LIVE.eventsOpen ? "true" : "false") + '">' +
    (LIVE.eventsOpen ? "hide the " : "show the ") + n + " events" + "</button>");
  h.push("</div>");
  return h.join("");
}

/* the events, one click away, newest first */
function liveEventsBox(s) {
  var evs = liveEvents(s);
  var h = ['<div class="evbox">'];
  h.push('<div class="evbox-h">events, newest first</div>');
  h.push('<ol class="events">');
  for (var i = evs.length - 1; i >= 0; i--) {
    var e = evs[i];
    h.push('<li class="ev k-' + esc(e[1]) + '"><time>' + esc(e[0]) + "</time><span class=\"evtext\">" + esc(e[2]) + "</span></li>");
  }
  h.push("</ol></div>");
  return h.join("");
}

/* the state of the session, for anyone who wants the record */
function liveStateBox(s) {
  var j = {
    id: s.id,
    kind: s.kind,
    state: liveState(s),
    machine: s.machine,
    origin: s.origin,
    started_by: s.started_by,
    started_at: s.started_at,
    elapsed: liveDur(liveElapsed(s)),
    frames: LIVE.frames[s.id] || 0
  };
  if (s.ttl_seconds) j.ttl_left = liveDur(liveLeft(s));
  if (s.stop_reason) j.stop_reason = s.stop_reason;
  return '<details class="statebox"><summary>the session state (json)</summary><pre class="mono">' +
    esc(JSON.stringify(j, null, 2)) + "</pre></details>";
}

/* ---------- the public surface ---------- */

LIVE.start = function () {
  var all = liveSessions();
  all.forEach(function (s) {
    LIVE.frames[s.id] = s.frames || 0;
    LIVE.extra[s.id] = [];
    LIVE.out[s.id] = [];
    LIVE.steps[s.id] = [];
    LIVE.seq[s.id] = 0;
    LIVE.ended[s.id] = false;
  });
  if (!LIVE.sel && all.length) LIVE.sel = all[0].id;
};

LIVE.setSelected = function (id) {
  if (!id) return;
  if (liveSession(id)) LIVE.sel = id;
};

LIVE.setScreen = function (screen) {
  if (screen === "live") {
    if (!LIVE.timer) LIVE.timer = setInterval(liveTick, LIVE_TICK_MS);
  } else if (LIVE.timer) {
    clearInterval(LIVE.timer);
    LIVE.timer = null;
  }
};

LIVE.body = function () {
  var cur = liveSession(LIVE.sel);
  if (!cur) cur = liveSessions()[0];
  var h = [liveHead(), liveStrip(cur)];
  if (cur) {
    h.push(liveStage(cur));
    h.push(liveTicker(cur));
    if (LIVE.eventsOpen) h.push(liveEventsBox(cur));
    h.push(liveStateBox(cur));
  }
  return '<div class="livewrap">' + h.join("") + "</div>";
};
