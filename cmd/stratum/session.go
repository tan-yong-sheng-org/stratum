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
	"strings"
	"time"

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
// is not a flag is argv: the words are the input, not flags.
//
// The caller's flags are the caller's wherever they come. A "--holder"
// or a "--json" that comes after the words is still the caller's flag:
// it is taken back out of the words, so it never reaches the command by
// accident. A "--" ends the caller's flags and hands the rest of the
// line to the command, so a command that needs "--json" or "--holder" as
// one of its own words says so with "--".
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
	var words []string
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if arg == "--" {
			// The separator ends the caller's flags: the rest of the
			// line is the command's own, flags and all.
			a.argv = append(words, rest[i+1:]...)
			return a, nil
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		switch name {
		case "--json":
			a.asJSON = true
			continue
		case "--holder":
			v := inline
			if !hasInline {
				if i+1 >= len(rest) || strings.HasPrefix(rest[i+1], "-") {
					return a, fmt.Errorf("--holder needs a value")
				}
				i++
				v = rest[i]
			}
			a.holder = v
			continue
		}
		if strings.HasPrefix(arg, "-") && len(words) == 0 {
			// An unknown flag before the words is a mistake: the words
			// have not started, so this is not one of them.
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
		// Everything else is a word for the command, flag or not: a
		// command that takes "-l" needs it.
		words = append(words, arg)
	}
	a.argv = words
	return a, nil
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
