package main

// The session verb: a local record and an event stream for each named,
// long-lived interaction with one machine.
//
// A session is recorded, not held. stratum does not own the byte path of
// whatever runs on the machine; it records what it was asked to do and
// what came back, and a separate process reads the record and the stream
// from the config directory.
//
// One client drives a session at a time. The holder token is printed by
// `session open` and by `session take`; a client that does not hold the
// session cannot drive it, and its input is ignored.
//
// The commands:
//   session open --host NAME --kind KIND --name LABEL [--command ARG] [--ttl DURATION] [--json]
//   session list [--json]
//   session show <id> [--json]
//   session input <id> [--holder TOKEN] [--json] <arg>...
//   session watch <id> [--from SEQ] [--once] [--timeout DURATION] [--json]
//   session take <id> [--json]
//   session release <id> --holder TOKEN [--json]
//   session close <id> [--holder TOKEN] [--json]

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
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

// sessionWatchInterval is how often the watch verb looks for new events.
// The stream is a file on disk, so a poll is all a watcher needs: there
// is no connection between the process that writes the stream and the
// process that reads it.
const sessionWatchInterval = 200 * time.Millisecond

// sessionRedacted replaces the holder token in the output of the verbs
// that do not mint one.
const sessionRedacted = "[redacted]"

// runSession runs one session subcommand.
func runSession(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("session needs a subcommand: open, list, show, input, watch, take, release, close")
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
	case "watch":
		return runSessionWatch(args[1:])
	case "take":
		return runSessionTake(args[1:])
	case "release":
		return runSessionRelease(args[1:])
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
	TTL     time.Duration
	JSON    bool
}

// parseSessionOpenArgs reads `--host NAME --kind KIND --name LABEL
// [--command ARG]... [--ttl DURATION] [--json]`. A flag may be written
// as "--flag VALUE" or "--flag=VALUE", and a value that looks like a
// flag is refused. Every "--command" adds one word to the argv, so an
// argument that starts with a dash is written inline: "--command=--session".
// The first literal "--" ends the flags, and the words after it join the
// argv.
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
		case "--ttl":
			v, err := value()
			if err != nil {
				return a, err
			}
			d, err := time.ParseDuration(v)
			if err != nil {
				return a, fmt.Errorf("--ttl needs a duration, got %q", v)
			}
			if d <= 0 {
				return a, fmt.Errorf("--ttl needs a duration that is longer than zero, got %q", v)
			}
			a.TTL = d
		case "--json":
			a.JSON = true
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

// runSessionOpen records a new session and prints its id and the holder
// token that lets one client drive it.
func runSessionOpen(args []string) error {
	a, err := parseSessionOpenArgs(args)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Create(a.Kind, a.Name, a.Host, a.Command, a.TTL)
	if err != nil {
		return err
	}
	if a.JSON {
		return printSessionJSON(rec)
	}
	fmt.Println(rec.ID)
	fmt.Println(rec.Holder)
	return nil
}

// sessionArgs are the flags of one session invocation.
//
// Each verb fills in the fields it takes and leaves the rest at their
// zero value.
type sessionArgs struct {
	asJSON  bool
	holder  string
	ttl     time.Duration
	from    int64
	once    bool
	timeout time.Duration
	id      string
	argv    []string
	words   []string
}

// parseSessionArgs reads the flags of one session verb and the words
// that are not flags.
//
// The verb says which flags it takes in its own switch, so the flags a
// verb documents are the flags it accepts. A flag may be written
// "--flag VALUE" or "--flag=VALUE"; the verb asks for the value through
// the callback, so a flag that takes no value never eats the next word.
func parseSessionArgs(args []string, handle func(a *sessionArgs, name string, take func() (string, error)) (bool, error)) (sessionArgs, error) {
	var a sessionArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			a.words = append(a.words, arg)
			continue
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		consumed := false
		take := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if consumed || i+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			i++
			consumed = true
			return args[i], nil
		}
		taken, err := handle(&a, name, take)
		if err != nil {
			return a, err
		}
		if !taken {
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	return a, nil
}

// sessionIDArg reads the session id of a verb that takes one id.
//
// The id is the only word of the invocation: every flag is named, so a
// second word is a mistake and not a second argument.
func sessionIDArg(verb string, words []string) (string, error) {
	if len(words) != 1 {
		return "", fmt.Errorf("session %s needs a session id", verb)
	}
	if !session.ValidID(words[0]) {
		return "", fmt.Errorf("%q is not a session id", words[0])
	}
	return words[0], nil
}

// parseSessionInputArgs reads the session id, the flags and the input
// words of an input invocation.
//
// The id comes first. After it the flags may come, and everything that
// is not a flag is argv: the words are the input, not flags. A leading
// "--" ends the flags and is dropped.
//
// A "--json" that comes after the words is still the caller's flag: it
// is taken back out of the words, so it does not reach the command. A
// command that needs "--json" as one of its own words says so with "--".
func parseSessionInputArgs(args []string) (sessionArgs, error) {
	var a sessionArgs
	if len(args) == 0 {
		return a, fmt.Errorf("session input needs a session id")
	}
	if !session.ValidID(args[0]) {
		return a, fmt.Errorf("%q is not a session id", args[0])
	}
	a.id = args[0]
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if arg == "--" {
			a.argv = append(a.argv, rest[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") {
			// The words start here and run to the end of the line.
			a.argv = append(a.argv, rest[i:]...)
			// A trailing "--json" is the caller's flag, not a word for
			// the command, so it comes back out of the words.
			if n := len(a.argv); n > 0 && a.argv[n-1] == "--json" {
				a.asJSON = true
				a.argv = a.argv[:n-1]
			}
			break
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		switch name {
		case "--json":
			a.asJSON = true
		case "--holder":
			v := inline
			if !hasInline {
				if i+1 >= len(rest) {
					return a, fmt.Errorf("--holder needs a value")
				}
				i++
				v = rest[i]
			}
			a.holder = v
		default:
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	return a, nil
}

// runSessionList prints every session record, newest first.
func runSessionList(args []string) error {
	a, err := parseSessionArgs(args, func(a *sessionArgs, name string, take func() (string, error)) (bool, error) {
		switch name {
		case "--json":
			a.asJSON = true
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	if len(a.words) != 0 {
		return fmt.Errorf("session list takes no arguments")
	}
	store := session.New(config.Dir(""))
	records, err := store.List()
	if err != nil {
		return err
	}
	if a.asJSON {
		views := make([]session.Record, 0, len(records))
		for _, rec := range records {
			views = append(views, sessionView(rec))
		}
		return printSessionJSON(views)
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

// runSessionShow prints one session and its event stream.
func runSessionShow(args []string) error {
	a, err := parseSessionArgs(args, func(a *sessionArgs, name string, take func() (string, error)) (bool, error) {
		switch name {
		case "--json":
			a.asJSON = true
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	id, err := sessionIDArg("show", a.words)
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
	if a.asJSON {
		return printSessionJSON(session.Detail{Session: sessionView(rec), Events: events})
	}
	printSessionDetail(os.Stdout, rec, events)
	return nil
}

// runSessionInput runs the session's command with the words appended, on
// the session's machine.
//
// The input is ignored when the caller does not hold the session: the
// command does not run and nothing is written to the stream.
func runSessionInput(args []string) error {
	a, err := parseSessionInputArgs(args)
	if err != nil {
		return err
	}
	if len(a.argv) == 0 {
		return fmt.Errorf("session input needs the words to run")
	}
	store := session.New(config.Dir(""))
	rec, err := store.Get(a.id)
	if err != nil {
		return err
	}
	if rec.State == session.StateClosed {
		return fmt.Errorf("session %s is closed", a.id)
	}
	if err := session.Authorize(rec, a.holder); err != nil {
		return fmt.Errorf("%w: the input was ignored", err)
	}
	doc, err := loadValidatedDoc("")
	if err != nil {
		return err
	}
	// The session's command is the base: the words are appended to it, so
	// the same session runs the same program with different input.
	argv := append(append([]string{}, rec.Command...), a.argv...)
	res, err := apply.Exec(doc, apply.ExecOptions{
		Host:    rec.Host,
		Timeout: sessionInputTimeout,
		Command: argv,
	})
	if err != nil {
		// The command could not run. The stream says so, so a reader
		// sees the attempt and not only the silence.
		if _, aerr := store.Append(a.id, session.Event{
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
	ev, err := store.Append(a.id, session.Event{
		Type:      session.EventInput,
		Command:   argv,
		ExitCode:  &exit,
		Stdout:    res.Stdout,
		Stderr:    res.Stderr,
		Truncated: &truncated,
	})
	if err != nil {
		return err
	}
	if a.asJSON {
		// The event carries the remote's own bytes, so stdout holds the
		// JSON and nothing else.
		return printSessionJSON(ev)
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

// runSessionWatch follows the session's event stream as it grows.
//
// The stream is a file, so a second process sees what the first one
// wrote with no connection between them. The watch ends when the
// session closes, when --once has printed what is there, or when
// --timeout runs out.
func runSessionWatch(args []string) error {
	a, err := parseSessionArgs(args, func(a *sessionArgs, name string, take func() (string, error)) (bool, error) {
		switch name {
		case "--json":
			a.asJSON = true
			return true, nil
		case "--from":
			v, err := take()
			if err != nil {
				return false, err
			}
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				return false, fmt.Errorf("--from needs a sequence number, got %q", v)
			}
			a.from = n
			return true, nil
		case "--once":
			a.once = true
			return true, nil
		case "--timeout":
			v, err := take()
			if err != nil {
				return false, err
			}
			d, err := time.ParseDuration(v)
			if err != nil {
				return false, fmt.Errorf("--timeout needs a duration, got %q", v)
			}
			if d <= 0 {
				return false, fmt.Errorf("--timeout needs a duration that is longer than zero, got %q", v)
			}
			a.timeout = d
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	id, err := sessionIDArg("watch", a.words)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	watcher, err := store.Watch(id, a.from)
	if err != nil {
		return err
	}
	var deadline time.Time
	if a.timeout > 0 {
		deadline = time.Now().Add(a.timeout)
	}
	for {
		events, err := watcher.Next()
		if err != nil {
			return err
		}
		for _, ev := range events {
			if err := printSessionEvent(ev, a.asJSON); err != nil {
				return err
			}
			if ev.Type == session.EventClose {
				return nil
			}
		}
		if a.once {
			return nil
		}
		if len(events) == 0 {
			rec, err := store.Get(id)
			if err != nil {
				return err
			}
			if rec.State == session.StateClosed {
				return nil
			}
		}
		if !deadline.IsZero() && time.Now().After(deadline) {
			return fmt.Errorf("the session watch timed out after %s", a.timeout)
		}
		time.Sleep(sessionWatchInterval)
	}
}

// runSessionTake hands the session to a new holder.
//
// The token is rotated, so the client that held the session before this
// call cannot drive it any more. The new token is printed, and only the
// holder may print it.
func runSessionTake(args []string) error {
	a, err := parseSessionArgs(args, func(a *sessionArgs, name string, take func() (string, error)) (bool, error) {
		switch name {
		case "--json":
			a.asJSON = true
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	id, err := sessionIDArg("take", a.words)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Take(id)
	if err != nil {
		return err
	}
	if a.asJSON {
		return printSessionJSON(rec)
	}
	fmt.Println(rec.ID)
	fmt.Println(rec.Holder)
	return nil
}

// runSessionRelease drops the holder, so any client may drive the
// session again.
func runSessionRelease(args []string) error {
	a, err := parseSessionArgs(args, func(a *sessionArgs, name string, take func() (string, error)) (bool, error) {
		switch name {
		case "--json":
			a.asJSON = true
			return true, nil
		case "--holder":
			v, err := take()
			if err != nil {
				return false, err
			}
			a.holder = v
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	id, err := sessionIDArg("release", a.words)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Release(id, a.holder)
	if err != nil {
		return err
	}
	if a.asJSON {
		return printSessionJSON(sessionView(rec))
	}
	fmt.Println(rec.ID)
	return nil
}

// runSessionClose closes a session.
func runSessionClose(args []string) error {
	a, err := parseSessionArgs(args, func(a *sessionArgs, name string, take func() (string, error)) (bool, error) {
		switch name {
		case "--json":
			a.asJSON = true
			return true, nil
		case "--holder":
			v, err := take()
			if err != nil {
				return false, err
			}
			a.holder = v
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	id, err := sessionIDArg("close", a.words)
	if err != nil {
		return err
	}
	store := session.New(config.Dir(""))
	rec, err := store.Close(id, a.holder)
	if err != nil {
		return err
	}
	if a.asJSON {
		return printSessionJSON(sessionView(rec))
	}
	fmt.Println(rec.ID)
	return nil
}

// sessionView is a session record with the holder token masked.
//
// The token is the key that lets a client drive the session, so it is
// printed only by the verbs that mint one: open and take.
func sessionView(rec session.Record) session.Record {
	if rec.Holder != "" {
		rec.Holder = sessionRedacted
	}
	return rec
}

// printSessionJSON writes a value as indented JSON.
func printSessionJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// printSessionEvent prints one event of a stream.
//
// With --json the events are printed one JSON object per line, so a
// reader can follow the stream as it grows.
func printSessionEvent(ev session.Event, asJSON bool) error {
	if asJSON {
		b, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	}
	exit := "-"
	if ev.ExitCode != nil {
		exit = strconv.Itoa(*ev.ExitCode)
	}
	command := strings.Join(ev.Command, " ")
	if command == "" {
		command = "-"
	}
	fmt.Printf("%s\t%s\t%s\t%s\n", ev.Time, ev.Type, exit, command)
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
	fmt.Fprintf(tw, "holder\t%s\n", sessionHolderView(rec.Holder))
	fmt.Fprintf(tw, "end_reason\t%s\n", rec.EndReason)
	fmt.Fprintf(tw, "expires_at\t%s\n", rec.ExpiresAt)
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

// sessionHolderView names the holder of a session without naming its
// token.
func sessionHolderView(holder string) string {
	if holder == "" {
		return "-"
	}
	return sessionRedacted
}

// sessionKindList names the kinds a session may have.
func sessionKindList() string {
	names := make([]string, 0, len(session.Kinds))
	for _, k := range session.Kinds {
		names = append(names, string(k))
	}
	return strings.Join(names, ", ")
}
