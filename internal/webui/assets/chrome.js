"use strict";
// chrome.js - the page chrome and the router that picks the screen.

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

