// The first run: a fleet with nothing in it. The first screen has to
// say what to do next and the operator adds the first machine
// through the form. The file on disk is the evidence.

import { readFileSync } from "node:fs";
import path from "node:path";

import { check, fleetDir, sleep } from "./state.mjs";
import { OVERFLOW, click, consoleErrors, evaluate, pickOption, shot } from "./page.mjs";

// firstRunPass proves the first run: a fleet with nothing in it. The first
// screen has to say what to do next, the machines screen has to offer the form
// that adds the first machine, and the operator adds it through that form. The
// file on disk is the evidence.
export async function firstRunPass(cdp) {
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
