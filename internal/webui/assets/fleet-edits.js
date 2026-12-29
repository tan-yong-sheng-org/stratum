"use strict";
// fleet-edits.js - the guided fleet edits.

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

