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
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

// agentRunner is one agent CLI the surface can hold a conversation with.
type agentRunner interface {
	// turnLine builds the shell line that runs one turn on the machine.
	turnLine(sessionID, message string) string
	// reply pulls the agent's plain text out of one line of output.
	// It reports false when the line carries no answer.
	reply(line []byte) (string, bool)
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
	if err := cmd.Start(); err != nil {
		s.emit("note", "The agent could not be started: "+err.Error())
		s.endTurn()
		return
	}

	replies := make(chan string, 32)
	go func() {
		defer close(replies)
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
		for sc.Scan() {
			if text, ok := runner.reply(sc.Bytes()); ok {
				replies <- text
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

	// The turn belongs to the session: ending the session ends the turn,
	// and a turn that hangs is stopped rather than left running.
	s.setTurnCmd(cmd)
	timer := time.AfterFunc(agentTurnTimeout, func() {
		s.emit("note", "The agent did not answer within "+agentTurnTimeout.String()+". The turn was stopped.")
		killCmd(cmd)
	})
	defer func() {
		timer.Stop()
		s.setTurnCmd(nil)
	}()

	said := false
	for text := range replies {
		said = true
		s.emit("reply", text)
	}
	waitErr := cmd.Wait()

	mu.Lock()
	noise := strings.TrimSpace(errText.String())
	mu.Unlock()

	switch {
	case said:
		// The agent answered. Nothing more to say.
	case waitErr != nil:
		s.emit("note", "The agent did not answer: "+waitErr.Error())
	default:
		s.emit("note", "The agent did not answer. "+noise)
	}
	s.endTurn()
}
