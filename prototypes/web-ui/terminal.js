/* The terminal the live surface draws on.
 *
 * One xterm instance serves every session. The element that holds it is a
 * singleton too: the page rebuilds the live surface on every redraw, and the
 * terminal is moved into the new slot rather than thrown away, so the
 * scrollback and the buffer survive.
 *
 * The cloud agent talks over a chat, not a shell, so it has no terminal
 * here. This one serves the ephemeral terminal: it shows the commands the
 * agent ran and takes no input.
 *
 * Nothing here talks to a socket. The words are the words the live layer
 * already had.
 */

var TERM = {
  ok: false,          /* xterm and its fit addon are on the page */
  term: null,
  fitAddon: null,
  hostEl: null,       /* the node the terminal lives in. it outlives a redraw. */
  slot: null,         /* the node the host is currently put into */
  session: null,      /* the session the terminal is showing */
  written: 0,         /* how many transcript lines the terminal already has */
  codes: {
    ink: "\x1b[38;2;227;234;242m",
    text: "\x1b[38;2;163;176;190m",
    dim: "\x1b[38;2;125;138;153m",
    bold: "\x1b[1m",
    off: "\x1b[0m"
  }
};

/* one terminal, made the first time a terminal session is shown */
TERM.ensure = function () {
  if (TERM.term) return TERM.term;
  if (!window.Terminal || !window.FitAddon) return null;

  var mono = "";
  try {
    mono = getComputedStyle(document.documentElement).getPropertyValue("--mono").trim();
  } catch (e) {
    mono = "";
  }

  TERM.term = new window.Terminal({
    fontFamily: mono || "monospace",
    fontSize: 13,
    lineHeight: 1.35,
    cursorBlink: false,
    cursorStyle: "bar",
    scrollback: 400,
    convertEol: true,
    screenReaderMode: false,
    theme: {
      background: "#111820",
      foreground: "#a3b0be",
      cursor: "#63c98a",
      cursorAccent: "#111820",
      selectionBackground: "#24313f",
      black: "#111820",
      red: "#e08179",
      green: "#63c98a",
      yellow: "#d8b46a",
      blue: "#6fb3f0",
      magenta: "#b48fd6",
      cyan: "#63b7c9",
      white: "#e3eaf2"
    }
  });

  TERM.fitAddon = new window.FitAddon.FitAddon();
  TERM.term.loadAddon(TERM.fitAddon);

  TERM.hostEl = document.createElement("div");
  /* lterm-ro hides the cursor: this terminal only shows. */
  TERM.hostEl.className = "lterm lterm-ro";
  TERM.term.open(TERM.hostEl);

  /* this terminal only shows. xterm keeps a hidden textarea around for
   * typing, so take it out of the tab order and out of the a11y tree, and
   * say what the box is instead. */
  var ta = TERM.hostEl.querySelector("textarea");
  if (ta) {
    ta.setAttribute("aria-hidden", "true");
    ta.setAttribute("tabindex", "-1");
    ta.readOnly = true;
  }
  TERM.hostEl.setAttribute("role", "log");
  TERM.hostEl.setAttribute("aria-label", "terminal output");

  if (window.ResizeObserver) {
    TERM.observer = new ResizeObserver(function () { TERM.fit(); });
    TERM.observer.observe(TERM.hostEl);
  }

  return TERM.term;
};

/* size the terminal to the space it was given */
TERM.fit = function () {
  if (!TERM.fitAddon || !TERM.hostEl) return;
  var box = TERM.hostEl.getBoundingClientRect();
  if (box.width < 40 || box.height < 40) return;
  try {
    TERM.fitAddon.fit();
  } catch (e) {
    /* the host has no size yet. the resize observer tries again. */
  }
};

/* the words on the screen, coloured by who said them */
TERM.style = function (line, i) {
  var t = String(line).replace(/[\u0000-\u001f\u007f]/g, "");
  var c = TERM.codes;
  var who = SURF.who(t, i);
  if (who === "cmd") return c.bold + c.ink + t + c.off;
  if (who === "ag") return c.ink + t + c.off;
  if (who === "banner") return c.dim + t + c.off;
  return c.text + t + c.off;
};

/* put the transcript on the screen */
TERM.sync = function (s, lines) {
  var term = TERM.ensure();
  if (!term) return;

  var slot = document.querySelector('.lsurf [data-live="termslot"]');
  if (!slot) return;

  /* the terminal moves into the new slot, so the buffer survives the redraw */
  if (TERM.slot !== slot) {
    TERM.slot = slot;
    slot.appendChild(TERM.hostEl);
    TERM.fit();
  }

  if (TERM.session !== s.id) {
    TERM.session = s.id;
    TERM.written = 0;
    term.reset();
  }

  /* the transcript shrank, so the session was rebuilt. start over. */
  if (lines.length < TERM.written) {
    term.reset();
    TERM.written = 0;
  }

  if (lines.length > TERM.written) {
    var out = "";
    for (var i = TERM.written; i < lines.length; i++) {
      out += TERM.style(lines[i], i) + "\r\n";
    }
    term.write(out);
    TERM.written = lines.length;
  }
};

/* did the renderer load? the live layer checks this before it draws one. */
TERM.ok = !!(window.Terminal && window.FitAddon);
