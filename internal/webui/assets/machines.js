"use strict";
// machines.js - the machines screen.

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

