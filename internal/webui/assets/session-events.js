"use strict";
// session-events.js - the work surface's reading of a session's events.

// applyEvent puts one event into the viewer. Every event carries its place in
// the session, so an event that was already seen is dropped and a replayed
// history is not printed twice.
function applyEvent(ev) {
  if (!live || !ev) return;
  var seq = ev.seq;
  if (typeof seq === "number") {
    if (live.seen[seq]) return;
    live.seen[seq] = true;
    if (seq > live.lastSeq) live.lastSeq = seq;
    if (live.sock) live.sock.lastSeq = live.lastSeq;
  }
  eventItems(ev).forEach(function (it) { live.items.push(it); });
  var type = ev.type || "";
  if (live.kind === "browser" && ev.stdout) {
    // A snapshot names the elements the operator can act on. A new snapshot
    // replaces the old list, because the page it was taken on is gone.
    if (isSnapshot(ev)) live.refs = parseRefs(ev.stdout);
  }
  if (live.kind === "browser" && type === "input") refreshPicture();
  // The holder and the end of the session are the server's news, so the
  // surface asks for them rather than guessing.
  if (type === "take" || type === "release" || type === "close") refreshSession();
}

// eventItems turns one event into the lines the viewer shows.
function eventItems(ev) {
  var items = [];
  var type = ev.type || "";
  var out = ev.stdout !== undefined && ev.stdout !== null ? ev.stdout : (ev.text || "");
  if (type === "input") {
    // What the operator sent is shown as it was sent, so the transcript
    // reads as a conversation and not as output with no question.
    var sent = sentText(ev);
    if (sent) items.push({ kind: "sent", text: sent });
  }
  if (type === "error") {
    items.push({ kind: "error", text: ev.stderr || ev.end_reason || "The session reported an error." });
  }
  if (type === "close") {
    items.push({ kind: "note", text: "The session is closed." });
  }
  if (out) {
    if (live.kind === "agent") {
      agentItems(out).forEach(function (it) { items.push(it); });
    } else {
      items.push({ kind: "out", text: out });
    }
  }
  if (ev.stderr) {
    // The error style is for output that failed. When the command worked,
    // the same text is only a note.
    var style = ev.exit_code ? "err" : "note";
    if (live.kind === "agent") style = "error";
    items.push({ kind: style, text: ev.stderr });
  }
  if (typeof ev.exit_code === "number" && ev.exit_code !== 0) {
    items.push({ kind: "note", text: "The command failed with exit code " + ev.exit_code + "." });
  }
  if (ev.truncated) {
    items.push({ kind: "note", text: "The output was cut short." });
  }
  return items;
}

// agentItems reads the JSON lines an agent turn writes. The reply is a chat
// bubble, the tool calls and the errors are smaller lines under it, and a
// line that is not JSON is shown as it came.
function agentItems(text) {
  var items = [];
  String(text || "").split("\n").forEach(function (line) {
    var t = line.trim();
    if (!t) return;
    var obj = null;
    try { obj = JSON.parse(t); } catch (e) { obj = null; }
    if (!obj || typeof obj !== "object") {
      items.push({ kind: "out", text: t });
      return;
    }
    var kind = obj.type || "";
    // A message is a message whether the agent named it "message" or
    // "message_end", and whether it put the role inside the object or beside
    // it. The reply is the answer, so it is a bubble.
    var msg = obj.message || (obj.role ? obj : null);
    if (msg) {
      var body = contentText(msg.content);
      if (!body) return;
      if (msg.role === "user") items.push({ kind: "sent", text: body });
      else if (msg.role === "assistant") items.push({ kind: "bubble", text: body });
      else items.push({ kind: "out", text: body });
      return;
    }
    if (kind === "tool_execution_start") {
      items.push({ kind: "tool", text: "tool: " + (obj.toolName || "tool") + " " + brief(obj.args) });
      return;
    }
    if (kind === "tool_execution_end") {
      var body2 = resultText(obj.result);
      if (obj.isError) items.push({ kind: "error", text: body2 || "The tool failed." });
      else if (body2) items.push({ kind: "tool", text: body2 });
      return;
    }
    if (kind === "error") {
      items.push({ kind: "error", text: errorText(obj) });
      return;
    }
    // Any other line of the agent's own is not shown.
  });
  return items;
}

// contentText is the text of a message, which is a list of parts.
function contentText(content) {
  if (!content) return "";
  if (typeof content === "string") return content;
  if (Object.prototype.toString.call(content) === "[object Array]") {
    return content.map(function (part) {
      if (typeof part === "string") return part;
      if (part && typeof part.text === "string") return part.text;
      return "";
    }).filter(Boolean).join("\n");
  }
  if (typeof content.text === "string") return content.text;
  return "";
}

// resultText is the text a tool gave back.
function resultText(result) {
  if (!result) return "";
  if (typeof result === "string") return result;
  if (result.content) return contentText(result.content);
  return "";
}

// errorText is the words of an error the agent reported.
function errorText(obj) {
  if (typeof obj === "string") return obj;
  if (obj.error) return errorText(obj.error);
  if (obj.message) {
    return typeof obj.message === "string" ? obj.message : contentText(obj.message.content);
  }
  return "The agent reported an error.";
}

// brief is a tool's arguments on one short line.
function brief(args) {
  if (!args) return "";
  var text = "";
  try { text = JSON.stringify(args); } catch (e) { return ""; }
  if (text.length > 200) text = text.slice(0, 200) + "...";
  return text;
}

// commandText is the command of an event as one line. The server sends it as
// a list of words.
function commandText(cmd) {
  if (!cmd) return "";
  if (typeof cmd === "string") return cmd;
  if (Object.prototype.toString.call(cmd) === "[object Array]") return cmd.join(" ");
  return String(cmd);
}

// sentText is what the operator sent, without the command the session runs.
// The server records the whole command line, base and words together, so the
// base the session was opened with is taken off the front. What is left is
// the line the operator typed.
function sentText(ev) {
  var cmd = ev && ev.command;
  var base = live && live.session ? live.session.command : null;
  if (Object.prototype.toString.call(cmd) !== "[object Array]") return commandText(cmd);
  if (Object.prototype.toString.call(base) === "[object Array]" && base.length && cmd.length >= base.length) {
    var same = true;
    for (var i = 0; i < base.length; i++) {
      if (cmd[i] !== base[i]) { same = false; break; }
    }
    if (same) return cmd.slice(base.length).join(" ");
  }
  return cmd.join(" ");
}

// isSnapshot says whether an event is the answer to a snapshot. The refs the
// operator can act on come from that answer.
function isSnapshot(ev) {
  return commandText(ev.command).toLowerCase().indexOf("snapshot") >= 0;
}

// parseRefs reads the elements a snapshot named.
function parseRefs(text) {
  var found = [];
  var seen = {};
  String(text || "").split("\n").forEach(function (line) {
    var hits = line.match(/@[A-Za-z]?[0-9]+/g);
    if (!hits) return;
    hits.forEach(function (ref) {
      if (seen[ref]) return;
      seen[ref] = true;
      var label = line.split(ref).join(" ").replace(/\s+/g, " ").trim();
      found.push({ ref: ref, label: label });
    });
  });
  return found;
}

