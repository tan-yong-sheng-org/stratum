package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/session"
)

// TestParseSessionOpenArgs covers the flags of `session open`: the two
// ways a value is written, the repeated --command, the "--" that ends
// the flags, and the values that are refused.
func TestParseSessionOpenArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want sessionOpenArgs
	}{
		{
			name: "the three flags",
			args: []string{"--host", "box", "--kind", "browser", "--name", "demo"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindBrowser, Name: "demo"},
		},
		{
			name: "inline values",
			args: []string{"--host=box", "--kind=agent", "--name=demo"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindAgent, Name: "demo"},
		},
		{
			name: "one command word",
			args: []string{"--host", "box", "--kind", "browser", "--name", "demo", "--command", "/bin/echo"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindBrowser, Name: "demo", Command: []string{"/bin/echo"}},
		},
		{
			name: "a command of several words",
			args: []string{"--host", "box", "--kind", "browser", "--name", "demo", "--command", "agent-browser", "--command=--session", "--command", "demo"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindBrowser, Name: "demo", Command: []string{"agent-browser", "--session", "demo"}},
		},
		{
			name: "a dash leading word is written inline",
			args: []string{"--host", "box", "--kind", "browser", "--name", "demo", "--command=--session"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindBrowser, Name: "demo", Command: []string{"--session"}},
		},
		{
			name: "the first dash dash ends the flags",
			args: []string{"--host", "box", "--kind", "browser", "--name", "demo", "--", "agent-browser", "--session", "demo"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindBrowser, Name: "demo", Command: []string{"agent-browser", "--session", "demo"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSessionOpenArgs(tc.args)
			if err != nil {
				t.Fatalf("parseSessionOpenArgs: %v", err)
			}
			if got.Host != tc.want.Host || got.Kind != tc.want.Kind || got.Name != tc.want.Name {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			if strings.Join(got.Command, " ") != strings.Join(tc.want.Command, " ") {
				t.Errorf("command = %v, want %v", got.Command, tc.want.Command)
			}
		})
	}
}

// TestParseSessionOpenArgsRefuses covers the arguments that are not a
// session: a missing flag, a kind that is not a kind, a flag-looking
// value and a word that is not a flag at all.
func TestParseSessionOpenArgsRefuses(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no host", args: []string{"--kind", "browser", "--name", "demo"}, want: "--host"},
		{name: "no kind", args: []string{"--host", "box", "--name", "demo"}, want: "--kind"},
		{name: "no name", args: []string{"--host", "box", "--kind", "browser"}, want: "--name"},
		{name: "an unknown kind", args: []string{"--host", "box", "--kind", "robot", "--name", "demo"}, want: "--kind"},
		{name: "a flag as the host", args: []string{"--host", "--kind", "browser", "--name", "demo"}, want: "--host needs a value"},
		{name: "an unknown flag", args: []string{"--host", "box", "--kind", "browser", "--name", "demo", "--nope"}, want: "unexpected argument"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSessionOpenArgs(tc.args)
			if err == nil {
				t.Fatal("parseSessionOpenArgs: want an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}
		})
	}
}

// TestParseSessionInputArgs covers the input words: they are argv, even
// when they start with a dash, and the id is refused when it is not one.
func TestParseSessionInputArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantID  string
		wantArg []string
	}{
		{
			name:    "one word",
			args:    []string{"0123456789ab", "hello"},
			wantID:  "0123456789ab",
			wantArg: []string{"hello"},
		},
		{
			name:    "a dash leading word is kept",
			args:    []string{"0123456789ab", "--verbose"},
			wantID:  "0123456789ab",
			wantArg: []string{"--verbose"},
		},
		{
			name:    "the separator is dropped",
			args:    []string{"0123456789ab", "--", "--verbose"},
			wantID:  "0123456789ab",
			wantArg: []string{"--verbose"},
		},
		{
			name:    "no words",
			args:    []string{"0123456789ab"},
			wantID:  "0123456789ab",
			wantArg: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, argv, err := parseSessionInputArgs(tc.args)
			if err != nil {
				t.Fatalf("parseSessionInputArgs: %v", err)
			}
			if id != tc.wantID {
				t.Errorf("id = %q, want %q", id, tc.wantID)
			}
			if strings.Join(argv, " ") != strings.Join(tc.wantArg, " ") {
				t.Errorf("argv = %v, want %v", argv, tc.wantArg)
			}
		})
	}
}

// TestParseSessionInputArgsRefuses covers an id that is not an id and a
// missing one.
func TestParseSessionInputArgsRefuses(t *testing.T) {
	if _, _, err := parseSessionInputArgs(nil); err == nil {
		t.Error("parseSessionInputArgs with no id: want an error")
	}
	if _, _, err := parseSessionInputArgs([]string{"../../etc/passwd", "hello"}); err == nil {
		t.Error("parseSessionInputArgs with a path as the id: want an error")
	}
}

// TestParseSessionIDArgs covers the id of a show or close invocation.
func TestParseSessionIDArgs(t *testing.T) {
	id, err := parseSessionIDArgs("show", []string{"0123456789ab"})
	if err != nil {
		t.Fatalf("parseSessionIDArgs: %v", err)
	}
	if id != "0123456789ab" {
		t.Errorf("id = %q, want %q", id, "0123456789ab")
	}
	if _, err := parseSessionIDArgs("show", nil); err == nil {
		t.Error("parseSessionIDArgs with no id: want an error")
	}
	if _, err := parseSessionIDArgs("close", []string{"not an id"}); err == nil {
		t.Error("parseSessionIDArgs with a word as the id: want an error")
	}
	if _, err := parseSessionIDArgs("close", []string{"0123456789ab", "extra"}); err == nil {
		t.Error("parseSessionIDArgs with two ids: want an error")
	}
}

// TestRunSessionRecordsAndReadsASession drives the verb end to end over
// a scratch config directory: open writes the record, list and show read
// it back, and close marks it closed.
func TestRunSessionRecordsAndReadsASession(t *testing.T) {
	t.Setenv("STRATUM_CONFIG_DIR", t.TempDir())

	var openErr error
	out := captureStdout(t, func() {
		openErr = runSession([]string{"open", "--host", "box", "--kind", "browser", "--name", "demo", "--command", "/bin/echo"})
	})
	if openErr != nil {
		t.Fatalf("session open: %v", openErr)
	}
	id := strings.TrimSpace(out)
	if !session.ValidID(id) {
		t.Fatalf("the printed id = %q, want a session id", id)
	}

	var listErr error
	list := captureStdout(t, func() {
		listErr = runSession([]string{"list", "--json"})
	})
	if listErr != nil {
		t.Fatalf("session list: %v", listErr)
	}
	var records []session.Record
	if err := json.Unmarshal([]byte(list), &records); err != nil {
		t.Fatalf("the list is not a JSON array: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("the list has %d records, want 1", len(records))
	}
	if records[0].ID != id || records[0].Kind != session.KindBrowser || records[0].Host != "box" {
		t.Errorf("the record = %+v, want the session that was opened", records[0])
	}

	var showErr error
	shown := captureStdout(t, func() {
		showErr = runSession([]string{"show", id, "--json"})
	})
	if showErr != nil {
		t.Fatalf("session show: %v", showErr)
	}
	var detail session.Detail
	if err := json.Unmarshal([]byte(shown), &detail); err != nil {
		t.Fatalf("the show output is not JSON: %v", err)
	}
	if detail.Session.ID != id {
		t.Errorf("the session = %+v, want %s", detail.Session, id)
	}
	if len(detail.Events) != 1 || detail.Events[0].Type != session.EventOpen {
		t.Errorf("the events = %+v, want one open event", detail.Events)
	}

	var closeErr error
	closed := captureStdout(t, func() {
		closeErr = runSession([]string{"close", id})
	})
	if closeErr != nil {
		t.Fatalf("session close: %v", closeErr)
	}
	if strings.TrimSpace(closed) != id {
		t.Errorf("close printed %q, want the id %q", strings.TrimSpace(closed), id)
	}
	var afterErr error
	after := captureStdout(t, func() {
		afterErr = runSession([]string{"show", id, "--json"})
	})
	if afterErr != nil {
		t.Fatalf("session show: %v", afterErr)
	}
	detail = session.Detail{}
	if err := json.Unmarshal([]byte(after), &detail); err != nil {
		t.Fatalf("the show output is not JSON: %v", err)
	}
	if detail.Session.State != session.StateClosed {
		t.Errorf("the state = %q, want %q", detail.Session.State, session.StateClosed)
	}
	if len(detail.Events) != 2 || detail.Events[1].Type != session.EventClose {
		t.Errorf("the events = %+v, want the open event and the close event", detail.Events)
	}
}

// TestRunSessionListEmptyIsAnEmptyArray covers the JSON of a store with
// nothing in it: an array, not null.
func TestRunSessionListEmptyIsAnEmptyArray(t *testing.T) {
	t.Setenv("STRATUM_CONFIG_DIR", t.TempDir())
	var listErr error
	out := captureStdout(t, func() {
		listErr = runSession([]string{"list", "--json"})
	})
	if listErr != nil {
		t.Fatalf("session list: %v", listErr)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("the list = %q, want %q", strings.TrimSpace(out), "[]")
	}
}

// TestRunSessionNamesItsSubcommands covers the two places a reader looks
// to learn which session subcommands exist: the switch and the error
// the command prints when it does not recognise one.
func TestRunSessionNamesItsSubcommands(t *testing.T) {
	err := runSession(nil)
	if err == nil {
		t.Fatal("runSession with no subcommand: want an error")
	}
	for _, verb := range []string{"open", "list", "show", "input", "close"} {
		if !strings.Contains(err.Error(), verb) {
			t.Errorf("error = %q, want it to name %q", err, verb)
		}
	}
	if err := runSession([]string{"fly"}); err == nil {
		t.Error("runSession with an unknown subcommand: want an error")
	}
}
