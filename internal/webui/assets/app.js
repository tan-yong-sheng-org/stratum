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

