"use strict";
// actions.js - the page's actions and the handlers behind them.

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

