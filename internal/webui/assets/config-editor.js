"use strict";
// config-editor.js - the fleet config editor.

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

