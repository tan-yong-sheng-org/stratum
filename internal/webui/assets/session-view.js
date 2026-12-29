"use strict";
// session-view.js - the work surface's view of a live session.

// ------------------------------------------------------------ the work surface

// The work surface is the whole window while a session is open. The sidebar,
// the banner, the chip strip and the big meta row are gone: the operator
// opened one session to watch one thing, and chrome around the answer is
// still chrome. What is left is the viewer, one line of facts about the
// session, and the input.

// openSession puts the work surface up for one session.
function openSession(id) {
  closeSheet();
  var sheet = document.getElementById("sheet");
  sheet.hidden = false;
  sheet.innerHTML =
    '<div class="sheet full work" role="dialog" aria-modal="true" aria-label="Session">' +
    '<div class="work-bar">' +
    '<button type="button" class="btn small" data-act="close">Sessions</button>' +
    '<span class="work-meta" id="w-meta"></span>' +
    '<button type="button" class="btn small" id="w-hold" data-act="hold"></button>' +
    '<button type="button" class="btn small" data-act="reconnect">Reconnect</button>' +
    "</div>" +
    '<div class="work-view" id="w-view"></div>' +
    '<div class="work-input" id="w-input"></div>' +
    '<p class="work-err" id="w-err" role="status" aria-live="polite"></p>' +
    "</div>";
  document.body.classList.add("in-session");

  live = {
    id: id,
    kind: "terminal",
    session: null,
    sock: null,
    lastSeq: 0,
    seen: {},
    items: [],
    refs: [],
    picURL: "",
    browNote: "",
    sig: "",
    lastFocus: document.activeElement
  };

  // The session is on its way. The surface says so, so the operator reads a
  // line and not an empty box.
  paintWaiting();

  api("/api/sessions").then(function (d) {
    if (!live || live.id !== id) return;
    lastSessions = d.sessions || [];
    var s = lastSessions.filter(function (x) { return x.id === id; })[0];
    if (!s) {
      // The session is gone before it could be shown. The surface closes and
      // the list says why, rather than the operator staring at nothing.
      closeSheet();
      var f = document.getElementById("flash");
      if (f) {
        f.textContent = "That session is not in the list any more. It may have ended.";
        f.className = "flash err";
      }
      return;
    }
    live.kind = s.kind;
    live.session = s;
    paintLive();
    openSocket(id);
    if (s.kind === "browser") refreshPicture();
    tick();
    focusWork();
  }).catch(function (err) {
    setWorkError(err.message);
  });
}

// paintWaiting draws the surface for the moment before the session arrives.
// It is the same shape as the live surface with one line of words in it, so
// nothing jumps when the real thing lands.
function paintWaiting() {
  var meta = document.getElementById("w-meta");
  if (meta) meta.textContent = "Opening the session...";
  var hold = document.getElementById("w-hold");
  if (hold) { hold.textContent = "Take"; hold.disabled = true; }
  var view = document.getElementById("w-view");
  if (view) view.innerHTML = '<div class="empty">Opening the session...</div>';
}

// paintLive draws the work surface: the compact meta line and the viewer.
// The input is drawn apart, because a redraw of the viewer must not throw
// away what the operator has typed.
function paintLive() {
  if (!live) return;
  var view = document.getElementById("w-view");
  if (!view || !live.session) return;
  // The input only changes when the kind or the holder changes, so it is
  // redrawn then and not on every event.
  var sig = live.kind + "|" + holderWord(live.session) + "|" + (isLive(live.session) ? "1" : "0");
  if (sig !== live.sig) {
    live.sig = sig;
    paintWorkInput();
  }
  var meta = document.getElementById("w-meta");
  if (meta) meta.textContent = metaLine(live.session);
  var hold = document.getElementById("w-hold");
  if (hold) {
    hold.textContent = holderWord(live.session) === "you" ? "Release" : "Take";
    hold.disabled = !isLive(live.session);
  }
  var top = view.scrollTop;
  var before = view.scrollHeight;
  view.innerHTML = viewMarkup();
  if (live.picURL) {
    var img = document.getElementById("w-pic");
    if (img) img.src = live.picURL;
  }
  // New output scrolls to the end. Otherwise the reader keeps their place.
  if (view.scrollHeight > before) view.scrollTop = view.scrollHeight;
  else view.scrollTop = top;
}

// metaLine is the one line of facts about the session: the machine, the kind,
// who holds it, how long is left and how it ended.
function metaLine(s) {
  var bits = [];
  if (s.machine) bits.push(s.machine);
  bits.push(kindLabel(s.kind));
  bits.push(holderWord(s));
  var left = timeLeft(s);
  if (left) bits.push(left);
  // An open session has no end reason yet, so the line does not carry one.
  if (!isLive(s)) bits.push(endReason(s));
  return bits.join(" - ");
}

// paintWorkInput draws the input line and the note that says who may type.
function paintWorkInput() {
  var box = document.getElementById("w-input");
  if (!box || !live || !live.session) return;
  var s = live.session;
  var mine = holderWord(s) === "you";
  var open = isLive(s);
  var usable = mine && open;
  var h = "";
  if (live.kind === "browser") {
    h += '<div class="work-acts">' +
      '<button type="button" class="btn small" data-act="browse" data-args="snapshot">Snapshot</button>' +
      '<button type="button" class="btn small" data-act="browse" data-args="get text">Get text</button>' +
      "</div>";
  }
  h += '<form class="workline" id="w-form">' +
    '<input id="w-text" class="worktext" type="text" autocomplete="off" spellcheck="false" aria-label="' +
    esc(inputLabel(live.kind)) + '" placeholder="' + esc(inputLabel(live.kind)) + '"' +
    (usable ? "" : " disabled") + ">" +
    '<button type="submit" class="btn primary"' + (usable ? "" : " disabled") + ">" +
    esc(inputVerb(live.kind)) + "</button></form>";
  if (!open) {
    h += '<p class="work-hint">This session is closed. What it said is kept here for reading.</p>';
  } else if (!mine) {
    h += '<p class="work-hint">' + esc(holderNote(s)) + "</p>";
  }
  box.innerHTML = h;
}

// inputLabel is the placeholder on the input line, and inputVerb is the
// button on it. They differ by kind, because the kinds take different things.
function inputLabel(kind) {
  if (kind === "agent") return "Type a message, then press Enter";
  if (kind === "browser") return "Type a command: open, snapshot, click, fill, get";
  return "Type a line, then press Enter";
}

function inputVerb(kind) {
  if (kind === "terminal") return "Run";
  return "Send";
}

// viewMarkup draws the viewer for the kind of session. A terminal shows its
// output, an agent shows the conversation, a browser shows the screen.
function viewMarkup() {
  if (live.kind === "agent") return agentMarkup();
  if (live.kind === "browser") return browserMarkup();
  return terminalMarkup();
}

// terminalMarkup shows what the machine said. The output is in the machine's
// own font, because a line of shell output read in a proportional font is
// hard to read.
function terminalMarkup() {
  var h = '<div class="term-out">';
  if (!live.items.length) h += emptyBox("Nothing has come back yet.");
  live.items.forEach(function (it) {
    if (it.kind === "sent") h += '<pre class="term-block sent">' + esc(it.text) + "</pre>";
    else if (it.kind === "err") h += '<pre class="term-block err">' + esc(it.text) + "</pre>";
    else if (it.kind === "note") h += '<p class="term-note">' + esc(it.text) + "</p>";
    else h += '<pre class="term-block">' + esc(it.text) + "</pre>";
  });
  h += "</div>";
  return h;
}

// agentMarkup shows the conversation with the agent. The reply is a bubble.
// The tool calls and the errors are smaller lines under it, because they are
// the machinery and not the answer.
function agentMarkup() {
  var h = '<div class="chat">';
  if (!live.items.length) h += emptyBox("The agent has not said anything yet.");
  live.items.forEach(function (it) {
    if (it.kind === "bubble") h += '<div class="bubble">' + esc(it.text) + "</div>";
    else if (it.kind === "sent") h += '<div class="bubble sent">' + esc(it.text) + "</div>";
    else if (it.kind === "tool") h += '<p class="tool-line">' + esc(it.text) + "</p>";
    else if (it.kind === "error") h += '<p class="tool-line err">' + esc(it.text) + "</p>";
    else h += '<pre class="term-block">' + esc(it.text) + "</pre>";
  });
  h += "</div>";
  return h;
}

// browserMarkup shows the screen of the browser session and the elements the
// operator can act on. The refs come from the last snapshot, so the list is
// what the operator can click or type into right now.
function browserMarkup() {
  var h = '<div class="browser">';
  h += '<img class="brow-pic" id="w-pic" alt="The screen of the browser session"';
  if (live.picURL) h += ' src="' + live.picURL + '"';
  h += ">";
  h += '<div class="brow-bar">' +
    '<button type="button" class="btn small" data-act="browse-pic">Refresh the screen</button>' +
    '<span class="pic-note" id="w-brow-note">' + esc(live.browNote) + "</span></div>";
  if (live.refs.length) {
    h += '<div class="refs"><div class="block-title">Elements you can act on</div>';
    h += '<div class="reflist">' + live.refs.map(function (r) {
      return '<span class="ref"><button type="button" class="refbtn" data-act="browse-ref" data-ref="' +
        esc(r.ref) + '">' + esc(r.ref) + "</button>" +
        (r.label ? '<span class="reflabel">' + esc(r.label) + "</span>" : "") + "</span>";
    }).join("") + "</div>";
    h += '<div class="fillrow"><label for="w-fill-ref">Fill into</label>' +
      '<select id="w-fill-ref" class="picker">' + live.refs.map(function (r) {
        return '<option value="' + esc(r.ref) + '">' + esc(r.ref) + "</option>";
      }).join("") + "</select>" +
      '<input id="w-fill-text" class="worktext" type="text" placeholder="Text to type" ' +
      'aria-label="Text to type into the element">' +
      '<button type="button" class="btn small" data-act="browse-fill">Fill</button></div>';
    h += "</div>";
  }
  h += "</div>";
  return h;
}

