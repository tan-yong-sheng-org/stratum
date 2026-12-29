"use strict";
// session-transport.js - the work surface's connection and its transport.

// openSocket opens the live connection for a session. The server sends what
// the session already said when a page connects, and then one frame for each
// new event.
function openSocket(id) {
  if (!live) return;
  var proto = location.protocol === "https:" ? "wss:" : "ws:";
  var sock = new WebSocket(proto + "//" + location.host + "/ws/sessions/" + encodeURIComponent(id));
  sock.lastSeq = live.lastSeq;
  live.sock = sock;
  sock.onmessage = function (msg) {
    // A frame from a connection that was replaced is not about this session
    // any more, so it is dropped.
    if (!live || live.sock !== sock) return;
    var data = null;
    try { data = JSON.parse(msg.data); } catch (e) { return; }
    if (!data) return;
    if (data.type === "history") {
      // The server replays what the session already said. The view is drawn
      // from scratch, so a reconnect does not print it twice.
      live.items = [];
      live.seen = {};
      live.lastSeq = 0;
      (data.events || []).forEach(function (ev) { applyEvent(ev); });
      if (live.sock) live.sock.lastSeq = live.lastSeq;
      paintLive();
      return;
    }
    if (data.type === "event") {
      applyEvent(data.event);
      paintLive();
      return;
    }
    // A frame that is an event on its own is taken as one.
    if (typeof data.seq === "number") {
      applyEvent(data);
      paintLive();
    }
  };
  sock.onclose = function () {
    if (!live || live.sock !== sock) return;
    setWorkError("The live connection closed. Reconnect to see more.");
  };
  sock.onerror = function () {
    if (!live || live.sock !== sock) return;
    setWorkError("The live connection failed. Reconnect to try again.");
  };
}

// reconnect opens the live connection again. It is what the operator presses
// when the connection dropped.
function reconnect() {
  if (!live) return;
  var id = live.id;
  var old = live.sock;
  live.sock = null;
  if (old) {
    try { old.close(); } catch (e) { /* it is already gone */ }
  }
  setWorkError("");
  openSocket(id);
}

// refreshSession reads the session again. The holder and the end reason can
// change while the operator is looking, so the surface follows them.
function refreshSession() {
  if (!live) return;
  var id = live.id;
  api("/api/sessions").then(function (d) {
    if (!live || live.id !== id) return;
    lastSessions = d.sessions || [];
    var s = lastSessions.filter(function (x) { return x.id === id; })[0];
    if (!s) return;
    var was = live.session;
    live.session = s;
    paintLive();
    // The list behind the open view has to follow the session. A session
    // that ended is history, not a running session.
    if (was && isLive(was) && !isLive(s)) repaintSessionList();
  }).catch(function () { /* the next event will try again */ });
}

// refreshList reads the sessions again and redraws the list behind the page.
function refreshList() {
  return api("/api/sessions").then(function (d) {
    if (live) return;
    lastSessions = d.sessions || [];
    repaintSessionList();
  }).catch(function () { /* the list keeps what it has */ });
}

var tickTimer = null;

function tick() {
  if (tickTimer) clearInterval(tickTimer);
  tickTimer = setInterval(function () {
    if (!live) { clearInterval(tickTimer); tickTimer = null; return; }
    refreshSession();
  }, 5000);
}

// closeSheet takes the work surface down and gives the page back.
function closeSheet() {
  if (tickTimer) { clearInterval(tickTimer); tickTimer = null; }
  var was = live;
  if (was) {
    if (was.sock) { try { was.sock.close(); } catch (e) { /* it is already gone */ } }
    if (was.picURL) URL.revokeObjectURL(was.picURL);
  }
  live = null;
  document.body.classList.remove("in-session");
  var sheet = document.getElementById("sheet");
  sheet.hidden = true;
  sheet.innerHTML = "";
}

// closeWork takes the work surface down and puts the focus back on the row
// it came from. The list is read again first, because the session behind the
// view may have ended while the operator was looking at it.
function closeWork() {
  var id = live ? live.id : "";
  closeSheet();
  refreshList().then(function () {
    var back = document.querySelector('#sess-lists button[data-act="open"][data-id="' + id + '"]');
    if (back) back.focus();
  });
}

// focusWork puts the keyboard on the input, because that is what the
// operator came to the session to use.
function focusWork() {
  var box = document.getElementById("w-text");
  if (box && !box.disabled) {
    box.focus();
    return;
  }
  var back = document.querySelector('#sheet button[data-act="close"]');
  if (back) back.focus();
}

// trapTab keeps the keyboard inside the work surface. It is a dialog, so Tab
// must not walk out of it into the page behind.
function trapTab(ev) {
  if (ev.key !== "Tab") return;
  var sheet = document.getElementById("sheet");
  if (!sheet) return;
  var items = sheet.querySelectorAll("button:not([disabled]), input:not([disabled]), select:not([disabled]), a[href]");
  if (!items.length) return;
  var first = items[0];
  var last = items[items.length - 1];
  var active = document.activeElement;
  if (ev.shiftKey && active === first) {
    ev.preventDefault();
    last.focus();
  } else if (!ev.shiftKey && active === last) {
    ev.preventDefault();
    first.focus();
  }
}

// setWorkError puts a message under the input, where the operator is looking.
function setWorkError(text) {
  var box = document.getElementById("w-err");
  if (box) box.textContent = text || "";
}

// holdSession takes the session or gives it up. One button does both, and
// its label says which of the two it is about to do.
function holdSession() {
  if (!live || !live.session) return;
  var action = holderWord(live.session) === "you" ? "release" : "take";
  api("/api/sessions/" + encodeURIComponent(live.id) + "/control", {
    method: "POST",
    body: { action: action }
  }).then(function (res) {
    var s = res && (res.session || res);
    if (s && s.id) {
      live.session = s;
      live.sig = "";
      paintLive();
    }
  }).catch(function (err) {
    setWorkError(err.message);
  });
}

// sendWork sends what the operator typed. Each kind takes different things: a
// terminal takes a line to run, an agent takes a message, and a browser takes
// a command.
function sendWork() {
  if (!live) return;
  var box = document.getElementById("w-text");
  if (!box || box.disabled) return;
  var line = box.value.trim();
  if (!line) return;
  var args = null;
  if (live.kind === "browser") {
    args = browserArgs(line);
    if (!args) {
      setWorkError("That is not a browser command. Use open, snapshot, click, fill or get.");
      return;
    }
  } else {
    args = [line];
  }
  box.value = "";
  setWorkError("");
  sendArgs(live.id, args);
}

// browserArgs turns a typed line into the arguments the browser tool takes.
// The verb comes first, and the rest of the line is what the verb is given.
function browserArgs(line) {
  var parts = String(line).trim().split(/\s+/);
  var verb = parts.shift().toLowerCase();
  if (verb === "snapshot") return ["snapshot"];
  if (verb === "open" || verb === "click" || verb === "get") {
    if (!parts.length) return null;
    return [verb].concat(parts);
  }
  if (verb === "fill") {
    // The text to type is the rest of the line, spaces and all.
    if (parts.length < 2) return null;
    var ref = parts.shift();
    return ["fill", ref, parts.join(" ")];
  }
  return null;
}

// sendArgs hands arguments to the session and puts the answer on the page.
function sendArgs(id, args) {
  return api("/api/sessions/" + encodeURIComponent(id) + "/input", {
    method: "POST",
    body: { args: args }
  }).then(function (res) {
    // The server answers with the event it recorded. A body that wraps it in
    // "event" is read the same way, so either shape draws the same line.
    var ev = res && (res.event || res);
    if (ev && typeof ev.seq === "number") applyEvent(ev);
    paintLive();
    return res;
  }).catch(function (err) {
    setWorkError(err.message);
    return null;
  });
}

// refreshPicture asks for the screen of a browser session. The server gives
// the picture as an image, or says in plain words why there is none.
function refreshPicture() {
  if (!live || live.kind !== "browser") return;
  var id = live.id;
  fetch("/api/sessions/" + encodeURIComponent(id) + "/picture", { credentials: "same-origin" })
    .then(function (res) {
      var type = res.headers.get("content-type") || "";
      if (!res.ok || type.indexOf("image") < 0) {
        return res.text().then(function (body) {
          var message = "The screen is not available.";
          try {
            var parsed = JSON.parse(body);
            if (parsed && parsed.error) message = parsed.error;
          } catch (e) { /* the body was not the error the server sends */ }
          throw new Error(message);
        });
      }
      return res.blob();
    })
    .then(function (blob) {
      if (!live || live.id !== id) return;
      if (live.picURL) URL.revokeObjectURL(live.picURL);
      live.picURL = URL.createObjectURL(blob);
      live.browNote = "";
      var img = document.getElementById("w-pic");
      if (img) img.src = live.picURL;
      var note = document.getElementById("w-brow-note");
      if (note) note.textContent = "";
    })
    .catch(function (err) {
      if (!live || live.id !== id) return;
      live.browNote = err.message;
      var note = document.getElementById("w-brow-note");
      if (note) note.textContent = err.message;
    });
}

