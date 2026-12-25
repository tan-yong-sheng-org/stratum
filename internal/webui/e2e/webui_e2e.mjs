// Drive the Stratum web surface in a real browser, against a fake origin.
//
//   node webui_e2e.mjs <repo-root> [--shots <dir>]
//
// The script builds the binary, writes a fleet whose origin is a shell script
// (so nothing real is touched), starts `stratum web` on loopback, then opens
// headless Chrome over CDP and walks the four screens at 360, 768 and 1280
// pixels in light and dark. It checks that nothing overflows, that the page
// logs no console errors, that the keyboard alone can move focus and that the
// focus is visible, and that the config editor can check and save.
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
  writeFile(path.join(fleetDir, "config.toml"), `[kit]
version = 1

[origins.here]
type = "local"
lifecycle = "adopted"

[machines.laptop]
origin = "here"
components = ["pi"]
default_agent = "pi"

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
  if (r.exceptionDetails) throw new Error(r.exceptionDetails.text || "evaluate failed");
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
  await sleep(1200);
  const opened = await evaluate(cdp, `!!document.querySelector('#sheet .xterm')`);
  check("the terminal view opens", opened, opened ? "" : "no terminal in the sheet");
  const rows = `(() => { const t = live && live.term; if (!t || !t.buffer) return -1; return t.buffer.active.length; })()`;
  const before = await evaluate(cdp, rows);
  await click(cdp, `button[data-act="reconnect"]`);
  await sleep(1800);
  const after = await evaluate(cdp, rows);
  check("reconnect brings the transcript back", before > 0 && after > 0, "before " + before + " after " + after);
  // The view keeps what it has and the replay adds only what was missed,
  // so the line count does not grow by the length of the whole transcript.
  check("reconnect does not print the transcript twice", before > 0 && after <= before + 6, "before " + before + " after " + after);

  // A frame that arrives on the connection that was replaced must not move
  // the place in the session. The live connection still has to send what
  // the session said, and a place that moved past that would make it skip
  // it, so the text would be lost.
  const stale = await evaluate(cdp, `(() => {
    const old = live.sock;
    if (!old) return { ok: false, why: "no live connection" };
    const mark = live.lastSeq;
    reconnect();
    try {
      old.onmessage({ data: JSON.stringify({ seq: mark + 1000, type: "output", text: "LATE-FRAME-MARKER" }) });
    } catch (e) {
      return { ok: false, why: String(e && e.message) };
    }
    return { ok: true, mark: mark, after: live.lastSeq };
  })()`);
  check("a late frame on the replaced connection does not move the place",
    !!stale.ok && stale.after === stale.mark,
    "mark " + stale.mark + " after " + stale.after + (stale.why ? " " + stale.why : ""));

  // The connection that is live is still the one that takes frames. The
  // place is put back afterwards, so the frame that is sent for the check
  // does not take the place of a frame the server sends later.
  const premark = JSON.stringify(stale.ok ? stale.mark : 0);
  await evaluate(cdp, `(() => {
    const sock = live.sock;
    if (!sock) return false;
    sock.onmessage({ data: JSON.stringify({ seq: ${premark} + 1, type: "output", text: "LIVE-FRAME-MARKER" }) });
    return true;
  })()`);
  await sleep(800);
  const screen = await evaluate(cdp, `(() => {
    const mark = ${premark};
    if (live.lastSeq === mark + 1) {
      live.lastSeq = mark;
      if (live.sock) live.sock.lastSeq = mark;
    }
    const t = live && live.term;
    if (!t || !t.buffer) return "";
    const lines = t.buffer.active;
    let out = "";
    for (let i = 0; i < lines.length; i++) {
      const l = lines[i];
      out += l && l.translateToString ? l.translateToString(true) + "\\n" : "";
    }
    return out;
  })()`);
  check("the late frame is not on the screen", screen.indexOf("LATE-FRAME-MARKER") < 0,
    screen.indexOf("LATE-FRAME-MARKER") < 0 ? "not there" : "it is there");
  check("the live connection still takes frames", screen.indexOf("LIVE-FRAME-MARKER") >= 0,
    screen.indexOf("LIVE-FRAME-MARKER") >= 0 ? "there" : "not there");

  const errs = consoleErrors(cdp);
  check("reconnect logs no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));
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
  const port = await freePort();
  // The fleet dir comes first: the CLI reads the first bare argument as the
  // config dir and everything after it as flags.
  const child = spawn(bin, ["web", fleetDir, "--addr", `127.0.0.1:${port}`], {
    cwd: repoRoot,
    env: { ...process.env, STRATUM_KIT_DIR: "", STRATUM_USER_HOME: path.join(work, "home") },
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
  await configPass(cdp);
  await sessionPass(cdp);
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
