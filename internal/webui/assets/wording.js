"use strict";
// wording.js - the sentences the page speaks.

// ------------------------------------------------------------------ wording

// reachSentence keeps "the origin did not answer" and "the machine is gone"
// as two different sentences. They are different facts.
function reachSentence(m) {
  switch (m.reach) {
    case "gone": return "Its origin does not list it any more.";
    case "no_answer": return "Its origin did not answer.";
    case "unknown": return "We could not tell where this machine is.";
    case "local": return "It runs on this computer.";
    case "running": return "It is running.";
    case "stopped": return "It is stopped.";
    default: return m.remote ? "It is " + m.remote + "." : "";
  }
}

// reachStep names the one thing to do about a machine that is not answering.
// Every reach reads differently and every one of them says what to do next,
// because a row that only says "not reachable" leaves the operator stuck.
function reachStep(m) {
  switch (m.reach) {
    case "gone":
      return "Remove it from the fleet config, or turn it on again at its origin.";
    case "no_answer":
      return "Check the origin's connection, then reload this page.";
    case "unknown":
      return "Check the origin's settings, then reload this page.";
    case "stopped":
      return "Turn it on at its origin, then reload this page.";
    case "local":
    case "running":
      return "";
    default:
      return m.remote ? "Check " + m.remote + ", then reload this page." : "";
  }
}

// runtimeWord says where apps run on a machine, in plain words. The
// internal name of the runtime is not something the operator needs.
function runtimeWord(runtime) {
  switch (runtime) {
    case "bare": return "apps run straight on the machine";
    case "podman": return "apps run inside a container";
    case "": return "";
    default: return "apps run in " + runtime;
  }
}

function reachDot(reach) {
  if (reach === "gone") return "bad";
  if (reach === "no_answer" || reach === "unknown") return "warn";
  if (reach === "running" || reach === "local") return "ok";
  return "";
}

// doctorDot turns a doctor state into the same three dots the rest of the
// UI uses: ok, warn or bad.
function doctorDot(state) {
  if (state === "ok" || state === "observed") return "ok";
  if (state === "drift" || state === "skipped" || state === "not_probed") return "warn";
  if (state === "blocked" || state === "missing" || state === "fail") return "bad";
  return "";
}

function timeLeft(sess) {
  if (!sess || !isLive(sess)) return "";
  // A session with no expiry has no clock to read, so it says nothing about
  // time rather than "no time left", which reads as a session about to end.
  if (!sess.expires_at) return "";
  var t = sess.time_left_seconds;
  if (typeof t !== "number") return "";
  if (t <= 0) return "time is up";
  if (t < 60) return plural(t, "second", "seconds") + " left";
  return plural(Math.ceil(t / 60), "minute", "minutes") + " left";
}

// holderWord says who can type into a session right now. "you", "another
// client" or "free".
function holderWord(sess) {
  if (!sess) return "";
  if (sess.holder === "you") return "you";
  if (sess.holder === "another client") return "another client";
  return "free";
}

// holderNote says it in a sentence, so the input box can say why it is shut.
function holderNote(sess) {
  var h = holderWord(sess);
  if (h === "you") return "You hold this session.";
  if (h === "another client") return "Another client holds this session. Take it to send input.";
  return "Nobody holds this session. Take it to send input.";
}

// sessionName is what the session is called. The server gives it a name;
// the kind and the id are the fallback.
function sessionName(sess) {
  if (!sess) return "";
  if (sess.name) return sess.name;
  return kindLabel(sess.kind) + " " + (sess.id || "");
}

// endReason says how a session ended. An open session has no end reason yet.
function endReason(sess) {
  if (!sess) return "";
  if (isLive(sess)) return "open";
  return sess.end_reason || "closed";
}

// createdAt says when a session began, so two rows that read the same can
// still be told apart.
function createdAt(sess) {
  if (!sess || !sess.created_at) return "";
  var d = new Date(sess.created_at);
  if (isNaN(d.getTime())) return "";
  var h = d.getHours();
  var m = d.getMinutes();
  var ampm = h >= 12 ? "pm" : "am";
  var hh = h % 12;
  if (hh === 0) hh = 12;
  return "started " + hh + ":" + (m < 10 ? "0" + m : m) + ampm;
}

// observedSentence says how much of the machine was actually seen. It is
// the plain reading of the internal "observed" state.
function observedSentence(observed) {
  switch (observed) {
    case "observed": return "The machine answered and was checked.";
    case "unreachable": return "The origin did not answer.";
    case "probe_failed": return "The machine answered, but a check did not pass.";
    case "not_probed": return "Nobody has checked this machine yet.";
    default: return observed ? String(observed) : "";
  }
}

// observedStep names the next step for a machine that was not seen, or not
// seen properly. Each of the three states is a different fact and each one
// says what to do about it.
function observedStep(observed) {
  switch (observed) {
    case "unreachable":
      return "Check the network and the origin, then check the machine again.";
    case "probe_failed":
      return "Open the machine and read the checks below.";
    case "not_probed":
      return "Run a live check of this machine.";
    default:
      return "";
  }
}

// isLive says whether a session is still open. A closed session is history:
// it is read-only in the list and it is not a work surface.
function isLive(sess) {
  return !!sess && sess.state === "open";
}

function kindLabel(k) {
  return KIND_LABEL[k] || k;
}

