"use strict";
// gateway.js - the gateway address and key.

// ----------------------------------------------------------------- gateway
//
// The gateway form writes one provider's address and its key.
//
// The address goes into the provider's own config.toml, the key goes into
// the fleet's auth.json, and the value never comes back to the page: the
// answer says where the value went, not what was typed.
//
// What the operator typed is held here while the card is on screen, so a
// redraw of the list does not throw it away. It is dropped the moment the
// server has taken it.
var gatewayKept = {};
var gatewayMsg = {};

function gatewayId(key) {
  return String(key || "").replace(/[^a-zA-Z0-9_-]/g, "-");
}

// gatewayNote says what is known about the value today.
function gatewayNote(g) {
  switch (g.state) {
    case "set":
      return "A value for " + g.secret + " is saved. This page does not replace one.";
    case "elsewhere":
      return "The value for " + g.secret + " comes from " + g.source + ". This page does not write that.";
    case "template":
      return "The value for " + g.secret + " is still the placeholder the template shipped.";
    default:
      return "No value for " + g.secret + " yet.";
  }
}

function gatewayBlock(g) {
  var id = gatewayId(g.key);
  var kept = gatewayKept[g.key] || {};
  var url = kept.url !== undefined && kept.url !== null ? kept.url : g.url;
  var h = '<form class="block gwblock" data-gw="' + esc(g.key) + '">';
  h += '<div class="block-title">Gateway</div>';
  h += '<p class="block-hint">The address ' + esc(g.key) + " talks to, and the key it uses.</p>";
  h += '<div class="field"><label for="gw-url-' + id + '">Address</label>' +
    '<input id="gw-url-' + id + '" class="gw-url" type="text" autocomplete="off" spellcheck="false" value="' +
    esc(url) + '">' +
    "<p class=\"hint\">This app's own config.toml.</p></div>";
  if (g.writable) {
    h += '<div class="field"><label for="gw-value-' + id + '">Key</label>' +
      '<input id="gw-value-' + id + '" class="gw-value" type="password" autocomplete="off" spellcheck="false" value="' +
      esc(kept.value || "") + '">' +
      '<p class="hint">Kept in <code>auth.json</code> under <code>secrets.' + esc(g.secret) +
      "</code>. It is never shown again.</p></div>";
  }
  h += '<p class="block-note">' + esc(gatewayNote(g)) + "</p>";
  h += '<div class="cfgbar"><button type="submit" class="btn primary">Save</button></div>';
  h += '<div class="cfgslot" data-gwslot="' + id + '" role="status" aria-live="polite">';
  if (gatewayMsg[g.key]) {
    h += '<div class="cfgmsg ' + gatewayMsg[g.key].kind + '">' + esc(gatewayMsg[g.key].text) + "</div>";
  }
  h += "</div>";
  h += "</form>";
  return h;
}

// gatewaySave sends the address and the key to the server.
//
// The value goes one way: it is written to auth.json and never read back.
// Nothing here puts it into the page, and the answer from the server says
// where it went.
function gatewaySave(form) {
  var key = form.getAttribute("data-gw");
  var urlEl = form.querySelector(".gw-url");
  var valEl = form.querySelector(".gw-value");
  var slot = form.querySelector(".cfgslot");
  var url = urlEl ? urlEl.value.trim() : "";
  var value = valEl ? valEl.value : "";
  gatewayKept[key] = { url: url, value: value };
  if (slot) slot.innerHTML = '<div class="cfgmsg">Saving...</div>';
  api("/api/components/" + encodeURIComponent(key) + "/gateway", {
    method: "POST",
    body: { url: url, value: value }
  })
    .then(function (r) {
      // The value is on disk now, and it is not coming back to the page.
      gatewayKept[key] = { url: url, value: "" };
      gatewayMsg[key] = {
        kind: "ok",
        text: "Saved. The address is in this app's config.toml and the key is in auth.json under secrets." +
          (r && r.secret ? r.secret : "") + "."
      };
      // The card now shows the new state, so the screen is drawn again.
      render();
    })
    .catch(function (err) {
      var text = err.message || "the server refused the change";
      if (err.body && err.body.problems && err.body.problems.length) {
        text += ": " + err.body.problems.join("; ");
      }
      gatewayMsg[key] = { kind: "bad", text: text };
      // The value stays in the field so the operator does not type it again.
      if (slot) slot.innerHTML = '<div class="cfgmsg bad">' + esc(text) + "</div>";
    });
}

