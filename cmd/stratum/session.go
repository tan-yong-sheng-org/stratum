package main

// The session verb: a local record and an event stream for each named,
// long-lived interaction with one machine.
//
// A session is recorded, not held. stratum does not own the byte path of
// whatever runs on the machine; it records what it was asked to do and
// what came back, and a separate process reads the record and the stream
// from the config directory.
//
// The commands:
//   session open --host NAME --kind KIND --name LABEL [--command ARG]
//   session list [--json]
//   session show <id> [--json]
//   session input <id> <arg>...
//   session close <id>

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
)

// sessionInputTimeout bounds one input command. The same limit the
// exec verb uses by default: an input that never comes back is not a
// session the operator can steer.
const sessionInputTimeout = 120 * time.Second

// runSession runs one session subcommand.
func runSession(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("session needs a subcommand: open, list, show, input, close")
	}
	switch args[0] {
	case "open":
		return runSessionOpen(args[1:])
	case "list":
		return runSessionList(args[1:])
	case "show":
		return runSessionShow(args[1:])
	case "input":
		return runSessionInput(args[1:])
	case "close":
		return runSessionClose(args[1:])
	default:
		return fmt.Errorf("unknown session subcommand %q", args[0])
	}
}

// sessionOpenArgs is one parsed `stratum session open` invocation.
type sessionOpenArgs struct {
	Host    string
	Kind    session.Kind
	Name    string
	Command []string
}

// parseSessionOpenArgs reads `--host NAME --kind KIND --name LABEL
// [--command ARG]...`. A flag may be written as "--flag VALUE" or
// "--flag=VALUE", and a value that looks like a flag is refused. Every
// "--command" adds one word to the argv, so an argument that starts with
// a dash is written inline: "--command=--session". The first literal "--"
// ends the flags, and the words after it join the argv.
func parseSessionOpenArgs(args []string) (sessionOpenArgs, error) {
	var a sessionOpenArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			a.Command = append(a.Command, args[i+1:]...)
			break
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return "", fmt.Errorf("%s needs a value", name)
			}
			i++
			return args[i], nil
		}
		switch name {
		case "--host":
			v, err := value()
			if err != nil {
				return a, err
			}
			if v == "" {
				return a, fmt.Errorf("--host needs a machine name")
			}
			a.Host = v
		case "--kind":
			v, err := value()
			if err != nil {
				return a, err
			}
			if !session.ValidKind(session.Kind(v)) {
				return a, fmt.Errorf("--kind needs one of %s, got %q", sessionKindList(), v)
			}
			a.Kind = session.Kind(v)
		case "--name":
			v, err := value()
			if err != nil {
				return a, err
			}
			if v == "" {
				return a, fmt.Errorf("--name needs a label")
			}
			a.Name = v
		case "--command":
			v, err := value()
			if err != nil {
				return a, err
			}
			if v == "" {
				return a, fmt.Errorf("--command needs a value")
			}
			a.Command = append(a.Command, v)
		default:
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	if a.Host == "" {
		return a, fmt.Errorf("session open needs --host NAME")
	}
	if a.Kind == "" {
		return a, fmt.Errorf("session open needs --kind KIND")
	}
	if a.Name == "" {
		return a, fmt.Errorf("session open needs --name LABEL")
	}
	return a, nil
}

// runSessionOpen records a new session and prints its id.
func runSessionOpen(args []string) error {
	a, err := parseSessionOpenArgs(args)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Create(a.Kind, a.Name, a.Host, a.Command)
	if err != nil {
		return err
	}
	fmt.Println(rec.ID)
	return nil
}

// runSessionList prints every session record, newest first.
func runSessionList(args []string) error {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		default:
			return fmt.Errorf("unexpected argument %q", arg)
		}
	}
	store := session.New(config.Dir(""))
	records, err := store.List()
	if err != nil {
		return err
	}
	if asJSON {
		b, err := json.MarshalIndent(records, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	}
	if len(records) == 0 {
		fmt.Println("no sessions")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tKIND\tNAME\tHOST\tSTATE\tCREATED\tUPDATED")
	for _, rec := range records {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			rec.ID, rec.Kind, rec.Name, rec.Host, rec.State, rec.CreatedAt, rec.UpdatedAt)
	}
	return w.Flush()
}

// parseSessionIDArgs reads the session id of a show or close
// invocation. The id is the only argument.
func parseSessionIDArgs(verb string, args []string) (string, error) {
	id := ""
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, "-"):
			return "", fmt.Errorf("unexpected argument %q", arg)
		case id == "":
			id = arg
		default:
			return "", fmt.Errorf("unexpected argument %q", arg)
		}
	}
	if id == "" {
		return "", fmt.Errorf("session %s needs a session id", verb)
	}
	if !session.ValidID(id) {
		return "", fmt.Errorf("%q is not a session id", id)
	}
	return id, nil
}

// parseSessionInputArgs reads the session id and the input words of an
// input invocation.
//
// Everything after the id is argv, even when it starts with a dash: the
// words are the input, not flags. A leading "--" is the separator and is
// dropped.
func parseSessionInputArgs(args []string) (string, []string, error) {
	if len(args) == 0 {
		return "", nil, fmt.Errorf("session input needs a session id")
	}
	id := args[0]
	if !session.ValidID(id) {
		return "", nil, fmt.Errorf("%q is not a session id", id)
	}
	rest := args[1:]
	if len(rest) > 0 && rest[0] == "--" {
		rest = rest[1:]
	}
	return id, rest, nil
}

// runSessionShow prints one session and its event stream.
func runSessionShow(args []string) error {
	asJSON := false
	rest := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--json" {
			asJSON = true
			continue
		}
		rest = append(rest, arg)
	}
	id, err := parseSessionIDArgs("show", rest)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Get(id)
	if err != nil {
		return err
	}
	events, err := store.Events(id)
	if err != nil {
		return err
	}
	if asJSON {
		b, err := json.MarshalIndent(session.Detail{Session: rec, Events: events}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	}
	printSessionDetail(os.Stdout, rec, events)
	return nil
}

// runSessionInput sends input to a session and records what came back.
//
// The argv is the record's command with the given words appended, run on
// the record's host through the exec path.
func runSessionInput(args []string) error {
	id, rest, err := parseSessionInputArgs(args)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Get(id)
	if err != nil {
		return err
	}
	if rec.State == session.StateClosed {
		return fmt.Errorf("session %s is closed", id)
	}
	argv := append(append([]string{}, rec.Command...), rest...)
	if len(argv) == 0 {
		return fmt.Errorf("session %s has no command to run", id)
	}
	doc, err := loadValidatedDoc("")
	if err != nil {
		return err
	}
	res, err := apply.Exec(doc, apply.ExecOptions{
		Host:    rec.Host,
		Timeout: sessionInputTimeout,
		Command: argv,
	})
	if err != nil {
		// The command could not run. The stream says so, so a reader
		// sees the attempt and not only the silence.
		if _, aerr := store.Append(id, session.Event{
			Type:    session.EventError,
			Command: argv,
			Stderr:  err.Error(),
		}); aerr != nil {
			return aerr
		}
		return err
	}
	exit := res.ExitCode
	truncated := res.Truncated
	if _, err := store.Append(id, session.Event{
		Type:      session.EventInput,
		Command:   argv,
		ExitCode:  &exit,
		Stdout:    res.Stdout,
		Stderr:    res.Stderr,
		Truncated: &truncated,
	}); err != nil {
		return err
	}
	// The remote's own bytes go to the matching streams, so the operator
	// sees what the session printed.
	if _, err := os.Stdout.WriteString(res.Stdout); err != nil {
		return fmt.Errorf("write the remote stdout: %w", err)
	}
	if _, err := os.Stderr.WriteString(res.Stderr); err != nil {
		return fmt.Errorf("write the remote stderr: %w", err)
	}
	return execOutcome(rec.Host, sessionInputTimeout, res)
}

// runSessionClose closes a session.
func runSessionClose(args []string) error {
	id, err := parseSessionIDArgs("close", args)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Close(id)
	if err != nil {
		return err
	}
	fmt.Println(rec.ID)
	return nil
}

// printSessionDetail prints one session and its events as text.
func printSessionDetail(w *os.File, rec session.Record, events []session.Event) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "id\t%s\n", rec.ID)
	fmt.Fprintf(tw, "kind\t%s\n", rec.Kind)
	fmt.Fprintf(tw, "name\t%s\n", rec.Name)
	fmt.Fprintf(tw, "host\t%s\n", rec.Host)
	fmt.Fprintf(tw, "state\t%s\n", rec.State)
	fmt.Fprintf(tw, "command\t%s\n", strings.Join(rec.Command, " "))
	fmt.Fprintf(tw, "created\t%s\n", rec.CreatedAt)
	fmt.Fprintf(tw, "updated\t%s\n", rec.UpdatedAt)
	tw.Flush()
	if len(events) == 0 {
		return
	}
	fmt.Fprintln(w, "\nevents")
	ew := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(ew, "TIME\tTYPE\tEXIT\tCOMMAND")
	for _, ev := range events {
		exit := "-"
		if ev.ExitCode != nil {
			exit = fmt.Sprintf("%d", *ev.ExitCode)
		}
		command := strings.Join(ev.Command, " ")
		if command == "" {
			command = "-"
		}
		fmt.Fprintf(ew, "%s\t%s\t%s\t%s\n", ev.Time, ev.Type, exit, command)
	}
	ew.Flush()
}

// sessionKindList names the kinds a session may have.
func sessionKindList() string {
	names := make([]string, 0, len(session.Kinds))
	for _, k := range session.Kinds {
		names = append(names, string(k))
	}
	return strings.Join(names, ", ")
}
