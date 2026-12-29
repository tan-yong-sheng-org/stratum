"use strict";
// component-settings.js - a component's own settings file.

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

