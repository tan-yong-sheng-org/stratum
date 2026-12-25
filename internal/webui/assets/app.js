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
}

function initialTheme() {
  var stored = null;
  try { stored = localStorage.getItem(THEME_KEY); } catch (e) { /* no storage */ }
  if (stored === "light" || stored === "dark") return stored;
  if (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches) return "dark";
  return "light";
}

// ------------------------------------------------------------------- state

var SCREENS = [
  { id: "home", label: "Home", icon: "i-home" },
  { id: "apps", label: "Apps", icon: "i-apps" },
  { id: "machines", label: "Machines", icon: "i-machines" },
  { id: "sessions", label: "Sessions", icon: "i-terminal" }
];

var KIND_LABEL = { terminal: "Terminal", agent: "Agent", browser: "Browser", device: "Device" };

// The kinds of session the server knows about. The device kind is not built
// yet, so the page says so plainly and offers no way to start one.
var KINDS = ["terminal", "agent", "browser", "device"];

var counts = {};
var lastSessions = [];
var live = null; // the session open in the work surface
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
  faApp: "", // the app being added
  fleetPending: "" // which guided form a warning belongs to: "machine" or "app"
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

// reachStep names the one thing to do about a machine that is not answering.
// Every reach reads differently and every one of them says what to do next,
// because a row that only says "not reachable" leaves the operator stuck.
function reachStep(m) {
  switch (m.reach) {
    case "gone":
      return "Remove it from the fleet config, or turn it on again at its origin.";
    case "no_answer":
      return "Check the origin's connection, then reload this page.";
    case "unknown":
      return "Check the origin's settings, then reload this page.";
    case "stopped":
      return "Turn it on at its origin, then reload this page.";
    case "local":
    case "running":
      return "";
    default:
      return m.remote ? "Check " + m.remote + ", then reload this page." : "";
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
  if (!sess || !isLive(sess)) return "";
  // A session with no expiry has no clock to read, so it says nothing about
  // time rather than "no time left", which reads as a session about to end.
  if (!sess.expires_at) return "";
  var t = sess.time_left_seconds;
  if (typeof t !== "number") return "";
  if (t <= 0) return "time is up";
  if (t < 60) return plural(t, "second", "seconds") + " left";
  return plural(Math.ceil(t / 60), "minute", "minutes") + " left";
}

// holderWord says who can type into a session right now. "you", "another
// client" or "free".
function holderWord(sess) {
  if (!sess) return "";
  if (sess.holder === "you") return "you";
  if (sess.holder === "another client") return "another client";
  return "free";
}

// holderNote says it in a sentence, so the input box can say why it is shut.
function holderNote(sess) {
  var h = holderWord(sess);
  if (h === "you") return "You hold this session.";
  if (h === "another client") return "Another client holds this session. Take it to send input.";
  return "Nobody holds this session. Take it to send input.";
}

// sessionName is what the session is called. The server gives it a name;
// the kind and the id are the fallback.
function sessionName(sess) {
  if (!sess) return "";
  if (sess.name) return sess.name;
  return kindLabel(sess.kind) + " " + (sess.id || "");
}

// endReason says how a session ended. An open session has no end reason yet.
function endReason(sess) {
  if (!sess) return "";
  if (isLive(sess)) return "open";
  return sess.end_reason || "closed";
}

// createdAt says when a session began, so two rows that read the same can
// still be told apart.
function createdAt(sess) {
  if (!sess || !sess.created_at) return "";
  var d = new Date(sess.created_at);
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

// observedStep names the next step for a machine that was not seen, or not
// seen properly. Each of the three states is a different fact and each one
// says what to do about it.
function observedStep(observed) {
  switch (observed) {
    case "unreachable":
      return "Check the network and the origin, then check the machine again.";
    case "probe_failed":
      return "Open the machine and read the checks below.";
    case "not_probed":
      return "Run a live check of this machine.";
    default:
      return "";
  }
}

// isLive says whether a session is still open. A closed session is history:
// it is read-only in the list and it is not a work surface.
function isLive(sess) {
  return !!sess && sess.state === "open";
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
    //
    // The button says what it confirms. A warning about a machine and a
    // warning about an app are not the same answer.
    var label = form.fleetPending === "app" ? "Yes, put it there" : "Yes, add it";
    return '<div class="cfgmsg warn">' + esc(prop.warning) + "</div>" +
      '<div class="cfgbar">' +
      '<button type="button" class="btn primary" data-act="fleet-confirm">' + label + "</button>" +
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
  form.fleetPending = "machine";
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
//
// The confirm path posts the values that were warned about, not the ones in
// the form right now: the operator confirmed that machine, and a warning
// about a different machine is not a warning about this one.
function proposeApp(confirm) {
  var machine, component;
  form.fleetPending = "app";
  if (confirm) {
    machine = form.faMachine;
    component = form.faApp;
  } else {
    machine = (document.getElementById("fa-machine") || {}).value || "";
    component = (document.getElementById("fa-app") || {}).value || "";
    form.faMachine = machine;
    form.faApp = component;
  }
  api("/api/fleet/app", { method: "POST", body: { machine: machine, component: component, confirm: !!confirm } })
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
      "so nobody knows whether it is there. A red dot means the origin does not list it any more, so the machine is gone. " +
      "A machine that needs something says what it is.</p>";
    h += '<div class="mlist">' + d.machines.map(machineRow).join("") + "</div>";
  }
  h += machineForm(d);
  main.innerHTML = h;
}

// machineStep names the one thing to do about a machine. A machine that is
// gone, that did not answer, that is missing a value or that was never
// checked reads differently, and each of them says what to do next.
function machineStep(m) {
  var reach = reachStep(m);
  if (reach) return reach;
  if (m.missing && m.missing.length) {
    return "Set the missing values in the fleet config, then reload this page.";
  }
  return observedStep(m.observed);
}

function machineRow(m) {
  // The missing values are secret names. Saying so is the difference
  // between a list the operator can act on and a list of jargon.
  var missing = (m.missing && m.missing.length)
    ? " - waiting on " + m.missing.length + " secret" + (m.missing.length === 1 ? "" : "s") +
      " (" + m.missing.join(", ") + ")" : "";
  // The list says how the machine reads and what to do about it, so the
  // operator never has to open a machine to find out what is wrong with it.
  var seen = (m.observed && m.observed !== "observed" && m.reach !== "gone" && m.reach !== "no_answer")
    ? "<p>" + esc(observedSentence(m.observed)) + "</p>" : "";
  var step = machineStep(m);
  return '<div class="mrow machine"><span class="dot ' + reachDot(m.reach) + '"></span>' +
    '<span class="mrow-main"><h3>' + esc(m.name) + "</h3>" +
    "<p>" + esc(reachSentence(m)) + "</p>" +
    "<p>" + esc((m.origin_name || "no origin") + " - " +
      plural(m.components, "app", "apps") + missing) + "</p>" + seen +
    (step ? '<p class="nextstep">' + esc(step) + "</p>" : "") + "</span>" +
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

// DEVICE_NOTE is what the page says when the server does not say it itself.
// The device kind is not built, and an operator has to be told that in plain
// words instead of being left to find a button that does nothing.
var DEVICE_NOTE = "No origin in this fleet offers a device screen to watch and type into yet.";

// kindsOf is the list of kinds to offer, in a fixed order. The device kind is
// always in it, even when the server leaves it out, because the page has to
// say plainly that there is no device session yet.
function kindsOf(d) {
  var byKind = {};
  (d.kinds || []).forEach(function (k) { byKind[k.kind] = k; });
  var out = [];
  KINDS.forEach(function (kind) {
    var found = byKind[kind];
    if (kind === "device") {
      // The device kind is not built. It never gets a start button, whatever
      // the server says about it, and it always says why in plain words.
      out.push({ kind: kind, available: false, note: (found && found.note) || DEVICE_NOTE });
      return;
    }
    if (found) out.push(found);
  });
  return out;
}

function renderSessions(d) {
  lastSessions = d.sessions || [];
  d.machines = d.machines || [];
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
    h += '<div class="mlist">' + kindsOf(d).map(function (k) {
      // A kind that is not built gets no button. The device kind is not
      // built, so it never gets one, whatever the server says about it.
      if (!k.available) {
        return '<div class="mrow"><span class="mrow-main"><h3>' + esc(kindLabel(k.kind)) + "</h3>" +
          "<p>" + esc(k.note || DEVICE_NOTE) + "</p></span></div>";
      }
      var on = picked[k.kind] || d.preferred;
      if (!usable.some(function (m) { return m.name === on; })) {
        on = usable[0].name;
      }
      var opts = d.machines.map(function (m) {
        var gone = m.reach === "gone";
        // A machine that will not answer is marked before it is picked,
        // so the operator finds out here and not after waiting.
        var mark = "";
        if (gone) mark = " - gone";
        else if (m.reach === "no_answer") mark = " - did not answer";
        else if (m.reach === "unknown") mark = " - state unknown";
        return '<option value="' + esc(m.name) + '"' + (m.name === on ? " selected" : "") +
          (gone ? " disabled" : "") + ">" + esc(m.name + mark) + "</option>";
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

// sessionsBlocks draws the Open and the Closed list. It lives apart from
// renderSessions so the list can be redrawn on its own when a session ends
// while its view is open.
function sessionsBlocks() {
  var running = lastSessions.filter(isLive);
  var done = lastSessions.filter(function (s) { return !isLive(s); });

  var h = '<div class="block"><div class="block-title">Open</div>';
  if (!running.length) {
    h += emptyBox("No session is running right now.");
  } else {
    h += '<div class="slist">' + running.map(sessionRow).join("") + "</div>";
  }
  h += "</div>";

  if (done.length) {
    h += '<div class="block"><div class="block-title">Closed</div>' +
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
  var when = createdAt(s);
  // The row says what the session is, who holds it and how long is left.
  // A closed session says how it ended, because that is all there is to say.
  // A session with no time limit says nothing about time, so the line does
  // not end in a dangling separator.
  var detail = kindLabel(s.kind) + " on " + s.machine;
  if (running) {
    detail += " - " + holderWord(s);
    var left = timeLeft(s);
    if (left) detail += " - " + left;
  } else {
    detail += " - " + endReason(s);
  }
  if (when) detail += " - " + when;
  var buttons = "";
  var note = "";
  if (running) {
    buttons = '<button type="button" class="btn small" data-act="open" data-id="' + esc(s.id) + '">Watch</button>';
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
  // A closed session is history. It gets no button, because there is
  // nothing to open: it is read here.
  return '<div class="srow"><span class="dot ' + (running ? "ok" : "") + '"></span>' +
    '<span class="srow-main"><h3>' + esc(sessionName(s)) + "</h3>" +
    "<p>" + esc(detail) + "</p>" + note + "</span>" +
    '<span class="row-act">' + buttons + "</span></div>";
}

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

// applyEvent puts one event into the viewer. Every event carries its place in
// the session, so an event that was already seen is dropped and a replayed
// history is not printed twice.
function applyEvent(ev) {
  if (!live || !ev) return;
  var seq = ev.seq;
  if (typeof seq === "number") {
    if (live.seen[seq]) return;
    live.seen[seq] = true;
    if (seq > live.lastSeq) live.lastSeq = seq;
    if (live.sock) live.sock.lastSeq = live.lastSeq;
  }
  eventItems(ev).forEach(function (it) { live.items.push(it); });
  var type = ev.type || "";
  if (live.kind === "browser" && ev.stdout) {
    // A snapshot names the elements the operator can act on. A new snapshot
    // replaces the old list, because the page it was taken on is gone.
    if (isSnapshot(ev)) live.refs = parseRefs(ev.stdout);
  }
  if (live.kind === "browser" && type === "input") refreshPicture();
  // The holder and the end of the session are the server's news, so the
  // surface asks for them rather than guessing.
  if (type === "take" || type === "release" || type === "close") refreshSession();
}

// eventItems turns one event into the lines the viewer shows.
function eventItems(ev) {
  var items = [];
  var type = ev.type || "";
  var out = ev.stdout !== undefined && ev.stdout !== null ? ev.stdout : (ev.text || "");
  if (type === "input") {
    // What the operator sent is shown as it was sent, so the transcript
    // reads as a conversation and not as output with no question.
    var sent = sentText(ev);
    if (sent) items.push({ kind: "sent", text: sent });
  }
  if (type === "error") {
    items.push({ kind: "error", text: ev.stderr || ev.end_reason || "The session reported an error." });
  }
  if (type === "close") {
    items.push({ kind: "note", text: "The session is closed." });
  }
  if (out) {
    if (live.kind === "agent") {
      agentItems(out).forEach(function (it) { items.push(it); });
    } else {
      items.push({ kind: "out", text: out });
    }
  }
  if (ev.stderr) {
    // The error style is for output that failed. When the command worked,
    // the same text is only a note.
    var style = ev.exit_code ? "err" : "note";
    if (live.kind === "agent") style = "error";
    items.push({ kind: style, text: ev.stderr });
  }
  if (typeof ev.exit_code === "number" && ev.exit_code !== 0) {
    items.push({ kind: "note", text: "The command failed with exit code " + ev.exit_code + "." });
  }
  if (ev.truncated) {
    items.push({ kind: "note", text: "The output was cut short." });
  }
  return items;
}

// agentItems reads the JSON lines an agent turn writes. The reply is a chat
// bubble, the tool calls and the errors are smaller lines under it, and a
// line that is not JSON is shown as it came.
function agentItems(text) {
  var items = [];
  String(text || "").split("\n").forEach(function (line) {
    var t = line.trim();
    if (!t) return;
    var obj = null;
    try { obj = JSON.parse(t); } catch (e) { obj = null; }
    if (!obj || typeof obj !== "object") {
      items.push({ kind: "out", text: t });
      return;
    }
    var kind = obj.type || "";
    // A message is a message whether the agent named it "message" or
    // "message_end", and whether it put the role inside the object or beside
    // it. The reply is the answer, so it is a bubble.
    var msg = obj.message || (obj.role ? obj : null);
    if (msg) {
      var body = contentText(msg.content);
      if (!body) return;
      if (msg.role === "user") items.push({ kind: "sent", text: body });
      else if (msg.role === "assistant") items.push({ kind: "bubble", text: body });
      else items.push({ kind: "out", text: body });
      return;
    }
    if (kind === "tool_execution_start") {
      items.push({ kind: "tool", text: "tool: " + (obj.toolName || "tool") + " " + brief(obj.args) });
      return;
    }
    if (kind === "tool_execution_end") {
      var body2 = resultText(obj.result);
      if (obj.isError) items.push({ kind: "error", text: body2 || "The tool failed." });
      else if (body2) items.push({ kind: "tool", text: body2 });
      return;
    }
    if (kind === "error") {
      items.push({ kind: "error", text: errorText(obj) });
      return;
    }
    // Any other line of the agent's own is not shown.
  });
  return items;
}

// contentText is the text of a message, which is a list of parts.
function contentText(content) {
  if (!content) return "";
  if (typeof content === "string") return content;
  if (Object.prototype.toString.call(content) === "[object Array]") {
    return content.map(function (part) {
      if (typeof part === "string") return part;
      if (part && typeof part.text === "string") return part.text;
      return "";
    }).filter(Boolean).join("\n");
  }
  if (typeof content.text === "string") return content.text;
  return "";
}

// resultText is the text a tool gave back.
function resultText(result) {
  if (!result) return "";
  if (typeof result === "string") return result;
  if (result.content) return contentText(result.content);
  return "";
}

// errorText is the words of an error the agent reported.
function errorText(obj) {
  if (typeof obj === "string") return obj;
  if (obj.error) return errorText(obj.error);
  if (obj.message) {
    return typeof obj.message === "string" ? obj.message : contentText(obj.message.content);
  }
  return "The agent reported an error.";
}

// brief is a tool's arguments on one short line.
function brief(args) {
  if (!args) return "";
  var text = "";
  try { text = JSON.stringify(args); } catch (e) { return ""; }
  if (text.length > 200) text = text.slice(0, 200) + "...";
  return text;
}

// commandText is the command of an event as one line. The server sends it as
// a list of words.
function commandText(cmd) {
  if (!cmd) return "";
  if (typeof cmd === "string") return cmd;
  if (Object.prototype.toString.call(cmd) === "[object Array]") return cmd.join(" ");
  return String(cmd);
}

// sentText is what the operator sent, without the command the session runs.
// The server records the whole command line, base and words together, so the
// base the session was opened with is taken off the front. What is left is
// the line the operator typed.
function sentText(ev) {
  var cmd = ev && ev.command;
  var base = live && live.session ? live.session.command : null;
  if (Object.prototype.toString.call(cmd) !== "[object Array]") return commandText(cmd);
  if (Object.prototype.toString.call(base) === "[object Array]" && base.length && cmd.length >= base.length) {
    var same = true;
    for (var i = 0; i < base.length; i++) {
      if (cmd[i] !== base[i]) { same = false; break; }
    }
    if (same) return cmd.slice(base.length).join(" ");
  }
  return cmd.join(" ");
}

// isSnapshot says whether an event is the answer to a snapshot. The refs the
// operator can act on come from that answer.
function isSnapshot(ev) {
  return commandText(ev.command).toLowerCase().indexOf("snapshot") >= 0;
}

// parseRefs reads the elements a snapshot named.
function parseRefs(text) {
  var found = [];
  var seen = {};
  String(text || "").split("\n").forEach(function (line) {
    var hits = line.match(/@[A-Za-z]?[0-9]+/g);
    if (!hits) return;
    hits.forEach(function (ref) {
      if (seen[ref]) return;
      seen[ref] = true;
      var label = line.split(ref).join(" ").replace(/\s+/g, " ").trim();
      found.push({ ref: ref, label: label });
    });
  });
  return found;
}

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

// ------------------------------------------------------------------ actions

function startSession(kind) {
  var pick = document.getElementById("pick-" + kind);
  var machine = pick ? pick.value : "";
  var flash = document.getElementById("start-err");
  if (flash) { flash.textContent = ""; flash.className = "flash err"; }
  api("/api/sessions", { method: "POST", body: { kind: kind, machine: machine } })
    .then(function (res) {
      // The server answers with the session it made. A body that wraps it in
      // "session" is read the same way, so either shape starts the view.
      var made = res && (res.session || res);
      if (!made || !made.id) throw new Error("The session was not started.");
      var id = made.id;
      return api("/api/sessions").then(function (d) {
        renderSessions(d);
        openSession(id);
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
      form.fleetPending = "";
      fleetPaint(false);
    }
  } else if (el.id === "fm-agent") {
    form.fmAgent = el.value;
  } else if (el.id === "fa-machine") {
    form.faMachine = el.value;
    // A standing warning is about the machine it was raised for. When the
    // operator picks a different one, the warning goes and the change has
    // to be asked for again.
    if (prop.warning) {
      prop = emptyProposal();
      form.fleetPending = "";
      fleetPaint(false);
    }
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
  if (!el || !el.classList) return;
  if (el.classList.contains("gwblock")) {
    ev.preventDefault();
    gatewaySave(el);
    return;
  }
  // The input of the work surface is a real form, so the Enter key sends it
  // the same way the button does.
  if (el.id === "w-form") {
    ev.preventDefault();
    sendWork();
  }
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
    // The warning belongs to whichever form raised it.
    if (form.fleetPending === "app") {
      proposeApp(true);
    } else {
      proposeMachine(true);
    }
  } else if (act === "fleet-app") {
    proposeApp(false);
  } else if (act === "fleet-save") {
    fleetSave();
  } else if (act === "fleet-cancel") {
    prop = emptyProposal();
    form.fleetPending = "";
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
    closeWork();
  } else if (act === "hold") {
    holdSession();
  } else if (act === "browse") {
    // The buttons of the browser viewer are one verb and its arguments.
    var words = (el.getAttribute("data-args") || "").split(/\s+/).filter(Boolean);
    if (live && words.length) sendArgs(live.id, words);
  } else if (act === "browse-ref") {
    if (live) sendArgs(live.id, ["click", el.getAttribute("data-ref")]);
  } else if (act === "browse-fill") {
    var ref = (document.getElementById("w-fill-ref") || {}).value || "";
    var text = (document.getElementById("w-fill-text") || {}).value || "";
    if (live && ref) sendArgs(live.id, ["fill", ref, text]);
  } else if (act === "browse-pic") {
    refreshPicture();
  }
});

// The work surface is a modal dialog, so Escape closes it and Tab stays
// inside it. The handler sits in the capture phase so the keys are seen
// before anything on the page can swallow them.
document.addEventListener("keydown", function (ev) {
  if (!live) return;
  if (ev.key === "Escape") {
    ev.preventDefault();
    ev.stopPropagation();
    closeWork();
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
