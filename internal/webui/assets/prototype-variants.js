// PROTOTYPE - throwaway, and never merged.
//
// It answers two questions the UI/UX audit raised about the machine list:
//
//   1. At fleet volume, what should the list be: the cards that ship, a
//      table, or cards below a threshold and a table above it?
//   2. What should the first run look like, when the config has no origin?
//
// It is inert unless the URL asks for it:
//
//   /?variant=cards&fleet=3       the shipped list, three machines
//   /?variant=table&fleet=14      a table, fourteen machines
//   /?variant=switch&fleet=14     a table at fourteen, and the way back
//   /?variant=switch&fleet=3      cards at three, and the way back
//   /?variant=firstrun&fleet=0    the first run, with no origin
//
// The fleet is synthetic: the question is the arrangement, not the data.
// It follows MachineItem (internal/webui/state.go) field for field, so a row
// reads the way a server row reads.

(function () {
  "use strict";

  // The first load redirects to "/", which drops the query string, so the
  // directive travels in the fragment instead:
  //
  //   #proto=table&fleet=14
  var directive = {};
  (location.hash || "").replace(/^#\/?/, "").split("&").forEach(function (kv) {
    var i = kv.indexOf("=");
    if (i > 0) directive[kv.slice(0, i)] = kv.slice(i + 1);
  });
  var variant = directive.proto;
  if (!variant) return;                       // inert without a question

  var ORIGINAL = window.renderMachines;       // the list that ships
  var THRESHOLD = 10;                         // above this a table reads better

  // ---------------------------------------------------------------- fleet

  function machine(name, origin, originName, reach, components, observed, missing) {
    return {
      name: name,
      origin: origin,
      origin_name: originName,
      runtime: "bare",
      state: "",
      observed: observed || "observed",
      reach: reach,
      components: components,
      missing: missing || [],
      notes: [],
      sessions: 0,
      gone: reach === "gone"
    };
  }

  var HERE = "This computer";
  var CLOUD = "A cloud box";
  var REMOTE = "A remote host";

  var SMALL = [
    machine("dev-box", "local/here", HERE, "local", 2),
    machine("build-runner", "instabox/work", CLOUD, "no_answer", 4),
    machine("old-lab", "", REMOTE, "gone", 0)
  ];

  var BIG = SMALL.concat([
    machine("gpu-01", "instabox/work", CLOUD, "running", 7),
    machine("edge-jp", "", REMOTE, "unknown", 1),
    machine("ci-runner", "instabox/work", CLOUD, "running", 3),
    machine("laptop", "local/here", HERE, "local", 5),
    machine("sandbox-7", "instabox/work", CLOUD, "no_answer", 2),
    machine("tinker", "", REMOTE, "unknown", 0),
    machine("staging", "instabox/work", CLOUD, "running", 4),
    machine("bench-3", "local/here", HERE, "local", 1),
    machine("eu-west-1", "instabox/work", CLOUD, "no_answer", 6, "probe_failed"),
    machine("scraper", "", REMOTE, "gone", 0),
    machine("media-box", "local/here", HERE, "local", 2, "observed", ["CLOUD_TOKEN"])
  ]);

  var FLEETS = { "0": [], "3": SMALL, "14": BIG };

  var ORIGINS = [
    { name: "here", type: "local", label: HERE },
    { name: "work", type: "instabox", label: CLOUD }
  ];

  // ------------------------------------------------------------- the state

  var state = {
    variant: variant,
    fleet: directive.fleet || (variant === "firstrun" ? "0" : variant === "cards" ? "3" : "14"),
    as: directive.as || "auto",                // auto, cards or table
    clean: directive.clean === "1"             // hide the switcher, for a capture
  };

  // The directive is in the fragment, so the app's own router would read it
  // as an unknown screen. Pin the router to the Machines screen while the
  // prototype is on.
  window.screenFromHash = function () { return "machines"; };
  window.machineFromHash = function () { return ""; };

  // ------------------------------------------------------------- the words

  function stateWord(m) {
    switch (m.reach) {
      case "gone": return "Gone";
      case "no_answer": return "No answer";
      case "unknown": return "Not sure";
      default: return "Answered";
    }
  }

  function dotClass(reach) {
    if (reach === "gone") return "bad";
    if (reach === "no_answer" || reach === "unknown") return "warn";
    return "ok";
  }

  // -------------------------------------------------------------- the table

  function tableList(data) {
    var h = '<div class="ptable-wrap"><table class="ptable"><thead><tr>' +
      "<th>Machine</th><th>State</th><th>Where it lives</th><th class=\"pc-num\">Apps</th><th></th>" +
      "</tr></thead><tbody>";
    data.machines.forEach(function (m) {
      h += "<tr>" +
        '<td class="pc-name">' + m.name + "</td>" +
        '<td class="pc-state"><span class="dot ' + dotClass(m.reach) + '"></span>' + stateWord(m) + "</td>" +
        "<td>" + (m.origin_name || "no origin") + "</td>" +
        '<td class="pc-num">' + m.components + "</td>" +
        '<td class="pc-act"><button type="button" class="btn small" data-act="nav" data-screen="machines" data-machine="' +
        m.name + '">Open</button></td></tr>';
    });
    h += "</tbody></table></div>";
    return h;
  }

  // ------------------------------------------------------ the first-run form

  function firstRunForm() {
    var h = '<div class="block"><div class="block-title">Add a machine</div>';
    h += '<div class="field"><span class="field-label">Where does this machine live</span>' +
      '<div class="pradio">' +
      '<label class="pradio-row"><input type="radio" name="proto-origin" value="here" checked>' +
      "<b>This computer</b><em>It runs here, on the computer you are sitting at.</em></label>" +
      '<label class="pradio-row"><input type="radio" name="proto-origin" value="work">' +
      "<b>A cloud box</b><em>A machine the kit creates and takes away for you.</em></label>" +
      '<label class="pradio-row"><input type="radio" name="proto-origin" value="ssh">' +
      "<b>A remote host</b><em>A machine that is already there, reached over SSH.</em></label>" +
      "</div>" +
      '<p class="hint">An origin is where a machine lives: this computer, a cloud box, or a remote host.</p></div>';
    h += '<div class="field"><label for="proto-name">What is it called</label>' +
      '<input id="proto-name" type="text" autocomplete="off" spellcheck="false" value="dev-box">' +
      '<p class="hint">Letters, digits, dashes and underscores. It becomes the ' +
      "<code>[machines.NAME]</code> table.</p></div>";
    h += '<div class="cfgbar"><button type="button" class="btn primary">Add it to the fleet config</button></div>';
    h += '<p class="block-hint">This changes the fleet config only. The machine is not created ' +
      "until you run <code>stratum plan</code> and then <code>stratum apply</code>.</p>";
    h += "</div>";
    return h;
  }

  // ------------------------------------------------------------- the screens

  function legend() {
    return '<p class="legend">A green dot means the machine answered. An amber dot means its origin did not answer, ' +
      "so nobody knows whether it is there. A red dot means the origin does not list it any more, so the machine is gone.</p>";
  }

  function renderTable(data) {
    window.counts.machines = data.machines.length;
    window.renderNav();
    var main = document.getElementById("main");
    var h = pageHead("Machines", "The computers stratum knows about.");
    if (!data.machines.length) {
      h += emptyBox("This fleet has no machine yet. The form below adds the first one to the fleet config.");
    } else {
      h += legend();
      if (state.variant === "switch") {
        h += '<div class="pway"><button type="button" class="btn small" data-pact="wayback">Show as cards</button>' +
          "<span>Fourteen machines read as a table. Cards are the better read below ten.</span></div>";
      }
      h += tableList(data);
    }
    h += machineForm(data);
    main.innerHTML = h;
  }

  function renderCards(data) {
    if (state.variant === "switch") {
      // The cards that ship, with the way back above them.
      window.counts.machines = data.machines.length;
      window.renderNav();
      var main = document.getElementById("main");
      var h = pageHead("Machines", "The computers stratum knows about.");
      h += legend();
      h += '<div class="pway"><button type="button" class="btn small" data-pact="wayback">Show as a table</button>' +
        "<span>Three machines read as cards. A table is the better read above ten.</span></div>";
      h += '<div class="mlist">' + data.machines.map(machineRow).join("") + "</div>";
      h += machineForm(data);
      main.innerHTML = h;
      return;
    }
    ORIGINAL.call(window, data);
  }

  function renderFirstRun(data) {
    window.counts.machines = 0;
    window.renderNav();
    var main = document.getElementById("main");
    var h = pageHead("Machines", "The computers stratum knows about.");
    h += emptyBox("This fleet has no machine yet. The form below adds the first one to the fleet config.");
    h += firstRunForm();
    main.innerHTML = h;
  }

  // ------------------------------------------------------------ the override

  window.renderMachines = function (d) {
    var data = {
      machines: FLEETS[state.fleet] || [],
      origins: state.fleet === "0" ? [] : ORIGINS,
      agents: []
    };
    if (state.variant === "firstrun") { renderFirstRun(data); return; }
    if (state.variant === "cards") { renderCards(data); return; }
    if (state.variant === "table") { renderTable(data); return; }
    // switch: cards below the threshold, a table above it, and a way back.
    var many = data.machines.length >= THRESHOLD;
    if (state.as === "cards" || (state.as === "auto" && !many)) { renderCards(data); return; }
    renderTable(data);
  };

  // ------------------------------------------------------------- the switcher

  var VARIANTS = [
    { id: "cards", label: "Cards" },
    { id: "table", label: "Table" },
    { id: "switch", label: "Switch" },
    { id: "firstrun", label: "First run" }
  ];
  var FLEET_SIZES = ["3", "14"];

  function switcherHTML() {
    var h = '<div class="pswitch" role="group" aria-label="Prototype variants">';
    h += '<span class="pswitch-label">Prototype</span>';
    VARIANTS.forEach(function (v) {
      h += '<button type="button" class="psw' + (state.variant === v.id ? " on" : "") +
        '" data-pv="' + v.id + '">' + v.label + "</button>";
    });
    h += '<span class="pswitch-sep"></span>';
    FLEET_SIZES.forEach(function (n) {
      h += '<button type="button" class="psw' + (state.fleet === n ? " on" : "") +
        '" data-pf="' + n + '">' + n + " machines</button>";
    });
    h += '<span class="pswitch-note">left and right change the arrangement</span>';
    h += "</div>";
    return h;
  }

  function mountSwitcher() {
    var bar = document.createElement("div");
    bar.innerHTML = switcherHTML();
    var el = bar.firstChild;
    document.body.appendChild(el);
  }

  function paintSwitcher() {
    var el = document.querySelector(".pswitch");
    if (el) el.outerHTML = switcherHTML();
  }

  // The Open button points at a machine the server does not have, so it is
  // inert here: the prototype is about the list, not the detail page.
  document.addEventListener("click", function (ev) {
    var open = ev.target.closest ? ev.target.closest("[data-machine]") : null;
    if (open) {
      ev.preventDefault();
      ev.stopPropagation();
      return;
    }
    var pv = ev.target.closest ? ev.target.closest("[data-pv]") : null;
    if (pv) {
      ev.preventDefault();
      state.variant = pv.getAttribute("data-pv");
      state.fleet = state.variant === "firstrun" ? "0" : state.variant === "cards" ? "3" : "14";
      paintSwitcher();
      window.render();
      return;
    }
    var pf = ev.target.closest ? ev.target.closest("[data-pf]") : null;
    if (pf) {
      ev.preventDefault();
      state.fleet = pf.getAttribute("data-pf");
      paintSwitcher();
      window.render();
      return;
    }
    var back = ev.target.closest ? ev.target.closest("[data-pact='wayback']") : null;
    if (back) {
      ev.preventDefault();
      state.as = state.as === "cards" ? "table" : "cards";
      window.render();
      return;
    }
  }, true);

  document.addEventListener("keydown", function (ev) {
    var variants = VARIANTS.map(function (v) { return v.id; });
    var i = variants.indexOf(state.variant);
    if (ev.key === "ArrowRight") {
      state.variant = variants[(i + 1) % variants.length];
    } else if (ev.key === "ArrowLeft") {
      state.variant = variants[(i + variants.length - 1) % variants.length];
    } else {
      return;
    }
    ev.preventDefault();
    state.fleet = state.variant === "firstrun" ? "0" : state.variant === "cards" ? "3" : "14";
    paintSwitcher();
    window.render();
  }, true);

  // --------------------------------------------------------------- the style

  var CSS = [
    ".ptable-wrap { background: var(--panel); border: 1px solid var(--line); border-radius: var(--r); overflow: hidden; }",
    ".ptable { width: 100%; border-collapse: collapse; }",
    ".ptable th { text-align: left; padding: 10px 18px; font-size: 11px; text-transform: uppercase; letter-spacing: 0.7px; color: var(--faint); font-weight: 620; border-bottom: 1px solid var(--line); }",
    ".ptable td { padding: 10px 18px; font-size: 13.5px; color: var(--dim); border-top: 1px solid var(--line); vertical-align: middle; }",
    ".ptable tbody tr:first-child td { border-top: 0; }",
    ".ptable .pc-name { color: var(--fg); font-weight: 560; font-size: 14.5px; }",
    ".ptable .pc-state { color: var(--fg); white-space: nowrap; }",
    ".ptable .pc-state .dot { display: inline-block; margin-right: 8px; }",
    ".ptable .pc-num { text-align: right; font-variant-numeric: tabular-nums; }",
    ".ptable th.pc-num { text-align: right; }",
    ".ptable .pc-act { width: 1%; white-space: nowrap; text-align: right; }",
    ".pway { display: flex; align-items: center; gap: 12px; margin: 0 0 12px; font-size: 12.5px; color: var(--faint); }",
    ".field-label { display: block; font-size: 13px; font-weight: 560; margin-bottom: 7px; }",
    ".pradio { display: flex; flex-direction: column; gap: 8px; }",
    ".pradio .pradio-row { display: grid; grid-template-columns: auto 1fr; column-gap: 11px; row-gap: 2px; align-items: center; margin: 0; padding: 10px 13px; border: 1px solid var(--line2); border-radius: 8px; cursor: pointer; font-size: inherit; font-weight: inherit; }",
    ".pradio .pradio-row input { grid-column: 1; grid-row: 1; width: auto; height: auto; padding: 0; margin: 0; }",
    ".pradio .pradio-row:has(input:checked) { border-color: var(--accent); background: var(--panel2); }",
    ".pradio .pradio-row b { grid-column: 2; grid-row: 1; font-size: 14px; font-weight: 560; color: var(--fg); }",
    ".pradio .pradio-row em { grid-column: 2; grid-row: 2; font-style: normal; font-size: 12.5px; color: var(--faint); }",
    ".pswitch { position: fixed; left: 50%; bottom: 18px; transform: translateX(-50%); display: flex; align-items: center; gap: 6px; padding: 8px 12px; background: var(--panel); border: 1px solid var(--line2); border-radius: 10px; box-shadow: 0 6px 22px rgba(0,0,0,0.14); z-index: 60; }",
    ".pswitch-label { font-size: 10px; letter-spacing: 0.09em; text-transform: uppercase; color: var(--faint); font-weight: 620; margin-right: 4px; }",
    ".pswitch-sep { width: 1px; height: 18px; background: var(--line2); margin: 0 4px; }",
    ".pswitch-note { font-size: 11px; color: var(--faint); margin-left: 6px; }",
    ".psw { padding: 5px 10px; border: 1px solid transparent; border-radius: 7px; background: none; color: var(--dim); font: inherit; font-size: 12.5px; cursor: pointer; }",
    ".psw:hover { border-color: var(--line2); color: var(--fg); }",
    ".psw.on { background: var(--accent); border-color: var(--accent); color: #fff; }"
  ].join("\n");

  var style = document.createElement("style");
  style.id = "prototype-style";
  style.textContent = CSS;
  document.head.appendChild(style);

  if (!state.clean) mountSwitcher();
  window.render();
})();
