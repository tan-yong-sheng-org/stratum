package sessionrun

// The property: input from a client that does not hold the session never
// runs the command.
//
// sessionrun.Run is the one seam every surface drives a session through, so
// the holder check lives there and this file states what it buys: the
// command runs for the client that holds the session and for no one else,
// and only a run that happened is written to the event stream.
//
// The command touches a marker file in a scratch directory, so "the command
// ran" is something the test can see rather than something it has to take
// on trust.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
)

// propSession creates a terminal session on the fake machine. Its command
// is a shell, so the input the caller sends is the shell line that runs.
func propSession(t *testing.T, dir string) (*session.Store, session.Record) {
	t.Helper()
	store := session.New(filepath.Join(dir, "sessions"))
	rec, err := store.Create(session.KindTerminal, "term", "box", []string{"bash", "-lc"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return store, rec
}

// propInputEvents counts the input events in the session's stream.
func propInputEvents(t *testing.T, store *session.Store, id string) int {
	t.Helper()
	events, err := store.Events(id)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, ev := range events {
		if ev.Type == session.EventInput {
			count++
		}
	}
	return count
}

// propRun drives the session with the given holder and reports what the
// run left behind: whether the command touched the marker, how many input
// events the run added to the stream, and what Run said.
func propRun(t *testing.T, d *config.Doc, store *session.Store, id, holder, marker string) (bool, int, error) {
	t.Helper()
	before := propInputEvents(t, store, id)
	_, err := Run(store, d, id, holder, []string{"touch", marker})
	added := propInputEvents(t, store, id) - before
	_, statErr := os.Stat(marker)
	return statErr == nil, added, err
}

// propSafeLabel says whether a label can be used as the name of the marker
// file. A label that could reach outside the scratch directory, or that is
// long enough for the file system to refuse the name, is not used.
func propSafeLabel(label string) bool {
	if label == "" || label == "." || label == ".." || len(label) > 64 {
		return false
	}
	for _, r := range label {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

// TestRunIgnoresInputFromAClientThatDoesNotHoldTheSession states the
// property on one session: the client that holds it runs the command and
// writes one input event, and a client that does not hold it runs nothing
// and writes nothing.
func TestRunIgnoresInputFromAClientThatDoesNotHoldTheSession(t *testing.T) {
	d := fakeDoc(t)
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	store, rec := propSession(t, dir)

	// A client that does not hold the session.
	ran, added, err := propRun(t, d, store, rec.ID, rec.Holder+"-other", marker)
	if err == nil {
		t.Errorf("the input of a client that does not hold the session was accepted")
	}
	if ran {
		t.Errorf("the command ran for a client that does not hold the session")
	}
	if added != 0 {
		t.Errorf("the run added %d input events, want none", added)
	}

	// The client that holds the session.
	ran, added, err = propRun(t, d, store, rec.ID, rec.Holder, marker)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !ran {
		t.Errorf("the command did not run for the client that holds the session")
	}
	if added != 1 {
		t.Errorf("the run added %d input events, want one", added)
	}
}

// TestRunIgnoresInputAfterTheHolderWasTaken states the property for the
// session whose holder was rotated: the client that held it before the
// take is a client that does not hold it now.
func TestRunIgnoresInputAfterTheHolderWasTaken(t *testing.T) {
	d := fakeDoc(t)
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	store, rec := propSession(t, dir)

	taken, err := store.Take(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if taken.Holder == rec.Holder {
		t.Fatalf("the holder token was not rotated")
	}

	ran, added, err := propRun(t, d, store, rec.ID, rec.Holder, marker)
	if err == nil {
		t.Errorf("the input of the client that lost the session was accepted")
	}
	if ran {
		t.Errorf("the command ran for the client that lost the session")
	}
	if added != 0 {
		t.Errorf("the run added %d input events, want none", added)
	}
}

// TestRunKeepsTheStreamWhenTheInputIsRefused pins what the stream holds
// around a refused input: the open event is still there, and no input
// event was added.
func TestRunKeepsTheStreamWhenTheInputIsRefused(t *testing.T) {
	d := fakeDoc(t)
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	store, rec := propSession(t, dir)

	before, err := store.Events(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 || before[0].Type != session.EventOpen {
		t.Fatalf("the fresh stream holds %d events, want one open event", len(before))
	}

	if _, _, err := propRun(t, d, store, rec.ID, rec.Holder+"-other", marker); err == nil {
		t.Errorf("the input of a client that does not hold the session was accepted")
	}

	after, err := store.Events(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Errorf("the stream holds %d events, want %d", len(after), len(before))
	}
	for _, ev := range after {
		if ev.Type == session.EventInput {
			t.Errorf("the refused input was written to the stream")
		}
		if strings.Contains(strings.Join(ev.Command, " "), "touch") {
			t.Errorf("the refused input reached the stream: %v", ev.Command)
		}
	}
}

// FuzzRunRunsTheCommandOnlyForTheClientThatHoldsTheSession is the
// property: the command runs if and only if the caller holds the session,
// and the stream gains an input event exactly when the command ran.
//
// The input the caller sends is the name of the marker file the command
// touches, so the input is fuzzed without letting it reach outside the
// scratch directory it belongs to.
func FuzzRunRunsTheCommandOnlyForTheClientThatHoldsTheSession(f *testing.F) {
	f.Add("ran", "some-other-client")
	f.Add("", "another")
	f.Add("marker-1", "y")

	f.Fuzz(func(t *testing.T, label, holder string) {
		if !propSafeLabel(label) {
			return
		}
		d := fakeDoc(t)
		dir := t.TempDir()
		store, rec := propSession(t, dir)

		// The client that holds the session.
		ran, added, err := propRun(t, d, store, rec.ID, rec.Holder, filepath.Join(dir, label))
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if !ran {
			t.Errorf("the command did not run for the client that holds the session")
		}
		if added != 1 {
			t.Errorf("the run added %d input events, want one", added)
		}

		// A client that does not hold it.
		ran, added, err = propRun(t, d, store, rec.ID, holder, filepath.Join(dir, label+"-other"))
		if holder == rec.Holder {
			// The fuzzed holder is the holder after all.
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if !ran {
				t.Errorf("the command did not run for the client that holds the session")
			}
			if added != 1 {
				t.Errorf("the run added %d input events, want one", added)
			}
			return
		}
		if err == nil {
			t.Errorf("the input of a client that does not hold the session was accepted")
		}
		if ran {
			t.Errorf("the command ran for a client that does not hold the session")
		}
		if added != 0 {
			t.Errorf("the run added %d input events, want none", added)
		}
	})
}
