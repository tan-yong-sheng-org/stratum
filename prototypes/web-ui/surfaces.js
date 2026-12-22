/* The surfaces: what a session looks like while you watch it.
 *
 * Two kinds of session, two kinds of surface.
 *
 * A media session (a browser page, an android device) is a picture. The
 * picture is drawn from the very lines the agent reads, so the picture and
 * the agent can never disagree about what is on the screen. The element the
 * agent is acting on gets a ring.
 *
 * A terminal session (the cloud agent, the ephemeral terminal) is text. Each
 * line says who typed it: you, the command, the agent, the output.
 *
 * This file loads after data.js and before live.js. esc() lives in app.js and
 * is only used here at render time.
 */
var SURF = {};

/* the viewport each kind of session is drawn at */
SURF.frames = { browser: { w: 1280, h: 800 }, device: { w: 360, h: 780 } };

SURF.mode = function (s) {
  return (s.kind === "browser" || s.kind === "device") ? "media" : "terminal";
};

SURF.frame = function (s, v) {
  v = v || s.view || {};
  if (s.kind === "device") {
    var bits = String(v.size || "360x780").split("x");
    return { w: parseInt(bits[0], 10) || 360, h: parseInt(bits[1], 10) || 780 };
  }
  return SURF.frames.browser;
};

/* how each element of a page is drawn */
SURF.roles = {
  heading: { size: 26, weight: 700, h: 40, gap: 18, tone: "strong" },
  text: { size: 16, weight: 400, h: 28, gap: 10, tone: "text" },
  field: { size: 16, weight: 400, h: 38, gap: 14, tone: "text", box: true },
  button: { size: 16, weight: 600, h: 40, gap: 16, tone: "on", box: true, solid: true },
  result: { size: 16, weight: 400, h: 30, gap: 10, tone: "text", box: true }
};

/* the states an element can be in, said after the label */
SURF.notes = ["filled in", "sent", "pressed", "selected", "opened", "closed"];

SURF.width = function (text, size, weight) {
  return String(text).length * size * (weight >= 600 ? 0.58 : 0.53);
};

SURF.fit = function (text, size, weight, maxw) {
  if (SURF.width(text, size, weight) <= maxw) return text;
  var per = size * (weight >= 600 ? 0.58 : 0.53);
  var n = Math.max(1, Math.floor(maxw / per) - 1);
  return String(text).slice(0, n) + "...";
};

/* a screen line is "role    label" */
SURF.parts = function (line) {
  var m = /^(\S+)\s{2,}(\S.*)$/.exec(line);
  if (!m || !SURF.roles[m[1]]) return { role: "text", text: line };
  return { role: m[1], text: m[2] };
};

SURF.note = function (text) {
  for (var i = 0; i < SURF.notes.length; i++) {
    var n = SURF.notes[i];
    if (text.length > n.length + 2 && text.slice(-(n.length + 2)) === ", " + n) {
      return { text: text.slice(0, -(n.length + 2)), note: n };
    }
  }
  return { text: text, note: "" };
};

/* one element of the page, as svg */
SURF.element = function (role, text, x, y, maxw) {
  var spec = SURF.roles[role] || SURF.roles.text;
  var n = SURF.note(text);
  var h = spec.h;
  var label = n.text;
  var tw = SURF.width(label, spec.size, spec.weight);
  var nw = n.note ? SURF.width(", " + n.note, 13, 400) : 0;
  var bw = 0;
  var tx = 0;
  var by = y + h / 2 + spec.size * 0.36;
  var rect = "";
  var fill = spec.tone === "strong" ? "var(--surf-strong)" : "var(--surf-text)";
  var noteX = 0;

  if (spec.solid) {
    /* the note stands beside the button, never on it: ink on the near black
     * fill cannot be read. */
    var room = maxw - nw - 8;
    if (room < 44) { n.note = ""; nw = 0; room = maxw; }
    if (tw + 26 > room) {
      label = SURF.fit(label, spec.size, spec.weight, room - 26);
      tw = SURF.width(label, spec.size, spec.weight);
    }
    bw = Math.min(tw + 26, room);
    tx = x + (bw - tw) / 2;
    fill = "var(--surf-on)";
    noteX = x + bw + 8;
    rect = '<rect x="' + x + '" y="' + y + '" width="' + bw + '" height="' + h +
      '" rx="4" fill="var(--surf-strong)" />';
  } else {
    if (tw + nw > maxw) {
      label = SURF.fit(label, spec.size, spec.weight, maxw - nw);
      tw = SURF.width(label, spec.size, spec.weight);
    }
    if (spec.box) {
      bw = maxw;
      tx = x + 12;
      rect = '<rect x="' + x + '" y="' + y + '" width="' + bw + '" height="' + h +
        '" rx="4" fill="var(--surf-box)" stroke="var(--surf-line)" stroke-width="1" />';
    } else {
      bw = tw;
      tx = x;
    }
    noteX = tx + tw + 8;
  }

  var html = rect;
  html += '<text x="' + tx + '" y="' + by + '" font-size="' + spec.size +
    '" font-weight="' + spec.weight + '" fill="' + fill + '">' + esc(label) + "</text>";
  if (n.note) {
    html += '<text x="' + noteX + '" y="' + by +
      '" font-size="13" font-weight="400" fill="var(--surf-note)">' + esc(n.note) + "</text>";
  }
  return { html: html, h: h, box: { x: x, y: y, w: bw, h: h } };
};

/* the whole picture of a media session */
SURF.picture = function (s, v, lines, mark, held) {
  var f = SURF.frame(s, v);
  var w = f.w, h = f.h;
  var device = s.kind === "device";
  var pad = device ? 16 : 28;
  var chromeH = device ? 70 : 46;
  var out = [];
  out.push('<rect x="0" y="0" width="' + w + '" height="' + h + '" fill="var(--surf-page)" />');
  if (device) {
    out.push('<rect x="0" y="0" width="' + w + '" height="24" fill="var(--surf-chrome)" />');
    out.push('<text x="14" y="16" font-size="11" fill="var(--surf-muted)">09:42</text>');
    out.push('<text x="' + (w / 2) + '" y="16" font-size="11" text-anchor="middle" fill="var(--surf-muted)">' +
      esc(v.device || "") + "</text>");
    out.push('<text x="' + (w - 14) + '" y="16" font-size="11" text-anchor="end" fill="var(--surf-muted)">87%</text>');
    out.push('<rect x="0" y="24" width="' + w + '" height="46" fill="var(--surf-chrome)" />');
    out.push('<line x1="0" y1="70" x2="' + w + '" y2="70" stroke="var(--surf-line)" stroke-width="1" />');
    out.push('<text x="' + pad + '" y="54" font-size="15" font-weight="600" fill="var(--surf-strong)">' +
      esc(v.app || "") + "</text>");
  } else {
    out.push('<rect x="0" y="0" width="' + w + '" height="46" fill="var(--surf-chrome)" />');
    out.push('<line x1="0" y1="46" x2="' + w + '" y2="46" stroke="var(--surf-line)" stroke-width="1" />');
    var pw = Math.min(560, w - 48);
    out.push('<rect x="24" y="11" width="' + pw + '" height="24" rx="12" fill="var(--surf-box)" stroke="var(--surf-line)" stroke-width="1" />');
    out.push('<text x="38" y="28" font-size="13" fill="var(--surf-text)">' + esc(lines[0] || "") + "</text>");
  }
  var y = chromeH + (device ? 14 : 22);
  var avail = w - pad * 2;
  var ring = "";
  for (var i = 1; i < lines.length; i++) {
    var p = SURF.parts(lines[i]);
    var el = SURF.element(p.role, p.text, pad, y, avail);
    out.push(el.html);
    if (i === mark) {
      var b = el.box;
      ring = '<rect x="' + (b.x - 5) + '" y="' + (b.y - 5) + '" width="' + (b.w + 10) +
        '" height="' + (b.h + 10) + '" rx="7" fill="none" stroke="' +
        (held ? "var(--surf-held)" : "var(--surf-ring)") + '" stroke-width="3" />';
    }
    y += el.h + (SURF.roles[p.role] || SURF.roles.text).gap;
  }
  if (device) {
    out.push('<rect x="' + (w / 2 - 60) + '" y="' + (h - 16) +
      '" width="120" height="4" rx="2" fill="var(--surf-line)" />');
  }
  out.push(ring);
  var what = device ? (v.device || "device") : "the page";
  return '<svg class="lsvg" viewBox="0 0 ' + w + " " + h + '" width="' + w + '" height="' + h +
    '" preserveAspectRatio="xMidYMid meet" role="img" aria-label="' +
    esc(what + " on " + (s.machine || "a machine")) + '">' + out.join("") + "</svg>";
};

/* who typed a line of a transcript */
SURF.who = function (line, i) {
  if (/^you> /.test(line)) return "you";
  if (/^\$ /.test(line)) return "cmd";
  if (/^> /.test(line)) return "ag";
  if (/^  /.test(line)) return "out";
  if (i === 0) return "banner";
  return "out";
};

/* what the agent is pointing at, said in words */
SURF.focus = function (lines, mark) {
  if (mark < 0 || mark >= lines.length) return "nothing yet";
  var p = SURF.parts(lines[mark]);
  return p.text || "nothing yet";
};

/* what the cloud agent answers. a mock, and it says so in the view.
 * it speaks first, then it shows the call it made to answer, so the thread
 * reads as a person answering and not as a log of one more command. */
SURF.answer = function (text) {
  var t = String(text).toLowerCase();
  if (/status|state|envelope/.test(t)) {
    return [
      "one report per machine, one state per origin. i can walk you through it.",
      "> read internal/status/report.go",
      "  the envelope the fleet screen renders"
    ];
  }
  if (/plan|apply|component/.test(t)) {
    return [
      "let me show you what the plan would change before anything moves.",
      "> plan the apply",
      "  3 components would change on dev-box"
    ];
  }
  if (/test|build/.test(t)) {
    return [
      "the change is small. let me prove it compiles first.",
      "> run go test ./internal/status",
      "  ok"
    ];
  }
  if (/device|tap|android|phone/.test(t)) {
    return [
      "the screen is already open on the phone. i will tap the row you mean.",
      "> tap the basket row",
      "  the basket screen is open on pixel-7"
    ];
  }
  return [
    "noted. i will keep going from where you left off.",
    "> read the last file you touched",
    "  noted, I will keep going"
  ];
};

/* The chat of a cloud agent. It reads as a conversation: what you wrote
 * sits in a bubble on the right, the agent speaks in plain flow on the
 * left, and every call it made is one muted row that opens into the
 * output it got back.
 *
 * The wire does not change. "you> " is a line you wrote, "> " is a call
 * the agent made, a line that starts with a space is what came back from
 * it, and "!! " is a call that did not go. The lines come from the same
 * screen text the agent reads, so the thread can never disagree with what
 * is happening.
 *
 * The agent's name rides once at the top of its turn, not on every line,
 * so a paragraph of prose is not a column of repeated names. */
SURF.chat = function (lines, name) {
  var blocks = [];
  var turn = null;
  var call = null;
  var head = "";

  function openTurn() {
    if (!turn) {
      turn = { rows: [] };
      blocks.push(turn);
    }
    return turn;
  }

  for (var i = 0; i < lines.length; i++) {
    var raw = String(lines[i]);
    if (/^you> /.test(raw)) {
      turn = null;
      call = null;
      blocks.push({ kind: "you", text: raw.slice(5) });
      continue;
    }
    if (/^!! /.test(raw)) {
      turn = null;
      call = null;
      blocks.push({ kind: "err", text: raw.slice(3) });
      continue;
    }
    if (/^> /.test(raw)) {
      var said = raw.slice(2);
      var cut = said.indexOf(" ");
      call = {
        kind: "call",
        verb: cut < 0 ? said : said.slice(0, cut),
        arg: cut < 0 ? "" : said.slice(cut + 1),
        out: []
      };
      openTurn().rows.push(call);
      continue;
    }
    /* what came back from the call above, or the agent saying something */
    var text = raw.replace(/^\s+/, "");
    if (i === 0) {
      head = name && text.indexOf(name) === 0
        ? text.slice(name.length).replace(/^\s+/, "")
        : text;
      continue;
    }
    if (/^\s/.test(raw) && call) {
      call.out.push(text);
      continue;
    }
    if (!text) continue;
    openTurn().rows.push({ kind: "say", text: text });
  }

  var h = ['<div class="lchat-col">'];
  if (head) h.push('<p class="lchat-h">' + esc(head) + "</p>");
  for (var b = 0; b < blocks.length; b++) {
    var blk = blocks[b];
    if (blk.kind === "you") {
      h.push('<p class="lchat-y">' + esc(blk.text) + "</p>");
      continue;
    }
    if (blk.kind === "err") {
      h.push('<p class="lchat-e"><span class="lchat-x">!</span>' +
        esc(blk.text) + "</p>");
      continue;
    }
    h.push('<div class="lchat-turn">');
    if (name) h.push('<p class="lchat-who">' + esc(name) + "</p>");
    for (var r = 0; r < blk.rows.length; r++) {
      var row = blk.rows[r];
      if (row.kind === "say") {
        h.push('<p class="lchat-p">' + esc(row.text) + "</p>");
        continue;
      }
      h.push('<details class="lchat-d"><summary class="lchat-s">' +
        '<span class="lchat-v">' + esc(row.verb) + "</span>" +
        (row.arg ? ' <span class="lchat-a">' + esc(row.arg) + "</span>" : "") +
        "</summary>");
      if (row.out.length) {
        h.push('<pre class="lchat-o">' + esc(row.out.join("\n")) + "</pre>");
      }
      h.push("</details>");
    }
    h.push("</div>");
  }
  return h.join("") + "</div>";
};
