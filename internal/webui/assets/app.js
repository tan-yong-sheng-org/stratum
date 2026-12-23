"use strict";
// app.js - the stratum local surface.
//
// Every value on this page comes from the stratum binary: /api for the four
// screens, /ws/sessions/<id> for live session output. There is no mock data
// here, so an empty fleet renders an empty state and a hosting provider that
// did not answer reads differently from a machine that is gone.

// ------------------------------------------------------------- small helpers

function esc(s) {
  return String(s === null || s === undefined ? "" : s)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function api(path, opts) {
  var o = opts || {};
  return fetch(path, {
    method: o.method || "GET",
    credentials: "same-origin",
    headers: o.body ? { "Content-Type": "application/json" } : {},
    body: o.body ? JSON.stringify(o.body) : undefined
  }).then(function (res) {
    return res.text().then(function (text) {
      var body = null;
      try { body = text ? JSON.parse(text) : null; } catch (e) { body = null; }
      if (!res.ok) {
        var msg = body && body.error ? body.error : "the server answered " + res.status;
        var err = new Error(msg);
        err.status = res.status;
        throw err;
      }
      return body;
    });
  });
}

function plural(n, one, many) {
  return n + " " + (n === 1 ? one : many);
}

// ------------------------------------------------------------------- theme

var THEME_KEY = "stratum-theme";

function setTheme(t) {
  document.documentElement.dataset.theme = t;
  try { localStorage.setItem(THEME_KEY, t); } catch (e) { /* no storage, no theme memory */ }
  var btn = document.getElementById("theme-toggle");
  if (btn) btn.textContent = t === "dark" ? "Light" : "Dark";
  if (live && live.term) live.term.options.theme = xtermTheme();
}

function initialTheme() {
  var stored = null;
  try { stored = localStorage.getItem(THEME_KEY); } catch (e) { /* no storage */ }
  if (stored === "light" || stored === "dark") return stored;
  if (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches) return "dark";
  return "light";
}

function xtermTheme() {
  if (document.documentElement.dataset.theme !== "dark") {
    return { background: "#ffffff", foreground: "#1b1d21", cursor: "#1b1d21", selectionBackground: "#cfe3ff" };
  }
  return { background: "#14161a", foreground: "#e6e8ec", cursor: "#e6e8ec", selectionBackground: "#2b3a4d" };
}

// ------------------------------------------------------------------- state

var SCREENS = [
  { id: "home", label: "Home", icon: "i-home" },
  { id: "apps", label: "Apps", icon: "i-apps" },
  { id: "machines", label: "Machines", icon: "i-machines" },
  { id: "sessions", label: "Sessions", icon: "i-terminal" }
];

var KIND_LABEL = { terminal: "Terminal", agent: "Agent", browser: "Browser", device: "Device" };

var counts = {};
var lastSessions = [];
var live = null; // the session currently open in the overlay
var picked = {}; // the machine the operator chose for each kind of session
var appMachine = ""; // the machine whose apps the Apps screen is showing

// ------------------------------------------------------------------ wording

// providerName turns the internal "type/instance" key into the word the
// operator reads: a hosting provider.
function providerName(origin) {
  var o = origin || "";
  var type = o.indexOf("/") >= 0 ? o.split("/")[0] : o;
  if (type === "local") return "this computer";
  if (type === "ssh") return "another computer";
  return type;
}

// reachSentence keeps "the provider did not answer" and "the machine is gone"
// as two different sentences. They are different facts.
function reachSentence(reach, remote) {
  switch (reach) {
    case "gone": return "The hosting provider does not list it any more.";
    case "no_answer": return "The hosting provider did not answer.";
    case "unknown": return "We could not tell where this machine is.";
    case "local": return "It runs on this computer.";
    case "running": return "It is running.";
    case "stopped": return "It is stopped.";
    default: return remote ? "It is " + remote + "." : "";
  }
}

function reachDot(reach) {
  if (reach === "gone") return "bad";
  if (reach === "no_answer" || reach === "unknown") return "warn";
  if (reach === "running" || reach === "local") return "ok";
  return "";
}

function timeLeft(sess) {
  if (!sess) return "";
  if (sess.state !== "running" && sess.state !== "starting") return "ended";
  var t = sess.time_left_seconds;
  if (typeof t !== "number" || t <= 0) return "no time left";
  if (t < 60) return plural(t, "second", "seconds") + " left";
  return plural(Math.ceil(t / 60), "minute", "minutes") + " left";
}

function controlLabel(c) {
  return c === "agent" ? "The agent has control" : "You have control";
}

function kindLabel(k) {
  return KIND_LABEL[k] || k;
}

// ------------------------------------------------------------------ markup

function pageHead(title, lede) {
  return '<div class="page-head"><h1 class="headline">' + esc(title) + "</h1>" +
    (lede ? '<p class="lede">' + esc(lede) + "</p>" : "") + "</div>";
}

function emptyBox(text) {
  return '<div class="empty">' + esc(text) + "</div>";
}

function navRow(title, sub, screen) {
  return '<button type="button" class="mrow" data-act="nav" data-screen="' + esc(screen) + '">' +
    '<span class="mrow-main"><h3>' + esc(title) + "</h3><p>" + esc(sub) + "</p></span>" +
    '<span class="row-act">Open</span></button>';
}

// -------------------------------------------------------------------- router

function screenFromHash() {
  var h = (location.hash || "").replace(/^#\/?/, "");
  var id = h.split("/")[0];
  for (var i = 0; i < SCREENS.length; i++) if (SCREENS[i].id === id) return id;
  return "home";
}

function machineFromHash() {
  var h = (location.hash || "").replace(/^#\/?/, "");
  var parts = h.split("/");
  return parts.length > 1 && parts[1] ? decodeURIComponent(parts[1]) : "";
}

function renderNav() {
  var cur = screenFromHash();
  document.getElementById("nav").innerHTML = SCREENS.map(function (s) {
    var n = counts[s.id];
    return '<button type="button" data-act="nav" data-screen="' + s.id + '"' +
      (s.id === cur ? ' aria-current="true"' : "") + ">" +
      '<svg class="ic" aria-hidden="true"><use href="#' + s.icon + '"></use></svg>' +
      "<span>" + esc(s.label) + "</span>" +
      (n === undefined ? "" : '<span class="count">' + esc(n) + "</span>") +
      "</button>";
  }).join("");
}

function loading(main) {
  main.innerHTML = pageHead("Loading", "One moment.") + '<p class="count-note">Reading the fleet from disk.</p>';
}

function failed(main, err) {
  main.innerHTML = pageHead("Something went wrong", "") +
    '<div class="empty"><p>' + esc(err && err.message ? err.message : String(err)) + "</p>" +
    '<button type="button" class="btn" data-act="reload">Try again</button></div>';
}

function render() {
  renderNav();
  var main = document.getElementById("main");
  loading(main);
  var s = screenFromHash();
  var p;
  if (s === "home") {
    p = api("/api/home").then(renderHome);
  } else if (s === "apps") {
    p = api("/api/apps").then(renderApps);
  } else if (s === "machines") {
    var m = machineFromHash();
    p = m ? api("/api/machines/" + encodeURIComponent(m)).then(renderMachine).catch(function (err) {
      if (err.status === 404) { location.hash = "#machines"; return; }
      throw err;
    }) : api("/api/machines").then(renderMachines);
  } else {
    p = api("/api/sessions").then(renderSessions);
  }
  p.catch(function (err) { failed(main, err); });
}

// -------------------------------------------------------------------- home

function renderHome(d) {
  counts.apps = d.apps;
  counts.machines = d.machines;
  counts.sessions = d.sessions;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Home", "Your machines, your apps and your sessions, on this computer.");
  h += '<div class="steps"><div class="step" data-state="next">' +
    '<span class="step-n">1</span>' +
    '<div class="step-body"><h2>' + esc(d.next.title) + "</h2>" +
    '<p class="step-note">' + esc(d.next.body) + "</p></div>" +
    '<div class="step-action"><button type="button" class="btn primary" data-act="nav" data-screen="' +
    esc(d.next.screen) + '">Go there</button></div></div></div>';

  h += '<div class="block"><div class="block-title">This fleet</div><div class="mlist">' +
    navRow("Machines", plural(d.machines, "machine", "machines"), "machines") +
    navRow("Apps", plural(d.apps, "app", "apps"), "apps") +
    navRow("Sessions", plural(d.sessions, "live session", "live sessions"), "sessions") +
    "</div></div>";

  if (d.issues && d.issues.length) {
    h += '<div class="block"><div class="block-title">Needs a look</div><div class="issues">' +
      d.issues.map(function (i) {
        return '<div class="issue" data-kind="warn"><div class="issue-body"><h3>' + esc(i.title) + "</h3>" +
          (i.body ? '<p class="why">' + esc(i.body) + "</p>" : "") + "</div></div>";
      }).join("") + "</div></div>";
  }

  main.innerHTML = h;
}

// -------------------------------------------------------------------- apps

function renderApps(d) {
  counts.apps = d.apps.length;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Apps", "Everything stratum can put on a machine.");
  if (!d.machines.length) {
    h += emptyBox("There are no machines yet, so there is nowhere to put an app. Add one first.");
    main.innerHTML = h;
    return;
  }
  h += '<div class="block"><div class="block-title">Machines</div>' +
    '<p class="block-hint">Pick a machine to see only the apps that go on it. Pick it again to see them all.</p>' +
    '<div class="mlist">' +
    d.machines.map(function (name) {
      var on = name === appMachine;
      return '<button type="button" class="mrow' + (on ? " on" : "") + '" data-act="app-machine" data-machine="' + esc(name) + '">' +
        '<span class="mrow-main"><h3>' + esc(name) + "</h3></span>" +
        '<span class="row-act"><span class="fact">' + (on ? "showing its apps" : "show its apps") + "</span></span></button>";
    }).join("") + "</div></div>";

  if (!d.apps.length) {
    h += '<div class="block"><div class="block-title">Apps</div>' +
      emptyBox("No apps are defined in this config yet.") + "</div>";
    main.innerHTML = h;
    return;
  }

  h += '<div class="block"><div class="block-title">Apps</div>' +
    '<input class="search" id="app-search" type="search" placeholder="Search apps" aria-label="Search apps">' +
    '<div class="cards" id="app-cards">' + appCards(d.apps) + "</div></div>";

  main.innerHTML = h;
  var search = document.getElementById("app-search");
  search.addEventListener("input", function () {
    document.getElementById("app-cards").innerHTML = appCards(d.apps, search.value);
  });
}

function appCards(apps, filter) {
  var q = (filter || "").trim().toLowerCase();
  var shown = apps.filter(function (a) {
    if (appMachine && (a.on || []).indexOf(appMachine) < 0) return false;
    if (!q) return true;
    return (a.name + " " + (a.description || "") + " " + (a.group || "")).toLowerCase().indexOf(q) >= 0;
  });
  if (!shown.length) {
    if (appMachine) return emptyBox("No app goes on " + appMachine + " yet.");
    return emptyBox("No app matches that search.");
  }
  return shown.map(function (a) {
    var facts = (a.on && a.on.length)
      ? a.on.map(function (m) { return '<span class="fact">' + esc(m) + "</span>"; }).join("")
      : '<span class="fact">not on any machine</span>';
    return '<div class="card"><div class="card-top"><h3>' + esc(a.name) + "</h3>" +
      '<span class="cat">' + esc(a.group) + "</span></div>" +
      (a.description ? '<p class="card-desc">' + esc(a.description) + "</p>" : "") +
      '<div class="facts">' + facts + "</div></div>";
  }).join("");
}

// ---------------------------------------------------------------- machines

function renderMachines(d) {
  counts.machines = d.machines.length;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Machines", "The computers stratum knows about.");
  if (!d.machines.length) {
    h += emptyBox("There are no machines in this fleet yet. Add one to config/config.toml, then reload this page.");
    main.innerHTML = h;
    return;
  }
  h += '<div class="mlist">' + d.machines.map(machineRow).join("") + "</div>";
  main.innerHTML = h;
}

function machineRow(m) {
  var missing = (m.missing && m.missing.length)
    ? " - missing " + m.missing.join(", ") : "";
  return '<div class="mrow"><span class="dot ' + reachDot(m.reach) + '"></span>' +
    '<span class="mrow-main"><h3>' + esc(m.name) + "</h3>" +
    "<p>" + esc(reachSentence(m.reach, m.remote)) + "</p>" +
    "<p>" + esc("hosting provider: " + providerName(m.origin) + " - " +
      plural(m.components, "app", "apps") + missing) + "</p></span>" +
    '<span class="row-act"><button type="button" class="btn small" data-act="nav" data-screen="machines" data-machine="' +
    esc(m.name) + '">Open</button></span></div>';
}

function renderMachine(d) {
  renderNav();
  var main = document.getElementById("main");

  var h = '<div class="page-head"><button type="button" class="btn small" data-act="nav" data-screen="machines">All machines</button>' +
    '<h1 class="headline">' + esc(d.name) + "</h1></div>";

  h += '<div class="mlist"><div class="mrow"><span class="dot ' + reachDot(d.reach) + '"></span>' +
    '<span class="mrow-main"><h3>Where it is</h3><p>' + esc(reachSentence(d.reach, d.remote)) + "</p>" +
    "<p>" + esc("hosting provider: " + providerName(d.origin) + " - " + plural(d.components, "app", "apps")) + "</p></span></div></div>";

  if (d.gone) {
    h += '<div class="block">' + emptyBox("This machine is gone. The hosting provider does not list it any more.") + "</div>";
  }

  if (d.probes && d.probes.length) {
    h += '<div class="block"><div class="block-title">Checks</div><div class="plist">' +
      d.probes.map(function (p) {
        return '<div class="prow"><span class="dot ' + (p.ok ? "ok" : "warn") + '"></span>' +
          '<span class="mrow-main"><h3>' + esc(p.component) + "</h3><p>" +
          (p.ok ? "answered" : "did not answer") + "</p></span></div>";
      }).join("") + "</div></div>";
  }

  if (d.sessions) {
    h += '<div class="block"><div class="block-title">Sessions</div>' +
      emptyBox(plural(d.sessions, "session", "sessions") + " are running on this machine.") + "</div>";
  }

  main.innerHTML = h;
}

// ---------------------------------------------------------------- sessions

function renderSessions(d) {
  lastSessions = d.sessions || [];
  counts.sessions = lastSessions.length;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Sessions", "Talk to a machine while you watch.");
  h += '<div class="flash" id="flash" role="status" aria-live="polite"></div>';

  h += '<div class="block"><div class="block-title">Start a session</div>';
  if (!d.machines.length) {
    h += emptyBox("There are no machines to start a session on yet.");
  } else {
    h += '<div class="mlist">' + d.kinds.map(function (k) {
      if (!k.available) {
        return '<div class="mrow"><span class="mrow-main"><h3>' + esc(kindLabel(k.kind)) + "</h3>" +
          "<p>" + esc(k.note) + "</p></span></div>";
      }
      var opts = d.machines.map(function (m) {
        var on = picked[k.kind] || d.preferred;
        return '<option value="' + esc(m) + '"' + (m === on ? " selected" : "") + ">" +
          esc(m) + "</option>";
      }).join("");
      return '<div class="mrow"><span class="mrow-main"><h3>' + esc(kindLabel(k.kind)) + "</h3>" +
        "<p>" + esc(k.describe || "on one machine") + "</p></span>" +
        '<span class="row-act"><select class="picker" id="pick-' + esc(k.kind) + '" aria-label="Machine for the ' +
        esc(kindLabel(k.kind)) + ' session">' + opts + "</select> " +
        '<button type="button" class="btn primary" data-act="start" data-kind="' + esc(k.kind) +
        '">Start</button></span></div>';
    }).join("") + "</div>";
  }
  h += "</div>";

  h += '<div class="block"><div class="block-title">Running</div>';
  if (!lastSessions.length) {
    h += emptyBox("No session is running right now.");
  } else {
    h += '<div class="slist">' + lastSessions.map(sessionRow).join("") + "</div>";
  }
  h += "</div>";

  main.innerHTML = h;
}

function sessionRow(s) {
  return '<div class="srow"><span class="dot ' + (s.state === "running" ? "ok" : "") + '"></span>' +
    '<span class="srow-main"><h3><button type="button" class="sname" data-act="open" data-id="' + esc(s.id) + '">' +
    esc(s.title) + "</button></h3>" +
    "<p>" + esc("on " + s.machine + " - " + controlLabel(s.control) + " - " + timeLeft(s)) + "</p></span>" +
    '<span class="row-act"><button type="button" class="btn small" data-act="open" data-id="' + esc(s.id) +
    '">Watch</button> <button type="button" class="btn small" data-act="stop" data-id="' + esc(s.id) +
    '">End</button></span></div>';
}

// ------------------------------------------------------------ session sheet

function openSession(id) {
  closeSheet();
  var sheet = document.getElementById("sheet");
  sheet.hidden = false;
  sheet.innerHTML =
    '<div class="sheet-back full" data-act="close"></div>' +
    '<div class="sheet full" role="dialog" aria-modal="true" aria-label="Session">' +
    '<div class="full-head"><div><h2 id="s-title">Session</h2>' +
    '<p class="full-sub" id="s-sub"></p></div>' +
    '<div class="sess-actions"><span class="chip" id="s-control"></span>' +
    '<span class="chip" id="s-time"></span>' +
    '<button type="button" class="btn small" data-act="close">Close</button></div></div>' +
    '<p class="full-note" id="s-note"></p>' +
    '<div class="term-screen" id="s-out"></div>' +
    '<div class="msg-row" id="s-input"></div></div>';

  live = { id: id, term: null, sock: null, kind: "terminal", lastFocus: document.activeElement };

  api("/api/sessions").then(function (d) {
    lastSessions = d.sessions || [];
    var s = lastSessions.filter(function (x) { return x.id === id; })[0];
    if (!s) {
      closeSheet();
      return;
    }
    live.kind = s.kind;
    paintSession(s);
    if (s.kind === "terminal") {
      mountTerminal(s);
    } else {
      document.getElementById("s-out").innerHTML = '<pre class="out" id="s-log"></pre>';
      mountMessageBox(s);
    }
    openSocket(id);
    tick();
  }).catch(function (err) {
    var note = document.getElementById("s-note");
    if (note) note.textContent = err.message;
  });
}

function paintSession(s) {
  document.getElementById("s-title").textContent = s.title;
  document.getElementById("s-sub").textContent = "on " + s.machine + " - " + kindLabel(s.kind);
  var ctl = document.getElementById("s-control");
  ctl.textContent = controlLabel(s.control);
  ctl.className = "chip " + (s.control === "agent" ? "agent" : "operator");
  document.getElementById("s-time").textContent = timeLeft(s);
}

function mountTerminal(s) {
  var host = document.getElementById("s-out");
  if (!window.Terminal) {
    host.innerHTML = '<pre class="out" id="s-log"></pre>';
    document.getElementById("s-note").textContent =
      "The terminal view could not start, so output is shown as plain text. Typing goes to the machine as a line.";
    mountMessageBox(s);
    return;
  }
  var term = new window.Terminal({
    convertEol: true,
    cursorBlink: true,
    fontSize: 13,
    theme: xtermTheme()
  });
  term.open(host);
  live.term = term;
  term.onData(function (data) { sendFrame({ type: "input", text: data }); });
}

function mountMessageBox(s) {
  var row = document.getElementById("s-input");
  row.innerHTML = '<input class="msg-input" id="s-msg" type="text" placeholder="Type a message" aria-label="Message">' +
    '<button type="button" class="btn primary" data-act="send">Send</button>';
  var input = document.getElementById("s-msg");
  input.addEventListener("keydown", function (ev) {
    if (ev.key === "Enter") {
      ev.preventDefault();
      sendMessage();
    }
  });
  row.querySelector('[data-act="send"]').addEventListener("click", sendMessage);
  function sendMessage() {
    var text = input.value;
    if (!text) return;
    input.value = "";
    sendFrame({ type: "input", text: text + "\n" });
  }
}

function openSocket(id) {
  var proto = location.protocol === "https:" ? "wss:" : "ws:";
  var sock;
  try {
    sock = new WebSocket(proto + "//" + location.host + "/ws/sessions/" + encodeURIComponent(id));
  } catch (e) {
    return;
  }
  live.sock = sock;
  sock.onmessage = function (m) {
    var ev;
    try { ev = JSON.parse(m.data); } catch (e) { return; }
    handleEvent(ev);
  };
  sock.onclose = function () {
    if (live && live.sock === sock) {
      document.getElementById("s-note").textContent = "The live connection closed.";
    }
  };
}

function handleEvent(ev) {
  if (!live) return;
  if (ev.type === "output") {
    if (live.term) {
      live.term.write(ev.text);
    } else {
      var log = document.getElementById("s-log");
      if (log) {
        log.textContent += ev.text;
        log.scrollTop = log.scrollHeight;
      }
    }
  } else if (ev.type === "say") {
    appendLog("you: " + ev.text + "\n");
  } else if (ev.type === "reply") {
    appendLog("agent: " + ev.text + "\n");
  } else if (ev.type === "note") {
    appendLog(ev.text + "\n");
  } else if (ev.type === "state" || ev.type === "control") {
    if (ev.text) document.getElementById("s-note").textContent = ev.text;
    refreshSession();
  } else if (ev.type === "error") {
    document.getElementById("s-note").textContent = ev.text;
  }
}

// appendLog adds one line to the conversation of an agent session.
function appendLog(text) {
  var log = document.getElementById("s-log");
  if (!log) return;
  log.textContent += text;
  log.scrollTop = log.scrollHeight;
}

function refreshSession() {
  if (!live) return;
  var id = live.id;
  api("/api/sessions").then(function (d) {
    if (!live || live.id !== id) return;
    lastSessions = d.sessions || [];
    var s = lastSessions.filter(function (x) { return x.id === id; })[0];
    if (s) paintSession(s);
  }).catch(function () { /* the next event will try again */ });
}

var tickTimer = null;

function tick() {
  if (tickTimer) clearInterval(tickTimer);
  tickTimer = setInterval(function () {
    if (!live) { clearInterval(tickTimer); tickTimer = null; return; }
    refreshSession();
  }, 5000);
}

function closeSheet() {
  if (tickTimer) { clearInterval(tickTimer); tickTimer = null; }
  if (live) {
    if (live.sock) { try { live.sock.close(); } catch (e) { /* already closed */ } }
    if (live.term) { try { live.term.dispose(); } catch (e) { /* already gone */ } }
    if (live.lastFocus && live.lastFocus.focus) live.lastFocus.focus();
  }
  live = null;
  var sheet = document.getElementById("sheet");
  sheet.hidden = true;
  sheet.innerHTML = "";
}

// ------------------------------------------------------------------ actions

function sendInput(id, text) {
  api("/api/sessions/" + encodeURIComponent(id) + "/input", { method: "POST", body: { text: text } })
    .catch(function (err) {
      var note = document.getElementById("s-note");
      if (note) note.textContent = err.message;
    });
}

// sendFrame hands input to the machine. The live connection carries it when
// it is open, so a keystroke does not need a request of its own.
function sendFrame(frame) {
  if (!live) return;
  if (live.sock && live.sock.readyState === 1) {
    live.sock.send(JSON.stringify(frame));
    return;
  }
  sendInput(live.id, frame.text);
}

function startSession(kind) {
  var pick = document.getElementById("pick-" + kind);
  var machine = pick ? pick.value : "";
  var flash = document.getElementById("flash");
  if (flash) { flash.textContent = ""; flash.className = "flash"; }
  api("/api/sessions", { method: "POST", body: { kind: kind, machine: machine } })
    .then(function (s) {
      return api("/api/sessions").then(function (d) {
        renderSessions(d);
        openSession(s.id);
      });
    })
    .catch(function (err) {
      var f = document.getElementById("flash");
      if (f) {
        f.textContent = err.message;
        f.className = "flash err";
      }
    });
}

function stopSession(id) {
  api("/api/sessions/" + encodeURIComponent(id), { method: "DELETE" })
    .then(function () { return api("/api/sessions"); })
    .then(renderSessions)
    .catch(function (err) {
      var f = document.getElementById("flash");
      if (f) { f.textContent = err.message; f.className = "flash err"; }
    });
}

// rememberPick keeps the machine the operator chose for each kind of session,
// so a re-render does not put the choice back to the first machine.
document.addEventListener("change", function (ev) {
  var el = ev.target;
  if (!el || !el.id || el.id.indexOf("pick-") !== 0) return;
  picked[el.id.slice(5)] = el.value;
});

document.addEventListener("click", function (ev) {
  var el = ev.target.closest ? ev.target.closest("[data-act]") : null;
  if (!el) return;
  var act = el.getAttribute("data-act");
  if (act === "nav") {
    var screen = el.getAttribute("data-screen");
    var machine = el.getAttribute("data-machine");
    location.hash = "#" + screen + (machine ? "/" + encodeURIComponent(machine) : "");
  } else if (act === "reload") {
    render();
  } else if (act === "app-machine") {
    var pickedMachine = el.getAttribute("data-machine");
    appMachine = appMachine === pickedMachine ? "" : pickedMachine;
    render();
  } else if (act === "start") {
    startSession(el.getAttribute("data-kind"));
  } else if (act === "open") {
    openSession(el.getAttribute("data-id"));
  } else if (act === "stop") {
    stopSession(el.getAttribute("data-id"));
  } else if (act === "close") {
    closeSheet();
  }
});

document.addEventListener("keydown", function (ev) {
  if (ev.key === "Escape" && live) closeSheet();
});

document.getElementById("theme-toggle").addEventListener("click", function () {
  setTheme(document.documentElement.dataset.theme === "dark" ? "light" : "dark");
});

window.addEventListener("hashchange", function () {
  if (live) closeSheet();
  render();
});

setTheme(initialTheme());
render();
