package main

// The session verbs that record a session and hand it to a client:
// open, list, show, take, release and close.

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/sessionrun"
)

// runSessionOpen records a new session and prints its id and the holder
// token that lets one client drive it.
func runSessionOpen(args []string) error {
	a, err := parseSessionOpenArgs(args)
	if err != nil {
		return err
	}
	// A session with no command of its own runs the kind's base command, so
	// a session opened here runs the same program as one opened in the web
	// surface.
	command := a.Command
	if len(command) == 0 {
		base, ok := sessionrun.DefaultCommand(a.Kind)
		if !ok {
			return fmt.Errorf("a %s session has no command to run yet", a.Kind)
		}
		command = base
	}
	store := session.New(config.Dir(""))
	rec, err := store.Create(a.Kind, a.Name, a.Host, command, a.TTL)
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
