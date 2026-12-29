// The device screen: blocked, and the page says why.

import { check, sleep } from "./state.mjs";
import { click, evaluate } from "./page.mjs";

export async function devicePass(cdp) {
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
