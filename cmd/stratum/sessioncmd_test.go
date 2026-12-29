package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/session"
)

// TestRunSessionRecordsAndReadsASession drives the verb end to end: a
// session is recorded, it is listed, it is shown, and it is closed by
// the client that holds it.
//
// The machine is the operator's own, through the local origin, so the
// test needs no vendor and no network.
func TestRunSessionRecordsAndReadsASession(t *testing.T) {
	sessionFixture(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"open", "--host", "testbox", "--kind", "terminal", "--name", "demo"}); err != nil {
			t.Fatalf("session open: %v", err)
		}
	})
	fields := strings.Fields(out)
	if len(fields) != 2 {
		t.Fatalf("session open printed %q, want the id and the holder token on two lines", out)
	}
	id, holder := fields[0], fields[1]
	if !session.ValidID(id) {
		t.Fatalf("session open printed %q, want a session id", id)
	}
	if holder == "" {
		t.Fatal("session open printed no holder token")
	}

	list := captureStdout(t, func() {
		if err := runSession([]string{"list", "--json"}); err != nil {
			t.Fatalf("session list: %v", err)
		}
	})
	var records []session.Record
	if err := json.Unmarshal([]byte(list), &records); err != nil {
		t.Fatalf("session list --json is not json: %v", err)
	}
	if len(records) != 1 || records[0].ID != id {
		t.Fatalf("session list --json = %v, want the one session %s", records, id)
	}
	if records[0].Kind != session.KindTerminal || records[0].Name != "demo" || records[0].Host != "testbox" {
		t.Fatalf("session list --json = %+v, want the terminal session demo on testbox", records[0])
	}
	if records[0].Holder != "[redacted]" {
		t.Fatalf("session list --json printed the holder %q, want it masked", records[0].Holder)
	}

	shown := captureStdout(t, func() {
		if err := runSession([]string{"show", id, "--json"}); err != nil {
			t.Fatalf("session show: %v", err)
		}
	})
	var detail session.Detail
	if err := json.Unmarshal([]byte(shown), &detail); err != nil {
		t.Fatalf("session show --json is not json: %v", err)
	}
	if detail.Session.ID != id {
		t.Fatalf("session show --json = %+v, want the session %s", detail.Session, id)
	}
	if detail.Session.Holder != "[redacted]" {
		t.Fatalf("session show --json printed the holder %q, want it masked", detail.Session.Holder)
	}
	if len(detail.Events) == 0 || detail.Events[0].Type != session.EventOpen {
		t.Fatalf("session show --json events = %+v, want the open event first", detail.Events)
	}

	// The session is held, so a client that does not hold it cannot close
	// it and cannot drive it.
	err := runSession([]string{"close", id})
	if err == nil {
		t.Fatal("session close without the holder token closed the session")
	}
	if !strings.Contains(err.Error(), "held by another client") {
		t.Fatalf("error = %q, want it to say the session is held by another client", err.Error())
	}

	if err := runSession([]string{"close", id, "--holder", holder}); err != nil {
		t.Fatalf("session close with the holder token: %v", err)
	}
	if err := runSession([]string{"input", id, "echo", "hello"}); err == nil {
		t.Fatal("session input on a closed session was accepted")
	}
}

// TestRunSessionDrivesTheMachine covers the input of the holder: the
// command runs on the machine, its output comes back, and the stream
// carries the result.
func TestRunSessionDrivesTheMachine(t *testing.T) {
	sessionFixture(t)

	id, holder := openSession(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"input", id, "--holder", holder, "echo", "hello"}); err != nil {
			t.Fatalf("session input: %v", err)
		}
	})
	if !strings.Contains(out, "hello") {
		t.Fatalf("session input printed %q, want the output of the command", out)
	}

	store := session.New(configDir())
	events, err := store.Events(id)
	if err != nil {
		t.Fatalf("read the event stream: %v", err)
	}
	var sawInput bool
	for _, ev := range events {
		if ev.Type != session.EventInput {
			continue
		}
		sawInput = true
		if ev.ExitCode == nil || *ev.ExitCode != 0 {
			t.Fatalf("the input event carries the exit code %v, want 0", ev.ExitCode)
		}
		if !strings.Contains(ev.Stdout, "hello") {
			t.Fatalf("the input event carries the stdout %q, want the output of the command", ev.Stdout)
		}
	}
	if !sawInput {
		t.Fatalf("the event stream %+v has no input event", events)
	}
}

// TestRunSessionAppendsToTheRecordedCommand covers the append rule:
// the session's command is the base and the input words are appended to
// it, so one session runs the same program with different input.
func TestRunSessionAppendsToTheRecordedCommand(t *testing.T) {
	sessionFixture(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"open", "--host", "testbox", "--kind", "terminal", "--name", "demo", "--command", "echo"}); err != nil {
			t.Fatalf("session open: %v", err)
		}
	})
	fields := strings.Fields(out)
	if len(fields) != 2 {
		t.Fatalf("session open printed %q, want the id and the holder token on two lines", out)
	}
	id, holder := fields[0], fields[1]

	out = captureStdout(t, func() {
		if err := runSession([]string{"input", id, "--holder", holder, "hello", "world"}); err != nil {
			t.Fatalf("session input: %v", err)
		}
	})
	if !strings.Contains(out, "hello world") {
		t.Fatalf("session input printed %q, want the recorded command run with the words appended", out)
	}
}

// TestRunSessionIgnoresTheInputOfANonHolder covers the holder rule: a
// client that does not hold the session cannot drive it, and its input
// leaves no trace in the stream.
func TestRunSessionIgnoresTheInputOfANonHolder(t *testing.T) {
	sessionFixture(t)

	id, _ := openSession(t)

	err := runSession([]string{"input", id, "echo", "hello"})
	if err == nil {
		t.Fatal("session input from a client that does not hold the session was accepted")
	}
	if !strings.Contains(err.Error(), "held by another client") {
		t.Fatalf("error = %q, want it to say the session is held by another client", err.Error())
	}
	if !strings.Contains(err.Error(), "the input was ignored") {
		t.Fatalf("error = %q, want it to say the input was ignored", err.Error())
	}

	store := session.New(configDir())
	events, err := store.Events(id)
	if err != nil {
		t.Fatalf("read the event stream: %v", err)
	}
	for _, ev := range events {
		if ev.Type == session.EventInput {
			t.Fatalf("the ignored input left an event in the stream: %+v", ev)
		}
	}
}

// TestRunSessionTakeRotatesTheHolder covers the handover: the token
// changes, the old token no longer drives the session, and the new one
// does.
func TestRunSessionTakeRotatesTheHolder(t *testing.T) {
	sessionFixture(t)

	id, holder := openSession(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"take", id}); err != nil {
			t.Fatalf("session take: %v", err)
		}
	})
	fields := strings.Fields(out)
	if len(fields) != 2 {
		t.Fatalf("session take printed %q, want the id and the new holder token on two lines", out)
	}
	taken := fields[1]
	if taken == holder {
		t.Fatal("session take printed the same holder token, want a new one")
	}

	err := runSession([]string{"input", id, "--holder", holder, "echo", "hello"})
	if err == nil {
		t.Fatal("the old holder token still drives the session")
	}
	if err := runSession([]string{"input", id, "--holder", taken, "echo", "hello"}); err != nil {
		t.Fatalf("the new holder token does not drive the session: %v", err)
	}
}

// TestRunSessionReleaseDropsTheHolder covers the release: only the
// holder may release, and after the release any client may drive the
// session again.
func TestRunSessionReleaseDropsTheHolder(t *testing.T) {
	sessionFixture(t)

	id, holder := openSession(t)

	if err := runSession([]string{"release", id, "--holder", "not-the-holder"}); err == nil {
		t.Fatal("session release from a client that does not hold the session was accepted")
	}
	if err := runSession([]string{"release", id, "--holder", holder}); err != nil {
		t.Fatalf("session release: %v", err)
	}
	if err := runSession([]string{"input", id, "echo", "hello"}); err != nil {
		t.Fatalf("the session is not open to any client after the release: %v", err)
	}
}

// TestRunSessionWatchPrintsTheStream covers the watch: it prints the
// events of the stream as they are, one JSON object per line.
//
// The stream is a file, so a reader that was not the writer sees the
// same events; that is what the second process in the shell script
// proves with the same verb.
func TestRunSessionWatchPrintsTheStream(t *testing.T) {
	sessionFixture(t)

	id, _ := openSession(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"watch", id, "--from", "0", "--once", "--json"}); err != nil {
			t.Fatalf("session watch: %v", err)
		}
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 0 {
		t.Fatal("session watch printed nothing")
	}
	for _, line := range lines {
		var ev session.Event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("session watch printed %q, want one json object per line", line)
		}
		if ev.Seq < 1 {
			t.Fatalf("the event %+v has no sequence number", ev)
		}
	}
	if !strings.Contains(out, `"type":"open"`) {
		t.Fatalf("session watch printed %q, want the open event", out)
	}
}

// TestRunSessionListEmptyIsAnEmptyArray covers the list of a fleet with
// no sessions: an empty array, not a null.
func TestRunSessionListEmptyIsAnEmptyArray(t *testing.T) {
	sessionFixture(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"list", "--json"}); err != nil {
			t.Fatalf("session list: %v", err)
		}
	})
	if strings.TrimSpace(out) != "[]" {
		t.Fatalf("session list --json printed %q, want an empty array", out)
	}
}

// TestRunSessionOpenGivesTheKindItsBaseCommand covers the command a
// session runs when the operator names none. The web surface gives a
// session the same base command, so a session opened here runs the same
// program as one opened there.
func TestRunSessionOpenGivesTheKindItsBaseCommand(t *testing.T) {
	sessionFixture(t)

	out := captureStdout(t, func() {
		if err := runSession([]string{"open", "--host", "testbox", "--kind", "terminal", "--name", "demo"}); err != nil {
			t.Fatalf("session open: %v", err)
		}
	})
	id := strings.Fields(out)[0]

	shown := captureStdout(t, func() {
		if err := runSession([]string{"show", id, "--json"}); err != nil {
			t.Fatalf("session show: %v", err)
		}
	})
	var detail session.Detail
	if err := json.Unmarshal([]byte(shown), &detail); err != nil {
		t.Fatalf("session show --json is not json: %v", err)
	}
	want := []string{"bash", "-lc"}
	if strings.Join(detail.Session.Command, " ") != strings.Join(want, " ") {
		t.Fatalf("the session command = %v, want %v", detail.Session.Command, want)
	}
}

// TestRunSessionOpenRefusesAKindWithNoCommand covers the kind that has no
// program to run yet: the session is refused rather than opened with
// nothing to run.
func TestRunSessionOpenRefusesAKindWithNoCommand(t *testing.T) {
	sessionFixture(t)

	err := runSession([]string{"open", "--host", "testbox", "--kind", "device", "--name", "demo"})
	if err == nil {
		t.Fatal("session open --kind device was accepted, want it refused")
	}
	if !strings.Contains(err.Error(), "no command to run yet") {
		t.Fatalf("session open --kind device says %v, want it to name the missing command", err)
	}
}

// TestRunSessionNamesItsSubcommands covers the verbs the session verb
// answers to. The list needs no arguments, so it is not in the set.
func TestRunSessionNamesItsSubcommands(t *testing.T) {
	verbs := []string{"open", "show", "input", "watch", "take", "release", "close"}
	for _, verb := range verbs {
		err := runSession([]string{verb})
		if err == nil {
			t.Fatalf("session %s with no arguments was accepted", verb)
		}
		if !strings.Contains(err.Error(), verb) {
			t.Fatalf("session %s says %q, want the error to name the verb", verb, err.Error())
		}
	}
	err := runSession(nil)
	if err == nil || !strings.Contains(err.Error(), "open, list, show, input, watch, take, release, close") {
		t.Fatalf("session with no subcommand says %v, want the list of the subcommands", err)
	}
	err = runSession([]string{"nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown session subcommand") {
		t.Fatalf("session nope says %v, want it to be unknown", err)
	}
}
