package main

// The session verbs that drive a session and follow its event stream:
// input and watch.

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/sessionrun"
)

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
	doc, err := loadValidatedDoc("")
	if err != nil {
		return err
	}
	// The session's command is the base: the words are appended to it, so
	// the same session runs the same program with different input. The web
	// surface runs a session the same way, through the same call.
	out, err := sessionrun.Run(store, doc, a.id, a.holder, a.argv)
	if err != nil {
		return err
	}
	if a.asJSON {
		// The event carries the remote's own bytes, so stdout holds the
		// JSON and nothing else.
		return printSessionJSON(out.Event)
	}
	// The remote's own bytes go to the matching streams, so the operator
	// sees what the session printed.
	if _, err := os.Stdout.WriteString(out.Exec.Stdout); err != nil {
		return fmt.Errorf("write the remote stdout: %w", err)
	}
	if _, err := os.Stderr.WriteString(out.Exec.Stderr); err != nil {
		return fmt.Errorf("write the remote stderr: %w", err)
	}
	return execOutcome(out.Host, sessionInputTimeout, out.Exec)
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
