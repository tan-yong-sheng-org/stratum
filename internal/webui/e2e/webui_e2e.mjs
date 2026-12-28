// Drive the Stratum web surface in a real browser, against a fake origin.
//
//   node webui_e2e.mjs <repo-root> [--shots <dir>]
//
// The script builds the binary, writes a fleet whose origin is a shell script
// (so nothing real is touched), starts `stratum web` on loopback, then opens
// headless Chrome over CDP. The fleet starts empty, so the first run is part of
// the check: the first screen says what to do next and the operator adds the
// first machine through the form. After that the script walks the four screens
// at 360, 768 and 1280 pixels in light and dark. It checks that nothing
// overflows, that the page logs no console errors, that the keyboard alone can
// move focus and that the focus is visible, and that the config editor can
// check and save.
//
// It writes one PNG per width and theme plus a JSON report, and exits non-zero
// when a check fails.

import { spawn, spawnSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import net from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";

const repoRoot = path.resolve(process.argv[2] || ".");
let shotsDir = path.join(repoRoot, "docs", "verification", "shots");
const shotsArg = process.argv.indexOf("--shots");
if (shotsArg > -1 && process.argv[shotsArg + 1]) shotsDir = path.resolve(process.argv[shotsArg + 1]);

const work = mkdtempSync(path.join(tmpdir(), "stratum-e2e-"));
const fleetDir = path.join(work, "fleet");
const failures = [];
const report = { repoRoot, checks: [], screenshots: [], console: [] };

function check(name, ok, detail) {
  report.checks.push({ name, ok: !!ok, detail: detail === undefined ? "" : String(detail) });
  if (!ok) failures.push(name + (detail ? ": " + detail : ""));
  console.log((ok ? "PASS " : "FAIL ") + name + (detail ? " - " + detail : ""));
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// ---------------------------------------------------------------- the fleet

const ORIGIN_SH = `#!/usr/bin/env bash
set -euo pipefail
verb="\${1:-}"; shift || true
here="$(cd "$(dirname "\${BASH_SOURCE[0]}")" && pwd)"
case "$verb" in
  list) echo "laptop" ;;
  exists) exit 0 ;;
  info) echo "name: laptop"; echo "type: local" ;;
  exec)
    shift || true
    [ "\${1:-}" = "--" ] && shift || true
    # A terminal session runs a shell with --norc. It prints one line
    # first, so the transcript a check reads is text the machine said.
    case " $* " in
      *--norc*) echo "FAKE-ORIGIN-READY" ;;
    esac
    exec "$@"
    ;;
  desktop)
    action="\${1:-}"; shift || true
    case "$action" in
      ensure|status)
        cat "$here/screen.state"
        ;;
      takeover)
        printf '%s\\n' '{"installed":true,"installing":false,"running":true,"failed":false,"controller":"human"}' > "$here/screen.state"
        cat "$here/screen.state"
        ;;
      handback)
        printf '%s\\n' '{"installed":true,"installing":false,"running":true,"failed":false,"controller":"agent"}' > "$here/screen.state"
        cat "$here/screen.state"
        ;;
      stream)
        printf 'stream %s\\n' "\${3:-}" >> "$here/screen.log"
        printf '%s\\n' '{"url":"https://viewer.example/desktop/laptop","expires_at":"2030-01-01T00:00:00Z"}'
        ;;
      revoke)
        printf 'revoke\\n' >> "$here/screen.log"
        ;;
      *) exit 2 ;;
    esac
    ;;
  *) exit 2 ;;
esac
`;

function writeFile(p, body) {
  mkdirSync(path.dirname(p), { recursive: true });
  writeFileSync(p, body);
}

function writeFleet() {
  mkdirSync(fleetDir, { recursive: true });
  // The kit components come from the repo so the Apps screen has real entries.
  cpSync(path.join(repoRoot, "config", "components"), path.join(fleetDir, "components"), { recursive: true });
  if (existsSync(path.join(repoRoot, "config", "schema"))) {
    cpSync(path.join(repoRoot, "config", "schema"), path.join(fleetDir, "schema"), { recursive: true });
  }
  // The fleet starts with nothing in it: no machine, no app, no session. The
  // first run is part of the check, not a thing the check starts from.
  writeFile(path.join(fleetDir, "config.toml"), `[kit]
version = 1

[origins.here]
type = "local"
lifecycle = "adopted"

[machines]

[secrets.gateway-key]
source = "auth.json://secrets.gateway-key"

[secrets.hub-key]
source = "auth.json://secrets.hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets.tailscale-auth-key"
`);
  writeFile(path.join(fleetDir, "auth.json"), `{"origins":{}}`);
  writeFile(path.join(fleetDir, "origins", "local", "origin.toml"), `name = "local"
description = "A fake origin for the checks."
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["exists", "list", "exec", "info", "desktop"]
`);
  const originSh = path.join(fleetDir, "origins", "local", "origin.sh");
  writeFile(originSh, ORIGIN_SH);
  spawnSync("chmod", ["+x", originSh]);
  writeFile(
    path.join(fleetDir, "origins", "local", "screen.state"),
    `{"installed":true,"installing":false,"running":true,"failed":false,"controller":"agent"}`,
  );
}

// cliEnv is the environment the CLI and the surface run in.
//
// The config directory is the one the checks use, so both read the same
// fleet, the same credentials and the same session store. The surface
// takes no directory argument (ADR-017): the environment picks it.
function cliEnv() {
  return {
    ...process.env,
    STRATUM_CONFIG_DIR: fleetDir,
    STRATUM_KIT_DIR: "",
    STRATUM_USER_HOME: path.join(work, "home"),
  };
}

// ------------------------------------------------------------- the binary

function buildBinary() {
  const bin = path.join(work, "stratum");
  const env = { ...process.env, GOCACHE: process.env.GOCACHE || path.join(work, "gocache") };
  const r = spawnSync("go", ["build", "-o", bin, "./cmd/stratum"], { cwd: repoRoot, env, encoding: "utf8" });
  if (r.status !== 0) {
    console.error(r.stderr || "");
    throw new Error("go build failed");
  }
  return bin;
}

function freePort() {
  return new Promise((resolve) => {
    const srv = net.createServer();
    srv.listen(0, "127.0.0.1", () => {
      const p = srv.address().port;
      srv.close(() => resolve(p));
    });
  });
}

// --------------------------------------------------------------- the browser

function findChrome() {
  const candidates = [
    process.env.CHROME_PATH,
    "/usr/bin/google-chrome",
    "/usr/bin/google-chrome-stable",
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
  ].filter(Boolean);
  for (const c of candidates) if (existsSync(c)) return c;
  throw new Error("no chrome binary found; set CHROME_PATH");
}

class CDP {
  constructor(ws) {
    this.ws = ws;
    this.id = 0;
    this.waiting = new Map();
    this.events = [];
    ws.addEventListener("message", (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.id && this.waiting.has(msg.id)) {
        const { resolve, reject } = this.waiting.get(msg.id);
        this.waiting.delete(msg.id);
        if (msg.error) reject(new Error(msg.error.message));
        else resolve(msg.result);
      } else if (msg.method) {
        this.events.push(msg);
      }
    });
  }
  send(method, params = {}) {
    const id = ++this.id;
    return new Promise((resolve, reject) => {
      this.waiting.set(id, { resolve, reject });
      this.ws.send(JSON.stringify({ id, method, params }));
      setTimeout(() => {
        if (this.waiting.has(id)) {
          this.waiting.delete(id);
          reject(new Error(method + " timed out"));
        }
      }, 30000);
    });
  }
}

async function connect(url) {
  const ws = new WebSocket(url);
  await new Promise((resolve, reject) => {
    ws.addEventListener("open", resolve, { once: true });
    ws.addEventListener("error", reject, { once: true });
  });
  return new CDP(ws);
}

async function launchChrome() {
  const bin = findChrome();
  const profile = path.join(work, "chrome-profile");
  const child = spawn(
    bin,
    [
      "--headless=new",
      "--disable-gpu",
      "--no-first-run",
      "--no-default-browser-check",
      "--disable-extensions",
      "--hide-scrollbars",
      "--remote-debugging-port=0",
      "--user-data-dir=" + profile,
      "about:blank",
    ],
    { stdio: ["ignore", "pipe", "pipe"] },
  );
  const portFile = path.join(profile, "DevToolsActivePort");
  let port = 0;
  for (let i = 0; i < 100 && !port; i++) {
    await sleep(200);
    if (existsSync(portFile)) {
      const txt = readFileSync(portFile, "utf8").split("\n");
      if (txt[0] && txt[0].trim()) port = Number(txt[0].trim());
    }
  }
  if (!port) throw new Error("chrome did not report a debug port");
  const res = await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: "PUT" });
  const target = await res.json();
  const cdp = await connect(target.webSocketDebuggerUrl);
  cdp.port = port;
  cdp.child = child;
  return cdp;
}

// --------------------------------------------------------------- the checks

async function evaluate(cdp, expression) {
  const r = await cdp.send("Runtime.evaluate", {
    expression,
    returnByValue: true,
    awaitPromise: true,
  });
  if (r.exceptionDetails) {
    // The text of an exception is the word "Uncaught". The reason the page
    // threw is in the exception itself, so that is what is reported.
    const why = (r.exceptionDetails.exception && r.exceptionDetails.exception.description)
      || r.exceptionDetails.text || "evaluate failed";
    throw new Error(String(why));
  }
  return r.result ? r.result.value : undefined;
}

async function waitFor(cdp, expression, ms = 15000) {
  const started = Date.now();
  while (Date.now() - started < ms) {
    try {
      const ok = await evaluate(cdp, "!!(" + expression + ")");
      if (ok) return true;
    } catch (e) {
      /* the page may still be loading */
    }
    await sleep(150);
  }
  return false;
}

// The file on disk is the evidence for a save. Wait for the file to change
// rather than guess how long the server needs to write it.
async function waitForFile(file, from, ms = 15000) {
  const started = Date.now();
  let text = readFileSync(file, "utf8");
  while (text === from && Date.now() - started < ms) {
    await sleep(100);
    text = readFileSync(file, "utf8");
  }
  return text;
}

function consoleErrors(cdp) {
  const out = [];
  for (const ev of cdp.events) {
    if (ev.method === "Runtime.consoleAPICalled" && ev.params.type === "error") {
      out.push(ev.params.args.map((a) => a.value || a.description || "").join(" "));
    } else if (ev.method === "Runtime.exceptionThrown") {
      out.push("exception: " + (ev.params.exceptionDetails?.text || ""));
    } else if (ev.method === "Log.entryAdded" && ev.params.entry.level === "error") {
      out.push(ev.params.entry.text);
    }
  }
  return out;
}

async function goto(cdp, url) {
  await cdp.send("Page.navigate", { url });
  await waitFor(cdp, "document.readyState === 'complete'");
  await waitFor(cdp, "document.querySelector('#main')");
  await sleep(400);
}

async function click(cdp, selector) {
  const found = await evaluate(
    cdp,
    `(() => { const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) return false; el.click(); return true; })()`,
  );
  await sleep(500);
  return found;
}

async function shot(cdp, name) {
  const r = await cdp.send("Page.captureScreenshot", { format: "png" });
  const file = path.join(shotsDir, name);
  mkdirSync(shotsDir, { recursive: true });
  writeFileSync(file, Buffer.from(r.data, "base64"));
  report.screenshots.push(path.relative(repoRoot, file));
  return file;
}

const OVERFLOW = `(() => {
  const w = window.innerWidth;
  const doc = document.documentElement.scrollWidth;
  const body = document.body.scrollWidth;
  return { w, worst: Math.max(doc, body) };
})()`;

let pageUrl = "";

async function setTheme(cdp, theme) {
  await evaluate(cdp, `localStorage.setItem('stratum-theme', ${JSON.stringify(theme)})`);
  await goto(cdp, pageUrl);
}

async function walkScreens(cdp, label) {
  for (const screen of ["home", "machines", "apps", "sessions"]) {
    const clicked = await click(cdp, `button[data-act="nav"][data-screen="${screen}"]`);
    if (!clicked) {
      check(label + " nav " + screen, false, "no nav button");
      continue;
    }
    await sleep(700);
    const o = await evaluate(cdp, OVERFLOW);
    check(label + " no overflow on " + screen, o.worst <= o.w + 1, "innerWidth " + o.w + " scrollWidth " + o.worst);
    await shot(cdp, `e2e-${label}-${screen}.png`);
  }
  const errs = consoleErrors(cdp);
  check(label + " no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));
  if (errs.length) report.console.push({ label, errs });
}

async function keyboardPass(cdp, label) {
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await evaluate(cdp, "if (document.activeElement) document.activeElement.blur();");
  const seen = [];
  let visible = 0;
  for (let i = 0; i < 14; i++) {
    await cdp.send("Input.dispatchKeyEvent", { type: "keyDown", key: "Tab", code: "Tab", windowsVirtualKeyCode: 9 });
    await cdp.send("Input.dispatchKeyEvent", { type: "keyUp", key: "Tab", code: "Tab", windowsVirtualKeyCode: 9 });
    await sleep(90);
    const info = await evaluate(
      cdp,
      `(() => {
        const el = document.activeElement;
        if (!el || el === document.body) return null;
        const s = getComputedStyle(el);
        const ring = (s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0) || s.boxShadow !== 'none';
        const r = el.getBoundingClientRect();
        return { tag: el.tagName, text: (el.textContent || '').trim().slice(0, 30), ring, onScreen: r.width > 0 && r.height > 0 };
      })()`,
    );
    if (info) {
      seen.push(info.tag + ":" + info.text);
      if (info.ring && info.onScreen) visible++;
    }
  }
  check(label + " keyboard reaches controls", seen.length >= 4, seen.length + " stops");
  check(label + " focus is visible", visible >= 3, visible + " of " + seen.length + " stops showed a focus ring");
}

async function configPass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await sleep(600);
  const before = await evaluate(cdp, "document.querySelector('#cfg-text') ? document.querySelector('#cfg-text').value : ''");
  check("config editor shows the file", before.includes("[kit]"), before.slice(0, 40));

  // A valid edit: add a comment line at the top.
  await evaluate(
    cdp,
    `(() => { const t = document.querySelector('#cfg-text'); t.value = '# added by the e2e check\\n' + t.value;
      t.dispatchEvent(new Event('input', { bubbles: true })); })()`,
  );
  await click(cdp, `button[data-act="cfg-check"]`);
  await sleep(1200);
  const okText = await evaluate(cdp, "document.querySelector('#cfg-result')?.innerText || ''");
  check("config check accepts a valid edit", /passes the checks/i.test(okText), okText.slice(0, 120));
  const diffLines = await evaluate(cdp, "document.querySelectorAll('#cfg-result .diffline').length");
  check("config check shows a diff", diffLines > 0, diffLines + " diff lines");

  // An invalid edit must not be saveable.
  await evaluate(
    cdp,
    `(() => { const t = document.querySelector('#cfg-text'); t.value = 'this is not toml at all [[[';
      t.dispatchEvent(new Event('input', { bubbles: true })); })()`,
  );
  await click(cdp, `button[data-act="cfg-check"]`);
  await sleep(1200);
  const badText = await evaluate(cdp, "document.querySelector('#cfg-result')?.innerText || ''");
  check("config check refuses broken text", /does not pass/i.test(badText), badText.slice(0, 120));
  const saveDisabled = await evaluate(cdp, "document.querySelector('#cfg-save')?.disabled");
  check("save is off for broken text", saveDisabled === true, "disabled=" + saveDisabled);
}

// overlayPass proves a component's own settings file can be edited from the
// page: the operator opens the editor from an app card, checks a valid edit,
// sees what would change, saves it, and then finds that broken text is
// refused and never lands on disk. The file in the temporary kit is the
// evidence.
async function overlayPass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="apps"]`);
  await sleep(900);

  const key = await evaluate(
    cdp,
    `(() => { const b = document.querySelector('button[data-act="ov-open"]');
      return b ? b.getAttribute('data-key') : ''; })()`,
  );
  check("a component with settings of its own offers an editor", !!key, "key=" + key);
  if (!key) return;

  await click(cdp, `button[data-act="ov-open"]`);
  await sleep(900);
  const text = await evaluate(cdp, "document.querySelector('#ov-text') ? document.querySelector('#ov-text').value : ''");
  check("the settings editor opens on the file", text.length > 0, text.slice(0, 60).replace(/\n/g, " "));

  // A valid edit: add a comment line at the top.
  await evaluate(
    cdp,
    `(() => { const t = document.querySelector('#ov-text'); t.value = '# added by the e2e check\\n' + t.value;
      t.dispatchEvent(new Event('input', { bubbles: true })); })()`,
  );
  await click(cdp, `button[data-act="ov-check"]`);
  await sleep(1200);
  const okText = await evaluate(cdp, "document.querySelector('#ov-result')?.innerText || ''");
  check("settings check accepts a valid edit", /passes the checks/i.test(okText), okText.slice(0, 120));
  const diffLines = await evaluate(cdp, "document.querySelectorAll('#ov-result .diffline').length");
  check("settings check shows what would change", diffLines > 0, diffLines + " diff lines");
  await shot(cdp, "e2e-overlay-editor.png");

  // Save it, then look at the file on disk.
  await click(cdp, `button[data-act="ov-save"]`);
  await sleep(1200);
  const savedText = await evaluate(cdp, "document.querySelector('#ov-result')?.innerText || ''");
  check("the settings save says so", /saved/i.test(savedText), savedText.slice(0, 120));

  const file = path.join(fleetDir, "components", key, "config.toml");
  const onDisk = existsSync(file) ? readFileSync(file, "utf8") : "";
  check("the settings file on disk holds the edit", onDisk.includes("# added by the e2e check"), file);

  // Broken text must not be saveable, and must not land on disk.
  await evaluate(
    cdp,
    `(() => { const t = document.querySelector('#ov-text'); t.value = 'this is not toml at all [[[';
      t.dispatchEvent(new Event('input', { bubbles: true })); })()`,
  );
  await click(cdp, `button[data-act="ov-check"]`);
  await sleep(1200);
  const badText = await evaluate(cdp, "document.querySelector('#ov-result')?.innerText || ''");
  check("settings check refuses broken text", /does not pass/i.test(badText), badText.slice(0, 120));
  const saveDisabled = await evaluate(cdp, "document.querySelector('#ov-save')?.disabled");
  check("save is off for broken settings", saveDisabled === true, "disabled=" + saveDisabled);
  const stillThere = existsSync(file) ? readFileSync(file, "utf8") : "";
  check("the settings file on disk still holds the good text", stillThere === onDisk, "changed=" + (stillThere !== onDisk));
}

// gatewayPass proves the gateway form. The operator types an address and a
// key and saves. The address lands in the provider's own config file, the
// value lands in the fleet's auth.json, and the value never comes back: not
// in the page, not in any answer the page reads, not in the fleet config.
//
// The value is a marker of its own, so "the value is nowhere else" is a
// thing the check can look for.
async function gatewayPass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="apps"]`);
  await sleep(900);

  const hasForm = await evaluate(cdp, `!!document.querySelector('form.gwblock[data-gw="magpie"]')`);
  check("a provider with a gateway offers the form", hasForm === true, "form=" + hasForm);
  if (!hasForm) return;

  const value = "e2e-gateway-value-71c4";
  const address = "http://127.0.0.1:4310";

  const typed = await evaluate(
    cdp,
    `(() => { const f = document.querySelector('form.gwblock[data-gw="magpie"]');
      const u = f.querySelector('.gw-url');
      u.value = ${JSON.stringify(address)}; u.dispatchEvent(new Event('input', { bubbles: true }));
      const v = f.querySelector('.gw-value');
      if (!v) return "no key field";
      v.value = ${JSON.stringify(value)}; v.dispatchEvent(new Event('input', { bubbles: true }));
      return "typed"; })()`,
  );
  check("the form takes an address and a key", typed === "typed", String(typed));
  if (typed !== "typed") return;

  await click(cdp, `form.gwblock[data-gw="magpie"] button[type="submit"]`);
  await waitFor(cdp, `document.querySelector('.cfgslot[data-gwslot="magpie"] .cfgmsg')`, 10000);
  const said = await evaluate(
    cdp,
    `document.querySelector('.cfgslot[data-gwslot="magpie"] .cfgmsg')?.innerText || ''`,
  );
  check("the save is answered", said.length > 0, said.slice(0, 140));
  check("the answer does not carry the key back", !said.includes(value), said.slice(0, 140));

  // The value lands in auth.json and the address in the provider's own
  // config. The files on disk are the evidence.
  const auth = readFileSync(path.join(fleetDir, "auth.json"), "utf8");
  check("the key lands in auth.json", auth.includes(value), auth.slice(0, 140));
  const overlay = readFileSync(path.join(fleetDir, "components", "magpie", "config.toml"), "utf8");
  check("the address lands in the provider's own config", overlay.includes(address), overlay.slice(0, 200));

  // The value is nowhere else.
  const body = await evaluate(cdp, "document.body.innerText");
  check("the page does not show the key", !body.includes(value), body.slice(0, 140));
  const inAnswers = await evaluate(
    cdp,
    `(async () => { const out = [];
      for (const p of ["/api/apps", "/api/home", "/api/config"]) {
        const r = await fetch(p); out.push(await r.text()); }
      return out.some((t) => t.includes(${JSON.stringify(value)})); })()`,
  );
  check("no answer the page reads carries the key", inAnswers === false, "seen=" + inAnswers);
  const fleet = readFileSync(path.join(fleetDir, "config.toml"), "utf8");
  check("the fleet config does not carry the key", !fleet.includes(value), fleet.slice(0, 140));

  // The form no longer offers to take a key: the value was taken and
  // dropped, and the page has no field left to hold it.
  const kept = await evaluate(
    cdp,
    `(() => { const v = document.querySelector('form.gwblock[data-gw="magpie"] .gw-value');
      return v ? "still there" : "gone"; })()`,
  );
  check("the form no longer offers a key field", kept === "gone", kept);

  // The page says the value is saved, and says where it came from.
  const note = await evaluate(
    cdp,
    `(() => { const n = document.querySelector('form.gwblock[data-gw="magpie"] .block-note');
      return n ? n.innerText : ''; })()`,
  );
  check("the page says the key is saved", /saved/i.test(note), note.slice(0, 140));
  const state = await evaluate(
    cdp,
    `(async () => { const r = await fetch("/api/apps"); const j = await r.json();
      for (const a of j.apps || []) if (a.key === "magpie" && a.gateway) return a.gateway.state + "/" + a.gateway.writable;
      return "no form"; })()`,
  );
  check("the server reports the key as saved and the form closed", state === "set/false", state);
  // The shot has to show the slot that changed, so bring it into view
  // first: the gateway slot sits below the fold on the apps screen.
  await evaluate(
    cdp,
    `(() => { const el = document.querySelector('form.gwblock[data-gw="magpie"]')
      || document.querySelector('.cfgslot[data-gwslot="magpie"]');
      if (el) el.scrollIntoView({ block: "center" }); return !!el; })()`,
  );
  await sleep(400);
  await shot(cdp, "e2e-gateway-form.png");
}

// pickOption chooses a value in a select and tells the page about it.
async function pickOption(cdp, selector, value) {
  return await evaluate(cdp, `(() => { const s = document.querySelector(${JSON.stringify(selector)});
    if (!s) return false; s.value = ${JSON.stringify(value)};
    s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`);
}

// firstRunPass proves the first run: a fleet with nothing in it. The first
// screen has to say what to do next, the machines screen has to offer the form
// that adds the first machine, and the operator adds it through that form. The
// file on disk is the evidence.
async function firstRunPass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await sleep(900);

  const home = await evaluate(cdp, `(() => {
    const main = document.getElementById('main');
    const next = document.querySelector('#main .step[data-state="next"]');
    return {
      next: next ? next.innerText : '',
      actions: document.querySelectorAll('#main .step[data-state="next"] .step-action button[data-act]').length,
      text: main ? main.innerText : '',
    };
  })()`);
  const nextText = home.next.replace(/\s+/g, " ");
  const homeText = home.text.replace(/\s+/g, " ");
  check("the first screen names one next action", home.actions === 1, "actions=" + home.actions);
  check("the first screen says there is no machine yet", /no machine yet/i.test(nextText), nextText.slice(0, 160));
  check("the first screen says the fleet has no machine", /none in this fleet yet/.test(homeText), homeText.slice(0, 200));
  check("the first screen logs no error", consoleErrors(cdp).length === 0, consoleErrors(cdp).slice(0, 3).join(" | "));
  await shot(cdp, "e2e-first-run-home.png");

  await click(cdp, `button[data-act="nav"][data-screen="machines"]`);
  await sleep(900);
  const empty = await evaluate(cdp, `(() => {
    const main = document.getElementById('main');
    return {
      text: main ? main.innerText : '',
      rows: document.querySelectorAll('#main .mlist .mrow').length,
      form: !!document.querySelector('#fm-name'),
    };
  })()`);
  const emptyText = empty.text.replace(/\s+/g, " ");
  check("the machines screen on an empty fleet lists no machine", empty.rows === 0, "rows=" + empty.rows);
  check("the machines screen on an empty fleet says so", /no machine yet/i.test(emptyText), emptyText.slice(0, 160));
  check("the machines screen on an empty fleet has the add form", empty.form === true, "form=" + empty.form);
  await shot(cdp, "e2e-first-run-machines.png");

  // The empty screen has to hold at the narrow width too.
  await cdp.send("Emulation.setDeviceMetricsOverride", { width: 360, height: 900, deviceScaleFactor: 1, mobile: false });
  await sleep(700);
  const narrow = await evaluate(cdp, OVERFLOW);
  check("the empty fleet screen does not overflow at 360", narrow.worst <= narrow.w + 1,
    "innerWidth " + narrow.w + " scrollWidth " + narrow.worst);
  check("the empty fleet screen logs no error at 360", consoleErrors(cdp).length === 0,
    consoleErrors(cdp).slice(0, 3).join(" | "));
  await shot(cdp, "e2e-first-run-machines-360.png");
  await cdp.send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });
  await sleep(700);

  // The operator adds the first machine through the form.
  const form = await evaluate(cdp, `(() => ({
    origins: Array.from(document.querySelectorAll('#fm-origin option')).map((o) => o.value).filter(Boolean),
    agents: Array.from(document.querySelectorAll('#fm-agent option')).map((o) => o.value).filter(Boolean),
  }))()`);
  check("the empty fleet form offers the fleet's origins", form.origins.length > 0, form.origins.join(","));
  check("the empty fleet form offers the kit's agents", form.agents.length > 0, form.agents.join(","));
  if (!form.origins.length || !form.agents.length) return;

  const name = "laptop";
  const agent = form.agents.indexOf("pi") > -1 ? "pi" : form.agents[0];
  await evaluate(cdp, `(() => { const n = document.querySelector('#fm-name');
    n.value = ${JSON.stringify(name)}; n.dispatchEvent(new Event('input', { bubbles: true })); })()`);
  await pickOption(cdp, "#fm-origin", form.origins[0]);
  await pickOption(cdp, "#fm-agent", agent);

  const before = readFileSync(path.join(fleetDir, "config.toml"), "utf8");
  await click(cdp, `button[data-act="fleet-machine"]`);
  await sleep(1500);

  const proposal = await evaluate(cdp, `(() => {
    const res = document.querySelector('#fleet-result');
    return {
      text: res ? res.innerText : '',
      diff: Array.from(document.querySelectorAll('#fleet-result .diffline')).map((l) => l.innerText.trim()),
    };
  })()`);
  const proposalText = proposal.text.replace(/\s+/g, " ");
  check("the first machine proposal is shown", proposal.text.indexOf(name) >= 0, proposalText.slice(0, 160));
  check("the first machine proposal shows the new table",
    proposal.diff.join("\n").indexOf("[machines." + name + "]") >= 0,
    proposal.diff.join(" | ").slice(0, 200));
  check("the first machine proposal names the CLI command", /stratum plan/.test(proposalText), proposalText.slice(0, 200));
  check("the first machine proposal wrote nothing", readFileSync(path.join(fleetDir, "config.toml"), "utf8") === before);
  await shot(cdp, "e2e-first-run-proposal.png");

  await click(cdp, `button[data-act="fleet-save"]`);
  await sleep(2000);
  const after = readFileSync(path.join(fleetDir, "config.toml"), "utf8");
  check("saving the first machine writes it into the fleet config",
    after.indexOf("[machines." + name + "]") >= 0, after.slice(0, 120));

  await click(cdp, `button[data-act="nav"][data-screen="machines"]`);
  await sleep(1500);
  const listed = await evaluate(cdp, `(() => {
    const main = document.getElementById('main');
    return main ? main.innerText : '';
  })()`);
  check("the first machine shows on the machines screen", listed.indexOf(name) >= 0, listed.replace(/\s+/g, " ").slice(0, 160));
  check("the first machine lists its agent", listed.indexOf(agent) >= 0, listed.replace(/\s+/g, " ").slice(0, 160));
  await shot(cdp, "e2e-first-run-saved.png");
}

// fleetEditPass drives the guided edit of the fleet config. The operator
// names a machine, the page asks the server what the config would look like,
// shows the difference and the CLI command, and the operator saves it. The
// file on disk is the evidence, so it is read back at the end.
async function fleetEditPass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="machines"]`);
  await waitFor(cdp, `document.querySelector('#fm-name')`);

  const form = await evaluate(cdp, `(() => ({
    name: !!document.querySelector('#fm-name'),
    origins: Array.from(document.querySelectorAll('#fm-origin option')).map((o) => o.value).filter(Boolean),
    agents: Array.from(document.querySelectorAll('#fm-agent option')).map((o) => o.value).filter(Boolean),
  }))()`);
  check("the machines screen has the add form", form.name === true, "form=" + form.name);
  check("the form offers the fleet's origins", form.origins.length > 0, form.origins.join(","));
  check("the form offers the kit's agents", form.agents.length > 0, form.agents.join(","));
  if (!form.name || !form.origins.length || !form.agents.length) return;

  const name = "e2e-box";
  await evaluate(cdp, `(() => { const n = document.querySelector('#fm-name');
    n.value = ${JSON.stringify(name)}; n.dispatchEvent(new Event('input', { bubbles: true })); })()`);
  await pickOption(cdp, "#fm-origin", form.origins[0]);
  await pickOption(cdp, "#fm-agent", form.agents[0]);

  const before = readFileSync(path.join(fleetDir, "config.toml"), "utf8");
  const clicked = await click(cdp, `button[data-act="fleet-machine"]`);
  // The answer comes back when it comes back. A fixed wait is a guess, and a
  // guess that is too short turns a slow answer into a false failure.
  const arrived = await waitFor(
    cdp,
    `document.querySelector('#fleet-result') && document.querySelector('#fleet-result').innerText.trim().length > 0`,
    10000,
  );
  const where = await evaluate(
    cdp,
    `(() => ({ hash: location.hash, result: !!document.querySelector('#fleet-result'),
      buttons: document.querySelectorAll('button[data-act="fleet-machine"]').length,
      main: ((document.getElementById('main') || {}).innerText || '').slice(0, 60) }))()`,
  );
  check("the add button is on the page", clicked === true,
    "clicked=" + clicked + " buttons=" + where.buttons + " hash=" + where.hash);

  const proposal = await evaluate(cdp, `(() => {
    const res = document.querySelector('#fleet-result');
    return {
      text: res ? res.innerText : '',
      diff: Array.from(document.querySelectorAll('#fleet-result .diffline')).map((l) => l.innerText.trim()),
      save: !!document.querySelector('#fleet-result [data-act="fleet-save"]'),
    };
  })()`);
  check("the machine proposal is shown", proposal.text.indexOf(name) >= 0,
    "arrived=" + arrived + " page=" + where.main.replace(/\s+/g, " ") + " " + proposal.text.slice(0, 120));
  check("the proposal shows the new table",
    proposal.diff.join("\n").indexOf("[machines." + name + "]") >= 0,
    proposal.diff.join(" | ").slice(0, 200));
  check("the proposal names the CLI command", /stratum plan/.test(proposal.text), proposal.text.slice(0, 200));
  check("the proposal can be saved", proposal.save === true, "save=" + proposal.save);
  check("the proposal wrote nothing", readFileSync(path.join(fleetDir, "config.toml"), "utf8") === before);

  // The operator has unsaved text in the config editor. A guided save must
  // not change the file under that text and leave the text unsaveable.
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await waitFor(cdp, `document.querySelector('#cfg-text')`);
  await evaluate(
    cdp,
    `(() => { const t = document.querySelector('#cfg-text');
      t.value = '# typed by the operator\\n' + t.value;
      t.dispatchEvent(new Event('input', { bubbles: true })); })()`,
  );
  const typed = await evaluate(cdp, "document.querySelector('#cfg-text')?.value || ''");
  check("the operator's unsaved text is in the editor",
    typed.indexOf("# typed by the operator") >= 0, typed.slice(0, 40));
  await click(cdp, `button[data-act="nav"][data-screen="machines"]`);
  await waitFor(cdp, `document.querySelector('#fm-name')`);
  // The form still holds what the operator typed, so this asks for the same
  // change again. The proposal is drawn again with the Save button on it.
  await click(cdp, `button[data-act="fleet-machine"]`);
  const reshown = await waitFor(cdp, `document.querySelector('#fleet-result [data-act="fleet-save"]')`);
  check("the change can be shown again", reshown === true, "save=" + reshown);
  await click(cdp, `button[data-act="fleet-save"]`);
  await waitFor(cdp, "/unsaved changes/i.test(document.querySelector('#fleet-result')?.innerText || '')");
  const refusal = await evaluate(cdp, "document.querySelector('#fleet-result')?.innerText || ''");
  check("a guided save is refused while the editor holds unsaved text",
    /unsaved changes/i.test(refusal), refusal.slice(0, 160));
  check("the refused save wrote nothing",
    readFileSync(path.join(fleetDir, "config.toml"), "utf8") === before);
  await shot(cdp, "e2e-fleet-save-refused.png");

  // Put the editor back the way it was, and ask for the change again.
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await waitFor(cdp, `document.querySelector('#cfg-text')`);
  await click(cdp, `button[data-act="cfg-reload"]`);
  await waitFor(cdp, "!(document.querySelector('#cfg-text')?.value || '').includes('# typed by the operator')");
  const reloaded = await evaluate(cdp, "document.querySelector('#cfg-text')?.value || ''");
  check("reloading the editor drops the pending text",
    reloaded.indexOf("# typed by the operator") < 0, reloaded.slice(0, 40));
  await click(cdp, `button[data-act="nav"][data-screen="machines"]`);
  await waitFor(cdp, `document.querySelector('#fm-name')`);
  await click(cdp, `button[data-act="fleet-machine"]`);
  await waitFor(cdp, `document.querySelector('#fleet-result [data-act="fleet-save"]')`);

  await click(cdp, `button[data-act="fleet-save"]`);
  const after = await waitForFile(path.join(fleetDir, "config.toml"), before);
  check("saving the proposal writes the machine", after.indexOf("[machines." + name + "]") >= 0,
    after.slice(0, 60));
  check("saving the proposal keeps the machine that was there",
    after.indexOf("[machines.laptop]") >= 0, "laptop=" + after.indexOf("[machines.laptop]"));

  await click(cdp, `button[data-act="nav"][data-screen="machines"]`);
  await waitFor(cdp, `document.querySelector('#fm-name')`);
  const listed = await evaluate(cdp, `(() => {
    const main = document.getElementById('main');
    return main ? main.innerText : '';
  })()`);
  check("the new machine shows on the machines screen", listed.indexOf(name) >= 0, listed.slice(0, 160));
  await shot(cdp, "e2e-fleet-machine.png");

  // The second guided edit: put an app on a machine that is already there.
  await click(cdp, `button[data-act="nav"][data-screen="apps"]`);
  await waitFor(cdp, `document.querySelector('#fa-machine')`);
  const appForm = await evaluate(cdp, `(() => ({
    machines: Array.from(document.querySelectorAll('#fa-machine option')).map((o) => o.value).filter(Boolean),
    apps: Array.from(document.querySelectorAll('#fa-app option')).map((o) => o.value).filter(Boolean),
  }))()`);
  check("the apps screen has the add form", appForm.machines.length > 0, appForm.machines.join(","));
  check("the app form offers the kit's apps", appForm.apps.length > 0, appForm.apps.join(","));
  if (!appForm.machines.length || !appForm.apps.length) return;

  const machine = appForm.machines.indexOf("laptop") > -1 ? "laptop" : appForm.machines[0];
  const app = appForm.apps.indexOf("orca") > -1 ? "orca" : appForm.apps[0];
  await pickOption(cdp, "#fa-machine", machine);
  await pickOption(cdp, "#fa-app", app);

  const beforeApp = readFileSync(path.join(fleetDir, "config.toml"), "utf8");
  await click(cdp, `button[data-act="fleet-app"]`);
  await waitFor(cdp, `document.querySelector('#fleet-result [data-act="fleet-save"]')`);
  const appProposal = await evaluate(cdp, `(() => {
    const res = document.querySelector('#fleet-result');
    return {
      text: res ? res.innerText : '',
      diff: Array.from(document.querySelectorAll('#fleet-result .diffline')).map((l) => l.innerText.trim()),
      save: !!document.querySelector('#fleet-result [data-act="fleet-save"]'),
    };
  })()`);
  check("the app proposal is shown",
    appProposal.text.indexOf(app) >= 0 && appProposal.text.indexOf(machine) >= 0,
    appProposal.text.slice(0, 160));
  check("the app proposal shows the new item",
    appProposal.diff.join("\n").indexOf('"' + app + '"') >= 0,
    appProposal.diff.join(" | ").slice(0, 200));
  check("the app proposal wrote nothing",
    readFileSync(path.join(fleetDir, "config.toml"), "utf8") === beforeApp);

  await click(cdp, `button[data-act="fleet-save"]`);
  const afterApp = await waitForFile(path.join(fleetDir, "config.toml"), beforeApp);
  check("saving the app proposal writes the app",
    afterApp.indexOf('"' + app + '"') >= 0 && afterApp !== beforeApp,
    afterApp.slice(0, 60));
  check("the app proposal kept the other machines",
    afterApp.indexOf("[machines." + name + "]") >= 0 && afterApp.indexOf("[machines.laptop]") >= 0, "");
  await shot(cdp, "e2e-fleet-app.png");

  const errs = consoleErrors(cdp);
  check("the guided edits log no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));
}

// sessionIds reads the session ids the server knows about. The check can
// then name the session that was made, instead of counting buttons.
async function sessionIds(cdp) {
  return await evaluate(cdp, `(async () => {
    const r = await fetch("/api/sessions");
    const d = await r.json();
    return (d.sessions || []).map(function (s) { return s.id; });
  })()`);
}

async function sessionPass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="sessions"]`);
  await sleep(800);
  const beforeIds = await sessionIds(cdp);
  const started = await click(cdp, `button[data-act="start"][data-kind="terminal"]`);
  check("a terminal session can be started", started, started ? "" : "no start button");
  await sleep(1500);
  // The session has to show up as a session. The word "terminal" is on the
  // page as a kind label before anything is started, so the label proves
  // nothing: the entry with an open button is what says a session is live.
  // The id the server gave the session is read back from the server and
  // the button in the list has to carry that same id, so the check fails
  // when the list shows a different session or none.
  const afterIds = await sessionIds(cdp);
  const created = afterIds.filter(function (id) { return beforeIds.indexOf(id) < 0; });
  const sel = created.length === 1
    ? `button[data-act="open"][data-id="${created[0]}"]`
    : "";
  const listed = sel ? await evaluate(cdp, `!!document.querySelector(${JSON.stringify(sel)})`) : false;
  check("the session list shows the started session",
    started && created.length === 1 && listed,
    "started=" + started + " new sessions=" + created.length + " listed=" + listed);

  // The session is opened and the live connection is opened again. The
  // server sends what the session already said when a page connects. The
  // view keeps what it has, and each event carries its place in the
  // session, so the replay does not print the transcript twice.
  await click(cdp, sel);
  // The work surface draws the terminal view when the session arrives, so
  // the box is polled for instead of waited on with a fixed sleep.
  const viewUp = await waitFor(cdp, `document.querySelector('#sheet #w-view .term-out')`);
  check("the terminal view opens", viewUp, viewUp ? "" : "no terminal output in the sheet");

  // The input line is only live for the holder of the session. A session
  // opened from this page is already held by this page, so the button reads
  // "Release" and pressing it would give the session away. Only a session
  // held by somebody else is taken.
  const holdLabel = await evaluate(cdp,
    `(() => { const b = document.querySelector('#sheet button[data-act="hold"]');
      return b ? b.textContent.trim() : ""; })()`);
  if (holdLabel === "Take") await click(cdp, `#sheet button[data-act="hold"]`);
  const canType = await waitFor(
    cdp,
    `document.querySelector('#sheet #w-text') && !document.querySelector('#sheet #w-text').disabled`,
  );
  check("the operator holds the session and can type", canType,
    canType ? "" : "the input line stayed disabled (hold button read " + holdLabel + ")");

  // The line is typed into the input the way an operator types it, and the
  // form is sent with the keyboard.
  await evaluate(cdp, `document.querySelector('#sheet #w-text').focus()`);
  await cdp.send("Input.insertText", { text: "echo hello-from-the-terminal" });
  await cdp.send("Input.dispatchKeyEvent", {
    type: "keyDown", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, text: "\r",
  });
  await cdp.send("Input.dispatchKeyEvent", {
    type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13,
  });
  const MARKER = `document.querySelector('#sheet #w-view .term-out') &&
    document.querySelector('#sheet #w-view .term-out').textContent.indexOf("FAKE-ORIGIN-READY") >= 0`;
  let sawMarker = await waitFor(cdp, MARKER, 8000);
  if (!sawMarker) {
    // The Enter key did not send the form on this browser, so the button
    // the operator would press is used instead.
    await click(cdp, `#sheet #w-form button[type="submit"]`);
    sawMarker = await waitFor(cdp, MARKER, 8000);
  }

  // The screen is read as text: the output the machine gave is in the
  // terminal box, so what is read here is what the operator sees.
  const terminalText = `(() => {
    const box = document.querySelector('#sheet #w-view .term-out');
    return box ? box.textContent : "";
  })()`;
  const countOf = function (text, needle) { return text.split(needle).length - 1; };
  const beforeText = await evaluate(cdp, terminalText);
  const beforeCount = countOf(beforeText, "FAKE-ORIGIN-READY");
  check("the terminal shows what the machine said", sawMarker && beforeCount === 1,
    "marker count " + beforeCount + " text " + JSON.stringify(beforeText.slice(0, 200)));

  // The view is marked before the connection is opened again. The view is
  // drawn from scratch when the session is sent again, so the mark says
  // when the replay has landed and the transcript is read after that.
  await evaluate(cdp, `document.querySelector('#sheet #w-view .term-out').setAttribute("data-old", "1")`);
  await click(cdp, `#sheet button[data-act="reconnect"]`);
  const replayed = await waitFor(
    cdp,
    `!document.querySelector('#sheet #w-view .term-out[data-old="1"]')`,
  );
  const afterText = await evaluate(cdp, terminalText);
  const afterCount = countOf(afterText, "FAKE-ORIGIN-READY");
  check("reconnect brings the transcript back", replayed && afterCount >= 1,
    "marker count " + afterCount + " text " + JSON.stringify(afterText.slice(0, 200)));
  // The view keeps what it has and the replay adds only what was missed,
  // so the line the machine said is on the screen once, not twice.
  check("reconnect does not print the transcript twice", afterCount === 1,
    "marker count " + afterCount);

  // A frame that arrives on the connection that was replaced must not move
  // the place in the session. The live connection still has to send what
  // the session said, and a place that moved past that would make it skip
  // it, so the text would be lost.
  // The view is marked before the connection is opened again, so the wait
  // below says when the replay has been drawn.
  await evaluate(cdp, `document.querySelector('#sheet #w-view .term-out').setAttribute("data-old", "1")`);
  const stale = await evaluate(cdp, `(() => {
    const old = live.sock;
    if (!old) return { ok: false, why: "no live connection" };
    const mark = live.lastSeq;
    reconnect();
    try {
      old.onmessage({ data: JSON.stringify({ type: "event", event: { seq: mark + 1000, type: "input", stdout: "LATE-FRAME-MARKER\\n" } }) });
    } catch (e) {
      return { ok: false, why: String(e && e.message) };
    }
    return { ok: true, mark: mark, after: live.lastSeq };
  })()`);
  check("a late frame on the replaced connection does not move the place",
    !!stale.ok && stale.after === stale.mark,
    "mark " + stale.mark + " after " + stale.after + (stale.why ? " " + stale.why : ""));
  // The session is sent again on the new connection and the view is drawn
  // again from it. The frame below is read on that view and not on the one
  // that came before it.
  const redrawn = await waitFor(
    cdp,
    `!document.querySelector('#sheet #w-view .term-out[data-old="1"]')`,
  );
  check("the session is sent again on the new connection", redrawn,
    redrawn ? "" : "the view was not drawn again");

  // The connection that is live is still the one that takes frames. The
  // place is read and put back in one go, because the server sends the
  // session again on a new connection and that moves the place. The frame
  // that is sent for the check therefore does not take the place of a
  // frame the server sends later: the place is put back to what it was
  // before the frame was sent, so the next frame from the server is still
  // newer than the place and is not skipped.
  const liveFrame = await evaluate(cdp, `(() => {
    try {
      const sock = live.sock;
      if (!sock) return { ok: false, why: "no live connection" };
      const mark = live.lastSeq;
      sock.onmessage({ data: JSON.stringify({ type: "event", event: { seq: mark + 1, type: "input", stdout: "LIVE-FRAME-MARKER\\n" } }) });
      const after = live.lastSeq;
      live.lastSeq = mark;
      sock.lastSeq = mark;
      return { ok: true, mark: mark, after: after };
    } catch (e) {
      return { ok: false, why: "the page threw: " + String(e && e.message ? e.message : e) };
    }
  })()`);
  check("the live connection takes a frame",
    !!liveFrame.ok && liveFrame.after === liveFrame.mark + 1,
    "mark " + liveFrame.mark + " after " + liveFrame.after + (liveFrame.why ? " " + liveFrame.why : ""));
  await sleep(500);
  // The screen is read as text: the terminal box holds what the operator
  // sees, so a marker is on the screen when it is in the box.
  const screen = await evaluate(cdp, terminalText);
  check("the late frame is not on the screen", screen.indexOf("LATE-FRAME-MARKER") < 0,
    screen.indexOf("LATE-FRAME-MARKER") < 0 ? "not there" : "it is there");
  check("the live connection still takes frames", screen.indexOf("LIVE-FRAME-MARKER") >= 0,
    screen.indexOf("LIVE-FRAME-MARKER") >= 0 ? "there"
      : "not there; tail: " + screen.slice(-200));

  const errs = consoleErrors(cdp);
  check("reconnect logs no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));
}

// cliSessionPass opens a session in the terminal and watches it in the
// browser.
//
// There is one session model, so the session the CLI wrote to the store is
// the session the page reads. The holder rules are the same on both sides:
// a session held by another client takes no input, and the page takes the
// session before it can type.
async function cliSessionPass(cdp, bin) {
  // The work surface of the last session is taken down first, so the list
  // is drawn again and the machine picker is readable.
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await sleep(600);
  await click(cdp, `button[data-act="nav"][data-screen="sessions"]`);
  await sleep(800);
  // The machine the page would use for a terminal session is the one the
  // CLI session runs on, so both drive the same host.
  const machine = await evaluate(
    cdp,
    `(() => { const p = document.querySelector('#pick-terminal');
      return p ? p.value : ""; })()`,
  );
  if (!machine) {
    check("the terminal session has a machine to run on", false, "no machine picker");
    return;
  }

  const opened = spawnSync(
    bin,
    ["session", "open", "--host", machine, "--kind", "terminal", "--name", "cli-opened", "--json"],
    { cwd: repoRoot, env: cliEnv(), encoding: "utf8" },
  );
  check("the CLI opens a session", opened.status === 0,
    opened.status === 0 ? "" : (opened.stderr || "").trim());
  if (opened.status !== 0) return;

  let rec = null;
  try {
    rec = JSON.parse(opened.stdout);
  } catch (e) {
    rec = null;
  }
  const id = rec && rec.id ? rec.id : "";
  check("the CLI prints the session it opened", !!id,
    id || (opened.stdout || "").trim().slice(0, 120));
  if (!id) return;

  // The list is read again when the screen is drawn, so the page goes away
  // and comes back to pick up the session the CLI just wrote.
  await click(cdp, `button[data-act="nav"][data-screen="home"]`);
  await sleep(600);
  await click(cdp, `button[data-act="nav"][data-screen="sessions"]`);
  await sleep(800);
  const listed = await waitFor(
    cdp,
    `document.querySelector('button[data-act="open"][data-id="${id}"]')`,
    10000,
  );
  check("the CLI-opened session shows up in the web surface", listed === true,
    listed === true ? id : "not listed: " + id);
  if (!listed) return;

  await click(cdp, `button[data-act="open"][data-id="${id}"]`);
  const viewUp = await waitFor(cdp, `document.querySelector('#sheet #w-view .term-out')`);
  check("the CLI-opened session opens in the work surface", viewUp === true,
    viewUp === true ? "" : "no terminal output in the sheet");

  // The CLI made the session with its own holder, so the page does not hold
  // it: the button reads "Take" and the input line stays closed.
  const holdLabel = await evaluate(
    cdp,
    `(() => { const b = document.querySelector('#sheet button[data-act="hold"]');
      return b ? b.textContent.trim() : ""; })()`,
  );
  check("the CLI-opened session is held by another client", holdLabel === "Take",
    "the hold button read " + JSON.stringify(holdLabel));
  const inputOff = await evaluate(
    cdp,
    `(() => { const t = document.querySelector('#sheet #w-text');
      return !!t && t.disabled; })()`,
  );
  check("the input line is closed while another client holds the session",
    inputOff === true, "disabled=" + inputOff);

  // A page that does not hold the session cannot drive it: the request is
  // refused and nothing is written to the session's event stream.
  const eventsFile = path.join(fleetDir, "sessions", id + ".events.jsonl");
  const before = existsSync(eventsFile) ? readFileSync(eventsFile, "utf8") : "";
  const refused = await evaluate(
    cdp,
    `(async () => {
      const r = await fetch("/api/sessions/${id}/input", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ args: ["echo should-not-run"] }),
      });
      return { status: r.status, body: await r.text() };
    })()`,
  );
  const after = existsSync(eventsFile) ? readFileSync(eventsFile, "utf8") : "";
  check("input from a client that does not hold the session is refused",
    refused.status === 409, "status " + refused.status + " body " + (refused.body || "").slice(0, 120));
  check("the refusal says who holds the session",
    /held by another client/i.test(refused.body || ""), (refused.body || "").slice(0, 160));
  check("the refused input writes no input event", after === before,
    "the event file grew by " + (after.length - before.length) + " bytes");

  // Taking the session is what the page does before it can type.
  await click(cdp, `#sheet button[data-act="hold"]`);
  const canType = await waitFor(
    cdp,
    `document.querySelector('#sheet #w-text') && !document.querySelector('#sheet #w-text').disabled`,
  );
  check("the page takes the session and can type", canType === true,
    canType === true ? "" : "the input line stayed disabled");

  const marker = "hello-from-the-cli-holder";
  await evaluate(cdp, `document.querySelector('#sheet #w-text').focus()`);
  await cdp.send("Input.insertText", { text: "echo " + marker });
  await cdp.send("Input.dispatchKeyEvent", {
    type: "keyDown", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, text: "\r",
  });
  await cdp.send("Input.dispatchKeyEvent", { type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 });
  const shown = await waitFor(
    cdp,
    `(document.querySelector('#sheet #w-view .term-out') || {}).innerText &&
      (document.querySelector('#sheet #w-view .term-out').innerText || "").indexOf(${JSON.stringify(marker)}) >= 0`,
    30000,
  );
  check("the terminal shows what the machine said", shown === true,
    shown === true ? "the marker " + marker + " is on the screen"
      : "the marker never showed up");
  await shot(cdp, "cli-session-live.png");

  // The event stream is the record of what happened: one input event for
  // the line that was typed.
  const lines = readFileSync(eventsFile, "utf8");
  const inputs = lines.split("\n").filter(function (l) { return l.indexOf('"type":"input"') >= 0; });
  check("the holder's input wrote one input event", inputs.length === 1,
    "input events " + inputs.length);
  check("the input event carries the line that was typed",
    inputs.length === 1 && inputs[0].indexOf(marker) >= 0,
    inputs.length === 1 ? inputs[0].slice(0, 160) : "no input event");
}

async function devicePass(cdp) {
  await click(cdp, `button[data-act="nav"][data-screen="sessions"]`);
  await sleep(800);
  const hasDevice = await evaluate(cdp, `!!document.querySelector('button[data-act="start"][data-kind="device"]')`);
  const body = await evaluate(cdp, "document.body.innerText");
  // The word "device" is on the page either way: it is the heading of the
  // row. So the heading proves nothing. What has to be true is that no
  // device session can be started and that the page says why.
  const reason = "No origin in this fleet offers a device screen to watch and type into yet.";
  check(
    "device sessions are blocked, not mocked",
    !hasDevice && body.includes(reason),
    "start button=" + hasDevice + " reason given=" + body.includes(reason),
  );
}

async function main() {
  writeFleet();
  const bin = buildBinary();
  const port = await freePort();  // The config directory holds the fleet, the credentials and the sessions.
  // The CLI and the surface read the same one, so a session opened in the
  // terminal is live in the surface and one opened here is drivable from the
  // terminal.
  const child = spawn(bin, ["web", "--addr", `127.0.0.1:${port}`], {
    cwd: repoRoot,
    env: cliEnv(),
    stdio: ["ignore", "pipe", "pipe"],
  });
  let token = "";
  let serverErr = "";
  child.stderr.on("data", (buf) => {
    serverErr += buf.toString();
  });
  const tokenLine = new Promise((resolve) => {
    const timer = setTimeout(() => resolve(""), 20000);
    child.stdout.on("data", (buf) => {
      const text = buf.toString();
      const m = text.match(/http:\/\/127\.0\.0\.1:\d+\/\?token=([A-Za-z0-9._~-]+)/);
      if (m) {
        token = m[1];
        clearTimeout(timer);
        resolve(token);
      }
    });
  });
  await tokenLine;
  if (!token) throw new Error("the server did not print a token url" + (serverErr ? ": " + serverErr.trim() : ""));
  // The token is a secret for this run. It goes into the browser and nowhere else.
  pageUrl = `http://127.0.0.1:${port}/`;

  const cdp = await launchChrome();
  await cdp.send("Page.enable");
  await cdp.send("Runtime.enable");
  await cdp.send("Log.enable");
  await cdp.send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });

  // The first load carries the token in the query string; the server sets the
  // cookie and redirects to the plain path.
  await cdp.send("Page.navigate", { url: `http://127.0.0.1:${port}/?token=${token}` });
  await waitFor(cdp, "document.readyState === 'complete'");
  await sleep(1200);
  check("the surface loads with the token", await evaluate(cdp, "!!document.querySelector('#main')"), "");

  // The first run comes first: the fleet is empty here, so this proves the
  // first screen an operator sees and the form that adds the first machine.
  await firstRunPass(cdp);

  for (const width of [360, 768, 1280]) {
    await cdp.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
    for (const theme of ["light", "dark"]) {
      await setTheme(cdp, theme);
      await walkScreens(cdp, `${width}-${theme}`);
    }
  }

  await cdp.send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });
  await setTheme(cdp, "light");
  await keyboardPass(cdp, "keyboard");
  await fleetEditPass(cdp);
  await configPass(cdp);
  await overlayPass(cdp);
  await gatewayPass(cdp);
  await sessionPass(cdp);
  await cliSessionPass(cdp, bin);
  await devicePass(cdp);

  report.failures = failures;
  mkdirSync(shotsDir, { recursive: true });
  // The report lives beside the document that quotes it, not among the shots.
  // One path, so the copy in the repository is always the fresh one.
  const reportDir = path.join(repoRoot, "docs", "verification");
  mkdirSync(reportDir, { recursive: true });
  writeFileSync(path.join(reportDir, "e2e-report.json"), JSON.stringify(report, null, 2));

  cdp.child.kill("SIGTERM");
  child.kill("SIGTERM");
  console.log("\n" + (failures.length ? "FAILURES:\n- " + failures.join("\n- ") : "all checks passed"));
  process.exit(failures.length ? 1 : 0);
}

main().catch((err) => {
  console.error("e2e run failed: " + err.message);
  process.exit(2);
});
