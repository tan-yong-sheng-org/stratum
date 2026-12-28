package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/session"
)

// TestParseSessionOpenArgs covers the flags of `session open`: the two
// ways a value is written, the repeated --command, the "--" that ends
// the flags, the ttl, the json flag, and the values that are refused.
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
		{
			name: "a ttl and the json flag",
			args: []string{"--host", "box", "--kind", "browser", "--name", "demo", "--ttl", "5m", "--json"},
			want: sessionOpenArgs{Host: "box", Kind: session.KindBrowser, Name: "demo", TTL: 5 * time.Minute, JSON: true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSessionOpenArgs(tc.args)
			if err != nil {
				t.Fatalf("parseSessionOpenArgs(%v): %v", tc.args, err)
			}
			if got.Host != tc.want.Host {
				t.Errorf("host = %q, want %q", got.Host, tc.want.Host)
			}
			if got.Kind != tc.want.Kind {
				t.Errorf("kind = %q, want %q", got.Kind, tc.want.Kind)
			}
			if got.Name != tc.want.Name {
				t.Errorf("name = %q, want %q", got.Name, tc.want.Name)
			}
			if got.TTL != tc.want.TTL {
				t.Errorf("ttl = %s, want %s", got.TTL, tc.want.TTL)
			}
			if got.JSON != tc.want.JSON {
				t.Errorf("json = %v, want %v", got.JSON, tc.want.JSON)
			}
			if strings.Join(got.Command, " ") != strings.Join(tc.want.Command, " ") {
				t.Errorf("command = %q, want %q", got.Command, tc.want.Command)
			}
		})
	}
}

// TestParseSessionOpenArgsRefuses covers the values `session open` turns
// down: the three required flags, an unknown kind, a flag used as a
// value, an unknown flag, and a ttl that is not a duration.
func TestParseSessionOpenArgsRefuses(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no host", []string{"--kind", "terminal", "--name", "demo"}, "session open needs --host NAME"},
		{"no kind", []string{"--host", "box", "--name", "demo"}, "session open needs --kind KIND"},
		{"no name", []string{"--host", "box", "--kind", "terminal"}, "session open needs --name LABEL"},
		{"an unknown kind", []string{"--host", "box", "--kind", "mouse", "--name", "demo"}, "--kind needs one of"},
		{"a flag as the host", []string{"--host", "--kind", "--name", "demo"}, "--host needs a value"},
		{"an unknown flag", []string{"--host", "box", "--kind", "terminal", "--name", "demo", "--nope"}, "unexpected argument"},
		{"a ttl that is not a duration", []string{"--host", "box", "--kind", "terminal", "--name", "demo", "--ttl", "soon"}, "--ttl needs a duration"},
		{"a ttl of zero", []string{"--host", "box", "--kind", "terminal", "--name", "demo", "--ttl", "0s"}, "--ttl needs a duration that is longer than zero"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSessionOpenArgs(tc.args)
			if err == nil {
				t.Fatalf("parseSessionOpenArgs(%v) accepted the arguments", tc.args)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to say %q", err.Error(), tc.want)
			}
		})
	}
}

// TestParseSessionInputArgs covers the flags and the words of
// `session input`: the id comes first, the flags come after it, and
// everything that is not a flag is the input.
func TestParseSessionInputArgs(t *testing.T) {
	const id = "abc123"
	tests := []struct {
		name       string
		args       []string
		wantArgv   []string
		wantHolder string
		wantJSON   bool
	}{
		{"the id alone", []string{id}, nil, "", false},
		{"the words are the input", []string{id, "hello", "world"}, []string{"hello", "world"}, "", false},
		{"the json flag", []string{id, "--json", "hello"}, []string{"hello"}, "", true},
		{"the holder token", []string{id, "--holder", "tok", "hello"}, []string{"hello"}, "tok", false},
		{"an inline holder token", []string{id, "--holder=tok", "hello"}, []string{"hello"}, "tok", false},
		{"a dash leading word after the separator", []string{id, "--", "-x"}, []string{"-x"}, "", false},
		{"the json flag after the words", []string{id, "hello", "--json"}, []string{"hello"}, "", true},
		{"the json flag after the separator", []string{id, "--", "hello", "--json"}, []string{"hello", "--json"}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSessionInputArgs(tc.args)
			if err != nil {
				t.Fatalf("parseSessionInputArgs(%v): %v", tc.args, err)
			}
			if got.id != id {
				t.Errorf("id = %q, want %q", got.id, id)
			}
			if strings.Join(got.argv, " ") != strings.Join(tc.wantArgv, " ") {
				t.Errorf("argv = %q, want %q", got.argv, tc.wantArgv)
			}
			if got.holder != tc.wantHolder {
				t.Errorf("holder = %q, want %q", got.holder, tc.wantHolder)
			}
			if got.asJSON != tc.wantJSON {
				t.Errorf("json = %v, want %v", got.asJSON, tc.wantJSON)
			}
		})
	}
}

// TestParseSessionInputArgsRefuses covers the values `session input`
// turns down: a missing id, an id that is not an id, an unknown flag
// and a holder token with no value.
func TestParseSessionInputArgsRefuses(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no id", nil, "session input needs a session id"},
		{"an id that is not an id", []string{"../../etc/passwd", "hello"}, "is not a session id"},
		{"an unknown flag", []string{"abc123", "-x"}, "unexpected argument"},
		{"a holder token with no value", []string{"abc123", "--holder"}, "--holder needs a value"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSessionInputArgs(tc.args)
			if err == nil {
				t.Fatalf("parseSessionInputArgs(%v) accepted the arguments", tc.args)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to say %q", err.Error(), tc.want)
			}
		})
	}
}

// TestSessionIDArg covers the session id of a verb that takes one: one
// word, and that word is an id.
func TestSessionIDArg(t *testing.T) {
	tests := []struct {
		name  string
		verb  string
		words []string
		want  string
		fail  string
	}{
		{name: "one id", verb: "show", words: []string{"abc123"}, want: "abc123"},
		{name: "no word", verb: "show", words: nil, fail: "session show needs a session id"},
		{name: "two words", verb: "show", words: []string{"abc123", "def456"}, fail: "session show needs a session id"},
		{name: "a word that is not an id", verb: "show", words: []string{"../../etc/passwd"}, fail: "is not a session id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sessionIDArg(tc.verb, tc.words)
			if tc.fail != "" {
				if err == nil {
					t.Fatalf("sessionIDArg(%q, %v) accepted the words", tc.verb, tc.words)
				}
				if !strings.Contains(err.Error(), tc.fail) {
					t.Fatalf("error = %q, want it to say %q", err.Error(), tc.fail)
				}
				return
			}
			if err != nil {
				t.Fatalf("sessionIDArg(%q, %v): %v", tc.verb, tc.words, err)
			}
			if got != tc.want {
				t.Errorf("id = %q, want %q", got, tc.want)
			}
		})
	}
}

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

// openSession records a session and returns its id and its holder token.
func openSession(t *testing.T) (string, string) {
	t.Helper()
	out := captureStdout(t, func() {
		if err := runSession([]string{"open", "--host", "testbox", "--kind", "terminal", "--name", "demo"}); err != nil {
			t.Fatalf("session open: %v", err)
		}
	})
	fields := strings.Fields(out)
	if len(fields) != 2 {
		t.Fatalf("session open printed %q, want the id and the holder token on two lines", out)
	}
	return fields[0], fields[1]
}

// configDir is the config directory the fixture points the CLI at.
func configDir() string {
	return os.Getenv("STRATUM_CONFIG_DIR")
}

// sessionFixture writes a config directory with one machine that runs on
// the operator's own machine, so a session can be driven end to end
// without a vendor.
//
// The local origin is the kit's own: the command runs here, so the test
// needs no account, no network and no machine.
func sessionFixture(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("STRATUM_CONFIG_DIR", dir)
	t.Setenv("STRATUM_KIT_DIR", dir)
	t.Setenv("STRATUM_USER_HOME", t.TempDir())

	writeFile(t, filepath.Join(dir, "config.toml"), strings.Join([]string{
		"[kit]",
		"version = 1",
		"default_runtime = \"bare\"",
		"",
		"[origins.here]",
		"type = \"local\"",
		"",
		"[machines.testbox]",
		"origin = \"here\"",
		"",
		"[secrets]",
		"",
	}, "\n"))
	writeFile(t, filepath.Join(dir, "auth.json"), "{}")
	copyTree(t, filepath.Join("..", "..", "config", "schema"), filepath.Join(dir, "schema"))
	copyTree(t, filepath.Join("..", "..", "config", "origins", "local"), filepath.Join(dir, "origins", "local"))
}

// copyTree copies a directory tree, file modes included: an origin
// script that loses its executable bit cannot be run.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
	if err != nil {
		t.Fatalf("copy %s: %v", src, err)
	}
}
