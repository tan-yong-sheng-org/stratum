// The session the browser opens.

import { check, sleep } from "./state.mjs";
import { click, consoleErrors, evaluate, waitFor } from "./page.mjs";

// sessionIds reads the session ids the server knows about. The check can
// then name the session that was made, instead of counting buttons.
async function sessionIds(cdp) {
  return await evaluate(cdp, `(async () => {
    const r = await fetch("/api/sessions");
    const d = await r.json();
    return (d.sessions || []).map(function (s) { return s.id; });
  })()`);
}

export async function sessionPass(cdp) {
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
  // The work surface draws the terminal view when the session arrives, so
  // the box is polled for instead of waited on with a fixed sleep.
  const viewUp = await waitFor(cdp, `document.querySelector('#sheet #w-view .term-out')`);
  check("the terminal view opens", viewUp, viewUp ? "" : "no terminal output in the sheet");

  // The input line is only live for the holder of the session. A session
  // opened from this page is already held by this page, so the button reads
  // "Release" and pressing it would give the session away. Only a session
  // held by somebody else is taken.
  const holdLabel = await evaluate(cdp,
    `(() => { const b = document.querySelector('#sheet button[data-act="hold"]');
      return b ? b.textContent.trim() : ""; })()`);
  if (holdLabel === "Take") await click(cdp, `#sheet button[data-act="hold"]`);
  const canType = await waitFor(
    cdp,
    `document.querySelector('#sheet #w-text') && !document.querySelector('#sheet #w-text').disabled`,
  );
  check("the operator holds the session and can type", canType,
    canType ? "" : "the input line stayed disabled (hold button read " + holdLabel + ")");

  // The line is typed into the input the way an operator types it, and the
  // form is sent with the keyboard.
  await evaluate(cdp, `document.querySelector('#sheet #w-text').focus()`);
  await cdp.send("Input.insertText", { text: "echo hello-from-the-terminal" });
  await cdp.send("Input.dispatchKeyEvent", {
    type: "keyDown", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, text: "\r",
  });
  await cdp.send("Input.dispatchKeyEvent", {
    type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13,
  });
  const MARKER = `document.querySelector('#sheet #w-view .term-out') &&
    document.querySelector('#sheet #w-view .term-out').textContent.indexOf("FAKE-ORIGIN-READY") >= 0`;
  let sawMarker = await waitFor(cdp, MARKER, 8000);
  if (!sawMarker) {
    // The Enter key did not send the form on this browser, so the button
    // the operator would press is used instead.
    await click(cdp, `#sheet #w-form button[type="submit"]`);
    sawMarker = await waitFor(cdp, MARKER, 8000);
  }

  // The screen is read as text: the output the machine gave is in the
  // terminal box, so what is read here is what the operator sees.
  const terminalText = `(() => {
    const box = document.querySelector('#sheet #w-view .term-out');
    return box ? box.textContent : "";
  })()`;
  const countOf = function (text, needle) { return text.split(needle).length - 1; };
  const beforeText = await evaluate(cdp, terminalText);
  const beforeCount = countOf(beforeText, "FAKE-ORIGIN-READY");
  check("the terminal shows what the machine said", sawMarker && beforeCount === 1,
    "marker count " + beforeCount + " text " + JSON.stringify(beforeText.slice(0, 200)));

  // The view is marked before the connection is opened again. The view is
  // drawn from scratch when the session is sent again, so the mark says
  // when the replay has landed and the transcript is read after that.
  await evaluate(cdp, `document.querySelector('#sheet #w-view .term-out').setAttribute("data-old", "1")`);
  await click(cdp, `#sheet button[data-act="reconnect"]`);
  const replayed = await waitFor(
    cdp,
    `!document.querySelector('#sheet #w-view .term-out[data-old="1"]')`,
  );
  const afterText = await evaluate(cdp, terminalText);
  const afterCount = countOf(afterText, "FAKE-ORIGIN-READY");
  check("reconnect brings the transcript back", replayed && afterCount >= 1,
    "marker count " + afterCount + " text " + JSON.stringify(afterText.slice(0, 200)));
  // The view keeps what it has and the replay adds only what was missed,
  // so the line the machine said is on the screen once, not twice.
  check("reconnect does not print the transcript twice", afterCount === 1,
    "marker count " + afterCount);

  // A frame that arrives on the connection that was replaced must not move
  // the place in the session. The live connection still has to send what
  // the session said, and a place that moved past that would make it skip
  // it, so the text would be lost.
  // The view is marked before the connection is opened again, so the wait
  // below says when the replay has been drawn.
  await evaluate(cdp, `document.querySelector('#sheet #w-view .term-out').setAttribute("data-old", "1")`);
  const stale = await evaluate(cdp, `(() => {
    const old = live.sock;
    if (!old) return { ok: false, why: "no live connection" };
    const mark = live.lastSeq;
    reconnect();
    try {
      old.onmessage({ data: JSON.stringify({ type: "event", event: { seq: mark + 1000, type: "input", stdout: "LATE-FRAME-MARKER\\n" } }) });
    } catch (e) {
      return { ok: false, why: String(e && e.message) };
    }
    return { ok: true, mark: mark, after: live.lastSeq };
  })()`);
  check("a late frame on the replaced connection does not move the place",
    !!stale.ok && stale.after === stale.mark,
    "mark " + stale.mark + " after " + stale.after + (stale.why ? " " + stale.why : ""));
  // The session is sent again on the new connection and the view is drawn
  // again from it. The frame below is read on that view and not on the one
  // that came before it.
  const redrawn = await waitFor(
    cdp,
    `!document.querySelector('#sheet #w-view .term-out[data-old="1"]')`,
  );
  check("the session is sent again on the new connection", redrawn,
    redrawn ? "" : "the view was not drawn again");

  // The connection that is live is still the one that takes frames. The
  // place is read and put back in one go, because the server sends the
  // session again on a new connection and that moves the place. The frame
  // that is sent for the check therefore does not take the place of a
  // frame the server sends later: the place is put back to what it was
  // before the frame was sent, so the next frame from the server is still
  // newer than the place and is not skipped.
  const liveFrame = await evaluate(cdp, `(() => {
    try {
      const sock = live.sock;
      if (!sock) return { ok: false, why: "no live connection" };
      const mark = live.lastSeq;
      sock.onmessage({ data: JSON.stringify({ type: "event", event: { seq: mark + 1, type: "input", stdout: "LIVE-FRAME-MARKER\\n" } }) });
      const after = live.lastSeq;
      live.lastSeq = mark;
      sock.lastSeq = mark;
      return { ok: true, mark: mark, after: after };
    } catch (e) {
      return { ok: false, why: "the page threw: " + String(e && e.message ? e.message : e) };
    }
  })()`);
  check("the live connection takes a frame",
    !!liveFrame.ok && liveFrame.after === liveFrame.mark + 1,
    "mark " + liveFrame.mark + " after " + liveFrame.after + (liveFrame.why ? " " + liveFrame.why : ""));
  await sleep(500);
  // The screen is read as text: the terminal box holds what the operator
  // sees, so a marker is on the screen when it is in the box.
  const screen = await evaluate(cdp, terminalText);
  check("the late frame is not on the screen", screen.indexOf("LATE-FRAME-MARKER") < 0,
    screen.indexOf("LATE-FRAME-MARKER") < 0 ? "not there" : "it is there");
  check("the live connection still takes frames", screen.indexOf("LIVE-FRAME-MARKER") >= 0,
    screen.indexOf("LIVE-FRAME-MARKER") >= 0 ? "there"
      : "not there; tail: " + screen.slice(-200));

  const errs = consoleErrors(cdp);
  check("reconnect logs no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));
}

// cliSessionPass opens a session in the terminal and watches it in the
// browser.
//
// There is one session model, so the session the CLI wrote to the store is
// the session the page reads. The holder rules are the same on both sides:
// a session held by another client takes no input, and the page takes the
// session before it can type.
