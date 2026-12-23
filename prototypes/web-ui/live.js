/* PROTOTYPE - the live layer of the stratum surface mockup.
 *
 * The fleet screens answer "what is the state of my machines". This layer
 * answers "what is happening right now": a browser, a device, an ephemeral
 * terminal or a cloud agent, driven through the machine-scoped MCP server
 * and rendered as it runs.
 *
 * The session is the page. The sidebar stays, because it is how you get back
 * to the other views, but there is no session rail and no meta row here. What
 * is left is the session's own header line, one sentence saying what is
 * happening, the surface the agent is looking at, and the event log one click
 * away.
 *
 * A session is one of two surfaces, and the kind decides which:
 *
 *   a media session (a browser page, an android device) is a picture. The
 *   picture is drawn from the very lines the agent reads, so the picture and
 *   the agent can never disagree about what is on the screen. The element the
 *   agent is acting on wears a ring, and you can take the pointer away.
 *
 *   a terminal session (the cloud agent, the ephemeral terminal) is text. Each
 *   line says who typed it: you, the command, the agent, the output. The
 *   cloud agent takes a message from you; the ephemeral terminal does not,
 *   because it only shows the commands the agent ran.
 *
 * Nothing here talks to a socket. The frames, the events and the replies are
 * scripted, so the shape of the UI can be argued about without a backend.
 *
 * Load order matters. This file loads before app.js, so esc() and the other
 * helpers from app.js do not exist yet. They are used at render time only.
 */

var LIVE = {
  sel: null,          /* the session on screen */
  frames: {},         /* id -> the frame counter as it advances */
  extra: {},          /* id -> the events the scripted player appended */
  out: {},            /* id -> the screen lines the scripted player appended */
  seq: {},            /* id -> the index into the session's seq array */
  ended: {},          /* id -> true once the session ended during the mock */
  endedAt: {},        /* id -> the second it stopped, so the clock stops too */
  ctrl: {},           /* id -> true while you hold the pointer */
  wait: {},           /* id -> how many replies are still coming back */
  fail: {},           /* id -> the sentence that says what went wrong */
  failed: {},         /* id -> true once that session showed its failure */
  busy: {},           /* id -> true while the pointer is on its way to you */
  eventsOpen: false,  /* the event list stays closed until it is asked for */
  pickerOpen: false,  /* the session list stays closed until it is asked for */
  clock: 34925,       /* 09:42:05: the newest seeded event, plus two seconds */
  tickCount: 0,
  picHtml: null,      /* the last picture html, for the same reason */
  chatHtml: null,     /* the last chat rows html, for the same reason */
  chatNode: null,     /* the transcript element, so a rebuilt one scrolls again */
  chatSession: null,  /* the session the chat rows belong to */
  chatN: {},          /* how many lines each session has read out already */
  eventsHtml: null,   /* the last event list html, for the same reason */
  timer: null,
  onTick: null
};

var LIVE_TICK_MS = 1600;
var LIVE_MAX_EVENTS = 24;

/* The lines the scripted player appends to the ephemeral shell: one command
 * and what it printed. */
var LIVE_TERM_EXTRA = [
  "$ go test ./internal/status",
  "ok  github.com/tan-yong-sheng/stratum/internal/status",
  "$ stratum status --json | head -c 120",
  "3 machines: 1 ok, 1 drift, 1 missing",
  "$ echo $STRATUM_SESSION",
  "s-8e17"
];

/* The lines the scripted player appends to the cloud agent: one turn and
 * what it did. */
var LIVE_AGENT_EXTRA = [
  "> run go test ./internal/plan",
  "  ok",
  "> read docs/design/stacks.md",
  "  the vm-fleet stack: three machines, one browser, one device",
  "> edit internal/status/report.go",
  "  add the state the issue asks for",
  "> run go build ./..."
];

/* ---------- the data ---------- */

function liveSessions() {
  return (typeof MOCK !== "undefined" && MOCK && MOCK.sessions) || [];
}

function liveSession(id) {
  var all = liveSessions();
  for (var i = 0; i < all.length; i++) if (all[i].id === id) return all[i];
  return null;
}

/* the pillar this session belongs to, in the words the surface uses */
function livePillar(kind) {
  if (kind === "browser") return "browser";
  if (kind === "device") return "device";
  if (kind === "terminal") return "ephemeral terminal";
  if (kind === "agent") return "cloud agent";
  return "stream";
}

/* ---------- the state of a session ---------- */

/* the plain word for what the session is doing. magpie keeps a small set of
 * plain phrases here: answering, idle, waiting on tools. So does this. */
function liveState(s) {
  if (LIVE.ended[s.id]) return "stopped";
  if (s.state === "stopped") return "stopped";
  return "live";
}

/* why the stream closed, in words rather than a code */
function liveStopReason(s) {
  if (LIVE.ended[s.id]) return "the session ended and the machine was destroyed with it";
  if (s.stop_reason) return s.stop_reason;
  var evs = s.events || [];
  for (var i = 0; i < evs.length; i++) if (evs[i][1] === "system") return evs[i][2];
  return "the stream was closed";
}

function liveEvents(s) {
  var out = (s.events || []).slice();
  var extra = LIVE.extra[s.id] || [];
  for (var i = 0; i < extra.length; i++) out.push(extra[i]);
  /* the first line of the log is the call that started the stream, so the
   * cap trims the tail, never the head. */
  if (out.length > LIVE_MAX_EVENTS) out = [out[0]].concat(out.slice(out.length - LIVE_MAX_EVENTS + 1));
  return out;
}

function livePush(s, time, kind, text) {
  var e = LIVE.extra[s.id] || (LIVE.extra[s.id] = []);
  e.push([time, kind, text]);
  while (e.length > LIVE_MAX_EVENTS) e.shift();
}

function livePad(n) { return (n < 10 ? "0" : "") + n; }

function liveClock(sec) {
  var h = Math.floor(sec / 3600) % 24;
  var m = Math.floor(sec / 60) % 60;
  return livePad(h) + ":" + livePad(m) + ":" + livePad(sec % 60);
}

/* the seconds of the day a stamp names, so the mock clock and the seeded
 * event times speak the same language */
function liveSecOfDay(stamp) {
  if (!stamp) return 0;
  var t = Date.parse(stamp);
  if (isNaN(t)) return 0;
  return Math.floor(t / 1000) % 86400;
}

function liveDur(sec) {
  if (sec < 60) return sec + "s";
  var m = Math.floor(sec / 60);
  var r = sec % 60;
  return m + "m " + livePad(r) + "s";
}

function liveElapsed(s) {
  var start = liveSecOfDay(s.started_at);
  if (!start) return 0;
  var end = liveState(s) === "stopped" ? liveStopAt(s) : LIVE.clock;
  var d = end - start;
  return d < 0 ? 0 : d;
}

/* the second a stopped stream stopped, whether it was seeded or ended here */
function liveStopAt(s) {
  if (s.stopped_at) return liveSecOfDay(s.stopped_at);
  if (LIVE.endedAt[s.id] !== undefined) return LIVE.endedAt[s.id];
  return LIVE.clock;
}

/* the clock next to the state word */
function liveWhen(s) {
  if (liveState(s) !== "stopped") return "for " + liveDur(liveElapsed(s));
  return "at " + liveClock(liveStopAt(s));
}

function liveLeft(s) {
  if (!s.ttl_seconds) return 0;
  return s.ttl_seconds - liveElapsed(s);
}

/* ---------- the payload ---------- */

/* the view of a session right now: the base screen with the current step
 * laid over it */
function liveView(s) {
  var v = s.view || {};
  var out = {};
  for (var k in v) if (Object.prototype.hasOwnProperty.call(v, k)) out[k] = v[k];
  var seq = s.seq || [];
  var st = seq[LIVE.seq[s.id] || 0];
  if (st) {
    for (var j in st) {
      if (Object.prototype.hasOwnProperty.call(st, j) && j !== "act") out[j] = st[j];
    }
  }
  return out;
}

/* the screen text as the agent sees it */
function liveLines(s) {
  var lines = (liveView(s).screen || []).slice();
  if (s.kind === "terminal" || s.kind === "agent") {
    var extra = LIVE.out[s.id] || [];
    for (var i = 0; i < extra.length; i++) lines.push(extra[i]);
  }
  return lines;
}

/* the name the agent signs its messages with */
function liveAgentName(s) {
  var v = s.view || {};
  return v.agent || "agent";
}

/* the first line the agent said at or after a point. a line that starts with
 * a space is the output of a command, not something the agent said. */
function saidLine(lines, from) {
  for (var i = from; i < lines.length; i++) {
    var t = String(lines[i]);
    if (/^\s/.test(t)) continue;
    t = t.trim();
    if (!t || t.indexOf("you> ") === 0) continue;
    if (t.indexOf("!! ") === 0) return { text: t.slice(3), err: true };
    if (t.indexOf("> ") === 0) return { text: t.slice(2), err: false };
    return { text: t, err: false };
  }
  return null;
}

/* what the agent last said, said out loud where a screen reader can hear it.
 * the transcript stays the transcript; this is the one line of it that
 * matters now. it is published when the answer arrives, not only when the
 * live screen is redrawn, so leaving the screen does not swallow it. */
function publishChatStatus(s, lines, from) {
  var stEl = document.querySelector('[data-live="chatstatus"]');
  if (!stEl) return;
  var said = saidLine(lines, from);
  if (!said || !said.text) {
    stEl.textContent = "";
    return;
  }
  stEl.textContent = (said.err ? "" : liveAgentName(s) + ": ") + said.text.slice(0, 90);
}

/* the line the agent is acting on. a page or a phone screen names it; a
 * scrollback and a transcript do not, so the last command or the last turn
 * is the mark. */
function liveMark(s, lines) {
  if (SURF.mode(s) === "terminal") {
    for (var i = lines.length - 1; i >= 0; i--) {
      var w = SURF.who(lines[i], i);
      if (w === "cmd" || w === "ag") return i;
    }
    return lines.length - 1;
  }
  var m = liveView(s).mark;
  if (typeof m === "number") return m;
  return lines.length - 1;
}

function liveVerb(v) {
  if (v === "run") return "ran";
  if (v === "edit") return "edited";
  if (v === "read") return "read";
  return v + "ed";
}

/* the same verbs in the present, for the thing that is happening now */
function liveVerbNow(v) {
  if (v === "run") return "running";
  if (v === "edit") return "editing";
  if (v === "read") return "reading";
  return v + "ing";
}

/* one plain sentence: what is happening right now */
function liveAct(s) {
  if (liveState(s) === "stopped") return "the stream stopped: " + liveStopReason(s);
  if (LIVE.busy[s.id]) return "the pointer is coming over to you";
  if (LIVE.fail[s.id]) return LIVE.fail[s.id];
  if (LIVE.ctrl[s.id]) return "you have the pointer. the agent waits until you give it back";
  if (LIVE.wait[s.id]) return "the agent is reading your message";
  var lines = liveLines(s);
  var i;
  if (s.kind === "terminal") {
    for (i = lines.length - 1; i >= 0; i--) {
      if (/^\$ \S/.test(lines[i])) return "the shell ran " + lines[i].slice(2);
    }
    return "the shell is waiting for a command";
  }
  if (s.kind === "agent") {
    var last = lines.length ? lines[lines.length - 1] : "";
    if (/^> \S/.test(last)) {
      var q = last.slice(2).split(" ");
      return "the agent is " + liveVerbNow(q[0]) + " " + q.slice(1).join(" ");
    }
    for (i = lines.length - 1; i >= 0; i--) {
      if (/^> \S/.test(lines[i])) {
        var p = lines[i].slice(2).split(" ");
        return "the agent just " + liveVerb(p[0]) + " " + p.slice(1).join(" ");
      }
    }
    return "the agent is starting";
  }
  var seq = s.seq || [];
  var st = seq[LIVE.seq[s.id] || 0];
  if (st && st.act) return st.act;
  return "the agent is working";
}

/* ---------- the scripted player ---------- */

function liveTick() {
  LIVE.clock += 2;
  LIVE.tickCount += 1;
  var all = liveSessions();
  for (var i = 0; i < all.length; i++) {
    var s = all[i];
    /* a session that already stopped in the data is frozen: no frames, no
     * steps, no new output. only the terminal ends on its own. */
    if (LIVE.ended[s.id] || s.state === "stopped") continue;
    if (s.kind === "browser" || s.kind === "device") {
      /* you have the pointer: the agent holds still until you give it back */
      if (LIVE.ctrl[s.id]) continue;
      LIVE.frames[s.id] = (LIVE.frames[s.id] || 0) + 1;
      var seq = s.seq || [];
      if (seq.length && LIVE.tickCount % 3 === 0) {
        LIVE.seq[s.id] = ((LIVE.seq[s.id] || 0) + 1) % seq.length;
        livePush(s, liveClock(LIVE.clock), "frame",
          "frame " + LIVE.frames[s.id] + " delivered: " + seq[LIVE.seq[s.id]].act);
      }
      if (LIVE.tickCount % 5 === 0) {
        livePush(s, liveClock(LIVE.clock), "mcp",
          "mcp: stratum." + s.kind + ".act -> " + s.id + " frame " + LIVE.frames[s.id]);
      }
    } else if (s.kind === "terminal") {
      var line = LIVE_TERM_EXTRA.shift();
      if (line) {
        var o = LIVE.out[s.id] || (LIVE.out[s.id] = []);
        o.push(line);
      }
      if (liveLeft(s) <= 0) {
        LIVE.ended[s.id] = true;
        LIVE.endedAt[s.id] = LIVE.clock;
        livePush(s, liveClock(LIVE.clock), "system",
          "the session ended and the machine was destroyed with it");
      }
    } else if (s.kind === "agent") {
      var turn = LIVE_AGENT_EXTRA.shift();
      if (turn) {
        var o2 = LIVE.out[s.id] || (LIVE.out[s.id] = []);
        o2.push(turn);
      }
    }
  }
  /* the surface redraws itself once the state moved */
  if (LIVE.onTick) LIVE.onTick();
}

/* ---------- the surface ---------- */

/* the one header line: what this is, what state it is in, and the way to the
 * other sessions. the sidebar is the way back to the other views. */
function liveHead(s, count) {
  var st = liveState(s);
  return '<header class="lhead">' +
    '<span class="lpillar">' + esc(livePillar(s.kind)) + "</span>" +
    '<span class="lttl">' + esc(s.title) + "</span>" +
    '<span class="lstate ' + (st === "stopped" ? "sstop" : "srun") + '" data-live="state">' +
      esc(st) + "</span>" +
    '<span class="lwhen" data-live="when">' + esc(liveWhen(s)) + "</span>" +
    '<span class="lspacer"></span>' +
    '<button type="button" class="lq" data-act="picker" aria-controls="lpicker"' +
      ' aria-expanded="' + (LIVE.pickerOpen ? "true" : "false") + '">' +
      count + " sessions</button>" +
    "</header>";
}

/* the other streams, one click away and out of the way until then */
function livePicker(all, cur) {
  var rows = [];
  for (var i = 0; i < all.length; i++) {
    var s = all[i];
    var st = liveState(s);
    rows.push(
      '<button type="button" class="lprow' + (s.id === cur.id ? " on" : "") + '"' +
        ' aria-current="' + (s.id === cur.id ? "true" : "false") + '"' +
        ' data-act="session" data-id="' + esc(s.id) + '">' +
        '<span class="lpt">' + esc(s.title) + "</span>" +
        '<span class="lpp">' + esc(livePillar(s.kind)) + "</span>" +
        '<span class="lps ' + (st === "stopped" ? "sstop" : "srun") + '" data-live="pstate"' +
          ' data-id="' + esc(s.id) + '">' + esc(st) + "</span>" +
        '<span class="lpm">' + esc(s.machine || "") + "</span>" +
        '<span class="lpe" data-live="elapsed" data-id="' + esc(s.id) + '">' +
          esc(liveDur(liveElapsed(s))) + "</span>" +
      "</button>");
  }
  return '<div class="lpick" id="lpicker">' + rows.join("") + "</div>";
}

/* ---------- the surfaces ---------- */

/* the caption: what this is, where it runs, what state the stream is in, and
 * the way to take the pointer away from the agent. */
function liveCap(s) {
  var v = liveView(s);
  var media = SURF.mode(s) === "media";
  var what = "the page";
  if (s.kind === "device") what = v.device || "a device";
  else if (s.kind === "terminal") what = "a shell";
  else if (s.kind === "agent") what = "the agent";
  var size = s.kind === "device" ? (v.size || "") : "";
  var st = liveState(s);
  var held = !!LIVE.ctrl[s.id];
  var word = held ? "yours" : st;
  var cls = held ? "lcap-yours" : (st === "stopped" ? "lcap-stop" : "lcap-run");
  var frames = LIVE.frames[s.id] || 0;
  var tail = media
    ? '<span class="lcap-n" data-live="frames">' + frames + " frames</span>"
    : (s.ttl_seconds ? '<span class="lcap-n" data-live="ttl">' + esc(liveLeftText(s)) + "</span>" : "");
  var ctl = media
    ? '<button type="button" class="lctl" data-act="control" data-live="ctl"' +
      ' aria-pressed="' + (held ? "true" : "false") + '"' +
      ' aria-describedby="lnow"' +
      ' aria-busy="' + (LIVE.busy[s.id] ? "true" : "false") + '"' +
      (st === "stopped" || LIVE.busy[s.id] ? " disabled" : "") + ">" +
      (held ? "give the pointer back" : "take the pointer") + "</button>"
    : "";
  return '<div class="lcap">' +
    '<span class="lcap-v">' + esc(what) + (size ? " " + esc(size) : "") + "</span>" +
    '<span class="lcap-k">on ' + esc(s.machine || "a machine") + "</span>" +
    tail +
    '<span class="lspacer"></span>' +
    '<span class="lcap-live ' + cls + '" data-live="stream">' + esc(word) + "</span>" +
    ctl +
    "</div>";
}

/* the picture of a media session. the container stays the same node; only
 * the drawing inside it is swapped, so a click never lands on a new node. */
function liveMedia(s) {
  var lines = liveLines(s);
  var mark = liveMark(s, lines);
  var f = SURF.frame(s, liveView(s));
  return '<div class="lframe" data-live="pic">' +
    SURF.picture(s, liveView(s), lines, mark, !!LIVE.ctrl[s.id]) +
    "</div>" +
    '<p class="lpict"><span class="lpict-t" data-live="focus">the agent is on: ' +
    esc(SURF.focus(lines, mark)) + "</span>" +
    '<span class="lpict-m">mock picture</span></p>';
}

/* the terminal of a terminal session. the real renderer is moved into this
 * slot, so the buffer and the scrollback survive a redraw. */
function liveTerm(s) {
  if (!TERM.ok) {
    return '<p class="llegend">the terminal did not load. vendor/xterm.js is missing.</p>';
  }
  return '<div class="lterm-slot" data-live="termslot"></div>';
}

/* the row under the terminal. the ephemeral terminal only shows the commands
 * the agent ran, so it takes no input. */
function liveTermRow(s) {
  return '<p class="llegend">each $ line is a command the agent ran. this terminal takes no input.</p>';
}

/* the chat of a cloud agent. the transcript sits above and scrolls; the
 * composer sits under it and does not, so the caret survives a redraw.
 *
 * the thread is one reading column and the composer is one card, so the
 * page reads as a conversation and not as a stack of panes. */
function liveChat(s) {
  var off = liveState(s) === "stopped";
  var who = liveAgentName(s);
  return '<div class="lchat" data-live="chat" role="log" aria-live="off" ' +
      'aria-label="the conversation with the cloud agent">' +
      SURF.chat(liveLines(s), who) +
    "</div>" +
    /* the newest line is announced through the live region in the shell, not
     * one that lives here. a region born with its text is not announced by
     * every screen reader, and this one has to speak when the answer landed
     * while you were on another screen. */
    '<form class="lchat-form">' +
      '<div class="lchat-box">' +
        '<input class="lchat-in" id="lchat-in" name="msg" type="text" ' +
          'autocomplete="off" aria-label="message the cloud agent" ' +
          'aria-describedby="lnow" ' +
          (off ? " disabled" : "") +
          ' placeholder="ask ' + esc(who) + ' something">' +
        '<button class="lchat-send" type="submit"' + (off ? " disabled" : "") + ">send</button>" +
      "</div>" +
    "</form>";
}

/* how long the ephemeral terminal has left */
function liveLeftText(s) {
  var left = liveLeft(s);
  if (left <= 0) return "expired";
  return liveDur(left) + " left";
}

/* the foot: the event log behind a door, and the fact that this is a mock */
function liveFoot(s) {
  var n = liveEvents(s).length;
  return '<footer class="lfoot">' +
    '<button type="button" class="lq" data-act="events" data-live="evbtn"' +
      ' aria-controls="levents"' +
      ' aria-expanded="' + (LIVE.eventsOpen ? "true" : "false") + '">' +
      (LIVE.eventsOpen ? "hide the events" : "show the " + n + " events") + "</button>" +
    '<span class="lspacer"></span>' +
    '<span class="lmock">mock data</span>' +
    "</footer>";
}

/* the event log, once it is asked for */
function liveEventRows(s) {
  var evs = liveEvents(s);
  var rows = [];
  for (var i = 0; i < evs.length; i++) {
    rows.push('<div class="lev"><span class="lev-t">' + esc(evs[i][0]) + "</span>" +
      '<span class="lev-k">' + esc(evs[i][1]) + "</span>" +
      '<span class="lev-x">' + esc(evs[i][2]) + "</span></div>");
  }
  return rows.join("");
}

function liveEventsBox(s) {
  return '<div class="levbox" id="levents" data-live="events">' + liveEventRows(s) + "</div>";
}

function liveBody() {
  var all = liveSessions();
  if (!all.length) return '<div class="lsurf"><p class="lnow">no stream is open</p></div>';
  var s = liveSession(LIVE.sel) || all[0];
  /* the chat keeps its context in the reading column, so the session and the
   * words in it read as one thing. the other surfaces use the full width. */
  var chat = s.kind === "agent" && SURF.mode(s) !== "media";
  var h = ['<div class="lsurf' + (chat ? " lsurf-chat" : "") + '">'];
  h.push(liveHead(s, all.length));
  if (LIVE.pickerOpen) h.push(livePicker(all, s));
  h.push('<p class="lhero">' + esc(s.hero || s.title) + "</p>");
  h.push('<p class="lnow" id="lnow" data-live="now">' + esc(liveAct(s)) + "</p>");
  h.push(liveCap(s));
  if (SURF.mode(s) === "media") {
    h.push(liveMedia(s));
  } else if (s.kind === "agent") {
    h.push(liveChat(s));
  } else {
    h.push(liveTerm(s));
    h.push(liveTermRow(s));
  }
  if (LIVE.eventsOpen) h.push(liveEventsBox(s));
  h.push(liveFoot(s));
  h.push("</div>");
  return h.join("");
}

/* The tick repaints only the parts that move. The slab, the header and the
 * buttons stay the same node, so a click and a caret survive the redraw.
 * Only the nodes marked with data-live are touched. */
function livePaint(force) {
  var all = liveSessions();
  if (!all.length) return;
  var s = liveSession(LIVE.sel) || all[0];
  var lines = liveLines(s);
  var mark = liveMark(s, lines);
  var media = SURF.mode(s) === "media";

  if (media) {
    /* the picture is drawn from the very lines the agent reads, so it can
     * never disagree with the agent. only the drawing inside the container
     * is swapped, so the container keeps its place. */
    var picBox = document.querySelector('.lsurf [data-live="pic"]');
    if (picBox) {
      var pic = SURF.picture(s, liveView(s), lines, mark, !!LIVE.ctrl[s.id]);
      if (pic !== LIVE.picHtml) {
        LIVE.picHtml = pic;
        picBox.innerHTML = pic;
      }
    }
    var focEl = document.querySelector('.lsurf [data-live="focus"]');
    if (focEl) focEl.textContent = "the agent is on: " + SURF.focus(lines, mark);
  } else if (s.kind === "agent") {
    /* the chat rows. only the transcript is swapped, so the composer keeps
     * the caret while the agent works. */
    if (LIVE.chatSession !== s.id) {
      LIVE.chatSession = s.id;
      LIVE.chatHtml = null;
    }
    var chatBox = document.querySelector('.lsurf [data-live="chat"]');
    if (chatBox) {
      /* a fresh element (the events toggle rebuilt the body) starts at the
       * top, so put it back at the end. an old one keeps where you scrolled. */
      var fresh = chatBox !== LIVE.chatNode;
      LIVE.chatNode = chatBox;
      var rows = SURF.chat(lines, liveAgentName(s));
      if (rows !== LIVE.chatHtml) {
        LIVE.chatHtml = rows;
        chatBox.innerHTML = rows;
        fresh = true;
      }
      if (fresh) chatBox.scrollTop = chatBox.scrollHeight;
      /* announce only lines that arrived since the last paint: the first
       * spoken line of the new tail, with call output and your own echoes
       * skipped, so sending a message does not repeat the last reply. */
      var chatFrom = LIVE.chatN[s.id] || 0;
      if (lines.length > chatFrom) {
        LIVE.chatN[s.id] = lines.length;
        publishChatStatus(s, lines, chatFrom);
      }
      /* a redraw swapped the composer in fresh; put the draft for this
       * session back so opening the event log or the picker does not eat
       * what you typed. */
      var inEl = document.querySelector('.lsurf .lchat-in');
      if (inEl) {
        var draft = DRAFTS[s.id] || "";
        if (inEl.value !== draft) inEl.value = draft;
      }
    }
    /* a stopped session reads no more messages. the reason is in .lnow.
     * the send button only lights up when there is something to send. */
    var off = liveState(s) === "stopped";
    var inEl = document.querySelector('.lsurf .lchat-in');
    var sendEl = document.querySelector('.lsurf .lchat-send');
    if (inEl) inEl.disabled = off;
    if (sendEl) sendEl.disabled = off || !inEl || !inEl.value.trim();
  } else {
    TERM.sync(s, lines);
  }

  var st = liveState(s);
  var stEl = document.querySelector('.lsurf [data-live="state"]');
  if (stEl) {
    stEl.textContent = st;
    stEl.className = "lstate " + (st === "stopped" ? "sstop" : "srun");
  }
  var whenEl = document.querySelector('.lsurf [data-live="when"]');
  if (whenEl) whenEl.textContent = liveWhen(s);
  var nowEl = document.querySelector('.lsurf [data-live="now"]');
  if (nowEl) {
    nowEl.textContent = liveAct(s);
    nowEl.className = "lnow" + (LIVE.fail[s.id] ? " lnow-err" : "");
  }

  var evBtn = document.querySelector('.lsurf [data-live="evbtn"]');
  if (evBtn) {
    evBtn.textContent = LIVE.eventsOpen
      ? "hide the events"
      : "show the " + liveEvents(s).length + " events";
  }
  var frEl = document.querySelector('.lsurf [data-live="frames"]');
  if (frEl) frEl.textContent = (LIVE.frames[s.id] || 0) + " frames";
  var ttlEl = document.querySelector('.lsurf [data-live="ttl"]');
  if (ttlEl) ttlEl.textContent = liveLeftText(s);

  /* the stream word, and the way to take the pointer away from the agent */
  var held = !!LIVE.ctrl[s.id];
  var streamEl = document.querySelector('.lsurf [data-live="stream"]');
  if (streamEl) {
    streamEl.textContent = held ? "yours" : st;
    streamEl.className = "lcap-live " + (held ? "lcap-yours" : (st === "stopped" ? "lcap-stop" : "lcap-run"));
  }
  var ctlEl = document.querySelector('.lsurf [data-live="ctl"]');
  if (ctlEl) {
    ctlEl.textContent = held ? "give the pointer back" : "take the pointer";
    ctlEl.setAttribute("aria-pressed", held ? "true" : "false");
    ctlEl.className = "lctl" + (held ? " lheld" : "");
    ctlEl.setAttribute("aria-busy", LIVE.busy[s.id] ? "true" : "false");
    ctlEl.disabled = st === "stopped" || !!LIVE.busy[s.id];
  }

  if (LIVE.eventsOpen) {
    var box = document.querySelector('.lsurf [data-live="events"]');
    if (box) {
      var rows = liveEventRows(s);
      if (rows !== LIVE.eventsHtml) {
        LIVE.eventsHtml = rows;
        var keep = box.scrollTop;
        box.innerHTML = rows;
        box.scrollTop = keep;
      }
    }
  }

  var els = document.querySelectorAll('.lsurf [data-live="elapsed"]');
  for (var i = 0; i < els.length; i++) {
    var ps = liveSession(els[i].getAttribute("data-id"));
    if (ps) els[i].textContent = liveDur(liveElapsed(ps));
  }
  var sts = document.querySelectorAll('.lsurf [data-live="pstate"]');
  for (var j = 0; j < sts.length; j++) {
    var qs = liveSession(sts[j].getAttribute("data-id"));
    if (!qs) continue;
    var pst = liveState(qs);
    sts[j].textContent = pst;
    sts[j].className = "lps " + (pst === "stopped" ? "sstop" : "srun");
  }
}

/* ---------- the public surface ---------- */

LIVE.start = function () {
  var all = liveSessions();
  for (var i = 0; i < all.length; i++) {
    var s = all[i];
    LIVE.frames[s.id] = s.frames || 0;
    LIVE.extra[s.id] = [];
    LIVE.out[s.id] = [];
    LIVE.seq[s.id] = 0;
    LIVE.ended[s.id] = false;
    LIVE.ctrl[s.id] = false;
    LIVE.wait[s.id] = 0;
    LIVE.fail[s.id] = null;
    LIVE.failed[s.id] = false;
    LIVE.busy[s.id] = false;
  }
  LIVE.picHtml = null;
  LIVE.chatHtml = null;
  LIVE.chatSession = null;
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

/* you type a message to the cloud agent. it reads it, then answers. */
LIVE.send = function (text) {
  var s = liveSession(LIVE.sel);
  if (!s || !text) return false;
  /* a stopped session reads no more messages. say so instead of promising. */
  if (liveState(s) === "stopped") return false;
  var out = LIVE.out[s.id] || (LIVE.out[s.id] = []);
  /* the first attempt on a flaky session fails. the text stays in the box
   * and the line says what to do next. */
  if (s.flaky && !LIVE.failed[s.id]) {
    LIVE.failed[s.id] = true;
    LIVE.fail[s.id] = "the message did not go: the agent did not answer in time. press send again";
    /* the transcript as it stands, so the line that is read out is the one
     * that just arrived and not one from earlier in the session */
    var from = liveLines(s).length;
    out.push("!! the message did not go: the agent did not answer in time. press send again");
    publishChatStatus(s, liveLines(s), from);
    livePush(s, liveClock(LIVE.clock), "error",
      "the message did not go: the agent did not answer in time");
    if (LIVE.onTick) LIVE.onTick();
    return false;
  }
  LIVE.fail[s.id] = null;
  out.push("you> " + text);
  LIVE.wait[s.id] = (LIVE.wait[s.id] || 0) + 1;
  livePush(s, liveClock(LIVE.clock), "you", text);
  /* show the line straight away. the answer comes a beat later. */
  if (LIVE.onTick) LIVE.onTick();
  var reply = SURF.answer(text);
  setTimeout(function () {
    /* the answer can be prose, a call and its output, so every line goes in */
    /* the transcript as it stands, so the line that is read out is the one
     * that just arrived and not one from earlier in the session */
    var from = liveLines(s).length;
    for (var i = 0; i < reply.length; i++) out.push(reply[i]);
    /* one reply finished. the line keeps waiting while another is in the
     * air, so two sends do not clear the state early. */
    LIVE.wait[s.id] = Math.max(0, (LIVE.wait[s.id] || 0) - 1);
    /* the answer is read out here, so it is heard even when the live screen
     * is not the one on show. the paint would say the same thing again, so
     * the count is moved past it. */
    publishChatStatus(s, liveLines(s), from);
    /* the count belongs to the session the reply is for, not to the one on
     * screen, so a reply that lands while another session is open is not
     * read out twice when you come back. */
    LIVE.chatN[s.id] = liveLines(s).length;
    if (LIVE.onTick) LIVE.onTick();
  }, 900);
  return true;
};

/* the composer under the chat. the form is not inside the transcript, so a
 * redraw never takes the caret away from you. */
document.addEventListener("submit", function (ev) {
  var form = ev.target;
  if (!form || !form.classList || !form.classList.contains("lchat-form")) return;
  ev.preventDefault();
  var input = form.querySelector(".lchat-in");
  if (!input) return;
  var text = input.value;
  if (!text.trim()) return;
  if (!LIVE.send(text)) {
    /* the send failed. the text stays where it was, the caret stays too. */
    input.focus();
    return;
  }
  input.value = "";
  if (LIVE.sel) DRAFTS[LIVE.sel] = "";
  var sendEl = form.querySelector(".lchat-send");
  if (sendEl) sendEl.disabled = true;
  input.focus();
});

/* the send button follows the box: empty means nothing to send, so it stays
 * dim until there is a message. */
document.addEventListener("input", function (ev) {
  var el = ev.target;
  if (!el || !el.classList || !el.classList.contains("lchat-in")) return;
  var sendEl = document.querySelector('.lsurf .lchat-send');
  if (sendEl) sendEl.disabled = !el.value.trim();
  if (LIVE.sel) DRAFTS[LIVE.sel] = el.value;
});

/* take the pointer from the agent, or hand it back */
LIVE.toggleCtrl = function () {
  var s = liveSession(LIVE.sel);
  if (!s || liveState(s) === "stopped") return;
  if (LIVE.busy[s.id]) return;
  /* the handoff is a round trip to the agent, so it takes a moment. the
   * button waits, and the line says the pointer is on its way. */
  LIVE.busy[s.id] = true;
  if (LIVE.onTick) LIVE.onTick();
  setTimeout(function () {
    LIVE.busy[s.id] = false;
    /* the first handoff on a flaky session fails. the pointer stays with the
     * agent and the line says so. */
    if (s.flaky && !LIVE.failed[s.id]) {
      LIVE.failed[s.id] = true;
      LIVE.fail[s.id] = "the pointer did not come: the agent was mid-step. press the button again";
      livePush(s, liveClock(LIVE.clock), "error",
        "the pointer did not come: the agent was mid-step");
      announce(LIVE.fail[s.id]);
    } else {
      LIVE.fail[s.id] = null;
      LIVE.ctrl[s.id] = !LIVE.ctrl[s.id];
      livePush(s, liveClock(LIVE.clock), "control",
        LIVE.ctrl[s.id] ? "you took the pointer" : "you gave the pointer back");
      announce(LIVE.ctrl[s.id] ? "you took the pointer" : "you gave the pointer back");
    }
    if (LIVE.onTick) LIVE.onTick();
  }, 700);
};

/* the result of the handoff arrives after the button was pressed, so it goes
 * into a status region of its own. the transcript cannot carry it: that is a
 * log with the live region off, or every line of it would be announced. */
function announce(text) {
  var el = document.querySelector('[data-live="handoff"]');
  if (el) el.textContent = text;
}

LIVE.body = liveBody;
LIVE.paint = livePaint;
