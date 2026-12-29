"use strict";
// home.js - the home screen.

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

