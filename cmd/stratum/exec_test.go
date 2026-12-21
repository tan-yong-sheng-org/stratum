package main

import (
	"strings"
	"testing"
	"time"
)

// parseExecArgs turns `[dir] --host NAME [--cwd DIR] [--timeout SECONDS] --
// COMMAND [ARG...]` into execArgs. Everything after the first literal "--"
// belongs to the remote command untouched, flags may be written as
// "--flag V" or "--flag=V", and a missing or flag-looking value is refused
// rather than swallowed.
func TestParseExecArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want execArgs
	}{
		{
			name: "host and command",
			args: []string{"--host", "box", "--", "echo", "hi"},
			want: execArgs{Host: "box", Command: []string{"echo", "hi"}},
		},
		{
			name: "dir before flags",
			args: []string{"/cfg", "--host", "box", "--", "true"},
			want: execArgs{Dir: "/cfg", Host: "box", Command: []string{"true"}},
		},
		{
			name: "inline values and cwd",
			args: []string{"--host=box", "--cwd=/srv/app", "--", "pwd"},
			want: execArgs{Host: "box", Cwd: "/srv/app", Command: []string{"pwd"}},
		},
		{
			name: "timeout in whole seconds",
			args: []string{"--host", "box", "--timeout", "30", "--", "sleep", "1"},
			want: execArgs{Host: "box", Timeout: 30 * time.Second, Command: []string{"sleep", "1"}},
		},
		{
			name: "first dash dash ends the flags",
			args: []string{"--host", "box", "--", "sh", "-c", "echo -- --host"},
			want: execArgs{Host: "box", Command: []string{"sh", "-c", "echo -- --host"}},
		},
		{
			name: "dash leading command words are kept",
			args: []string{"--host", "box", "--", "ls", "-la", "--color=never"},
			want: execArgs{Host: "box", Command: []string{"ls", "-la", "--color=never"}},
		},
		{
			name: "flags in any order before the command",
			args: []string{"--timeout=5", "--cwd", "rel/dir", "--host", "box", "--", "make"},
			want: execArgs{Host: "box", Cwd: "rel/dir", Timeout: 5 * time.Second, Command: []string{"make"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseExecArgs(tc.args)
			if err != nil {
				t.Fatalf("parseExecArgs(%q) failed: %v", tc.args, err)
			}
			if got.Dir != tc.want.Dir || got.Host != tc.want.Host || got.Cwd != tc.want.Cwd || got.Timeout != tc.want.Timeout {
				t.Errorf("parseExecArgs(%q) = {Dir:%q Host:%q Cwd:%q Timeout:%v}, want {Dir:%q Host:%q Cwd:%q Timeout:%v}",
					tc.args, got.Dir, got.Host, got.Cwd, got.Timeout, tc.want.Dir, tc.want.Host, tc.want.Cwd, tc.want.Timeout)
			}
			if strings.Join(got.Command, "\x00") != strings.Join(tc.want.Command, "\x00") || len(got.Command) != len(tc.want.Command) {
				t.Errorf("parseExecArgs(%q) Command = %q, want %q", tc.args, got.Command, tc.want.Command)
			}
		})
	}
}

// Every unusable invocation is refused with a message that names what is
// missing or wrong, before any config is loaded.
func TestParseExecArgsRejects(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"no host", []string{"--", "echo"}, "exec needs --host NAME"},
		{"empty inline host", []string{"--host=", "--", "echo"}, "--host needs a machine name"},
		{"host missing value", []string{"--host"}, "--host needs a value"},
		{"host swallows a flag", []string{"--host", "--cwd", "/x", "--", "echo"}, "--host needs a value"},
		{"no command", []string{"--host", "box"}, "exec needs a command after --"},
		{"dash dash with nothing after", []string{"--host", "box", "--"}, "exec needs a command after --"},
		{"flag without dash dash", []string{"--host", "box", "echo", "hi"}, `unexpected argument "echo"`},
		{"unknown flag", []string{"--host", "box", "--nope", "--", "echo"}, `unexpected argument "--nope"`},
		{"cwd missing value", []string{"--host", "box", "--cwd"}, "--cwd needs a value"},
		{"cwd swallows a flag", []string{"--cwd", "--host", "box", "--", "echo"}, "--cwd needs a value"},
		{"empty inline cwd", []string{"--host", "box", "--cwd=", "--", "echo"}, "--cwd needs a directory"},
		{"timeout missing value", []string{"--host", "box", "--timeout", "--", "echo"}, "--timeout needs a value"},
		{"timeout zero", []string{"--host", "box", "--timeout", "0", "--", "echo"}, `--timeout needs whole seconds greater than 0, got "0"`},
		{"timeout negative", []string{"--host", "box", "--timeout", "-1", "--", "echo"}, "--timeout needs a value"},
		{"timeout not a number", []string{"--host", "box", "--timeout", "abc", "--", "echo"}, `--timeout needs whole seconds greater than 0, got "abc"`},
		{"timeout fractional", []string{"--host", "box", "--timeout", "1.5", "--", "echo"}, `--timeout needs whole seconds greater than 0, got "1.5"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseExecArgs(tc.args)
			if err == nil {
				t.Fatalf("parseExecArgs(%q) accepted, want error containing %q", tc.args, tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("parseExecArgs(%q) error = %q, want it to contain %q", tc.args, err.Error(), tc.wantErr)
			}
		})
	}
}

// run("exec", ...) goes through the same parser, so a bad invocation fails
// with the same message before any config directory is touched.
func TestRunExecRejectsBadInvocations(t *testing.T) {
	if err := run([]string{"exec", "--host", "box"}); err == nil || !strings.Contains(err.Error(), "exec needs a command after --") {
		t.Fatalf("run(exec --host box) = %v, want the missing command error", err)
	}
	if err := run([]string{"exec", "--", "echo", "hi"}); err == nil || !strings.Contains(err.Error(), "exec needs --host NAME") {
		t.Fatalf("run(exec -- echo hi) = %v, want the missing host error", err)
	}
}
