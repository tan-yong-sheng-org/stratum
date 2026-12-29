// The session the terminal opens and the browser watches. One session
// model, so the session the CLI wrote to the store is the session the
// page reads, and the holder rules are the same on both sides.

import { spawnSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import path from "node:path";

import { check, fleetDir, repoRoot, sleep } from "./state.mjs";
import { cliEnv } from "./fleet.mjs";
import { click, evaluate, shot, waitFor } from "./page.mjs";

// cliSessionPass opens a session in the terminal and watches it in the
// browser.
//
// There is one session model, so the session the CLI wrote to the store is
// the session the page reads. The holder rules are the same on both sides:
// a session held by another client takes no input, and the page takes the
// session before it can type.
export async function cliSessionPass(cdp, bin) {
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
