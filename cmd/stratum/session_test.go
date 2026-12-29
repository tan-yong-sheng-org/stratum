package main

import (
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
		{"the holder token after the words", []string{id, "hello", "--holder", "tok"}, []string{"hello"}, "tok", false},
		{"an inline holder token after the words", []string{id, "hello", "--holder=tok"}, []string{"hello"}, "tok", false},
		{"the json flag between the words", []string{id, "hello", "--json", "world"}, []string{"hello", "world"}, "", true},
		{"a command flag after the words", []string{id, "ls", "-la"}, []string{"ls", "-la"}, "", false},
		{"a flag after the separator is the command's own", []string{id, "hello", "--", "--holder", "tok"}, []string{"hello", "--holder", "tok"}, "", false},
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
		{"a flag as the holder token", []string{"abc123", "--holder", "--json", "hello"}, "--holder needs a value"},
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
