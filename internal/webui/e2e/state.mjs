// Shared state for the browser checks: where the fleet lives, what
// the checks found, and the two helpers every pass uses.

import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";

export const repoRoot = path.resolve(process.argv[2] || ".");
export let shotsDir = path.join(repoRoot, "docs", "verification", "shots");
const shotsArg = process.argv.indexOf("--shots");
if (shotsArg > -1 && process.argv[shotsArg + 1]) shotsDir = path.resolve(process.argv[shotsArg + 1]);

export const work = mkdtempSync(path.join(tmpdir(), "stratum-e2e-"));
export const fleetDir = path.join(work, "fleet");
export const failures = [];
export const report = { repoRoot, checks: [], screenshots: [], console: [] };

export function check(name, ok, detail) {
  report.checks.push({ name, ok: !!ok, detail: detail === undefined ? "" : String(detail) });
  if (!ok) failures.push(name + (detail ? ": " + detail : ""));
  console.log((ok ? "PASS " : "FAIL ") + name + (detail ? " - " + detail : ""));
}

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// The page URL. The server picks its port when it starts, so the
// page helpers read the URL from here instead of taking it as an
// argument every time.
export let pageUrl = "";

export function setPageUrl(url) {
  pageUrl = url;
}
