package webui

// The agent conversation.
//
// An agent session is a conversation, not a long-lived program: the
// operator sends a message, the agent runs one turn on the machine, and
// the answer comes back as plain text. These checks pin the two halves
// of that: the turn line the machine runs, and the transcript the
// operator sees.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// fakeRunner answers with a canned line, so the tests never call a
// model.
type fakeRunner struct{ piRunner }

func (fakeRunner) turnLine(sessionID, message string) string {
	return `printf '%s\n' '{"type":"message_end","message":{"role":"assistant",` +
		`"content":[{"type":"text","text":"OK"}]}}'`
}

// toolRunner answers with one tool call, what the tool printed, and then
// the answer, so the transcript can be checked end to end.
type toolRunner struct{ piRunner }

func (toolRunner) turnLine(sessionID, message string) string {
	return `printf '%s\n' ` +
		`'{"type":"tool_execution_start","toolCallId":"c1","toolName":"bash",` +
		`"args":{"command":"echo stratum-tool-probe"}}' ` +
		`'{"type":"tool_execution_end","toolCallId":"c1","toolName":"bash",` +
		`"result":{"content":[{"type":"text","text":"stratum-tool-probe\n"}]},"isError":false}' ` +
		`'{"type":"message_end","message":{"role":"assistant",` +
		`"content":[{"type":"text","text":"OK"}]}}'`
}

// agentFixture writes a fleet whose machine carries one agent, so a
// session of kind agent can be opened against it.
func agentFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("STRATUM_KIT_DIR", "")
	t.Setenv("STRATUM_USER_HOME", t.TempDir())

	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("config.toml", `
[kit]
version = 1

[origins.here]
type = "local"
lifecycle = "adopted"

[machines.laptop]
origin = "here"
components = ["fakeagent"]
default_agent = "fakeagent"
`)

	write("auth.json", `{"origins":{}}`)

	write("origins/local/origin.toml", `
name = "local"
description = "The operator's own machine."
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["exists", "list", "exec", "info"]
`)

	write("origins/local/origin.sh", `#!/usr/bin/env bash
set -euo pipefail
verb="${1:-}"; shift || true
case "$verb" in
  list) echo "laptop" ;;
  exists) exit 0 ;;
  info) echo "name: laptop"; echo "type: local" ;;
  exec)
    shift || true
    [ "${1:-}" = "--" ] && shift || true
    exec "$@"
    ;;
  *) exit 2 ;;
esac
`)

	write("components/fakeagent/component.toml", `
name = "fakeagent"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"

[agent]
cli = "fake"
config_dir = "~/.fake/agent"
capabilities = ["route"]
route = "fake route {group}"
`)

	return dir
}

// newAgentManager opens a manager over the agent fixture.
func newAgentManager(t *testing.T) *Manager {
	t.Helper()
	doc, err := config.Load(agentFixture(t))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return NewManager(doc, time.Minute)
}

// waitFor waits for an event of the given type and returns the
// transcript so far.
func waitFor(t *testing.T, s *session, kind string) []Event {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, e := range s.history() {
			if e.Type == kind {
				return s.history()
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the session never produced a %q event", kind)
	return nil
}

// waitForControl waits for the session to be held by the given one.
func waitForControl(t *testing.T, s *session, want string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if s.snapshot().Control == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the session is still held by %q, want %q", s.snapshot().Control, want)
}

// TestPiReplyReadsTheAssistantAnswer: the answer is the message_end
// event whose message carries the assistant role. Everything else on the
// line is the agent's machinery, not the answer.
func TestPiReplyReadsTheAssistantAnswer(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
		ok   bool
	}{
		{
			name: "the assistant message end",
			line: `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"OK"}]}}`,
			want: "OK", ok: true,
		},
		{
			name: "several text parts",
			line: `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"a"},{"type":"text","text":"b"}]}}`,
			want: "ab", ok: true,
		},
		{
			name: "a message start is not the answer",
			line: `{"type":"message_start","message":{"role":"assistant","content":[]}}`,
		},
		{
			name: "the system message is not the answer",
			line: `{"type":"message_end","message":{"role":"system","content":[{"type":"text","text":"You are a coding assistant"}]}}`,
		},
		{
			name: "not json at all",
			line: "not json",
		},
		{
			name: "an empty answer is no answer",
			line: `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"  "}]}}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := piRunner{}.reply([]byte(c.line))
			if ok != c.ok {
				t.Fatalf("reply: ok = %v, want %v (text %q)", ok, c.ok, got)
			}
			if got != c.want {
				t.Fatalf("reply: text = %q, want %q", got, c.want)
			}
		})
	}
}

// TestTheAgentTurnRunsHeadless: the turn must be a plain print-mode run
// of the agent CLI. A pty or a TUI would put escape codes on the page
// instead of the answer.
func TestTheAgentTurnRunsHeadless(t *testing.T) {
	line := agentTurn(piRunner{}, "sess1", "hello there")
	for _, want := range []string{"--mode json", "--print", "--session-id 'stratum-sess1'", "'hello there'"} {
		if !strings.Contains(line, want) {
			t.Errorf("the turn line is missing %q: %s", want, line)
		}
	}
	for _, unwanted := range []string{"script ", "-t ", "--tty"} {
		if strings.Contains(line, unwanted) {
			t.Errorf("the turn line must not carry %q: %s", unwanted, line)
		}
	}
}

// TestTheTurnFindsTheAgentOnPath: a plain shell has no ~/.local/bin on
// its PATH, so the turn puts it back.
func TestTheTurnFindsTheAgentOnPath(t *testing.T) {
	line := agentTurn(piRunner{}, "sess1", "hello")
	if !strings.Contains(line, `$HOME/.local/bin`) {
		t.Errorf("the turn line must put the agent's bin directory on PATH: %s", line)
	}
}

// TestAnAgentSessionIsAConversation: an agent session takes messages,
// not bytes, and the agent holds the conversation until the operator
// writes.
func TestAnAgentSessionIsAConversation(t *testing.T) {
	agentRunners["fake"] = fakeRunner{}
	defer delete(agentRunners, "fake")

	m := newAgentManager(t)
	snap, err := m.Start(KindAgent, "laptop")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if snap.InputMode != "lines" {
		t.Errorf("input mode = %q, want %q", snap.InputMode, "lines")
	}
	if snap.Control != ControlAgent {
		t.Errorf("control = %q, want %q", snap.Control, ControlAgent)
	}
	if snap.Kind != KindAgent {
		t.Errorf("kind = %q, want %q", snap.Kind, KindAgent)
	}

	s := m.sessions[snap.ID]
	if err := s.write("hello\n"); err != nil {
		t.Fatalf("write: %v", err)
	}

	events := waitFor(t, s, "reply")
	if events[len(events)-1].Text != "OK" {
		t.Errorf("the answer is %q, want %q", events[len(events)-1].Text, "OK")
	}
	var sawSay bool
	for _, e := range events {
		if e.Type == "say" && e.Text == "hello" {
			sawSay = true
		}
	}
	if !sawSay {
		t.Errorf("the operator's message is missing from the transcript: %v", events)
	}

	// The turn is over, so the conversation is the agent's again.
	waitForControl(t, s, ControlAgent)
}

// TestOneTurnAtATime: two messages in flight would have the agent
// writing to one session file at once.
func TestOneTurnAtATime(t *testing.T) {
	agentRunners["fake"] = fakeRunner{}
	defer delete(agentRunners, "fake")

	m := newAgentManager(t)
	snap, err := m.Start(KindAgent, "laptop")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	s := m.sessions[snap.ID]
	if err := s.write("first\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := s.write("second\n"); err == nil {
		t.Fatal("a second message while the agent is answering must be refused")
	}
	waitFor(t, s, "reply")
}

// TestTheTranscriptShowsTheToolCalls: the operator must see which tool
// the agent ran and what the tool printed, not only the answer.
func TestTheTranscriptShowsTheToolCalls(t *testing.T) {
	agentRunners["fake"] = toolRunner{}
	defer delete(agentRunners, "fake")

	m := newAgentManager(t)
	snap, err := m.Start(KindAgent, "laptop")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	s := m.sessions[snap.ID]
	if err := s.write("run the probe\n"); err != nil {
		t.Fatalf("write: %v", err)
	}

	events := waitFor(t, s, "tool_output")

	var call, out string
	for _, e := range events {
		switch e.Type {
		case "tool_call":
			call = e.Text
		case "tool_output":
			out = e.Text
		}
	}
	if !strings.Contains(call, "bash") || !strings.Contains(call, "stratum-tool-probe") {
		t.Errorf("the tool call is %q, want the tool name and its arguments", call)
	}
	if !strings.Contains(out, "stratum-tool-probe") {
		t.Errorf("the tool output is %q, want what the tool printed", out)
	}
}

// TestAFailedToolCallSaysSo: a tool that failed must not look like one
// that worked.
func TestAFailedToolCallSaysSo(t *testing.T) {
	call, ok := piRunner{}.tool([]byte(`{"type":"tool_execution_end","toolName":"bash",` +
		`"result":{"content":[{"type":"text","text":"boom"}]},"isError":true}`))
	if !ok {
		t.Fatal("a tool_execution_end line must be read as a tool call")
	}
	if !call.Failed {
		t.Error("the tool call must be marked as failed")
	}
	kind, text := toolEvent(call)
	if kind != "tool_output" {
		t.Errorf("event kind = %q, want %q", kind, "tool_output")
	}
	if !strings.Contains(text, "failed") {
		t.Errorf("the output is %q, want it to say the tool failed", text)
	}
}

// failingRunner answers and then exits badly, so the turn carries both
// an answer and a failure.
type failingRunner struct{ piRunner }

func (failingRunner) turnLine(sessionID, message string) string {
	return `printf '%s\n' '{"type":"message_end","message":{"role":"assistant",` +
		`"content":[{"type":"text","text":"OK"}]}}'; exit 3`
}

// TestAFailedTurnAfterTheAnswerIsTold: an agent that answered and then
// failed must not look like one that answered cleanly.
func TestAFailedTurnAfterTheAnswerIsTold(t *testing.T) {
	agentRunners["fake"] = failingRunner{}
	defer delete(agentRunners, "fake")

	m := newAgentManager(t)
	snap, err := m.Start(KindAgent, "laptop")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	s := m.sessions[snap.ID]
	if err := s.write("hello\n"); err != nil {
		t.Fatalf("write: %v", err)
	}

	deadline := time.Now().Add(10 * time.Second)
	var notes []string
	for time.Now().Before(deadline) {
		notes = nil
		for _, e := range s.history() {
			if e.Type == "note" {
				notes = append(notes, e.Text)
			}
		}
		for _, n := range notes {
			if strings.Contains(n, "ended with an error") {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the turn never said it ended with an error, notes: %v", notes)
}
