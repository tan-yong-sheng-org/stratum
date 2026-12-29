// The guided edits: what the forms write to the fleet directory.

import { readFileSync } from "node:fs";
import path from "node:path";

import { check, fleetDir } from "./state.mjs";
import { click, consoleErrors, evaluate, pickOption, shot, waitFor, waitForFile } from "./page.mjs";

export async function fleetEditPass(cdp) {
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
