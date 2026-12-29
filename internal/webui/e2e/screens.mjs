// The four screens: they must not overflow, they must log no console
// errors, the keyboard alone must reach the controls and the focus
// must be visible.

import { existsSync, readFileSync } from "node:fs";
import path from "node:path";

import { check, fleetDir, report, sleep } from "./state.mjs";
import { OVERFLOW, click, consoleErrors, evaluate, shot, waitFor } from "./page.mjs";

export async function walkScreens(cdp, label) {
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

export async function keyboardPass(cdp, label) {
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

export async function configPass(cdp) {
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
export async function overlayPass(cdp) {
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
export async function gatewayPass(cdp) {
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
