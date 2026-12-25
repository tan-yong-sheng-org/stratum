package webui

// Talking to an agent.
//
// A terminal session is a process on a machine with its pipes open: the
// operator types bytes and the machine echoes them back. An agent session
// is a conversation: the operator sends a message, the agent on the
// machine answers, and the answer comes back as plain text.
//
// The agent CLI on the machine decides how a turn runs. pi can run one
// turn headless and print the answer as JSON on stdout. An agent that
// cannot do that has no conversation here yet, and the surface says so
// instead of showing a screenful of escape codes.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

// agentRunner is one agent CLI the surface can hold a conversation with.
type agentRunner interface {
	// turnLine builds the shell line that runs one turn on the machine.
	turnLine(sessionID, message string) string
	// reply pulls the agent's plain text out of one line of output.
	// It reports false when the line carries no answer.
	reply(line []byte) (string, bool)
	// tool pulls one tool call out of one line of output. It reports
	// false when the line carries no tool call.
	tool(line []byte) (toolCall, bool)
}

// agentRunners are the agent CLIs the surface can talk to.
//
// The key is the CLI the agent component declares, not the component
// name: that is what runs on the machine.
var agentRunners = map[string]agentRunner{
	"pi": piRunner{},
}

// runnerFor returns the runner for an agent CLI, or an error that says
// plainly what is missing.
func runnerFor(cli string) (agentRunner, error) {
	if r, ok := agentRunners[cli]; ok {
		return r, nil
	}
	return nil, fmt.Errorf("the agent %q has no text mode yet, so the surface cannot show a readable conversation with it", cli)
}

// piRunner talks to the pi CLI.
//
// pi --mode json prints one JSON object per line. The answer is the
// message_end event whose message carries the assistant role. The session
// id keeps the conversation on the machine: every turn of one session
// carries the same id, so the agent remembers what was said.
type piRunner struct{}

func (piRunner) turnLine(sessionID, message string) string {
	return "pi --mode json --print --session-id " +
		shellQuote("stratum-"+sessionID) + " " + shellQuote(message)
}

// agentTurn is the shell line that runs one turn of the conversation.
//
// The agent CLI usually lives in the operator's own bin directory,
// which a plain `bash -c` does not have on its PATH: the turn would
// fail with "command not found" and the operator would see an agent
// that never answers. The line puts those directories back before the
// CLI runs.
func agentTurn(runner agentRunner, sessionID, message string) string {
	return `export PATH="$HOME/.local/bin:$HOME/bin:$PATH"; ` +
		runner.turnLine(sessionID, message)
}

func (piRunner) reply(line []byte) (string, bool) {
	var ev struct {
		Type    string `json:"type"`
		Message struct {
			Role    string `json:"role"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(line, &ev); err != nil {
		return "", false
	}
	if ev.Type != "message_end" || ev.Message.Role != "assistant" {
		return "", false
	}
	var b strings.Builder
	for _, c := range ev.Message.Content {
		if c.Type == "text" {
			b.WriteString(c.Text)
		}
	}
	text := b.String()
	if strings.TrimSpace(text) == "" {
		return "", false
	}
	return text, true
}

// The two halves of one tool call. The agent announces the tool and what
// it was given, then reports what the tool printed.
const (
	toolStart = "start"
	toolEnd   = "end"
)

// toolCall is one tool the agent ran on the machine.
type toolCall struct {
	// Phase is toolStart or toolEnd.
	Phase string
	// Name is the tool the agent called, for example bash.
	Name string
	// Args is what the tool was given, as the agent wrote it.
	Args string
	// Output is what the tool printed.
	Output string
	// Failed says the tool reported an error.
	Failed bool
}

// tool reads one tool call out of one line of pi's output.
//
// pi announces a tool with tool_execution_start, which carries the tool
// name and its arguments, and closes the call with tool_execution_end,
// which carries what the tool printed and whether it failed. The two
// halves are separate lines, so each line is read on its own.
func (piRunner) tool(line []byte) (toolCall, bool) {
	var ev struct {
		Type     string          `json:"type"`
		ToolName string          `json:"toolName"`
		Args     json.RawMessage `json:"args"`
		Result   struct {
			Content []toolContent `json:"content"`
		} `json:"result"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(line, &ev); err != nil {
		return toolCall{}, false
	}
	switch ev.Type {
	case "tool_execution_start":
		if ev.ToolName == "" {
			return toolCall{}, false
		}
		return toolCall{Phase: toolStart, Name: ev.ToolName, Args: compactArgs(ev.Args)}, true
	case "tool_execution_end":
		return toolCall{Phase: toolEnd, Name: ev.ToolName, Output: toolOutput(ev.Result.Content), Failed: ev.IsError}, true
	}
	return toolCall{}, false
}

// compactArgs renders the arguments of a tool call as one line of JSON.
// The agent can pass any shape, so the bytes are kept as they came.
func compactArgs(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return string(raw)
	}
	return buf.String()
}

// toolContent is one piece of what a tool printed.
type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// toolOutput joins the text the tool printed.
func toolOutput(content []toolContent) string {
	var b strings.Builder
	for _, c := range content {
		if c.Type != "text" {
			continue
		}
		b.WriteString(c.Text)
	}
	return b.String()
}

// turnEvent is one thing an agent turn produced: the answer, or a tool
// call and what it printed.
type turnEvent struct {
	kind string
	text string
}

// toolEvent turns one tool call into the line the operator reads.
func toolEvent(call toolCall) (string, string) {
	switch call.Phase {
	case toolStart:
		if call.Args == "" {
			return "tool_call", call.Name
		}
		return "tool_call", call.Name + " " + call.Args
	case toolEnd:
		body := strings.TrimRight(call.Output, "\n")
		if body == "" {
			body = "no output"
		}
		if call.Failed {
			if call.Name == "" {
				return "tool_output", "failed: " + body
			}
			return "tool_output", call.Name + " failed: " + body
		}
		if call.Name == "" {
			return "tool_output", body
		}
		return "tool_output", call.Name + ": " + body
	}
	return "", ""
}

// maxToolBytes bounds one tool event.
//
// A tool can print megabytes. The transcript keeps the head of the
// output and says that the rest was cut, so one tool call cannot fill
// the whole log.
const maxToolBytes = 64 * 1024

// clipText keeps the head of a text that is too long and says that the
// rest was cut. It never leaves half a character behind.
func clipText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := text[:limit]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut + "\n... (cut)"
}

// runAgentTurn sends one message to the agent on the machine and puts the
// answer in the transcript.
//
// The turn runs in the background. The operator's message is in the
// transcript before the turn starts, and the answer lands when the agent
// finishes.
func (m *Manager) runAgentTurn(s *session, runner agentRunner, message string) {
	m.mu.Lock()
	doc := m.doc
	m.mu.Unlock()

	line := agentTurn(runner, s.ID, message)
	cmd, err := apply.Stream(doc, s.Machine, "bash", "-c", line)
	if err != nil {
		s.emit("note", "The agent could not be started: "+err.Error())
		s.endTurn()
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.emit("note", "The agent could not be started: "+err.Error())
		s.endTurn()
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		s.emit("note", "The agent could not be started: "+err.Error())
		s.endTurn()
		return
	}
	// The turn belongs to the session: ending the session ends the turn,
	// and a turn that hangs is stopped rather than left running. It is
	// registered before the process starts, so a session that ends in
	// between still reaches the process.
	s.setTurnCmd(cmd)
	if err := cmd.Start(); err != nil {
		s.setTurnCmd(nil)
		s.emit("note", "The agent could not be started: "+err.Error())
		s.endTurn()
		return
	}

	events := make(chan turnEvent, 32)
	go func() {
		defer close(events)
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
		for sc.Scan() {
			if call, ok := runner.tool(sc.Bytes()); ok {
				kind, text := toolEvent(call)
				if text != "" {
					events <- turnEvent{kind: kind, text: clipText(text, maxToolBytes)}
				}
				continue
			}
			if text, ok := runner.reply(sc.Bytes()); ok {
				events <- turnEvent{kind: "reply", text: text}
			}
		}
	}()

	var mu sync.Mutex
	var errText strings.Builder
	go func() {
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 0, 64*1024), 256*1024)
		for sc.Scan() {
			mu.Lock()
			if errText.Len() < maxAgentNoise {
				errText.WriteString(sc.Text())
				errText.WriteString("\n")
			}
			mu.Unlock()
		}
	}()

	timer := time.AfterFunc(agentTurnTimeout, func() {
		s.emit("note", "The agent did not answer within "+agentTurnTimeout.String()+". The turn was stopped.")
		killCmd(cmd)
	})
	defer func() {
		timer.Stop()
		s.setTurnCmd(nil)
	}()

	said := false
	for ev := range events {
		if ev.kind == "reply" {
			said = true
		}
		s.emit(ev.kind, ev.text)
	}
	waitErr := cmd.Wait()

	mu.Lock()
	noise := strings.TrimSpace(errText.String())
	mu.Unlock()

	switch {
	case waitErr != nil && !said:
		s.emit("note", "The agent did not answer: "+waitErr.Error())
	case said && waitErr != nil:
		// The agent answered, but the turn ended badly. The answer may
		// be cut short, so the operator is told.
		s.emit("note", "The agent turn ended with an error: "+waitErr.Error())
	case said:
		// The agent answered. Nothing more to say.
	default:
		s.emit("note", "The agent did not answer. "+noise)
	}
	s.endTurn()
}
