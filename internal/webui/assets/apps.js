"use strict";
// apps.js - the apps screen.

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

