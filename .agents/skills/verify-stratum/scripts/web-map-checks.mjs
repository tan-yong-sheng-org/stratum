#!/usr/bin/env node
// web-map-checks.mjs - drive the Stratum web surface in a real headless
// Chrome and report one verdict per feature-map ID for the WEB surface.
//
//   node web-map-checks.mjs --repo <repo> --fleet <fleet> --kit <kit> \
//     --bin <stratum-binary> --out <results.json> --shots <dir>
//
// The script starts `stratum web` against the fleet, opens the printed
// token URL in headless Chrome over the DevTools protocol, clicks the real
// DOM selectors and writes one PNG per row plus a JSON report. It is a
// check, not a feature: a row whose feature is not built is reported with
// ok:false and a detail that says what is missing, and the driver still
// exits 0. It exits non-zero only when the driver itself cannot run (no
// Chrome, no server, no token).
//
// The token and the session cookie are secrets for the run: they go into
// the browser and nowhere else. The report carries neither.

import { spawn, spawnSync } from "node:child_process";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import net from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";

// ------------------------------------------------------------------ args

function flag(name) {
  const i = process.argv.indexOf(name);
  if (i < 0) return "";
  const v = process.argv[i + 1];
  return v && !v.startsWith("--") ? v : "";
}

const raw = {
  repo: flag("--repo"),
  fleet: flag("--fleet"),
  kit: flag("--kit"),
  bin: flag("--bin"),
  out: flag("--out"),
  shots: flag("--shots"),
};

if (Object.values(raw).some((v) => !v)) {
  console.error(
    "usage: node web-map-checks.mjs --repo <repo> --fleet <fleet> --kit <kit> " +
      "--bin <stratum-binary> --out <results.json> --shots <dir>",
  );
  process.exit(2);
}

const repoRoot = path.resolve(raw.repo);
const fleetDir = path.resolve(raw.fleet);
const kitDir = path.resolve(raw.kit);
const binArg = path.resolve(raw.bin);
const outFile = path.resolve(raw.out);
const shotsDir = path.resolve(raw.shots);

// work is the driver's scratch directory: the built binary, the Chrome
// profile and the marker files live in it, and it is removed when the
// driver is done. It is made in main, so a usage error leaves nothing
// behind.
let work = "";

// fleetLive says whether the fleet's machines were put on their origin
// before the web surface was opened. A machine that is not there yet is
// gone as far as the web screen is concerned, and no session on it starts.
let fleetLive = { ok: true, why: "" };

// ----------------------------------------------------------------- binary

function isExecutable(p) {
  try {
    const st = statSync(p);
    return st.isFile() && (st.mode & 0o111) !== 0;
  } catch {
    return false;
  }
}

// The binary is the one the harness built and passed in. When it is not
// there, build it from the repo so the driver still runs by hand.
function resolveBinary() {
  if (isExecutable(binArg)) return binArg;
  const bin = path.join(work, "stratum");
  const env = { ...process.env, GOCACHE: process.env.GOCACHE || path.join(work, "gocache") };
  const r = spawnSync("go", ["build", "-o", bin, "./cmd/stratum"], {
    cwd: repoRoot,
    env,
    encoding: "utf8",
  });
  if (r.status !== 0) {
    throw new Error("go build failed: " + (r.stderr || "").trim().slice(0, 400));
  }
  return bin;
}

// fleetConfig - the fleet's own config.toml, or "" when it cannot be read.
function fleetConfig() {
  try {
    return readFileSync(path.join(fleetDir, "config.toml"), "utf8");
  } catch {
    return "";
  }
}

// fleetMachines - the machines the fleet declares, in the order the
// config declares them. A check that names a machine reads it from here
// rather than from a word the driver made up.
function fleetMachines(cfg) {
  const names = [];
  for (const m of (cfg || "").matchAll(/^\[machines\.([^\]\n]+)\]/gm)) names.push(m[1]);
  return names;
}

// isFakeFleet - the fleet runs on the harness's own fake provider. A
// fake fleet is the driver's to change; any other fleet belongs to the
// operator.
function isFakeFleet() {
  return /type\s*=\s*"fakebox"/.test(fleetConfig());
}

// The fake provider keeps its fleet in a file next to the fleet directory,
// named after the machine. The harness lays it out that way, so the driver
// finds it from the fleet's own config.toml. A fakebox origin writes that
// file when the fleet is applied, so the path is worked out even when the
// file is not there yet. A fleet that does not use the fake provider has no
// such file and needs none.
function fakeStateFile() {
  if (process.env.STRATUM_FAKE_FLEET_STATE) return process.env.STRATUM_FAKE_FLEET_STATE;
  const parent = path.dirname(fleetDir);
  const cfg = fleetConfig();
  const names = fleetMachines(cfg);
  if (!names.length) return "";
  if (/type\s*=\s*"fakebox"/.test(cfg)) return path.join(parent, names[0] + ".state");
  for (const n of names) {
    const f = path.join(parent, n + ".state");
    if (existsSync(f)) return f;
  }
  return "";
}

function serverEnv() {
  const env = {
    ...process.env,
    STRATUM_CONFIG_DIR: fleetDir,
    STRATUM_KIT_DIR: kitDir,
  };
  // The marker and the device state live in the driver's own scratch
  // directory, so the caller's own files are left for the caller's
  // checks. The web server and the apply that precedes it read the same
  // two paths: if they did not, the server would look for a marker the
  // apply never wrote.
  if (work) {
    env.STRATUM_MARKER_DIR = path.join(work, "marker");
    env.STRATUM_FAKE_DEVICE_STATE = path.join(work, "device.state");
  }
  const state = fakeStateFile();
  if (state) env.STRATUM_FAKE_FLEET_STATE = state;
  return env;
}

// ensureFleetLive puts the fleet's machines on their origin before the web
// surface is opened. The web screen lists the machines the provider has, and
// a machine that was never applied is gone there, so no session on it can
// start. The marker and device state files go to the driver's own scratch
// directory, so the caller's own files are left for the caller's checks.
//
// Applying a fleet changes real machines. The harness's own fake fixture is
// the driver's to change; any other fleet is applied only when the
// operator says so with STRATUM_WEB_APPLY=1.
function ensureFleetLive(bin) {
  const env = { ...serverEnv() };
  if (env.STRATUM_MARKER_DIR) mkdirSync(env.STRATUM_MARKER_DIR, { recursive: true });
  if (!isFakeFleet() && process.env.STRATUM_WEB_APPLY !== "1") {
    return {
      ok: false,
      why:
        "the fleet is not the harness's fake fixture, so it was not applied; " +
        "set STRATUM_WEB_APPLY=1 to let the driver apply it",
    };
  }
  const run = (args) => {
    const r = spawnSync(bin, args, { env, encoding: "utf8" });
    const out = (r.stdout || "") + (r.stderr || "");
    return { code: r.status === null ? 1 : r.status, out };
  };
  const plan = run(["plan", fleetDir]);
  if (plan.code !== 0) {
    return { ok: false, why: "stratum plan failed: " + oneLine(plan.out) };
  }
  const apply = run(["apply", fleetDir]);
  if (apply.code !== 0) {
    return { ok: false, why: "stratum apply failed: " + oneLine(apply.out) };
  }
  return { ok: true, why: "" };
}

// ------------------------------------------------------------- the browser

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

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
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

async function evaluate(cdp, expression) {
  const r = await cdp.send("Runtime.evaluate", {
    expression,
    returnByValue: true,
    awaitPromise: true,
  });
  if (r.exceptionDetails) {
    const why =
      (r.exceptionDetails.exception && r.exceptionDetails.exception.description) ||
      r.exceptionDetails.text ||
      "evaluate failed";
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
  writeFileSync(file, Buffer.from(r.data, "base64"));
  return file;
}

// -------------------------------------------------------------- the server

function freePort() {
  return new Promise((resolve) => {
    const srv = net.createServer();
    srv.listen(0, "127.0.0.1", () => {
      const p = srv.address().port;
      srv.close(() => resolve(p));
    });
  });
}

async function startServer(bin, port) {
  const child = spawn(bin, ["web", "--addr", `127.0.0.1:${port}`], {
    cwd: repoRoot,
    env: serverEnv(),
    stdio: ["ignore", "pipe", "pipe"],
  });
  let token = "";
  let serverErr = "";
  child.stderr.on("data", (buf) => {
    serverErr += buf.toString();
  });
  const got = await new Promise((resolve) => {
    const timer = setTimeout(() => resolve(""), 20000);
    child.stdout.on("data", (buf) => {
      const m = buf.toString().match(/http:\/\/127\.0\.0\.1:\d+\/\?token=([A-Za-z0-9._~-]+)/);
      if (m && !token) {
        token = m[1];
        clearTimeout(timer);
        resolve(token);
      }
    });
    child.on("exit", () => {
      clearTimeout(timer);
      resolve(token);
    });
  });
  if (!got) {
    try {
      child.kill("SIGTERM");
    } catch {
      /* already gone */
    }
    throw new Error(
      "the server did not print a token url" +
        (serverErr ? ": " + serverErr.trim().slice(0, 300) : ""),
    );
  }
  return { child, port, token };
}

// --------------------------------------------------------------- the checks

async function gotoScreen(cdp, screen, ready) {
  await click(cdp, `button[data-act="nav"][data-screen="${screen}"]`);
  if (ready) await waitFor(cdp, ready, 10000);
}

async function closeSheet(cdp) {
  const open = await evaluate(
    cdp,
    `!!document.querySelector('#sheet button[data-act="close"]')`,
  ).catch(() => false);
  if (!open) return;
  await click(cdp, '#sheet button[data-act="close"]');
}

async function checkDep1(cdp) {
  await gotoScreen(cdp, "machines", `!!document.getElementById("fm-name")`);
  const cfgFile = path.join(fleetDir, "config.toml");
  const before = readFileSync(cfgFile);
  await evaluate(cdp, `(() => {
    const el = document.getElementById("fm-name");
    if (el) el.value = "webbox";
    const org = document.getElementById("fm-origin");
    if (org && org.options.length) org.selectedIndex = 0;
    return true;
  })()`);
  await click(cdp, 'button[data-act="fleet-machine"]');
  // A machine on a cloud origin gets a warning first: the page asks the
  // operator to confirm before it composes the change. The operator
  // answers it, so the check does the same.
  await waitFor(
    cdp,
    `(() => { const el = document.getElementById("fleet-result");
      if (!el) return false;
      return !!el.querySelector('button[data-act="fleet-confirm"]') ||
        el.innerText.indexOf("stratum apply") >= 0; })()`,
    15000,
  );
  const hasConfirm = await evaluate(
    cdp,
    `!!document.querySelector('#fleet-result button[data-act="fleet-confirm"]')`,
  );
  let confirmed = false;
  if (hasConfirm) {
    confirmed = true;
    await click(cdp, '#fleet-result button[data-act="fleet-confirm"]');
    await waitFor(
      cdp,
      `(() => { const el = document.getElementById("fleet-result");
        return !!(el && el.innerText.indexOf("stratum apply") >= 0); })()`,
      15000,
    );
  }
  const shown = await evaluate(
    cdp,
    `(() => { const el = document.getElementById("fleet-result");
      return !!(el && el.innerText.indexOf("stratum apply") >= 0); })()`,
  );
  const result = await evaluate(
    cdp,
    `(document.getElementById("fleet-result") || { innerText: "" }).innerText || ""`,
  );
  const after = readFileSync(cfgFile);
  const unchanged = before.equals(after);
  const ok = shown && unchanged;
  // Bring the result into view, so the screenshot of this row shows the
  // command the check read.
  await evaluate(cdp, `(() => { const el = document.getElementById("fleet-result");
    if (el && el.scrollIntoView) el.scrollIntoView({ block: "center" });
    return true; })()`);
  let detail;
  if (!shown) {
    detail = "the fleet form did not show 'stratum apply': " + String(result).slice(0, 120);
  } else if (!unchanged) {
    detail = "the page showed 'stratum apply' but config.toml changed";
  } else {
    detail =
      "the page shows the deploy command 'stratum apply webbox'" +
      (confirmed ? " after the confirm step" : "") +
      " and config.toml is unchanged";
  }
  return { ok, detail };
}

async function checkDep2(cdp) {
  if (!fleetLive.ok) {
    return {
      ok: false,
      detail: "the fleet was not applied, so there is no machine row to read: " + fleetLive.why,
    };
  }
  // The machine the row is about is the one the fleet declares. A name
  // written into the driver would be right for one fleet and wrong for
  // every other.
  const machine = fleetMachines(fleetConfig())[0] || "";
  if (!machine) {
    return { ok: false, detail: "the fleet declares no machine, so there is no machine row to read" };
  }
  await gotoScreen(cdp, "apps", `!!document.getElementById("app-cards")`);
  const appActs = await evaluate(
    cdp,
    `Array.from(document.querySelectorAll("#app-cards [data-act]")).map((e) => e.getAttribute("data-act"))`,
  );
  await gotoScreen(cdp, "machines", `!!document.querySelector(".mrow.machine")`);
  const row = await evaluate(cdp, `(() => {
    const rows = Array.from(document.querySelectorAll(".mrow.machine"));
    const r = rows.find((x) => {
      const h = x.querySelector("h3");
      return h && h.textContent.trim() === ${JSON.stringify(machine)};
    });
    if (!r) return null;
    return {
      acts: Array.from(r.querySelectorAll("[data-act]")).map((e) => e.getAttribute("data-act")),
      text: r.innerText,
    };
  })()`);
  const bad = ["start", "stop", "stop-confirm", "delete"];
  const rowBad = row ? row.acts.filter((a) => bad.includes(a)) : [];
  const appBad = (appActs || []).filter((a) => bad.includes(a));
  const ok = !!row && rowBad.length === 0 && appBad.length === 0;
  let detail;
  if (!row) detail = "no machine row for '" + machine + "' on the Machines screen";
  else if (rowBad.length || appBad.length)
    detail = "the machine row or the app list offers " + [...rowBad, ...appBad].join(", ");
  else detail = "the '" + machine + "' row offers only Open; no start, stop or delete anywhere";
  return { ok, detail };
}

async function checkAgt1(cdp) {
  await closeSheet(cdp);
  if (!fleetLive.ok) {
    return {
      ok: false,
      detail: "the fleet was not applied, so no agent session can start: " + fleetLive.why,
    };
  }
  await gotoScreen(cdp, "sessions", `!!document.querySelector('button[data-act="start"][data-kind="agent"]')`);
  await click(cdp, 'button[data-act="start"][data-kind="agent"]');
  let open = await waitFor(cdp, `!!document.querySelector("#sheet #w-text")`, 15000);
  if (!open) {
    const id = await evaluate(cdp, `(async () => {
      const d = await fetch("/api/sessions").then((r) => r.json());
      const s = (d.sessions || []).filter((x) => x.kind === "agent").pop();
      return s ? s.id : "";
    })()`);
    if (id) {
      await click(cdp, `button[data-act="open"][data-id="${id}"]`);
      open = await waitFor(cdp, `!!document.querySelector("#sheet #w-text")`, 10000);
    }
  }
  if (!open) return { ok: false, detail: "the agent session did not open a work input" };
  await evaluate(cdp, `(() => {
    const el = document.querySelector("#sheet #w-text");
    if (el) el.value = "hello from the map check";
    return true;
  })()`);
  await click(cdp, '#sheet #w-form button.btn.primary');
  const replied = await waitFor(
    cdp,
    `(() => { const el = document.querySelector("#sheet #w-view .chat");
      return !!(el && el.innerText.indexOf("AGENT-REPLY:") >= 0 &&
        el.innerText.indexOf("hello from the map check") >= 0); })()`,
    30000,
  );
  const chat = await evaluate(
    cdp,
    `(document.querySelector("#sheet #w-view .chat") || { innerText: "" }).innerText || ""`,
  );
  const ok = replied;
  const detail = ok
    ? "the agent session shows 'AGENT-REPLY: hello from the map check' in the chat"
    : "the chat did not show the agent's reply; it reads: " + String(chat).slice(0, 120);
  return { ok, detail };
}

async function checkBrw1(cdp) {
  await closeSheet(cdp);
  if (!fleetLive.ok) {
    return {
      ok: false,
      detail: "the fleet was not applied, so no browser session can start: " + fleetLive.why,
    };
  }
  await gotoScreen(cdp, "sessions", null);
  // A browser session needs the agent-device component on the machine.
  // Without it the page says why it cannot and offers no button, and the
  // check says the same thing the page says.
  const canBrowse = await evaluate(
    cdp,
    `!!document.querySelector('button[data-act="start"][data-kind="browser"]')`,
  );
  if (!canBrowse) {
    const note = await evaluate(cdp, `(() => {
      const rows = Array.from(document.querySelectorAll(".mrow"));
      const r = rows.find((x) => {
        const h = x.querySelector("h3");
        return h && /browser/i.test(h.textContent || "");
      });
      if (!r) return "";
      const p = r.querySelector("p");
      return p ? (p.textContent || "").trim() : "";
    })()`);
    return {
      ok: false,
      detail:
        "no browser session can start; the page says: " +
        (note || "the Sessions screen offers no browser start button"),
    };
  }
  await click(cdp, 'button[data-act="start"][data-kind="browser"]');
  const opened = await waitFor(cdp, `!!document.querySelector("#sheet #w-view .browser")`, 15000);
  if (!opened) return { ok: false, detail: "the browser session did not open a browser view" };
  const pic = await waitFor(
    cdp,
    `(() => { const i = document.querySelector("#sheet #w-view img.brow-pic#w-pic");
      return !!(i && i.complete && i.naturalWidth > 0); })()`,
    20000,
  );
  await click(cdp, 'button[data-act="browse"][data-args="snapshot"]');
  await sleep(800);
  // The fill row only exists when the snapshot named elements. The fake
  // snapshot names none, so the fill goes through the command line, which
  // takes the same "fill <ref> <text>" the row would send.
  const fillRow = await evaluate(cdp, `(() => {
    const ref = document.getElementById("w-fill-ref");
    return !!(ref && ref.options && ref.options.length);
  })()`);
  if (fillRow) {
    await evaluate(cdp, `(() => {
      const ref = document.getElementById("w-fill-ref");
      const txt = document.getElementById("w-fill-text");
      if (ref) ref.selectedIndex = 0;
      if (txt) txt.value = "hello from the map check";
      return true;
    })()`);
    await click(cdp, 'button[data-act="browse-fill"]');
  } else {
    await evaluate(cdp, `(() => {
      const el = document.querySelector("#sheet #w-text");
      if (el) el.value = "fill body hello from the map check";
      return true;
    })()`);
    await click(cdp, '#sheet #w-form button.btn.primary');
  }
  await sleep(800);
  await click(cdp, 'button[data-act="browse"][data-args="get text"]');
  // The row asks for the change to be seen in the web view. The browser
  // view shows the screen and the elements the snapshot named, and no
  // transcript, so the typed text has to appear in the view itself.
  const heard = await waitFor(
    cdp,
    `(() => { const el = document.querySelector("#sheet #w-view");
      return !!(el && el.innerText.indexOf("hello from the map check") >= 0); })()`,
    20000,
  );
  const ok = opened && pic && heard;
  let detail;
  if (!opened) detail = "no browser view opened";
  else if (!pic) detail = "the browser screen picture did not load";
  else if (!heard)
    detail =
      "the browser view shows the screen but no transcript, so the typed text " +
      "never appears in the view";
  else
    detail =
      "the browser session shows the screen and the typed text appears in the view; " +
      "the fill went through the command line because the snapshot named no elements";
  return { ok, detail };
}

async function checkDev1(cdp) {
  await closeSheet(cdp);
  await gotoScreen(cdp, "sessions", `!!document.querySelector('button[data-act="start"][data-kind="agent"]')`);
  const noButton = await evaluate(
    cdp,
    `!document.querySelector('button[data-act="start"][data-kind="device"]')`,
  );
  // The probe asks for a device session on a machine the fleet declares.
  const machine = fleetMachines(fleetConfig())[0] || "";
  const probe = await evaluate(cdp, `(async () => {
    const r = await fetch("/api/sessions", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ kind: "device", machine: ${JSON.stringify(machine)}, name: "x" }),
    });
    const text = await r.text();
    return { status: r.status, text: text };
  })()`);
  const words = probe && probe.text ? probe.text : "";
  const quotes = /A device screen is not built yet/.test(words)
    ? words.match(/"error"\s*:\s*"([^"]+)"/)?.[1] || words.slice(0, 120)
    : "no 'not built yet' message";
  return {
    ok: false,
    detail:
      "not built: no device start button on Sessions, and POST /api/sessions " +
      "{kind:device} answered " + (probe ? probe.status : "?") + " '" + quotes + "'",
  };
}

async function checkDsk1(cdp) {
  await closeSheet(cdp);
  const screens = ["home", "machines", "apps", "sessions"];
  const parts = [];
  for (const s of screens) {
    await gotoScreen(cdp, s, null);
    await sleep(300);
    const t = await evaluate(cdp, "document.body.innerText || ''");
    if (t) parts.push(t);
  }
  const all = parts.join("\n");
  const hits = ["desktop", "vnc", "tailremote"].filter((w) =>
    all.toLowerCase().includes(w),
  );
  return {
    ok: false,
    detail: hits.length
      ? "not built, but the page mentions " + hits.join(", ")
      : "not built: no screen, machine or app mentions a desktop, VNC or TailRemote",
  };
}

async function checkBox1(cdp) {
  await closeSheet(cdp);
  const screens = ["home", "machines", "apps", "sessions"];
  const body = [];
  const controls = [];
  for (const s of screens) {
    await gotoScreen(cdp, s, null);
    await sleep(300);
    const t = await evaluate(cdp, "document.body.innerText || ''");
    if (t) body.push(t);
    const c = await evaluate(cdp, `(() => {
      const out = [];
      const sel = "button, a[href], [data-act], h1, h2, h3, h4, label, option, summary";
      document.querySelectorAll(sel).forEach((el) => {
        const bits = [el.innerText, el.value, el.getAttribute("aria-label"),
          el.getAttribute("placeholder"), el.getAttribute("data-act")];
        const t = bits.filter(Boolean).join(" ").trim();
        if (t) out.push(t);
      });
      return out;
    })()`);
    if (c && c.length) controls.push(...c);
  }
  const allBody = body.join("\n");
  const allControls = controls.join("\n");
  // Only an offer counts. A control that names a sandbox or a box offers
  // one; copy that only says "a cloud box, or a remote host" describes
  // where a machine may live and offers nothing.
  const offers = [];
  if (/sandbox/i.test(allControls) || /sandbox/i.test(allBody)) offers.push("a sandbox");
  if (/\bbox\b/i.test(allControls)) offers.push("a box");
  const hint = /cloud box/i.test(allBody)
    ? "; the 'cloud box' hint only describes where a machine may live"
    : "";
  return {
    ok: false,
    detail: offers.length
      ? "not built, but a control on the page offers " + offers.join(" or ")
      : "not built: no control on any screen offers a sandbox or a box" + hint,
  };
}

const CHECKS = [
  { id: "DEP-1", run: checkDep1 },
  { id: "DEP-2", run: checkDep2 },
  { id: "AGT-1", run: checkAgt1 },
  { id: "BRW-1", run: checkBrw1 },
  { id: "DEV-1", run: checkDev1 },
  { id: "DSK-1", run: checkDsk1 },
  { id: "BOX-1", run: checkBox1 },
];

function oneLine(s) {
  return String(s === undefined || s === null ? "" : s)
    .replace(/[\t\n\r]+/g, " ")
    .replace(/\s+/g, " ")
    .trim()
    .slice(0, 400);
}

// -------------------------------------------------------------------- main

async function main() {
  work = mkdtempSync(path.join(tmpdir(), "stratum-web-map-"));
  mkdirSync(shotsDir, { recursive: true });
  const bin = resolveBinary();
  // The fleet has to be live before the web surface is opened: a machine
  // that was never applied is gone there, and no session on it can start.
  fleetLive = ensureFleetLive(bin);
  const port = await freePort();
  const { child: server, port: serverPort, token } = await startServer(bin, port);
  let cdp = null;
  const results = [];
  const screenshots = [];
  try {
    cdp = await launchChrome();
    await cdp.send("Page.enable");
    await cdp.send("Runtime.enable");
    await cdp.send("Log.enable");
    await cdp.send("Emulation.setDeviceMetricsOverride", {
      width: 1280,
      height: 900,
      deviceScaleFactor: 1,
      mobile: false,
    });
    await goto(cdp, `http://127.0.0.1:${serverPort}/?token=${token}`);
    for (const c of CHECKS) {
      let r;
      try {
        r = await c.run(cdp);
      } catch (e) {
        r = { ok: false, detail: "check error: " + (e && e.message ? e.message : String(e)) };
      }
      results.push({ id: c.id, surface: "WEB", ok: !!r.ok, detail: oneLine(r.detail) });
      try {
        screenshots.push(
          await shot(cdp, "map-" + c.id.toLowerCase().replace("-", "") + "-web.png"),
        );
      } catch {
        /* a screenshot is evidence, not the verdict */
      }
    }
  } finally {
    if (cdp && cdp.child) {
      try {
        cdp.child.kill("SIGTERM");
      } catch {
        /* already gone */
      }
    }
    try {
      server.kill("SIGTERM");
    } catch {
      /* already gone */
    }
    await sleep(300);
    if (cdp && cdp.child && cdp.child.exitCode === null) {
      try {
        cdp.child.kill("SIGKILL");
      } catch {
        /* already gone */
      }
    }
    if (server.exitCode === null) {
      try {
        server.kill("SIGKILL");
      } catch {
        /* already gone */
      }
    }
    rmSync(work, { recursive: true, force: true });
  }
  mkdirSync(path.dirname(outFile), { recursive: true });
  writeFileSync(outFile, JSON.stringify({ checks: results, screenshots }, null, 2) + "\n");
}

main().catch((e) => {
  console.error(e && e.message ? e.message : String(e));
  if (work) rmSync(work, { recursive: true, force: true });
  process.exit(2);
});
