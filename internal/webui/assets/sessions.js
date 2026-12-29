"use strict";
// sessions.js - the sessions screen.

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

