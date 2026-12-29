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
//
// The checks live in the sibling modules: state.mjs holds what they share,
// and one module holds each pass.

import { spawn } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";

import { buildBinary, freePort } from "./binary.mjs";
import { launchChrome } from "./browser.mjs";
import { cliSessionPass } from "./clisession.mjs";
import { devicePass } from "./device.mjs";
import { cliEnv, writeFleet } from "./fleet.mjs";
import { fleetEditPass } from "./fleetedit.mjs";
import { firstRunPass } from "./firstrun.mjs";
import { evaluate, setTheme, waitFor } from "./page.mjs";
import { sessionPass } from "./session.mjs";
import { configPass, gatewayPass, keyboardPass, overlayPass, walkScreens } from "./screens.mjs";
import { check, failures, report, repoRoot, setPageUrl, shotsDir, sleep } from "./state.mjs";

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
  setPageUrl(`http://127.0.0.1:${port}/`);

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
