// Package session keeps a local record and an event stream for every
// named, long-lived interaction with one machine.
//
// The record says which machine the session is on and which argv its
// input is appended to. The event stream says what happened to it, in
// order. Both live under the config directory, beside the other local
// records, so a separate process can read them while the CLI that wrote
// them is gone.
//
// One record shape serves every surface. The CLI, the MCP server and the
// web surface read and write this store, and
// config/schema/session.schema.json is the published contract for the
// record and the stream. ADR-020 records the model.
//
// stratum is not in the byte path of whatever runs on the machine: it
// records what it was asked to do and what came back. Nothing here holds
// a session open.
package session

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SchemaVersion is the version of the record and the event stream this
// package writes.
//
// A reader that does not know the version refuses the file rather than
// guessing what the fields mean.
const SchemaVersion = "v1"

// Kind is what a session is for.
type Kind string

// The kinds a session may have.
const (
	KindBrowser  Kind = "browser"
	KindDevice   Kind = "device"
	KindTerminal Kind = "terminal"
	KindAgent    Kind = "agent"
)

// Kinds lists every kind, in the order the CLI names them.
var Kinds = []Kind{KindBrowser, KindDevice, KindTerminal, KindAgent}

// ValidKind reports whether k is a kind a session may have.
func ValidKind(k Kind) bool {
	for _, v := range Kinds {
		if k == v {
			return true
		}
	}
	return false
}

// State is whether a session is still open.
type State string

// The states a session is in.
const (
	StateOpen   State = "open"
	StateClosed State = "closed"
)

// EndReason says why a session stopped.
type EndReason string

// The ways a session can end.
const (
	// EndReasonClosed means a client closed it.
	EndReasonClosed EndReason = "closed"
	// EndReasonExpired means it outlived its expiry.
	EndReasonExpired EndReason = "expired"
)

// EventType is what happened to a session.
type EventType string

// The event types the stream carries.
const (
	EventOpen    EventType = "open"
	EventInput   EventType = "input"
	EventTake    EventType = "take"
	EventRelease EventType = "release"
	EventClose   EventType = "close"
	EventError   EventType = "error"
)

// Record is one session: the machine it is on, the argv its input is
// appended to, who holds it and where it stands.
//
// Holder is the token of the client that may drive the session. It is
// empty when nobody holds it. EndReason says why a closed session
// stopped, and ExpiresAt says when an open one does.
type Record struct {
	ID            string    `json:"id"`
	SchemaVersion string    `json:"schema_version"`
	Kind          Kind      `json:"kind"`
	Name          string    `json:"name"`
	Host          string    `json:"host"`
	Command       []string  `json:"command"`
	State         State     `json:"state"`
	Holder        string    `json:"holder"`
	EndReason     EndReason `json:"end_reason"`
	ExpiresAt     string    `json:"expires_at"`
	CreatedAt     string    `json:"created_at"`
	UpdatedAt     string    `json:"updated_at"`
}

// Expired reports whether the session outlived its expiry.
//
// A session with no expiry never expires. The expiry is read from the
// record and not written back: a reader that finds an expired session
// reports it closed, and the next write records that state.
func (rec Record) Expired(now time.Time) bool {
	if rec.State == StateClosed || rec.ExpiresAt == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, rec.ExpiresAt)
	if err != nil {
		return false
	}
	return now.After(t)
}

// Event is one thing that happened to a session.
//
// The result fields belong to the command an event carries: an open or a
// close has no command and no result. ExitCode and Truncated are
// pointers so "no command ran" and "the command exited 0" stay
// different on the wire.
//
// Seq counts the events in the stream, so a reader that missed one can
// still tell which one it missed. EndReason carries the reason on a
// close.
//
// The holder token is not in the stream: the record holds the token of
// the client that may drive the session, and a log that carried it would
// hand the session to every reader of the log.
type Event struct {
	Seq       int64     `json:"seq"`
	Time      string    `json:"time"`
	Type      EventType `json:"type"`
	Command   []string  `json:"command,omitempty"`
	ExitCode  *int      `json:"exit_code,omitempty"`
	Stdout    string    `json:"stdout,omitempty"`
	Stderr    string    `json:"stderr,omitempty"`
	Truncated *bool     `json:"truncated,omitempty"`
	EndReason EndReason `json:"end_reason,omitempty"`
}

// Detail is one session together with its event stream.
type Detail struct {
	Session Record  `json:"session"`
	Events  []Event `json:"events"`
}

// Store is the sessions directory under a config directory.
//
// The records are "<id>.json" and the event streams "<id>.events.jsonl",
// one JSON object per line, appended.
type Store struct {
	dir string
}

// Dir returns the sessions directory under a config directory.
func Dir(configDir string) string {
	return filepath.Join(configDir, "sessions")
}

// New returns the store for a config directory. The directory is created
// when the first record is written, not here: reading a store that was
// never written to is not an error.
func New(configDir string) *Store {
	return &Store{dir: Dir(configDir)}
}

// Create writes a new session record and opens its event stream.
//
// The id is drawn at random and is the record's file name, so it is
// short and filesystem safe. The client that creates the session holds
// it: the holder token is in the record and is handed to the caller, so
// only that client may drive the session.
//
// A ttl of zero means the session does not expire.
func (s *Store) Create(kind Kind, name, host string, command []string, ttl time.Duration) (Record, error) {
	if err := s.ensureDir(); err != nil {
		return Record{}, err
	}
	id, err := newID()
	if err != nil {
		return Record{}, err
	}
	holder, err := newToken()
	if err != nil {
		return Record{}, err
	}
	now := time.Now().UTC()
	rec := Record{
		ID:            id,
		SchemaVersion: SchemaVersion,
		Kind:          kind,
		Name:          name,
		Host:          host,
		Command:       append([]string{}, command...),
		State:         StateOpen,
		Holder:        holder,
		CreatedAt:     now.Format(time.RFC3339),
		UpdatedAt:     now.Format(time.RFC3339),
	}
	if ttl > 0 {
		rec.ExpiresAt = now.Add(ttl).Format(time.RFC3339)
	}
	if err := s.write(rec); err != nil {
		return Record{}, err
	}
	ev, err := s.Append(id, Event{Type: EventOpen})
	if err != nil {
		return Record{}, err
	}
	rec.UpdatedAt = ev.Time
	return rec, nil
}

// Take hands the session to a new holder.
//
// The holder token is rotated, so the client that held the session
// before this call cannot drive it any more. That is the point of a
// handover: one client drives a session at a time.
//
// Take is a takeover: it does not ask for the token it replaces. The
// token is a coordination token between clients, not a secret against a
// local reader - it sits in the record, in the operator's config
// directory - and a session whose client died has to be recoverable.
// ADR-020 records the decision.
func (s *Store) Take(id string) (Record, error) {
	rec, err := s.Get(id)
	if err != nil {
		return Record{}, err
	}
	if rec.State == StateClosed {
		return Record{}, fmt.Errorf("session %s is closed", id)
	}
	token, err := newToken()
	if err != nil {
		return Record{}, err
	}
	rec.Holder = token
	if err := s.write(rec); err != nil {
		return Record{}, err
	}
	ev, err := s.Append(id, Event{Type: EventTake})
	if err != nil {
		return Record{}, err
	}
	rec.UpdatedAt = ev.Time
	return rec, nil
}

// Release drops the holder, so the session is open to any client again.
//
// Only the holder may release: a client that does not hold the session
// cannot free it either.
func (s *Store) Release(id, holder string) (Record, error) {
	rec, err := s.Get(id)
	if err != nil {
		return Record{}, err
	}
	if rec.State == StateClosed {
		return Record{}, fmt.Errorf("session %s is closed", id)
	}
	if err := Authorize(rec, holder); err != nil {
		return Record{}, err
	}
	rec.Holder = ""
	if err := s.write(rec); err != nil {
		return Record{}, err
	}
	ev, err := s.Append(id, Event{Type: EventRelease})
	if err != nil {
		return Record{}, err
	}
	rec.UpdatedAt = ev.Time
	return rec, nil
}

// Authorize reports whether holder may drive the session.
//
// A session nobody holds is open to every client: the holder only
// matters once somebody has taken it. A session with a holder is that
// holder's to drive, and every other client is refused.
func Authorize(rec Record, holder string) error {
	if rec.Holder == "" || rec.Holder == holder {
		return nil
	}
	return fmt.Errorf("session %s is held by another client", rec.ID)
}

// List returns every session record, newest first.
//
// A sessions directory that does not exist is an empty list, not an
// error: nothing has been recorded yet.
func (s *Store) List() ([]Record, error) {
	records := []Record{}
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return records, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the sessions directory: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		if id == e.Name() || !ValidID(id) {
			continue
		}
		rec, err := s.Get(id)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	// Newest first. Records opened in the same second are ordered by id,
	// so the list is the same on every read.
	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt != records[j].CreatedAt {
			return records[i].CreatedAt > records[j].CreatedAt
		}
		return records[i].ID < records[j].ID
	})
	return records, nil
}

// Get returns one session record.
//
// A record whose expiry has passed is reported closed, with the end
// reason "expired": the expiry is read from the record, and the next
// write records that state on disk.
func (s *Store) Get(id string) (Record, error) {
	rec, err := s.read(id)
	if err != nil {
		return Record{}, err
	}
	return derive(rec), nil
}

// read returns a record as it is on disk.
func (s *Store) read(id string) (Record, error) {
	if !ValidID(id) {
		return Record{}, fmt.Errorf("%q is not a session id", id)
	}
	b, err := os.ReadFile(filepath.Join(s.dir, id+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return Record{}, fmt.Errorf("unknown session %s", id)
	}
	if err != nil {
		return Record{}, fmt.Errorf("read the session record %s: %w", id, err)
	}
	var rec Record
	if err := json.Unmarshal(b, &rec); err != nil {
		return Record{}, fmt.Errorf("read the session record %s: %w", id, err)
	}
	return rec, nil
}

// derive applies the rules that depend on the clock: the schema version
// a record without one is read as, and the expiry that closes a session
// nobody closed.
func derive(rec Record) Record {
	if rec.SchemaVersion == "" {
		rec.SchemaVersion = SchemaVersion
	}
	if rec.Expired(time.Now().UTC()) {
		rec.State = StateClosed
		rec.EndReason = EndReasonExpired
	}
	return rec
}

// Events returns a session's event stream, oldest first.
//
// A line that is not a JSON object is an error, not a line to skip: a
// stream with a hole in it is a stream that cannot be trusted.
func (s *Store) Events(id string) ([]Event, error) {
	events := []Event{}
	if !ValidID(id) {
		return nil, fmt.Errorf("%q is not a session id", id)
	}
	f, err := os.Open(filepath.Join(s.dir, id+".events.jsonl"))
	if errors.Is(err, fs.ErrNotExist) {
		return events, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open the event stream for %s: %w", id, err)
	}
	defer f.Close()
	r := bufio.NewReader(f)
	for line := 1; ; line++ {
		text, err := r.ReadString('\n')
		if trimmed := strings.TrimSpace(text); trimmed != "" {
			var ev Event
			if uerr := json.Unmarshal([]byte(trimmed), &ev); uerr != nil {
				return nil, fmt.Errorf("read the event stream for %s: line %d: %w", id, line, uerr)
			}
			// A stream written before the sequence number existed is
			// numbered by its place in the stream.
			if ev.Seq == 0 {
				ev.Seq = int64(len(events) + 1)
			}
			events = append(events, ev)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("read the event stream for %s: %w", id, err)
		}
	}
	return events, nil
}

// Append writes one event to a session's event stream and touches the
// record's updated_at, so the record says when the session last moved.
//
// The event is stamped here, so every event carries the one clock.
func (s *Store) Append(id string, ev Event) (Event, error) {
	if !ValidID(id) {
		return Event{}, fmt.Errorf("%q is not a session id", id)
	}
	rec, err := s.read(id)
	if err != nil {
		return Event{}, err
	}
	if ev.Time == "" {
		ev.Time = timestamp()
	}
	if ev.Seq == 0 {
		events, err := s.Events(id)
		if err != nil {
			return Event{}, err
		}
		ev.Seq = int64(len(events)) + 1
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return Event{}, fmt.Errorf("encode the event for %s: %w", id, err)
	}
	line = append(line, '\n')
	f, err := os.OpenFile(filepath.Join(s.dir, id+".events.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return Event{}, fmt.Errorf("open the event stream for %s: %w", id, err)
	}
	// One write, one line: a reader sees a whole event or none of it.
	if _, err := f.Write(line); err != nil {
		f.Close()
		return Event{}, fmt.Errorf("write the event stream for %s: %w", id, err)
	}
	if err := f.Close(); err != nil {
		return Event{}, fmt.Errorf("write the event stream for %s: %w", id, err)
	}
	rec.UpdatedAt = ev.Time
	if err := s.write(rec); err != nil {
		return Event{}, err
	}
	return ev, nil
}

// Close closes a session: it appends a close event and marks the record
// closed.
//
// Closing a closed session changes nothing and writes no second event,
// so a retried close is not a new thing in the stream. An expired
// session is closed the first time it is looked at, so the record on
// disk stops saying open.
//
// The holder may close the session. A session that is already closed is
// returned as it is, whoever asks. An expired session may be closed by
// anybody: it is dead, and the client that held it may be gone.
func (s *Store) Close(id, holder string) (Record, error) {
	stored, err := s.read(id)
	if err != nil {
		return Record{}, err
	}
	rec := derive(stored)
	// The check is against the record as it is on disk, not against the
	// derived one: a record that expired reads as closed before it is
	// closed, and that first close has to write the event. The second
	// one finds the record closed and stops.
	if stored.State == StateClosed {
		return rec, nil
	}
	// The holder may close a session that is still live. An expired one
	// is dead: nobody can drive it any more, and the client that held
	// it may be gone, so requiring its token would leave the record on
	// disk saying open for good.
	if !stored.Expired(time.Now().UTC()) {
		if err := Authorize(rec, holder); err != nil {
			return Record{}, err
		}
	}
	reason := rec.EndReason
	if reason == "" {
		reason = EndReasonClosed
	}
	ev, err := s.Append(id, Event{Type: EventClose, EndReason: reason})
	if err != nil {
		return Record{}, err
	}
	rec.State = StateClosed
	rec.EndReason = reason
	rec.UpdatedAt = ev.Time
	if err := s.write(rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// Watcher follows one session's event stream.
//
// The cursor is the sequence number of the last event the caller has
// seen. The stream is a file, so a second process sees what the first
// one wrote without any connection between them.
type Watcher struct {
	store *Store
	id    string
	seq   int64
}

// Watch follows the session's stream from the given sequence number.
//
// A cursor of zero starts at the beginning of the stream.
func (s *Store) Watch(id string, from int64) (*Watcher, error) {
	if !ValidID(id) {
		return nil, fmt.Errorf("%q is not a session id", id)
	}
	return &Watcher{store: s, id: id, seq: from}, nil
}

// Seq is the sequence number of the last event the watcher has seen.
func (w *Watcher) Seq() int64 {
	return w.seq
}

// Next returns the events that are newer than the cursor and moves the
// cursor past them.
//
// It returns an empty slice when nothing has happened yet.
func (w *Watcher) Next() ([]Event, error) {
	events, err := w.store.Events(w.id)
	if err != nil {
		return nil, err
	}
	fresh := []Event{}
	for _, ev := range events {
		if ev.Seq > w.seq {
			fresh = append(fresh, ev)
			w.seq = ev.Seq
		}
	}
	return fresh, nil
}

// write replaces a record's file. The new file is written beside the
// old one and renamed over it, so a reader never sees half a record.
func (s *Store) write(rec Record) error {
	if err := s.ensureDir(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the session record %s: %w", rec.ID, err)
	}
	b = append(b, '\n')
	tmp, err := os.CreateTemp(s.dir, rec.ID+".json.*")
	if err != nil {
		return fmt.Errorf("create the session record %s: %w", rec.ID, err)
	}
	name := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(name)
		return fmt.Errorf("write the session record %s: %w", rec.ID, err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return fmt.Errorf("write the session record %s: %w", rec.ID, err)
	}
	if err := os.Rename(name, filepath.Join(s.dir, rec.ID+".json")); err != nil {
		os.Remove(name)
		return fmt.Errorf("write the session record %s: %w", rec.ID, err)
	}
	return nil
}

// ensureDir creates the sessions directory when it is not there.
func (s *Store) ensureDir() error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("create the sessions directory: %w", err)
	}
	return nil
}

// ValidID reports whether id can name a session file.
//
// Only lower case hex is allowed, so an id can never reach outside the
// sessions directory.
func ValidID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// newID draws a session id: six random bytes as hex, so twelve
// characters.
func newID() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("draw a session id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// timestamp is now, in UTC, as an RFC 3339 string.
func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// newToken draws a holder token: eight random bytes as hex, so sixteen
// characters.
func newToken() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("draw a holder token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}
