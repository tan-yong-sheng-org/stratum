// Package session keeps a local record and an event stream for every
// named, long-lived interaction with one machine.
//
// The record says which machine the session is on and which argv its
// input is appended to. The event stream says what happened to it, in
// order. Both live under the config directory, beside the other local
// records, so a separate process can read them while the CLI that wrote
// them is gone.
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

// EventType is what happened to a session.
type EventType string

// The event types the stream carries.
const (
	EventOpen  EventType = "open"
	EventInput EventType = "input"
	EventClose EventType = "close"
	EventError EventType = "error"
)

// Record is one session: the machine it is on, the argv its input is
// appended to, and where it stands.
type Record struct {
	ID        string   `json:"id"`
	Kind      Kind     `json:"kind"`
	Name      string   `json:"name"`
	Host      string   `json:"host"`
	Command   []string `json:"command"`
	State     State    `json:"state"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Event is one thing that happened to a session.
//
// The result fields belong to the command an event carries: an open or a
// close has no command and no result. ExitCode and Truncated are
// pointers so "no command ran" and "the command exited 0" stay
// different on the wire.
type Event struct {
	Time      string    `json:"time"`
	Type      EventType `json:"type"`
	Command   []string  `json:"command,omitempty"`
	ExitCode  *int      `json:"exit_code,omitempty"`
	Stdout    string    `json:"stdout,omitempty"`
	Stderr    string    `json:"stderr,omitempty"`
	Truncated *bool     `json:"truncated,omitempty"`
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
// short and filesystem safe.
func (s *Store) Create(kind Kind, name, host string, command []string) (Record, error) {
	if err := s.ensureDir(); err != nil {
		return Record{}, err
	}
	id, err := newID()
	if err != nil {
		return Record{}, err
	}
	now := timestamp()
	rec := Record{
		ID:        id,
		Kind:      kind,
		Name:      name,
		Host:      host,
		Command:   append([]string{}, command...),
		State:     StateOpen,
		CreatedAt: now,
		UpdatedAt: now,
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
func (s *Store) Get(id string) (Record, error) {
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
	rec, err := s.Get(id)
	if err != nil {
		return Event{}, err
	}
	if ev.Time == "" {
		ev.Time = timestamp()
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
// so a retried close is not a new thing in the stream.
func (s *Store) Close(id string) (Record, error) {
	rec, err := s.Get(id)
	if err != nil {
		return Record{}, err
	}
	if rec.State == StateClosed {
		return rec, nil
	}
	ev, err := s.Append(id, Event{Type: EventClose})
	if err != nil {
		return Record{}, err
	}
	rec.State = StateClosed
	rec.UpdatedAt = ev.Time
	if err := s.write(rec); err != nil {
		return Record{}, err
	}
	return rec, nil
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
