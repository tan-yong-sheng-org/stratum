// Package sessionrun runs one session's command with input appended.
//
// The CLI and the web surface both drive sessions, and they must drive them
// the same way: the same base command, the same machine, the same checks,
// the same event stream. So the work lives here once, and both callers use
// it.
package sessionrun

import (
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
)

// Timeout bounds one run of a session's command.
const Timeout = 120 * time.Second

// AgentOutputCap is how many bytes of an agent session's output are kept.
//
// An agent writes a whole tool catalog before its first reply, so the
// reply sits far past the default capture window. Keeping more of the
// stream is the difference between showing the reply and showing only
// the catalog.
//
// Terminal and browser sessions keep the default window: their output is
// short and meant to be read whole.
const AgentOutputCap = 4 * 1024 * 1024

// DefaultCommand is the command a kind of session runs when the operator
// names none.
//
// The words the operator types are appended to it, so one session runs one
// program with different input each time. A kind with no default command has
// no way to run yet, and the caller says so rather than opening a session
// that could never work.
//
// The CLI and the web surface both open sessions, so the default lives here
// once: a session opened in one runs the same program as a session opened in
// the other.
func DefaultCommand(kind session.Kind) ([]string, bool) {
	switch kind {
	case session.KindTerminal:
		return []string{"bash", "-lc"}, true
	case session.KindBrowser:
		return []string{"agent-device", "--platform", "web"}, true
	case session.KindAgent:
		return []string{"pi", "--mode", "json", "-p"}, true
	}
	return nil, false
}

// inputArgs is the argv the operator's input adds to a session's command.
//
// A terminal session runs a shell line and an agent session takes a
// message, so the words the caller passes are one line: they are joined.
// A browser session takes a command and its arguments, so its words stay
// apart.
//
// The CLI and the web surface both send input this way, and the rule lives
// here so they send the same thing.
func inputArgs(kind session.Kind, words []string) []string {
	switch kind {
	case session.KindTerminal, session.KindAgent:
		if len(words) == 0 {
			return nil
		}
		return []string{strings.Join(words, " ")}
	}
	return words
}

// Outcome is what one run of a session's command produced.
type Outcome struct {
	// Event is the event written to the session's stream.
	Event session.Event
	// Exec is what the machine said.
	Exec apply.ExecResult
	// Host is the machine the command ran on.
	Host string
}

// Run runs the session's base command with words appended, on the session's
// machine, and writes the outcome to the session's event stream.
//
// The input is ignored when the caller does not hold the session: the
// command does not run and nothing is written to the stream.
func Run(store *session.Store, doc *config.Doc, id, holder string, words []string) (Outcome, error) {
	rec, err := store.Get(id)
	if err != nil {
		return Outcome{}, err
	}
	if rec.State == session.StateClosed {
		return Outcome{}, fmt.Errorf("session %s is closed", id)
	}
	if err := session.Authorize(rec, holder); err != nil {
		return Outcome{}, fmt.Errorf("%w: the input was ignored", err)
	}
	// The session's command is the base: the input is appended to it, so
	// the same session runs the same program with different input.
	argv := append(append([]string{}, rec.Command...), inputArgs(rec.Kind, words)...)
	opts := apply.ExecOptions{
		Host:    rec.Host,
		Timeout: Timeout,
		Command: argv,
	}
	if rec.Kind == session.KindAgent {
		cap := AgentOutputCap
		opts.StdoutCap = &cap
	}
	res, err := apply.Exec(doc, opts)
	if err != nil {
		// The command could not run. The stream says so, so a reader
		// sees the attempt and not only the silence.
		ev, aerr := store.Append(id, session.Event{
			Type:    session.EventError,
			Command: argv,
			Stderr:  err.Error(),
		})
		if aerr != nil {
			return Outcome{Event: ev, Exec: res, Host: rec.Host}, aerr
		}
		return Outcome{Event: ev, Exec: res, Host: rec.Host}, err
	}
	exit := res.ExitCode
	truncated := res.Truncated
	ev, err := store.Append(id, session.Event{
		Type:      session.EventInput,
		Command:   argv,
		ExitCode:  &exit,
		Stdout:    res.Stdout,
		Stderr:    res.Stderr,
		Truncated: &truncated,
	})
	if err != nil {
		return Outcome{Exec: res, Host: rec.Host}, err
	}
	return Outcome{Event: ev, Exec: res, Host: rec.Host}, nil
}
