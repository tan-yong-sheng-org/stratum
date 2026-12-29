// The page: the calls that read it, click it, photograph it and
// wait for it to settle.

import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";

import { pageUrl, repoRoot, report, shotsDir, sleep } from "./state.mjs";

// --------------------------------------------------------------- the checks

export async function evaluate(cdp, expression) {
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

export async function waitFor(cdp, expression, ms = 15000) {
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
export async function waitForFile(file, from, ms = 15000) {
  const started = Date.now();
  let text = readFileSync(file, "utf8");
  while (text === from && Date.now() - started < ms) {
    await sleep(100);
    text = readFileSync(file, "utf8");
  }
  return text;
}

export function consoleErrors(cdp) {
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

export async function goto(cdp, url) {
  await cdp.send("Page.navigate", { url });
  await waitFor(cdp, "document.readyState === 'complete'");
  await waitFor(cdp, "document.querySelector('#main')");
  await sleep(400);
}

export async function click(cdp, selector) {
  const found = await evaluate(
    cdp,
    `(() => { const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) return false; el.click(); return true; })()`,
  );
  await sleep(500);
  return found;
}

export async function shot(cdp, name) {
  const r = await cdp.send("Page.captureScreenshot", { format: "png" });
  const file = path.join(shotsDir, name);
  mkdirSync(shotsDir, { recursive: true });
  writeFileSync(file, Buffer.from(r.data, "base64"));
  report.screenshots.push(path.relative(repoRoot, file));
  return file;
}

export const OVERFLOW = `(() => {
  const w = window.innerWidth;
  const doc = document.documentElement.scrollWidth;
  const body = document.body.scrollWidth;
  return { w, worst: Math.max(doc, body) };
})()`;

export async function setTheme(cdp, theme) {
  await evaluate(cdp, `localStorage.setItem('stratum-theme', ${JSON.stringify(theme)})`);
  await goto(cdp, pageUrl);
}

// pickOption chooses a value in a select and tells the page about it.
export async function pickOption(cdp, selector, value) {
  return await evaluate(cdp, `(() => { const s = document.querySelector(${JSON.stringify(selector)});
    if (!s) return false; s.value = ${JSON.stringify(value)};
    s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`);
}
