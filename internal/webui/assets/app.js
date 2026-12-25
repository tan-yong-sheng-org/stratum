"use strict";
// app.js - the stratum local surface.
//
// Every value on this page comes from the stratum binary: /api for the four
// screens, /ws/sessions/<id> for live session output. There is no mock data
// here, so an empty fleet renders an empty state and an origin that did not
// answer reads differently from a machine that is gone.

// ------------------------------------------------------------- small helpers

function esc(s) {
  return String(s === null || s === undefined ? "" : s)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

// A list the server has nothing for comes back as null. The screens read
// those lists by their length, so a null list arrives here as an empty one
// and the screen still draws instead of breaking.
var LIST_FIELDS = ["apps", "issues", "kinds", "machines", "sessions"];

function emptyLists(body) {
  if (!body || typeof body !== "object") return body;
  for (var i = 0; i < LIST_FIELDS.length; i++) {
    var k = LIST_FIELDS[i];
    if (body[k] === null) body[k] = [];
  }
  return body;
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
        // The body comes along so a caller can read the details the server
        // sent with the refusal, such as the list of problems.
        err.body = body;
        throw err;
      }
      return emptyLists(body);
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
var pendingEnd = ""; // the session whose end the operator is confirming
var appView = "apps"; // which view of the Apps screen is open

// The fleet config editor. The text stays here, not in the box, so a redraw
// does not throw away what the operator typed.
var cfg = {
  payload: null, // the file the editor was opened on
  text: "", // the text in the editor
  hash: "", // the hash of the file the text was loaded from
  checked: null, // the last answer from the checker
  checkedText: "", // the text that answer was about
  error: "", // the last thing the server refused
  saved: false
};

// The component's own settings. A component reads them from its own
// config.toml, next to its component.toml. The text stays here, not in the
// box, so a redraw does not throw away what the operator typed.
var ov = {
  open: false, // whether the editor is open
  key: "", // the component key it is open on
  name: "", // the component's name, for the heading
  payload: null, // the file the editor was opened on
  text: "", // the text in the editor
  hash: "", // the hash of the file the text was loaded from
  checked: null, // the last answer from the checker
  checkedText: "", // the text that answer was about
  error: "", // the last thing the server refused
  saved: false
};

// A guided change to the fleet config. The server composes the text and
// hands it back; nothing is written until the operator saves it.
var prop = {
  note: "", // what the change does, in one sentence
  text: "", // the file's text with the change in it
  hash: "", // the hash of the file it was composed against
  diff: [], // the difference against the file on disk
  problems: [], // what is wrong with the change
  commands: [], // the CLI commands that carry the change out
  ok: false, // whether the change passes the checks
  error: "" // the last thing the server refused
};

// What the operator typed into the guided forms. The forms are redrawn
// when the screen changes, so the values are kept here.
var form = {
  fmName: "", // the name of the machine being added
  fmOrigin: "", // the origin it goes on
  fmAgent: "", // the agent it starts with
  faMachine: "", // the machine an app goes on
  faApp: "" // the app being added
};

// ------------------------------------------------------------------ wording

// reachSentence keeps "the origin did not answer" and "the machine is gone"
// as two different sentences. They are different facts.
function reachSentence(m) {
  switch (m.reach) {
    case "gone": return "Its origin does not list it any more.";
    case "no_answer": return "Its origin did not answer.";
    case "unknown": return "We could not tell where this machine is.";
    case "local": return "It runs on this computer.";
    case "running": return "It is running.";
    case "stopped": return "It is stopped.";
    default: return m.remote ? "It is " + m.remote + "." : "";
  }
}

// runtimeWord says where apps run on a machine, in plain words. The
// internal name of the runtime is not something the operator needs.
function runtimeWord(runtime) {
  switch (runtime) {
    case "bare": return "apps run straight on the machine";
    case "podman": return "apps run inside a container";
    case "": return "";
    default: return "apps run in " + runtime;
  }
}

function reachDot(reach) {
  if (reach === "gone") return "bad";
  if (reach === "no_answer" || reach === "unknown") return "warn";
  if (reach === "running" || reach === "local") return "ok";
  return "";
}

// doctorDot turns a doctor state into the same three dots the rest of the
// UI uses: ok, warn or bad.
function doctorDot(state) {
  if (state === "ok" || state === "observed") return "ok";
  if (state === "drift" || state === "skipped" || state === "not_probed") return "warn";
  if (state === "blocked" || state === "missing" || state === "fail") return "bad";
  return "";
}

function timeLeft(sess) {
  if (!sess) return "";
  if (sess.state !== "running" && sess.state !== "starting") return "";
  var t = sess.time_left_seconds;
  if (typeof t !== "number" || t <= 0) return "no time left";
  if (t < 60) return plural(t, "second", "seconds") + " left";
  return plural(Math.ceil(t / 60), "minute", "minutes") + " left";
}

function controlLabel(sess) {
  // A session that broke is not the same as one that finished. Saying
  // "Ended" over a failure hides the reason the operator needs.
  if (!isLive(sess)) return sess.state === "failed" ? "Failed" : "Ended";
  return sess.control === "agent" ? "The agent has control" : "You have control";
}

// startedAt says when a session began, so two rows that read the same can
// still be told apart.
function startedAt(sess) {
  if (!sess || !sess.started_at) return "";
  var d = new Date(sess.started_at);
  if (isNaN(d.getTime())) return "";
  var h = d.getHours();
  var m = d.getMinutes();
  var ampm = h >= 12 ? "pm" : "am";
  var hh = h % 12;
  if (hh === 0) hh = 12;
  return "started " + hh + ":" + (m < 10 ? "0" + m : m) + ampm;
}

// observedSentence says how much of the machine was actually seen. It is
// the plain reading of the internal "observed" state.
function observedSentence(observed) {
  switch (observed) {
    case "observed": return "The machine answered and was checked.";
    case "unreachable": return "The origin did not answer.";
    case "probe_failed": return "The machine answered, but a check did not pass.";
    case "not_probed": return "Nobody has checked this machine yet.";
    default: return observed ? String(observed) : "";
  }
}

// isLive says whether a session is still going.
function isLive(sess) {
  return !!sess && (sess.state === "running" || sess.state === "starting");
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
  // The action names the screen it opens. A bare "Open" left the operator
  // guessing what was about to open.
  return '<button type="button" class="mrow" data-act="nav" data-screen="' + esc(screen) + '">' +
    '<span class="mrow-main"><h3>' + esc(title) + "</h3><p>" + esc(sub) + "</p></span>" +
    '<span class="row-act">Open ' + esc(title) + "</span></button>";
}

// nextLabel names where the next action takes the operator. "Go there"
// did not say what "there" was.
function nextLabel(next) {
  if (next.machine) return "Open " + next.machine;
  for (var i = 0; i < SCREENS.length; i++) {
    if (SCREENS[i].id === next.screen) return "Open " + SCREENS[i].label;
  }
  return "Open";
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
  // A 401 means the token in the page is not the one the server holds. The
  // token is minted per run, so a page left open across a restart cannot
  // recover by trying again. The operator has to open the launch link
  // again, and the page has to say so.
  if (err && err.status === 401) {
    main.innerHTML = pageHead("This page is out of date", "") +
      '<div class="empty"><p>Stratum prints a new link every time it starts, and this page still holds the old one. ' +
      "Open the link stratum printed when it started and the page will work.</p></div>";
    return;
  }
  main.innerHTML = pageHead("Something went wrong", "") +
    '<div class="empty"><p>' + esc(err && err.message ? err.message : String(err)) + "</p>" +
    '<button type="button" class="btn" data-act="reload">Try again</button></div>';
}

// The screens do not all answer at the same speed. Reading the fleet takes
// seconds, the app list does not, so a slow answer can land after the
// operator has already moved on. Every render takes a number, and only the
// newest one is allowed to paint.
var renderSeq = 0;

function render() {
  var seq = ++renderSeq;
  renderNav();
  var main = document.getElementById("main");
  loading(main);
  var s = screenFromHash();
  var p;
  // A late answer paints nothing, so it cannot cover the screen the
  // operator is on now.
  function newest(fn) {
    return function (d) { if (seq !== renderSeq) return; fn(d); };
  }
  if (s === "home") {
    // The Home screen carries the fleet config editor too, so the config
    // comes along with the fleet facts. A config that cannot be read does
    // not take the screen down with it.
    p = api("/api/home").then(function (d) {
      return api("/api/config").then(function (c) { d.config = c; return d; },
        function () { d.config = null; return d; });
    }).then(newest(renderHome));
  } else if (s === "apps") {
    p = api("/api/apps").then(newest(renderApps));
  } else if (s === "machines") {
    var m = machineFromHash();
    p = m ? api("/api/machines/" + encodeURIComponent(m)).then(newest(renderMachine)).catch(function (err) {
      if (err.status === 404) { if (seq === renderSeq) location.hash = "#machines"; return; }
      throw err;
    }) : api("/api/machines").then(newest(renderMachines));
  } else {
    p = api("/api/sessions").then(newest(renderSessions));
  }
  p.catch(function (err) { if (seq === renderSeq) failed(main, err); });
}

// -------------------------------------------------------------------- home

function renderHome(d) {
  counts.apps = d.apps;
  counts.machines = d.machines;
  counts.sessions = d.sessions;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Home", "Stratum sets up coding agents on your own computers. " +
    "This is where you watch them, talk to them, and open a shell.");
  h += '<div class="steps"><div class="step" data-state="next">' +
    '<div class="step-body"><h2>' + esc(d.next.title) + "</h2>" +
    '<p class="step-note">' + esc(d.next.body) + "</p></div>" +
    '<div class="step-action"><button type="button" class="btn primary" data-act="nav" data-screen="' +
    esc(d.next.screen) + '"' + (d.next.machine ? ' data-machine="' + esc(d.next.machine) + '"' : "") +
    ">" + esc(nextLabel(d.next)) + "</button></div></div></div>";
  h += '<div class="block"><div class="block-title">This fleet</div><div class="mlist">' +
    navRow("Machines", d.machines ? d.machines + " in this fleet" : "none in this fleet yet", "machines") +
    navRow("Apps", d.apps ? d.apps + " you can put on a machine" : "none defined yet", "apps") +
    navRow("Sessions", d.sessions ? d.sessions + " running now" : "none running now", "sessions") +
    "</div></div>";

  h += '<div class="block"><div class="block-title">Fleet config</div><div id="cfg-block">' +
    configBlock(d.config) + "</div></div>";

  if (d.issues && d.issues.length) {
    h += '<div class="block"><div class="block-title">Needs a look</div><div class="issues">' +
      d.issues.map(function (i) {
        return '<div class="issue" data-kind="warn"><div class="issue-body"><h3>' + esc(i.title) + "</h3>" +
          (i.body ? '<p class="why">' + esc(i.body) + "</p>" : "") + "</div></div>";
      }).join("") + "</div></div>";
  }

  // The editor is opened once. After that the text on the page belongs to
  // the operator, so a redraw must not put the file back.
  if (d.config && !cfg.payload) {
    cfg.payload = d.config;
    cfg.text = d.config.text;
    cfg.hash = d.config.hash;
  }

  main.innerHTML = h;

  wireCfgText();
  cfgPaint();
}

// ------------------------------------------------------- the config editor

// configBlock draws the editor. The text of the file is put in the box by
// code and not by markup, so the quotes in the file stay the quotes in the
// file.
function configBlock(c) {
  if (!c) {
    return '<div class="empty">The fleet config could not be read. Check that the server ' +
      "was started with a config directory that has a config.toml in it.</div>";
  }
  return '<p class="block-hint">This is <code>' + esc(c.file) + "</code>. Change it, check it, " +
    "then save it. Saving never overwrites a file that changed while you were editing.</p>" +
    '<textarea id="cfg-text" class="cfgtext" spellcheck="false" ' +
    'aria-label="Fleet config text"></textarea>' +
    '<div class="cfgbar">' +
    '<button type="button" class="btn" data-act="cfg-check">Check</button>' +
    '<button type="button" class="btn primary" id="cfg-save" data-act="cfg-save">Save</button>' +
    '<button type="button" class="btn small" data-act="cfg-reload">Reload</button>' +
    "</div>" +
    '<div id="cfg-result" class="cfgresult" tabindex="-1"></div>';
}

// wireCfgText puts the text into the box and keeps it in the state, so a
// redraw never throws away what the operator typed.
function wireCfgText() {
  var box = document.getElementById("cfg-text");
  if (!box) return;
  box.value = cfg.text;
  box.addEventListener("input", function () {
    cfg.text = box.value;
    cfg.saved = false;
    cfgPaint();
  });
}

// cfgCanSave says whether Save is allowed. It is allowed only when the last
// check was about the text that is on the page now, that text passed the
// checks, and the file on disk is still the one the operator was shown.
function cfgCanSave() {
  if (!cfg.checked || !cfg.checked.ok) return false;
  if (cfg.checked.hash !== cfg.hash) return false;
  if (cfg.checkedText !== cfg.text) return false;
  if (cfg.error) return false;
  return true;
}

// cfgResult is what the checker said, in the order a person needs it: what
// is wrong with the text, then what the text would change.
function cfgResult() {
  var h = "";
  if (cfg.error) h += '<div class="cfgmsg bad">' + esc(cfg.error) + "</div>";
  if (cfg.saved && !cfg.error) {
    h += '<div class="cfgmsg ok">Saved. The file on disk holds this text now.</div>';
  }
  if (cfg.checked) {
    var stale = cfg.checkedText !== cfg.text;
    if (stale) {
      h += '<div class="cfgmsg warn">This check is about the text before your last ' +
        "change. Check it again.</div>";
    }
    if (!cfg.checked.ok) {
      h += '<div class="cfgmsg bad">This text does not pass the checks.</div>';
      var probs = cfg.checked.problems || [];
      if (probs.length) {
        h += '<ul class="probs">' + probs.map(function (p) {
          return "<li>" + esc(p) + "</li>";
        }).join("") + "</ul>";
      }
    } else {
      h += '<div class="cfgmsg ok">This text passes the checks.</div>';
    }
    if (cfg.checked.hash !== cfg.hash) {
      h += '<div class="cfgmsg warn">The file on disk changed since you opened it. ' +
        "Load it again before you save.</div>";
    }
    if (!stale) {
      var changed = (cfg.checked.diff || []).filter(function (l) {
        return l.kind !== "same";
      });
      h += '<div class="cfgtitle">What would change</div>';
      if (changed.length) {
        h += '<div class="diff">' + changed.map(function (l) {
          var sign = l.kind === "add" ? "+" : l.kind === "remove" ? "-" : " ";
          return '<div class="diffline ' + l.kind + '"><span class="sign">' + sign +
            '</span><span class="dtext">' + esc(l.text) + "</span></div>";
        }).join("") + "</div>";
      } else {
        h += '<p class="count-note">Nothing. The text is the same as the file.</p>';
      }
    }
  }
  return h;
}

// cfgPaint puts the answer on the page and lets Save go only when the answer
// is about the text that is on the page now.
function cfgPaint(focus) {
  var res = document.getElementById("cfg-result");
  if (res) {
    res.innerHTML = cfgResult();
    if (focus) res.focus();
  }
  var save = document.getElementById("cfg-save");
  if (!save) return;
  if (cfgCanSave()) save.removeAttribute("disabled");
  else save.setAttribute("disabled", "disabled");
}

// checkConfig asks the server whether the text passes and what it changes.
function checkConfig() {
  var box = document.getElementById("cfg-text");
  if (box) cfg.text = box.value;
  api("/api/config/validate", { method: "POST", body: { text: cfg.text, hash: cfg.hash } })
    .then(function (check) {
      cfg.checked = check;
      cfg.checkedText = cfg.text;
      cfg.error = "";
      cfg.saved = false;
      cfgPaint(true);
    })
    .catch(function (err) {
      cfg.error = err.message;
      cfgPaint(true);
    });
}

// saveConfig writes the text to the file. The server refuses to write a file
// that changed since it was shown, and refuses text that fails the checks.
function saveConfig() {
  var box = document.getElementById("cfg-text");
  if (box) cfg.text = box.value;
  api("/api/config/save", { method: "POST", body: { text: cfg.text, hash: cfg.hash } })
    .then(function (res) {
      cfg.hash = res.hash;
      cfg.checked = null;
      cfg.checkedText = "";
      cfg.error = "";
      cfg.saved = true;
      if (cfg.payload) {
        cfg.payload.text = cfg.text;
        cfg.payload.hash = res.hash;
      }
      cfgPaint();
    })
    .catch(function (err) {
      cfg.error = err.message;
      if (err.status === 409) {
        // The file moved under the operator. The old check is about nothing
        // now, so Save stays closed until the file is loaded again.
        cfg.checked = null;
        cfg.checkedText = "";
      }
      if (err.status === 422 && err.body && err.body.check) {
        cfg.checked = err.body.check;
        cfg.checkedText = cfg.text;
      }
      cfgPaint(true);
    });
}

// reloadConfig throws away the text on the page and puts the file back.
function reloadConfig() {
  api("/api/config").then(function (c) {
    cfg.payload = c;
    cfg.text = c.text;
    cfg.hash = c.hash;
    cfg.checked = null;
    cfg.checkedText = "";
    cfg.error = "";
    cfg.saved = false;
    var host = document.getElementById("cfg-block");
    if (host) {
      host.innerHTML = configBlock(c);
      wireCfgText();
    }
    cfgPaint();
  }).catch(function (err) {
    cfg.error = err.message;
    cfgPaint(true);
  });
}

// ------------------------------------------- a component's own settings file

// overlayBlock draws the editor for a component's own settings. The text of
// the file is put in the box by code and not by markup, so the quotes in the
// file stay the quotes in the file.
function overlayBlock() {
  if (!ov.payload) return "";
  return '<div class="block"><div class="block-title">Settings for ' + esc(ov.name) + "</div>" +
    '<p class="block-hint">This is <code>' + esc(ov.payload.file) + "</code>, the file this " +
    "component reads its settings from. Change it, check it, then save it. Saving never " +
    "overwrites a file that changed while you were editing.</p>" +
    '<textarea id="ov-text" class="cfgtext" spellcheck="false" ' +
    'aria-label="' + esc(ov.name) + ' settings text"></textarea>' +
    '<div class="cfgbar">' +
    '<button type="button" class="btn" data-act="ov-check">Check</button>' +
    '<button type="button" class="btn primary" id="ov-save" data-act="ov-save">Save</button>' +
    '<button type="button" class="btn small" data-act="ov-reload">Reload</button>' +
    '<button type="button" class="btn small" data-act="ov-close">Close</button>' +
    "</div>" +
    '<div id="ov-result" class="cfgresult" tabindex="-1"></div></div>';
}

// wireOvText puts the text into the box and keeps it in the state, so a
// redraw never throws away what the operator typed.
function wireOvText() {
  var box = document.getElementById("ov-text");
  if (!box) return;
  box.value = ov.text;
  box.addEventListener("input", function () {
    ov.text = box.value;
    ov.saved = false;
    ovPaint();
  });
}

// ovDraw puts the editor on the page, or takes it off the page when it is
// closed.
function ovDraw() {
  var host = document.getElementById("ov-block");
  if (!host) return;
  if (!ov.open) {
    host.innerHTML = "";
    return;
  }
  host.innerHTML = overlayBlock();
  wireOvText();
  ovPaint();
}

// ovCanSave says whether Save is allowed. It is allowed only when the last
// check was about the text that is on the page now, that text passed the
// checks, and the file on disk is still the one the operator was shown.
function ovCanSave() {
  if (!ov.checked || !ov.checked.ok) return false;
  if (ov.checked.hash !== ov.hash) return false;
  if (ov.checkedText !== ov.text) return false;
  if (ov.error) return false;
  return true;
}

// ovPaint puts the answer on the page and lets Save go only when the answer
// is about the text that is on the page now.
function ovPaint(focus) {
  var res = document.getElementById("ov-result");
  if (res) {
    res.innerHTML = ovResult();
    if (focus) res.focus();
  }
  var save = document.getElementById("ov-save");
  if (!save) return;
  if (ovCanSave()) save.removeAttribute("disabled");
  else save.setAttribute("disabled", "disabled");
}

// ovResult is what the checker said, in the order a person needs it: what
// is wrong with the text, then what the text would change.
function ovResult() {
  var h = "";
  if (ov.error) h += '<div class="cfgmsg bad">' + esc(ov.error) + "</div>";
  if (ov.saved && !ov.error) {
    h += '<div class="cfgmsg ok">Saved. The file on disk holds this text now.</div>';
  }
  if (ov.checked) {
    var stale = ov.checkedText !== ov.text;
    if (stale) {
      h += '<div class="cfgmsg warn">This check is about the text before your last ' +
        "change. Check it again.</div>";
    }
    if (!ov.checked.ok) {
      h += '<div class="cfgmsg bad">This text does not pass the checks.</div>';
      var probs = ov.checked.problems || [];
      if (probs.length) {
        h += '<ul class="probs">' + probs.map(function (p) {
          return "<li>" + esc(p) + "</li>";
        }).join("") + "</ul>";
      }
    } else {
      h += '<div class="cfgmsg ok">This text passes the checks.</div>';
    }
    if (ov.checked.hash !== ov.hash) {
      h += '<div class="cfgmsg warn">The file on disk changed since you opened it. ' +
        "Load it again before you save.</div>";
    }
    if (!stale) {
      var changed = (ov.checked.diff || []).filter(function (l) {
        return l.kind !== "same";
      });
      h += '<div class="cfgtitle">What would change</div>';
      if (changed.length) {
        h += '<div class="diff">' + changed.map(function (l) {
          var sign = l.kind === "add" ? "+" : l.kind === "remove" ? "-" : " ";
          return '<div class="diffline ' + l.kind + '"><span class="sign">' + sign +
            '</span><span class="dtext">' + esc(l.text) + "</span></div>";
        }).join("") + "</div>";
      } else {
        h += '<p class="count-note">Nothing. The text is the same as the file.</p>';
      }
    }
  }
  return h;
}

// openOverlay shows the settings file of one component.
function openOverlay(key, name) {
  ov.key = key;
  ov.name = name;
  ov.open = true;
  ov.error = "";
  ov.saved = false;
  ov.checked = null;
  ov.checkedText = "";
  api("/api/components/" + encodeURIComponent(key) + "/config")
    .then(function (p) {
      ov.payload = p;
      ov.text = p.text;
      ov.hash = p.hash;
      ovDraw();
    })
    .catch(function (err) {
      ov.error = err.message;
      ov.payload = null;
      ovDraw();
    });
}

// closeOverlay takes the editor off the page and forgets what was in it.
function closeOverlay() {
  ov.open = false;
  ov.key = "";
  ov.name = "";
  ov.payload = null;
  ov.text = "";
  ov.hash = "";
  ov.checked = null;
  ov.checkedText = "";
  ov.error = "";
  ov.saved = false;
  ovDraw();
}

// checkOverlayText asks the server whether the text passes and what it
// changes.
function checkOverlayText() {
  var box = document.getElementById("ov-text");
  if (box) ov.text = box.value;
  api("/api/components/" + encodeURIComponent(ov.key) + "/config/validate", {
    method: "POST",
    body: { text: ov.text, hash: ov.hash }
  })
    .then(function (check) {
      ov.checked = check;
      ov.checkedText = ov.text;
      ov.error = "";
      ov.saved = false;
      ovPaint(true);
    })
    .catch(function (err) {
      ov.error = err.message;
      ovPaint(true);
    });
}

// saveOverlay writes the text to the component's settings file. The server
// refuses to write a file that changed since it was shown, and refuses text
// that fails the checks.
function saveOverlay() {
  var box = document.getElementById("ov-text");
  if (box) ov.text = box.value;
  api("/api/components/" + encodeURIComponent(ov.key) + "/config/save", {
    method: "POST",
    body: { text: ov.text, hash: ov.hash }
  })
    .then(function (res) {
      ov.hash = res.hash;
      ov.checked = null;
      ov.checkedText = "";
      ov.error = "";
      ov.saved = true;
      if (ov.payload) {
        ov.payload.text = ov.text;
        ov.payload.hash = res.hash;
      }
      ovPaint();
    })
    .catch(function (err) {
      ov.error = err.message;
      if (err.status === 409) {
        // The file moved under the operator. The old check is about nothing
        // now, so Save stays closed until the file is loaded again.
        ov.checked = null;
        ov.checkedText = "";
      }
      if (err.status === 422 && err.body && err.body.check) {
        ov.checked = err.body.check;
        ov.checkedText = ov.text;
      }
      ovPaint(true);
    });
}

// reloadOverlay throws away the text on the page and puts the file back.
function reloadOverlay() {
  api("/api/components/" + encodeURIComponent(ov.key) + "/config")
    .then(function (p) {
      ov.payload = p;
      ov.text = p.text;
      ov.hash = p.hash;
      ov.checked = null;
      ov.checkedText = "";
      ov.error = "";
      ov.saved = false;
      ovDraw();
    })
    .catch(function (err) {
      ov.error = err.message;
      ovPaint(true);
    });
}

// --------------------------------------------------------- guided fleet edits

// emptyProposal is a proposal with nothing in it.
function emptyProposal() {
  return { note: "", text: "", hash: "", diff: [], problems: [], commands: [], ok: false, warning: "", error: "" };
}

// proposalFrom reads the server's answer into the proposal.
function proposalFrom(p) {
  return {
    note: p.note || "",
    text: p.text || "",
    hash: p.hash || "",
    diff: p.diff || [],
    problems: p.problems || [],
    commands: p.commands || [],
    ok: !!p.ok,
    warning: p.warning || "",
    error: ""
  };
}

// machineForm draws the form that adds a machine to the fleet.
//
// The form writes nothing. It asks the server to compose the change, shows
// the difference, and the operator saves that change. The machine itself is
// not created here: that is stratum plan and stratum apply, in the CLI.
function machineForm(d) {
  var origins = d.origins || [];
  var agents = d.agents || [];
  var h = '<div class="block"><div class="block-title">Add a machine</div>';
  if (!origins.length) {
    h += '<p class="block-note">This config has no origin, so there is nowhere to put a machine. ' +
      "Write an <code>[origins.NAME]</code> table in the fleet config on the Home screen first.</p></div>";
    return h;
  }
  h += '<p class="block-hint">This changes the fleet config only. The machine is not created ' +
    "until you run <code>stratum plan</code> and then <code>stratum apply</code>.</p>";
  h += '<div class="field"><label for="fm-name">Name</label>' +
    '<input id="fm-name" type="text" autocomplete="off" spellcheck="false" value="' + esc(form.fmName) + '">' +
    '<p class="hint">Letters, digits, dashes and underscores. It becomes the ' +
    "<code>[machines.NAME]</code> table.</p></div>";
  h += '<div class="field"><label for="fm-origin">Where it lives</label><select id="fm-origin">' +
    origins.map(function (o) {
      return '<option value="' + esc(o.name) + '"' + (o.name === form.fmOrigin ? " selected" : "") + ">" +
        esc(o.label || o.name) + "</option>";
    }).join("") + "</select>" +
    '<p class="hint">An origin is where a machine lives: this computer, a cloud box, or a remote host.</p></div>';
  h += '<div class="field"><label for="fm-agent">Agent</label><select id="fm-agent">' +
    '<option value="">None yet</option>' +
    agents.map(function (a) {
      return '<option value="' + esc(a.name) + '"' + (a.name === form.fmAgent ? " selected" : "") + ">" +
        esc(a.name) + "</option>";
    }).join("") + "</select>" +
    '<p class="hint">An agent is an app: the program that does the work on the machine. ' +
    "You can leave this empty and add one later.</p></div>";
  h += '<div class="cfgbar"><button type="button" class="btn" data-act="fleet-machine">Show the change</button></div>';
  h += '<div id="fleet-result" class="cfgresult" tabindex="-1" role="status"></div>';
  h += "</div>";
  return h;
}

// appForm draws the form that puts an app on a machine.
//
// Like the machine form, it changes the fleet config and nothing else. The
// app is installed when the operator runs stratum apply.
function appForm(d) {
  var machines = d.machines || [];
  var h = '<div class="block"><div class="block-title">Put an app on a machine</div>';
  if (!machines.length) {
    h += '<p class="block-note">There is no machine yet, so there is nowhere to put an app. ' +
      "Add one on the Machines screen first.</p></div>";
    return h;
  }
  var apps = d.apps.filter(function (a) { return (a.view || "apps") === "apps"; });
  if (!apps.length) {
    h += '<p class="block-note">This config defines no apps yet.</p></div>';
    return h;
  }
  h += '<p class="block-hint">This adds the app to the machine in the fleet config. ' +
    "The app is installed when you run <code>stratum plan</code> and then <code>stratum apply</code>.</p>";
  h += '<div class="field"><label for="fa-machine">Machine</label><select id="fa-machine">' +
    machines.map(function (m) {
      return '<option value="' + esc(m) + '"' + (m === form.faMachine ? " selected" : "") + ">" + esc(m) + "</option>";
    }).join("") + "</select></div>";
  h += '<div class="field"><label for="fa-app">App</label><select id="fa-app">' +
    apps.map(function (a) {
      return '<option value="' + esc(a.name) + '"' + (a.name === form.faApp ? " selected" : "") + ">" +
        esc(a.name) + "</option>";
    }).join("") + "</select>" +
    '<p class="hint">An agent is an app too: a program that does the work on the machine.</p></div>';
  h += '<div class="cfgbar"><button type="button" class="btn" data-act="fleet-app">Show the change</button></div>';
  h += '<div id="fleet-result" class="cfgresult" tabindex="-1" role="status"></div>';
  h += "</div>";
  return h;
}

// fleetResult is the proposal on the page: what the change does, what it
// changes, and the command that carries it out.
function fleetResult() {
  if (prop.error) return '<div class="cfgmsg bad">' + esc(prop.error) + "</div>";
  if (prop.warning) {
    // A warning is not a failed check. Nothing was composed yet, so there
    // is no diff and nothing to save: the operator answers the warning
    // first, and the change is composed after that.
    return '<div class="cfgmsg warn">' + esc(prop.warning) + "</div>" +
      '<div class="cfgbar">' +
      '<button type="button" class="btn primary" data-act="fleet-confirm">Yes, add it</button>' +
      '<button type="button" class="btn" data-act="fleet-cancel">Discard</button></div>';
  }
  if (!prop.note) return "";
  var h = "";
  if (prop.ok) {
    h += '<div class="cfgmsg ok">' + esc(prop.note) + "</div>";
  } else {
    h += '<div class="cfgmsg bad">This change does not pass the checks, so it cannot be saved.</div>';
    if (prop.problems.length) {
      h += '<ul class="probs">' + prop.problems.map(function (p) {
        return "<li>" + esc(p) + "</li>";
      }).join("") + "</ul>";
    }
  }
  if (prop.diff && prop.diff.length) {
    h += '<div class="cfgtitle">What would change</div><div class="diff">' +
      prop.diff.map(function (l) {
        var sign = l.kind === "add" ? "+" : l.kind === "remove" ? "-" : " ";
        return '<div class="diffline ' + l.kind + '"><span class="sign">' + sign +
          '</span><span class="dtext">' + esc(l.text) + "</span></div>";
      }).join("") + "</div>";
  }
  if (prop.commands && prop.commands.length) {
    h += '<p class="count-note">Then, in the CLI: ' +
      prop.commands.map(function (c) { return "<code>" + esc(c) + "</code>"; }).join(" then ") + "</p>";
  }
  if (prop.ok) {
    h += '<div class="cfgbar">' +
      '<button type="button" class="btn primary" data-act="fleet-save">Save to the fleet config</button>' +
      '<button type="button" class="btn" data-act="fleet-cancel">Discard</button></div>';
  }
  return h;
}

// fleetPaint puts the proposal on the page and moves the focus to it, so
// the operator's eyes go where the answer is.
function fleetPaint(focus) {
  var res = document.getElementById("fleet-result");
  if (!res) return;
  res.innerHTML = fleetResult();
  if (focus) res.focus();
}

// proposeMachine asks the server what the fleet config would look like with
// the new machine in it. Nothing is written.
//
// The confirm path posts the values that were warned about, not the ones in
// the form right now: the operator confirmed that machine, and a warning
// about a different origin is not a warning about this one.
function proposeMachine(confirm) {
  var name, origin, agent;
  if (confirm) {
    name = form.fmName;
    origin = form.fmOrigin;
    agent = form.fmAgent;
  } else {
    name = (document.getElementById("fm-name") || {}).value || "";
    origin = (document.getElementById("fm-origin") || {}).value || "";
    agent = (document.getElementById("fm-agent") || {}).value || "";
    form.fmName = name;
    form.fmOrigin = origin;
    form.fmAgent = agent;
  }
  api("/api/fleet/machine", { method: "POST", body: { name: name, origin: origin, agent: agent, confirm: !!confirm } })
    .then(function (p) {
      prop = proposalFrom(p);
      fleetPaint(true);
    })
    .catch(function (err) {
      prop = emptyProposal();
      prop.error = err.message;
      fleetPaint(true);
    });
}

// proposeApp asks the server what the fleet config would look like with the
// app on the machine. Nothing is written.
function proposeApp() {
  var machine = (document.getElementById("fa-machine") || {}).value || "";
  var component = (document.getElementById("fa-app") || {}).value || "";
  form.faMachine = machine;
  form.faApp = component;
  api("/api/fleet/app", { method: "POST", body: { machine: machine, component: component } })
    .then(function (p) {
      prop = proposalFrom(p);
      fleetPaint(true);
    })
    .catch(function (err) {
      prop = emptyProposal();
      prop.error = err.message;
      fleetPaint(true);
    });
}

// fleetSave writes the proposed text to the fleet config. It goes through
// the same path as every other config save, so the checks and the refusal
// to overwrite a file that changed are the same.
//
// The proposal was composed from the file on disk. If the operator has
// typed something into the config editor, saving the proposal would change
// the file under that text and leave the text unsaveable. So the guided
// save is refused until the editor is dealt with, and nothing is written.
function fleetSave() {
  if (cfg.payload && cfg.text !== cfg.payload.text) {
    prop.error = "You have unsaved changes in the config editor on the Home screen. " +
      "Save them there, or reload the editor to drop them, then show this change again. " +
      "Nothing was written.";
    fleetPaint(true);
    return;
  }
  api("/api/config/save", { method: "POST", body: { text: prop.text, hash: prop.hash } })
    .then(function () {
      prop = emptyProposal();
      return api("/api/config").then(function (c) {
        if (!cfg.payload) {
          // The editor was never opened, so there is nothing to bring back
          // into line with the file.
        } else if (cfg.text === cfg.payload.text) {
          // The operator has not typed anything into the editor, so it can
          // show the file as it is on disk now.
          cfg.payload = c;
          cfg.text = c.text;
          cfg.hash = c.hash;
          cfg.checked = null;
          cfg.checkedText = "";
          cfg.error = "";
        } else {
          // The operator has typed something. Their text was composed
          // against the file as it was before this change, so the save path
          // refuses it until they reload.
          cfg.error = "The fleet config changed on disk while you were editing it. " +
            "Reload it before you save.";
        }
        cfg.saved = false;
        form.fmName = "";
        form.faMachine = "";
        form.faApp = "";
        render();
      });
    })
    .catch(function (err) {
      prop.error = err.message;
      fleetPaint(true);
    });
}

// ----------------------------------------------------------------- gateway
//
// The gateway form writes one provider's address and its key.
//
// The address goes into the provider's own config.toml, the key goes into
// the fleet's auth.json, and the value never comes back to the page: the
// answer says where the value went, not what was typed.
//
// What the operator typed is held here while the card is on screen, so a
// redraw of the list does not throw it away. It is dropped the moment the
// server has taken it.
var gatewayKept = {};
var gatewayMsg = {};

function gatewayId(key) {
  return String(key || "").replace(/[^a-zA-Z0-9_-]/g, "-");
}

// gatewayNote says what is known about the value today.
function gatewayNote(g) {
  switch (g.state) {
    case "set":
      return "A value for " + g.secret + " is saved. This page does not replace one.";
    case "elsewhere":
      return "The value for " + g.secret + " comes from " + g.source + ". This page does not write that.";
    case "template":
      return "The value for " + g.secret + " is still the placeholder the template shipped.";
    default:
      return "No value for " + g.secret + " yet.";
  }
}

function gatewayBlock(g) {
  var id = gatewayId(g.key);
  var kept = gatewayKept[g.key] || {};
  var url = kept.url !== undefined && kept.url !== null ? kept.url : g.url;
  var h = '<form class="block gwblock" data-gw="' + esc(g.key) + '">';
  h += '<div class="block-title">Gateway</div>';
  h += '<p class="block-hint">The address ' + esc(g.key) + " talks to, and the key it uses.</p>";
  h += '<div class="field"><label for="gw-url-' + id + '">Address</label>' +
    '<input id="gw-url-' + id + '" class="gw-url" type="text" autocomplete="off" spellcheck="false" value="' +
    esc(url) + '">' +
    "<p class=\"hint\">This app's own config.toml.</p></div>";
  if (g.writable) {
    h += '<div class="field"><label for="gw-value-' + id + '">Key</label>' +
      '<input id="gw-value-' + id + '" class="gw-value" type="password" autocomplete="off" spellcheck="false" value="' +
      esc(kept.value || "") + '">' +
      '<p class="hint">Kept in <code>auth.json</code> under <code>secrets.' + esc(g.secret) +
      "</code>. It is never shown again.</p></div>";
  }
  h += '<p class="block-note">' + esc(gatewayNote(g)) + "</p>";
  h += '<div class="cfgbar"><button type="submit" class="btn primary">Save</button></div>';
  h += '<div class="cfgslot" data-gwslot="' + id + '" role="status" aria-live="polite">';
  if (gatewayMsg[g.key]) {
    h += '<div class="cfgmsg ' + gatewayMsg[g.key].kind + '">' + esc(gatewayMsg[g.key].text) + "</div>";
  }
  h += "</div>";
  h += "</form>";
  return h;
}

// gatewaySave sends the address and the key to the server.
//
// The value goes one way: it is written to auth.json and never read back.
// Nothing here puts it into the page, and the answer from the server says
// where it went.
function gatewaySave(form) {
  var key = form.getAttribute("data-gw");
  var urlEl = form.querySelector(".gw-url");
  var valEl = form.querySelector(".gw-value");
  var slot = form.querySelector(".cfgslot");
  var url = urlEl ? urlEl.value.trim() : "";
  var value = valEl ? valEl.value : "";
  gatewayKept[key] = { url: url, value: value };
  if (slot) slot.innerHTML = '<div class="cfgmsg">Saving...</div>';
  api("/api/components/" + encodeURIComponent(key) + "/gateway", {
    method: "POST",
    body: { url: url, value: value }
  })
    .then(function (r) {
      // The value is on disk now, and it is not coming back to the page.
      gatewayKept[key] = { url: url, value: "" };
      gatewayMsg[key] = {
        kind: "ok",
        text: "Saved. The address is in this app's config.toml and the key is in auth.json under secrets." +
          (r && r.secret ? r.secret : "") + "."
      };
      // The card now shows the new state, so the screen is drawn again.
      render();
    })
    .catch(function (err) {
      var text = err.message || "the server refused the change";
      if (err.body && err.body.problems && err.body.problems.length) {
        text += ": " + err.body.problems.join("; ");
      }
      gatewayMsg[key] = { kind: "bad", text: text };
      // The value stays in the field so the operator does not type it again.
      if (slot) slot.innerHTML = '<div class="cfgmsg bad">' + esc(text) + "</div>";
    });
}

// -------------------------------------------------------------------- apps

// The Apps screen has three views. A view is a way of looking at the same
// catalog, not a new place: an install and an agent are apps, a setting is
// setup, a codebase is code.
var APP_VIEWS = [
  { id: "apps", label: "Apps" },
  { id: "setup", label: "Setup" },
  { id: "code", label: "Code" }
];

var VIEW_COPY = {
  apps: {
    title: "Apps",
    lede: "Apps are the things stratum puts on a machine. A program and a coding agent are both apps.",
    hint: "Each app names the machines it goes on. The packages an agent brings along sit under that agent.",
    empty: "No apps are defined in this config yet."
  },
  setup: {
    title: "Setup",
    lede: "Setup holds the settings a machine needs before an app can run.",
    hint: "A setting is not an app of its own. It is part of the app it sets up.",
    empty: "No settings are defined in this config yet."
  },
  code: {
    title: "Code",
    lede: "Code holds the codebases stratum keeps in step with a machine.",
    hint: "A codebase is a source of files, so it does not appear in the Apps list.",
    empty: "No codebases are defined in this config yet."
  }
};

function renderApps(d) {
  counts.apps = d.apps.filter(function (a) { return (a.view || "apps") === "apps"; }).length;
  renderNav();
  var main = document.getElementById("main");

  var copy = VIEW_COPY[appView] || VIEW_COPY.apps;
  var h = pageHead("Apps", copy.lede);

  h += '<div class="viewtabs" role="group" aria-label="Apps views">';
  APP_VIEWS.forEach(function (v) {
    var n = d.apps.filter(function (a) { return (a.view || "apps") === v.id; }).length;
    h += '<button type="button" class="viewtab' + (appView === v.id ? " on" : "") +
      '" data-act="app-view" data-view="' + v.id + '"' +
      ' aria-pressed="' + (appView === v.id ? "true" : "false") + '">' + v.label +
      ' <span class="vcount">' + n + "</span></button>";
  });
  h += "</div>";

  if (!d.machines.length) {
    h += emptyBox("There are no machines yet, so there is nowhere to put an app. Add one first.");
    main.innerHTML = h;
    return;
  }
  if (appView === "apps") h += appForm(d);
  h += '<div class="block"><div class="block-title">Machines</div>' +
    '<p class="block-hint">Pick a machine to see only the apps that go on it. Pick it again to show all.</p>' +
    '<div class="chiprow">' +
    '<button type="button" class="mchip' + (appMachine ? "" : " on") + '" data-act="app-machine" data-machine="">All</button>' +
    d.machines.map(function (name) {
      return '<button type="button" class="mchip' + (name === appMachine ? " on" : "") +
        '" data-act="app-machine" data-machine="' + esc(name) + '">' + esc(name) + "</button>";
    }).join("") + "</div></div>";

  var shown = d.apps.filter(function (a) { return (a.view || "apps") === appView; });
  if (!shown.length) {
    h += '<div class="block"><div class="block-title">' + copy.title + "</div>" +
      emptyBox(copy.empty) + "</div>";
    main.innerHTML = h;
    return;
  }

  h += '<div class="block"><div class="block-title">' + copy.title + "</div>" +
    '<p class="block-hint">' + copy.hint + "</p>" +
    '<input class="search" id="app-search" type="search" placeholder="Search ' +
    copy.title.toLowerCase() + '" aria-label="Search ' + copy.title.toLowerCase() + '">' +
    '<div class="cards" id="app-cards">' + appCards(shown) + "</div></div>";

  // The editor for a component's own settings sits under the list, so the
  // list stays readable while it is open.
  h += '<div id="ov-block"></div>';

  main.innerHTML = h;
  var search = document.getElementById("app-search");
  search.addEventListener("input", function () {
    document.getElementById("app-cards").innerHTML = appCards(shown, search.value);
  });
  ovDraw();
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
    // The title is the app in the catalog, not a link. The machine names on
    // the card are the links: they take the operator to where the app lives.
    var facts = (a.on && a.on.length)
      ? a.on.map(function (m) {
          return '<button type="button" class="fact link" data-act="nav" data-screen="machines" data-machine="' +
            esc(m) + '">' + esc(m) + "</button>";
        }).join("")
      : '<span class="fact">not on any machine</span>';
    if (a.requires && a.requires.length) {
      facts += '<span class="fact">needs: ' + esc(a.requires.join(", ")) + "</span>";
    }
    if (a.execution === "daemon") {
      facts += '<span class="fact">runs in the background</span>';
    }
    var pkgs = "";
    if (a.packages && a.packages.length) {
      // A package belongs to the agent it extends, so it sits under that
      // agent instead of standing in the list on its own.
      pkgs = '<div class="pkgs"><div class="pkgs-title">Packages</div>' +
        a.packages.map(function (p) {
          return '<div class="pkg"><h4>' + esc(p.name) + "</h4>" +
            (p.description ? "<p>" + esc(p.description) + "</p>" : "") + "</div>";
        }).join("") + "</div>";
    }
    // A component that declares settings of its own can be opened for
    // editing. The button names the component by its key, which is what
    // the server looks it up by.
    var edit = "";
    if (a.configurable && a.key) {
      edit = '<button type="button" class="btn small" data-act="ov-open" ' +
        'data-key="' + esc(a.key) + '" data-name="' + esc(a.name) + '">Edit config</button>';
    }
    // A provider that declares an address and a key gets the gateway form
    // on its own card. The form writes the two files the provider needs,
    // and nothing else.
    var gw = a.gateway ? gatewayBlock(a.gateway) : "";
    return '<div class="card"><div class="card-top"><h3>' + esc(a.name) + "</h3>" +
      '<span class="cat">' + esc(a.group) + "</span></div>" +
      (a.description ? '<p class="card-desc">' + esc(a.description) + "</p>" : "") +
      '<div class="facts">' + facts + "</div>" + edit + gw + pkgs + "</div>";
  }).join("");
}

// ---------------------------------------------------------------- machines

function renderMachines(d) {
  counts.machines = d.machines.length;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Machines", "The computers stratum knows about.");
  if (!d.machines.length) {
    h += emptyBox("This fleet has no machine yet. The form below adds the first one to the fleet config.");
  } else {
    h += '<p class="legend">An origin is where a machine lives: this computer, a cloud box, or a remote host. ' +
      "A green dot means the machine answered. An amber dot means its origin did not answer, " +
      "so nobody knows whether it is there. A red dot means the origin does not list it any more, so the machine is gone.</p>";
    h += '<div class="mlist">' + d.machines.map(machineRow).join("") + "</div>";
  }
  h += machineForm(d);
  main.innerHTML = h;
}

function machineRow(m) {
  // The missing values are secret names. Saying so is the difference
  // between a list the operator can act on and a list of jargon.
  var missing = (m.missing && m.missing.length)
    ? " - waiting on " + m.missing.length + " secret" + (m.missing.length === 1 ? "" : "s") +
      " (" + m.missing.join(", ") + ")" : "";
  return '<div class="mrow machine"><span class="dot ' + reachDot(m.reach) + '"></span>' +
    '<span class="mrow-main"><h3>' + esc(m.name) + "</h3>" +
    "<p>" + esc(reachSentence(m)) + "</p>" +
    "<p>" + esc((m.origin_name || "no origin") + " - " +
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
    '<span class="mrow-main"><h3>Status</h3><p>' + esc(reachSentence(d)) + "</p>" +
    "<p>" + esc((d.origin_name || "no origin") + " - " + plural(d.components, "app", "apps")) + "</p>" +
    (runtimeWord(d.runtime) ? "<p>" + esc(runtimeWord(d.runtime)) + "</p>" : "") +
    (d.reach === "gone" || d.reach === "no_answer"
      ? ""
      : "<p>" + esc(observedSentence(d.observed)) + "</p>") + "</span></div></div>";

  // The next step goes near the top because it is the one line the operator
  // came for. The server decides what it says.
  if (d.next) {
    h += '<div class="block"><div class="block-title">Next step</div>' +
      '<p class="nextstep">' + esc(d.next) + "</p></div>";
  }

  if (d.gone) {
    // A short line, not an empty box. The status above already says the
    // machine is gone, and a big empty box pushed the list of secrets the
    // operator can act on below the fold.
    h += '<p class="count-note">This machine is gone. Remove it from the fleet config, or turn it on again.</p>';
  }

  if (d.missing && d.missing.length) {
    h += '<div class="block"><div class="block-title">Waiting on</div><div class="plist">' +
      d.missing.map(function (m) {
        return '<div class="prow"><span class="dot warn"></span>' +
          '<span class="mrow-main"><h3>' + esc(m) + "</h3>" +
          "<p>This value is not set yet, so the machine cannot run it.</p></span></div>";
      }).join("") + "</div></div>";
  }

  if (d.notes && d.notes.length) {
    // The block is labelled, because a line here and a line under Checks
    // read alike when neither says what it is.
    h += '<div class="block"><div class="block-title">From the machine</div>' +
      '<p class="block-hint">What the machine reported about itself. The Checks below say whether each app answered.</p>' +
      '<div class="plist">' +
      d.notes.map(function (n) {
        return '<div class="prow"><span class="mrow-main"><p>' + esc(n) + "</p></span></div>";
      }).join("") + "</div></div>";
  }

  if (d.plan && d.plan.length) {
    h += '<div class="block"><div class="block-title">Plan</div>' +
      '<p class="block-hint">What stratum would do to bring this machine in line with the config.</p>' +
      '<div class="plist">' +
      d.plan.map(function (p) {
        return '<div class="prow"><span class="mrow-main"><h3>' + esc(p.target) + "</h3><p>" +
          esc(p.action) + (p.detail ? " - " + esc(p.detail) : "") + "</p>" +
          (p.owners && p.owners.length
            ? '<p class="owners">belongs to ' + esc(p.owners.join(", ")) + "</p>"
            : "") +
          "</span></div>";
      }).join("") + "</div></div>";
  }

  if (d.doctor && d.doctor.length) {
    h += '<div class="block"><div class="block-title">Doctor</div>' +
      '<p class="block-hint">Each check the doctor ran on this computer\'s files. These checks do not ask the origin.</p>' +
      '<div class="plist">' +
      d.doctor.map(function (c) {
        return '<div class="prow"><span class="dot ' + doctorDot(c.state) + '"></span>' +
          '<span class="mrow-main"><h3>' + esc(c.subject) + "</h3><p>" + esc(c.summary) + "</p>" +
          (c.details && c.details.length
            ? "<ul class=\"probs\">" + c.details.map(function (x) {
                return "<li>" + esc(x) + "</li>";
              }).join("") + "</ul>"
            : "") +
          "</span></div>";
      }).join("") + "</div></div>";
  }

  if (d.probes && d.probes.length) {
    h += '<div class="block"><div class="block-title">Answers</div>' +
      '<p class="block-hint">Whether each app on this machine answered.</p><div class="plist">' +
      d.probes.map(function (p) {
        return '<div class="prow"><span class="dot ' + (p.ok ? "ok" : "warn") + '"></span>' +
          '<span class="mrow-main"><h3>' + esc(p.component) + "</h3><p>" +
          (p.ok ? "answered when checked" : "did not answer when checked") + "</p></span></div>";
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
  // The count is of live sessions. A finished session is history, and the
  // number on the sidebar should not count history.
  counts.sessions = lastSessions.filter(function (s) { return isLive(s); }).length;
  renderNav();
  var main = document.getElementById("main");

  var h = pageHead("Sessions", "Talk to a machine while you watch.");
  h += '<div class="flash" id="flash" role="status" aria-live="polite"></div>';

  h += '<div class="block"><div class="block-title">Start a session</div>';
  // A machine that is gone cannot take a session. It is not offered as a
  // choice and it never comes up preselected, because starting on it
  // would fail with a message the operator can do nothing about.
  var usable = d.machines.filter(function (m) { return m.reach !== "gone"; });
  if (!d.machines.length) {
    h += emptyBox("There are no machines to start a session on yet.");
  } else if (!usable.length) {
    h += emptyBox("Every machine in this fleet is gone. Bring one back, then reload this page.");
  } else {
    h += '<div class="mlist">' + d.kinds.map(function (k) {
      if (!k.available) {
        return '<div class="mrow"><span class="mrow-main"><h3>' + esc(kindLabel(k.kind)) + "</h3>" +
          "<p>" + esc(k.note) + "</p></span></div>";
      }
      // The browser kind needs a machine whose origin can show a screen. A
      // machine without one is marked before it is picked, so the operator
      // finds out here and not after waiting for a screen that never comes.
      var needsScreen = k.kind === "browser";
      var pickable = usable.filter(function (m) { return !needsScreen || m.screen; });
      if (!pickable.length) {
        return '<div class="mrow"><span class="mrow-main"><h3>' + esc(kindLabel(k.kind)) + "</h3>" +
          "<p>No machine in this fleet can show a screen. Add a machine whose origin offers one.</p></span></div>";
      }
      var on = picked[k.kind] || d.preferred;
      if (!pickable.some(function (m) { return m.name === on; })) {
        on = pickable[0].name;
      }
      var opts = d.machines.map(function (m) {
        var gone = m.reach === "gone";
        var noScreen = needsScreen && !m.screen;
        // A machine that will not answer is marked before it is picked,
        // so the operator finds out here and not after waiting.
        var mark = "";
        if (gone) mark = " - gone";
        else if (noScreen) mark = " - no screen";
        else if (m.reach === "no_answer") mark = " - did not answer";
        else if (m.reach === "unknown") mark = " - state unknown";
        return '<option value="' + esc(m.name) + '"' + (m.name === on ? " selected" : "") +
          (gone || noScreen ? " disabled" : "") + ">" + esc(m.name + mark) + "</option>";
      }).join("");
      return '<div class="mrow"><span class="mrow-main"><h3>' + esc(kindLabel(k.kind)) + "</h3>" +
        "<p>" + esc(k.describe || "on one machine") + "</p></span>" +
        '<span class="row-act"><select class="picker" id="pick-' + esc(k.kind) + '" aria-label="Machine for the ' +
        esc(kindLabel(k.kind)) + ' session">' + opts + "</select> " +
        '<button type="button" class="btn primary" data-act="start" data-kind="' + esc(k.kind) +
        '">Start</button></span></div>';
    }).join("") + "</div>";
  }
  // The error sits under the Start buttons, not at the top of the page, so
  // it is read where the operator pressed Start.
  h += '<p class="flash err" id="start-err" role="status" aria-live="polite"></p>';
  h += "</div>";

  h += '<div id="sess-lists">' + sessionsBlocks() + "</div>";

  main.innerHTML = h;
}

// sessionsBlocks draws the Running and Finished lists. It lives apart from
// renderSessions so the list can be redrawn on its own when a session ends
// while its view is open.
function sessionsBlocks() {
  var running = lastSessions.filter(isLive);
  var done = lastSessions.filter(function (s) { return !isLive(s); });

  var h = '<div class="block"><div class="block-title">Running</div>';
  if (!running.length) {
    h += emptyBox("No session is running right now.");
  } else {
    h += '<div class="slist">' + running.map(sessionRow).join("") + "</div>";
  }
  h += "</div>";

  if (done.length) {
    h += '<div class="block"><div class="block-title">Finished</div>' +
      '<div class="slist">' + done.map(sessionRow).join("") + "</div></div>";
  }
  return h;
}

// repaintSessionList redraws the session lists and the sidebar count. A
// session that ended while its view was open is history, not a running
// session, so the list behind that view must say so.
function repaintSessionList() {
  counts.sessions = lastSessions.filter(function (s) { return isLive(s); }).length;
  renderNav();
  var box = document.getElementById("sess-lists");
  if (box) box.innerHTML = sessionsBlocks();
}

function sessionRow(s) {
  var running = isLive(s);
  var when = startedAt(s);
  // The title already names the machine, so the line under it does not
  // say it a second time.
  var tail = " on " + s.machine;
  var where = s.title.slice(-tail.length) === tail ? "" : "on " + s.machine + " - ";
  var detail = running
    ? where + controlLabel(s) + " - " + timeLeft(s)
    : where + (s.ended_reason || "It has ended.");
  if (when) detail += " - " + when;
  var buttons = '<button type="button" class="btn small" data-act="open" data-id="' + esc(s.id) + '">' +
    (running ? "Watch" : "Open") + "</button>";
  var note = "";
  if (running) {
    if (pendingEnd === s.id) {
      // Ending a session cannot be undone, so it asks first.
      note = '<p class="why">Ending it stops the session on the machine. Nothing is kept.</p>';
      buttons += ' <button type="button" class="btn small danger" data-act="stop-confirm" data-id="' +
        esc(s.id) + '">Yes, end it</button>' +
        ' <button type="button" class="btn small" data-act="stop-cancel" data-id="' +
        esc(s.id) + '">Keep it running</button>';
    } else {
      buttons += ' <button type="button" class="btn small" data-act="stop" data-id="' + esc(s.id) + '">End session</button>';
    }
  }
  return '<div class="srow"><span class="dot ' + (s.state === "running" ? "ok" : "") + '"></span>' +
    '<span class="srow-main"><h3>' + esc(s.title) + "</h3>" +
    "<p>" + esc(detail) + "</p>" + note + "</span>" +
    '<span class="row-act">' + buttons + "</span></div>";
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
    '<button type="button" class="btn small" data-act="reconnect">Reconnect</button>' +
    '<button type="button" class="btn small" data-act="close">Close</button></div></div>' +
    '<p class="full-note" id="s-note"></p>' +
    '<div class="term-screen" id="s-out"></div>' +
    '<div class="msg-row" id="s-input"></div>' +
    '<p class="full-hint" id="s-hint"></p></div>';

  live = { id: id, term: null, sock: null, kind: "terminal", session: null, lastSeq: 0, lastFocus: document.activeElement };

  api("/api/sessions").then(function (d) {
    lastSessions = d.sessions || [];
    var s = lastSessions.filter(function (x) { return x.id === id; })[0];
    if (!s) {
      closeSheet();
      return;
    }
    live.kind = s.kind;
    live.session = s;
    paintSession(s);
    if (s.kind === "terminal") {
      mountTerminal(s);
    } else if (s.kind === "browser") {
      mountPicture(s);
    } else {
      document.getElementById("s-out").innerHTML = '<pre class="out" id="s-log"></pre>';
      mountMessageBox(s);
    }
    openSocket(id);
    tick();
    focusInSheet();
  }).catch(function (err) {
    var note = document.getElementById("s-note");
    if (note) note.textContent = err.message;
  });
}

// focusInSheet puts the caret where the operator works next: in the
// terminal, or in the message box of an agent session.
function focusInSheet() {
  if (live && live.term) { live.term.focus(); return; }
  var input = document.getElementById("s-msg");
  if (input) { input.focus(); return; }
  var hold = document.getElementById("s-hold");
  if (hold) { hold.focus(); return; }
  var btn = document.querySelector("#sheet button");
  if (btn) btn.focus();
}

// inTerminal says whether the operator is typing in the terminal.
function inTerminal() {
  if (!live || !live.term || !live.term.textarea) return false;
  var box = live.term.textarea;
  return document.activeElement === box || box.contains(document.activeElement);
}

// trapTab keeps the keyboard inside the session sheet while it is open.
function trapTab(ev) {
  if (ev.key !== "Tab" || !live || inTerminal()) return;
  var sheet = document.getElementById("sheet");
  var items = sheet.querySelectorAll("button, input, select, textarea, [href], [tabindex]:not([tabindex='-1'])");
  if (!items.length) return;
  var first = items[0];
  var last = items[items.length - 1];
  if (ev.shiftKey && document.activeElement === first) {
    ev.preventDefault();
    last.focus();
  } else if (!ev.shiftKey && document.activeElement === last) {
    ev.preventDefault();
    first.focus();
  }
}

function paintSession(s) {
  document.getElementById("s-title").textContent = s.title;
  var when = startedAt(s);
  var tail = " on " + s.machine;
  var where = s.title.slice(-tail.length) === tail ? "" : "on " + s.machine + " - ";
  document.getElementById("s-sub").textContent = where + kindLabel(s.kind) +
    (when ? " - " + when : "");
  var ctl = document.getElementById("s-control");
  var time = document.getElementById("s-time");
  if (isLive(s)) {
    ctl.textContent = controlLabel(s);
    ctl.className = "chip " + (s.control === "agent" ? "agent" : "operator");
    time.textContent = timeLeft(s);
  } else {
    // A finished session has no controller and no time left, so the chips
    // say what happened instead of saying it twice.
    ctl.textContent = controlLabel(s);
    ctl.className = "chip";
    time.textContent = s.ended_reason || "It has ended.";
  }
  if (s.kind === "browser" && isLive(s)) {
    ctl.textContent = s.control === "operator" ? "You have the screen" : "The agent has the screen";
  }
  var hint = isLive(s)
    ? "Escape closes this view. The session keeps running."
    : "Escape closes this view.";
  hint = "Shift+Tab returns to the buttons. " + hint;
  if (s.kind === "agent") {
    hint = "A message takes control for that turn. " + hint;
  }
  if (s.kind === "browser") {
    hint = "Shift+Tab returns to the buttons. " +
      "Click the picture to click and type into the machine. " +
      "The Close button leaves this view.";
  }
  document.getElementById("s-hint").textContent = hint;
  if (s.kind === "browser") {
    paintHold(s);
  }
}

// mountPicture shows the screen of a machine.
//
// The picture is served from this origin, so the browser sends the token
// with it. The provider's signed link stays inside that document: the
// page's own script never sees it.
function mountPicture(s) {
  var host = document.getElementById("s-out");
  var row = document.getElementById("s-input");
  host.className = "pic-stage";
  host.innerHTML =
    '<iframe class="pic-frame" id="s-pic" tabindex="0" title="The screen of ' + esc(s.machine) +
    '" src="' + pictureURL(s.id) + '"></iframe>';
  row.className = "pic-actions";
  row.innerHTML =
    '<button type="button" class="btn primary" id="s-hold"></button>' +
    '<span class="pic-note" id="s-hold-note"></span>';
  // The buttons move above the picture so the tab order and the eye agree:
  // the operator takes the screen before reaching for the screen.
  host.parentNode.insertBefore(row, host);
  document.getElementById("s-hold").addEventListener("click", takeScreen);
  paintHold(s);
}

// pictureURL is where the picture of a session is served from.
//
// The counter is there so a new picture is asked for, not the one the
// browser kept from before.
function pictureURL(id) {
  return "/api/sessions/" + encodeURIComponent(id) + "/picture?t=" + Date.now();
}

// paintHold says who holds the screen and what the button will do next.
function paintHold(s) {
  var btn = document.getElementById("s-hold");
  var note = document.getElementById("s-hold-note");
  if (!btn || !note) return;
  var mine = s.control === "operator";
  btn.textContent = mine ? "Give the screen back" : "Take the screen";
  btn.disabled = !isLive(s);
  note.textContent = mine
    ? "You have the screen. The machine takes it back on its own after a while."
    : "The agent has the screen. Take it to click and type into the machine.";
}

// takeScreen hands the screen to the operator, or gives it back.
//
// The hold belongs to the machine: it ends on its own, so what the machine
// answered, not what was asked for, decides what the button says next.
function takeScreen() {
  if (!live || !live.session) return;
  var want = live.session.control === "operator" ? "agent" : "operator";
  api("/api/sessions/" + encodeURIComponent(live.id) + "/control", {
    method: "POST",
    body: { control: want }
  }).then(function (sess) {
    if (!sess || !sess.id) return;
    live.session = sess;
    paintHold(sess);
    paintSession(sess);
    reloadPicture();
  }).catch(function (err) {
    var note = document.getElementById("s-note");
    if (note) note.textContent = err.message;
  });
}

// reloadPicture asks for the picture again. The signed link changes when
// the screen changes hands, so the frame is loaded anew.
function reloadPicture() {
  var frame = document.getElementById("s-pic");
  if (frame) frame.src = pictureURL(live.id);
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
  fitTerm(term, host);
  // The session view fills the window, so a window resize changes how wide
  // the terminal is. The columns are worked out again on every resize.
  var pending = null;
  var onResize = function () {
    if (pending) clearTimeout(pending);
    pending = setTimeout(function () {
      pending = null;
      if (live && live.term === term) fitTerm(term, host);
    }, 120);
  };
  window.addEventListener("resize", onResize);
  live.offResize = function () {
    window.removeEventListener("resize", onResize);
    if (pending) { clearTimeout(pending); pending = null; }
  };
  term.onData(function (data) { sendFrame({ type: "input", text: data }); });
}

// fitTerm makes the terminal use the width it is given. The vendored
// xterm has no fit addon, so the column count is worked out here from the
// width of the box and the width of one character. A phone is 390 pixels
// wide: at the default 80 columns the terminal scrolls sideways and the
// operator cannot see the line they typed.
function fitTerm(term, host) {
  var style = window.getComputedStyle(host);
  var width = host.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
  var cell = cellWidth(term);
  if (!width || !cell) return;
  var cols = Math.floor((width - 2) / cell);
  if (cols < 20) cols = 20;
  if (cols !== term.cols) term.resize(cols, term.rows);
}

// cellWidth measures one character the way the terminal draws it.
function cellWidth(term) {
  var opts = term.options || {};
  var probe = document.createElement("span");
  probe.style.position = "absolute";
  probe.style.visibility = "hidden";
  probe.style.whiteSpace = "pre";
  probe.style.fontFamily = opts.fontFamily || "courier-new, courier, monospace";
  probe.style.fontSize = (opts.fontSize || 13) + "px";
  probe.textContent = "M";
  document.body.appendChild(probe);
  var w = probe.getBoundingClientRect().width;
  probe.remove();
  return w;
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
  // The place in the session that is already on the page belongs to this
  // connection. A frame that arrives on a connection that was replaced is
  // dropped below, so it can never move the place past what the live
  // connection still has to send.
  sock.lastSeq = live.lastSeq;
  sock.onmessage = function (m) {
    if (!live || live.sock !== sock) return;
    var ev;
    try { ev = JSON.parse(m.data); } catch (e) { return; }
    handleEvent(ev, sock);
  };
  sock.onclose = function () {
    if (live && live.sock === sock) {
      live.sock = null;
      document.getElementById("s-note").textContent =
        "The live connection closed. Press Reconnect to open it again.";
    }
  };
}

// reconnect opens the live connection again.
//
// The server replays what the session has already said when a page
// connects. The view is not emptied first: the server keeps only a
// bounded amount of what was said, so emptying the view can lose the
// older part of a long session. Each event carries its place in the
// session, so the events that are already on the page are skipped and
// the replay only adds what was missed. The connection that was replaced
// is closed, and a frame that still arrives on it is dropped, so it
// cannot move the place past what the new connection has to send.
function reconnect() {
  if (!live) return;
  var old = live.sock;
  live.sock = null;
  if (old) {
    try { old.close(); } catch (e) { /* the socket was already gone */ }
  }
  openSocket(live.id);
  document.getElementById("s-note").textContent = "Reconnecting to the live session.";
}

function handleEvent(ev, sock) {
  if (!live) return;
  // Every event carries the place it has in the session. A reconnect makes
  // the server send what the session already said, so an event that is
  // already on the page is skipped and the text that is there is kept.
  // The place is kept per connection, so a frame from a connection that
  // was replaced cannot move it past what the live connection still has
  // to send.
  if (typeof ev.seq === "number") {
    var mark = sock && typeof sock.lastSeq === "number" ? sock.lastSeq : live.lastSeq;
    if (ev.seq <= mark) return;
    if (sock) sock.lastSeq = ev.seq;
    live.lastSeq = ev.seq;
  }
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
  } else if (ev.type === "tool_call") {
    appendLog("tool: " + ev.text + "\n");
  } else if (ev.type === "tool_output") {
    appendLog(ev.text + "\n");
  } else if (ev.type === "note") {
    appendLog(ev.text + "\n");
  } else if (ev.type === "picture") {
    reloadPicture();
  } else if (ev.type === "state" || ev.type === "control") {
    if (ev.text) document.getElementById("s-note").textContent = ev.text;
    if (live.kind === "browser") reloadPicture();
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
    var was = live.session;
    var s = lastSessions.filter(function (x) { return x.id === id; })[0];
    if (s) paintSession(s);
    live.session = s;
    // The list behind the open view has to follow the session. A session
    // that ended is history, not a running session.
    if (was && isLive(was) && (!s || !isLive(s))) repaintSessionList();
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
  var back = null;
  if (live) {
    if (live.offResize) live.offResize();
    if (live.sock) { try { live.sock.close(); } catch (e) { /* already closed */ } }
    if (live.term) { try { live.term.dispose(); } catch (e) { /* already gone */ } }
    // The list behind the sheet may have been redrawn, so the button that
    // opened it can be gone. Fall back to the row of this session.
    back = live.lastFocus;
    if (!back || back === document.body || !document.contains(back)) {
      back = document.querySelector('[data-act="open"][data-id="' + live.id + '"]');
    }
    if (!back) back = document.querySelector('[data-act="nav"]');
  }
  live = null;
  var sheet = document.getElementById("sheet");
  sheet.hidden = true;
  sheet.innerHTML = "";
  if (back && back.focus) back.focus();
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
  var flash = document.getElementById("start-err");
  if (flash) { flash.textContent = ""; flash.className = "flash err"; }
  api("/api/sessions", { method: "POST", body: { kind: kind, machine: machine } })
    .then(function (s) {
      return api("/api/sessions").then(function (d) {
        renderSessions(d);
        openSession(s.id);
      });
    })
    .catch(function (err) {
      var f = document.getElementById("start-err");
      if (f) {
        f.textContent = err.message;
        f.className = "flash err";
      }
    });
}

function stopSession(id) {
  pendingEnd = "";
  api("/api/sessions/" + encodeURIComponent(id), { method: "DELETE" })
    .then(function () { return api("/api/sessions"); })
    .then(function (d) {
      renderSessions(d);
      // The row the operator was on is gone, so the focus goes to the next
      // one instead of to nothing.
      var next = document.querySelector('[data-act="open"]');
      if (next) next.focus();
    })
    .catch(function (err) {
      var f = document.getElementById("flash");
      if (f) { f.textContent = err.message; f.className = "flash err"; }
    });
}

// redrawSessions redraws the sessions screen in place. The confirm buttons
// stay where the operator's eyes are, and the focus follows them.
function redrawSessions(focusAct) {
  return api("/api/sessions").then(function (d) {
    renderSessions(d);
    var el = focusAct ? document.querySelector('[data-act="' + focusAct + '"]') : null;
    if (el) el.focus();
  }).catch(function (err) {
    var f = document.getElementById("flash");
    if (f) { f.textContent = err.message; f.className = "flash err"; }
  });
}

// rememberPick keeps the machine the operator chose for each kind of session,
// so a re-render does not put the choice back to the first machine. The
// guided forms keep their values the same way.
document.addEventListener("change", function (ev) {
  var el = ev.target;
  if (!el || !el.id) return;
  if (el.id.indexOf("pick-") === 0) {
    picked[el.id.slice(5)] = el.value;
  } else if (el.id === "fm-origin") {
    form.fmOrigin = el.value;
    // A standing warning is about the origin it was raised for. When the
    // operator picks a different one, the warning goes and the change has
    // to be asked for again.
    if (prop.warning) {
      prop = emptyProposal();
      fleetPaint(false);
    }
  } else if (el.id === "fm-agent") {
    form.fmAgent = el.value;
  } else if (el.id === "fa-machine") {
    form.faMachine = el.value;
  } else if (el.id === "fa-app") {
    form.faApp = el.value;
  }
});

document.addEventListener("input", function (ev) {
  var el = ev.target;
  if (el && el.id === "fm-name") form.fmName = el.value;
});

// The gateway form is a real form, so the Enter key in either field sends
// it the same way the button does.
document.addEventListener("submit", function (ev) {
  var el = ev.target;
  if (!el || !el.classList || !el.classList.contains("gwblock")) return;
  ev.preventDefault();
  gatewaySave(el);
});

document.addEventListener("click", function (ev) {
  var el = ev.target.closest ? ev.target.closest("[data-act]") : null;
  if (!el) return;
  var act = el.getAttribute("data-act");
  if (act === "nav") {
    var screen = el.getAttribute("data-screen");
    var machine = el.getAttribute("data-machine");
    pendingEnd = "";
    location.hash = "#" + screen + (machine ? "/" + encodeURIComponent(machine) : "");
  } else if (act === "reload") {
    render();
  } else if (act === "app-machine") {
    var pickedMachine = el.getAttribute("data-machine");
    appMachine = appMachine === pickedMachine ? "" : pickedMachine;
    render();
  } else if (act === "app-view") {
    appView = el.getAttribute("data-view");
    render();
  } else if (act === "cfg-check") {
    checkConfig();
  } else if (act === "cfg-save") {
    saveConfig();
  } else if (act === "cfg-reload") {
    reloadConfig();
  } else if (act === "ov-open") {
    openOverlay(el.getAttribute("data-key"), el.getAttribute("data-name"));
  } else if (act === "ov-check") {
    checkOverlayText();
  } else if (act === "ov-save") {
    saveOverlay();
  } else if (act === "ov-reload") {
    reloadOverlay();
  } else if (act === "ov-close") {
    closeOverlay();
  } else if (act === "fleet-machine") {
    proposeMachine(false);
  } else if (act === "fleet-confirm") {
    proposeMachine(true);
  } else if (act === "fleet-app") {
    proposeApp();
  } else if (act === "fleet-save") {
    fleetSave();
  } else if (act === "fleet-cancel") {
    prop = emptyProposal();
    fleetPaint(true);
  } else if (act === "start") {
    startSession(el.getAttribute("data-kind"));
  } else if (act === "open") {
    openSession(el.getAttribute("data-id"));
  } else if (act === "reconnect") {
    reconnect();
  } else if (act === "stop") {
    // Ending a session cannot be undone, so the row asks first.
    pendingEnd = el.getAttribute("data-id");
    redrawSessions("stop-confirm");
  } else if (act === "stop-cancel") {
    pendingEnd = "";
    redrawSessions("stop");
  } else if (act === "stop-confirm") {
    stopSession(el.getAttribute("data-id"));
  } else if (act === "close") {
    closeSheet();
  }
});

// The sheet is a modal dialog, so Escape closes it. The terminal keeps Tab
// for the shell, so Shift+Tab is the way back out of it. The handler sits in
// the capture phase because xterm stops the propagation of the keys it
// handles, and the document would never see them otherwise.
document.addEventListener("keydown", function (ev) {
  if (!live) return;
  if (ev.key === "Escape") {
    ev.preventDefault();
    ev.stopPropagation();
    closeSheet();
    return;
  }
  if (ev.key === "Tab" && ev.shiftKey && inTerminal()) {
    ev.preventDefault();
    ev.stopPropagation();
    var close = document.querySelector('#sheet button[data-act="close"]');
    if (close) close.focus();
    return;
  }
  trapTab(ev);
}, true);

document.getElementById("theme-toggle").addEventListener("click", function () {
  setTheme(document.documentElement.dataset.theme === "dark" ? "light" : "dark");
});

window.addEventListener("hashchange", function () {
  if (live) closeSheet();
  render();
});

setTheme(initialTheme());
render();
