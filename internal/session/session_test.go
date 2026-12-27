package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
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
	rec, err := s.Create(KindBrowser, "demo", "box", []string{"agent-browser", "--session", "demo"}, 0)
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
	rec, err := s.Create(KindTerminal, "tty", "box", nil, 0)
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
	first, err := s.Create(KindBrowser, "first", "box", nil, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	second, err := s.Create(KindAgent, "second", "box", nil, 0)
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
	rec, err := s.Create(KindBrowser, "demo", "box", nil, 0)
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
	rec, err := s.Create(KindAgent, "demo", "box", []string{"agent-browser"}, 0)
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
	rec, err := s.Create(KindBrowser, "demo", "box", nil, 0)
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
	rec, err := s.Create(KindBrowser, "demo", "box", nil, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	closed, err := s.Close(rec.ID, rec.Holder)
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
	again, err := s.Close(rec.ID, rec.Holder)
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
	if _, err := s.Close("abcdef012345", ""); err == nil {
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

// TestTakeRotatesTheHolder covers a handover: the token changes, the old
// holder loses the session, the new one gets it, and the stream says so.
func TestTakeRotatesTheHolder(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	old := rec.Holder
	taken, err := s.Take(rec.ID)
	if err != nil {
		t.Fatalf("Take: %v", err)
	}
	if taken.Holder == old {
		t.Error("the holder token did not change")
	}
	if err := Authorize(taken, old); err == nil {
		t.Error("the old holder still drives the session: want an error")
	}
	if err := Authorize(taken, taken.Holder); err != nil {
		t.Errorf("the new holder cannot drive the session: %v", err)
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 || events[1].Type != EventTake {
		t.Fatalf("events = %+v, want the open event and one take event", events)
	}
}

// TestReleaseDropsTheHolder covers a release: the holder goes, so any
// client may drive the session again, and a release by a client that
// does not hold the session is refused.
func TestReleaseDropsTheHolder(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := s.Release(rec.ID, "someone-else"); err == nil {
		t.Error("a release by a client that does not hold the session: want an error")
	}
	released, err := s.Release(rec.ID, rec.Holder)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if released.Holder != "" {
		t.Errorf("holder = %q, want it empty after a release", released.Holder)
	}
	if err := Authorize(released, ""); err != nil {
		t.Errorf("an unheld session refuses a client that does not hold it: %v", err)
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 || events[1].Type != EventRelease {
		t.Fatalf("events = %+v, want the open event and one release event", events)
	}
}

// TestAuthorizeRefusesAnotherClient covers the rule every surface uses:
// one client drives a session at a time.
func TestAuthorizeRefusesAnotherClient(t *testing.T) {
	held := Record{ID: "abcdef012345", Holder: "the-token"}
	if err := Authorize(held, "another-token"); err == nil {
		t.Error("Authorize with another token: want an error")
	}
	if err := Authorize(held, "the-token"); err != nil {
		t.Errorf("Authorize with the holder's own token: %v", err)
	}
	free := Record{ID: "abcdef012345"}
	if err := Authorize(free, ""); err != nil {
		t.Errorf("Authorize on a session nobody holds: %v", err)
	}
}

// TestExpiredSessionReadsAsClosed covers the expiry: the record says it
// expired, and the stream carries one close event that says why.
func TestExpiredSessionReadsAsClosed(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil, time.Millisecond)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if rec.ExpiresAt == "" {
		t.Fatal("expires_at is empty, want the expiry the ttl asked for")
	}
	time.Sleep(10 * time.Millisecond)
	got, err := s.Get(rec.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.State != StateClosed {
		t.Errorf("state = %q, want %q", got.State, StateClosed)
	}
	if got.EndReason != EndReasonExpired {
		t.Errorf("end_reason = %q, want %q", got.EndReason, EndReasonExpired)
	}
	if _, err := s.Close(rec.ID, rec.Holder); err != nil {
		t.Fatalf("Close: %v", err)
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 || events[1].Type != EventClose || events[1].EndReason != EndReasonExpired {
		t.Fatalf("events = %+v, want the open event and one close event that says it expired", events)
	}
}

// TestCloseOfAnExpiredSessionIsIdempotent covers the expiry path: a
// session that expired reads as closed, and closing it again must not
// append a second close event.
func TestCloseOfAnExpiredSessionIsIdempotent(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil, time.Millisecond)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	for i := 1; i <= 2; i++ {
		if _, err := s.Close(rec.ID, rec.Holder); err != nil {
			t.Fatalf("Close %d: %v", i, err)
		}
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 {
		t.Errorf("events = %+v, want the open event and one close event", events)
	}
}

// TestExpiredSessionCanBeClosedWithoutItsHolder covers the crash case:
// the client that held the session is gone, so no client can present
// its token. The session expired, so it is dead anyway, and the record
// on disk must still be able to say that it ended.
func TestExpiredSessionCanBeClosedWithoutItsHolder(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil, time.Millisecond)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	if _, err := s.Close(rec.ID, ""); err != nil {
		t.Fatalf("Close an expired session without its holder: %v", err)
	}
	stored, err := s.read(rec.ID)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if stored.State != StateClosed {
		t.Errorf("state on disk = %q, want %q", stored.State, StateClosed)
	}
	events, err := s.Events(rec.ID)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 2 || events[1].Type != EventClose || events[1].EndReason != EndReasonExpired {
		t.Fatalf("events = %+v, want the open event and one close event that says it expired", events)
	}
}

// TestWatchFollowsTheStream covers a reader that starts at the
// beginning and sees the later events as they arrive, and a reader that
// starts at the end and sees nothing until there is something.
func TestWatchFollowsTheStream(t *testing.T) {
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", nil, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	w, err := s.Watch(rec.ID, 0)
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	events, err := w.Next()
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if len(events) != 1 || events[0].Type != EventOpen {
		t.Fatalf("events = %+v, want the open event", events)
	}
	if w.Seq() != 1 {
		t.Errorf("seq = %d, want 1", w.Seq())
	}
	if _, err := s.Append(rec.ID, Event{Type: EventInput, Command: []string{"ls"}}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	events, err = w.Next()
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if len(events) != 1 || events[0].Type != EventInput {
		t.Fatalf("events = %+v, want the input event", events)
	}
	tail, err := s.Watch(rec.ID, w.Seq())
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	events, err = tail.Next()
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("events = %+v, want none: the cursor is at the end", events)
	}
}

// TestRecordAndEventMatchThePublishedSchema covers the published
// contract: what the store writes is what the schema says, so a reader
// in any surface can rely on the shape.
func TestRecordAndEventMatchThePublishedSchema(t *testing.T) {
	raw, err := os.ReadFile("../../config/schema/session.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft7)
	url := "https://stratum.local/schema/session.schema.json"
	if err := compiler.AddResource(url, doc); err != nil {
		t.Fatal(err)
	}
	sch, err := compiler.Compile(url)
	if err != nil {
		t.Fatalf("the published schema does not compile: %v", err)
	}
	s := newStore(t)
	rec, err := s.Create(KindBrowser, "demo", "box", []string{"ls"}, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	check := func(what string, v any) {
		t.Helper()
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var instance any
		if err := json.Unmarshal(raw, &instance); err != nil {
			t.Fatal(err)
		}
		if err := sch.Validate(instance); err != nil {
			t.Errorf("the %s does not match the published schema: %v", what, err)
		}
	}
	check("record", rec)
	ev, err := s.Append(rec.ID, Event{Type: EventInput, Command: []string{"ls"}})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	check("event", ev)
}
