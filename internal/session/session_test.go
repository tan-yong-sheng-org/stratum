package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newStore returns a store over a scratch directory.
func newStore(t *testing.T) *Store {
	t.Helper()
	return New(t.TempDir())
}

// TestCreateWritesRecordAndOpenEvent covers what an operator sees right
// after `session open`: the record file, the fields on it, and the open
// event that starts the stream.
func TestCreateWritesRecordAndOpenEvent(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", []string{"agent-browser", "--session", "demo"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(rec.ID) != 12 {
		t.Errorf("id = %q, want 12 hex characters", rec.ID)
	}
	if !ValidID(rec.ID) {
		t.Errorf("id = %q, want a valid id", rec.ID)
	}
	if rec.Kind != KindBrowser || rec.Name != "demo" || rec.Host != "box" {
		t.Errorf("record = %+v, want the kind, name and host it was created with", rec)
	}
	if rec.State != StateOpen {
		t.Errorf("state = %q, want %q", rec.State, StateOpen)
	}
	if rec.CreatedAt != rec.UpdatedAt {
		t.Errorf("created_at = %q, updated_at = %q, want them the same at open", rec.CreatedAt, rec.UpdatedAt)
	}
	if _, err := os.Stat(filepath.Join(s.dir, rec.ID+".json")); err != nil {
		t.Errorf("the record file is not there: %v", err)
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 1 || events[0].Type != EventOpen {
		t.Fatalf("events = %+v, want one open event", events)
	}
	if events[0].ExitCode != nil || events[0].Command != nil {
		t.Errorf("the open event = %+v, want no command and no result", events[0])
	}
}

// TestCreateWithoutCommandKeepsAnEmptyArgv covers a record with no
// command prefix: the field is an empty list, not null, so a reader does
// not have to tell the two apart.
func TestCreateWithoutCommandKeepsAnEmptyArgv(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindTerminal, "tty", "box", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if rec.Command == nil {
		t.Error("command = nil, want an empty list")
	}
	got, err := s.Get(rec.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Command == nil || len(got.Command) != 0 {
		t.Errorf("command = %v, want an empty list", got.Command)
	}
}

// TestListIsNewestFirst covers the order the list is read in, and the
// empty case: a store that was never written to is an empty list, not
// an error.
func TestListIsNewestFirst(t *testing.T) {
	s := newStore(t)
	empty, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("list = %+v, want it empty", empty)
	}
	first, err := s.Create(KindBrowser, "first", "box", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	second, err := s.Create(KindAgent, "second", "box", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	records, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("list has %d records, want 2", len(records))
	}
	// The two records were written in the same second, so the tie is
	// broken by id and the order is the same on every read.
	if records[0].ID > records[1].ID {
		t.Errorf("list = %s, %s, want the ids in order", records[0].ID, records[1].ID)
	}
	if records[0].ID != first.ID && records[0].ID != second.ID {
		t.Errorf("list = %+v, want the records that were created", records)
	}
}

// TestListSkipsFilesThatAreNotSessions covers a stray file in the
// sessions directory: it is not a session, so it is not listed.
func TestListSkipsFilesThatAreNotSessions(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "notes.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	records, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(records) != 1 || records[0].ID != rec.ID {
		t.Errorf("list = %+v, want only the session", records)
	}
}

// TestGetRejectsAnUnknownOrUnsafeID covers the two ways a lookup can
// fail: no such session, and an id that is not an id at all.
func TestGetRejectsAnUnknownOrUnsafeID(t *testing.T) {
	s := newStore(t)
	if _, err := s.Get("abcdef012345"); err == nil {
		t.Error("Get on an unknown id: want an error")
	}
	for _, id := range []string{"../../etc/passwd", "ABCDEF", "abc def", ""} {
		if _, err := s.Get(id); err == nil {
			t.Errorf("Get(%q): want an error", id)
		}
	}
}

// TestAppendRecordsTheResult covers an input event: the command that
// ran, its exit code, its output, and the record's updated_at moving
// with it.
func TestAppendRecordsTheResult(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindAgent, "demo", "box", []string{"agent-browser"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	exit := 0
	truncated := false
	ev, err := s.Append(rec.ID, Event{
		Type:      EventInput,
		Command:   []string{"agent-browser", "hello"},
		ExitCode:  &exit,
		Stdout:    "hi",
		Stderr:    "",
		Truncated: &truncated,
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if ev.Time == "" {
		t.Error("the event carries no time")
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %+v, want the open event and the input event", events)
	}
	got := events[1]
	if got.Type != EventInput || got.ExitCode == nil || *got.ExitCode != 0 {
		t.Errorf("the input event = %+v, want an input with exit code 0", got)
	}
	if got.Stdout != "hi" {
		t.Errorf("stdout = %q, want %q", got.Stdout, "hi")
	}
	updated, err := s.Get(rec.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if updated.UpdatedAt != ev.Time {
		t.Errorf("updated_at = %q, want the event's time %q", updated.UpdatedAt, ev.Time)
	}
	if updated.State != StateOpen {
		t.Errorf("state = %q, want %q", updated.State, StateOpen)
	}
}

// TestEventsRefuseAMalformedLine covers a stream with a hole in it: the
// line is reported, not skipped, because a stream that cannot be read
// whole cannot be trusted.
func TestEventsRefuseAMalformedLine(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	path := filepath.Join(s.dir, rec.ID+".events.jsonl")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("not json\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	_, err = s.Events(rec.ID)
	if err == nil {
		t.Fatal("Events on a malformed line: want an error")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("error = %q, want it to name the line", err)
	}
}

// TestEventsOfAnUnknownSessionAreEmpty covers a record with no stream
// yet: an empty list, not an error.
func TestEventsOfAnUnknownSessionAreEmpty(t *testing.T) {
	s := newStore(t)
	events, err := s.Events("abcdef012345")
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("events = %+v, want it empty", events)
	}
}

// TestCloseMarksTheRecordAndIsIdempotent covers closing a session: the
// record is closed, the stream carries one close event, and a second
// close writes nothing new.
func TestCloseMarksTheRecordAndIsIdempotent(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	closed, err := s.Close(rec.ID)
	if err != nil {
		t.Fatalf("Close: %v", err)
	}
	if closed.State != StateClosed {
		t.Errorf("state = %q, want %q", closed.State, StateClosed)
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 || events[1].Type != EventClose {
		t.Fatalf("events = %+v, want the open event and one close event", events)
	}
	again, err := s.Close(rec.ID)
	if err != nil {
		t.Fatalf("the second Close: %v", err)
	}
	if again.State != StateClosed {
		t.Errorf("state = %q, want %q", again.State, StateClosed)
	}
	events, err = s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 {
		t.Errorf("events = %+v, want no second close event", events)
	}
}

// TestCloseOfAnUnknownSessionFails covers a close with nothing to close.
func TestCloseOfAnUnknownSessionFails(t *testing.T) {
	s := newStore(t)
	if _, err := s.Close("abcdef012345"); err == nil {
		t.Error("Close on an unknown id: want an error")
	}
}

// TestValidID covers the id shape: lower case hex only, so an id can
// never reach outside the sessions directory.
func TestValidID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "a drawn id", id: "0123456789ab", want: true},
		{name: "one character", id: "a", want: true},
		{name: "upper case is not an id", id: "ABCDEF", want: false},
		{name: "a path is not an id", id: "../../etc/passwd", want: false},
		{name: "a dot is not an id", id: "a.b", want: false},
		{name: "a space is not an id", id: "a b", want: false},
		{name: "empty is not an id", id: "", want: false},
		{name: "too long is not an id", id: strings.Repeat("a", 65), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ValidID(tc.id); got != tc.want {
				t.Errorf("ValidID(%q) = %v, want %v", tc.id, got, tc.want)
			}
		})
	}
}

// TestValidKind covers the kinds a session may have.
func TestValidKind(t *testing.T) {
	for _, k := range Kinds {
		if !ValidKind(k) {
			t.Errorf("ValidKind(%q) = false, want true", k)
		}
	}
	if ValidKind(Kind("robot")) {
		t.Error("ValidKind(\"robot\") = true, want false")
	}
}
