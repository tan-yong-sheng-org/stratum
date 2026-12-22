package main

import (
	"reflect"
	"strings"
	"testing"
)

// parseSSHArgs turns `[dir] --host NAME [--print] [-- SSH OPTION...]` into
// sshArgs. Everything after the first literal "--" belongs to ssh
// untouched, flags may be written as "--flag V" or "--flag=V", and a
// missing or flag-looking value is refused rather than swallowed.
func TestParseSSHArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want sshArgs
	}{
		{
			name: "host only",
			args: []string{"--host", "box"},
			want: sshArgs{Host: "box"},
		},
		{
			name: "dir before flags",
			args: []string{"/cfg", "--host", "box"},
			want: sshArgs{Dir: "/cfg", Host: "box"},
		},
		{
			name: "inline host",
			args: []string{"--host=box"},
			want: sshArgs{Host: "box"},
		},
		{
			name: "print",
			args: []string{"--host", "box", "--print"},
			want: sshArgs{Host: "box", Print: true},
		},
		{
			name: "options after the separator",
			args: []string{"--host", "box", "--", "-L", "8080:localhost:3000"},
			want: sshArgs{Host: "box", Args: []string{"-L", "8080:localhost:3000"}},
		},
		{
			name: "first dash dash ends the flags",
			args: []string{"--host", "box", "--", "--print"},
			want: sshArgs{Host: "box", Args: []string{"--print"}},
		},
		{
			name: "no options after the separator",
			args: []string{"--host", "box", "--"},
			want: sshArgs{Host: "box", Args: []string{}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSSHArgs(tc.args)
			if err != nil {
				t.Fatalf("parseSSHArgs(%v) failed: %v", tc.args, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseSSHArgs(%v) = %+v, want %+v", tc.args, got, tc.want)
			}
		})
	}
}

// TestParseSSHArgsRejects: a call without a machine, a flag without a
// value, and a word that is not a flag are all refused, so a mistyped
// command fails before it reaches a machine.
func TestParseSSHArgsRejects(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "no host",
			args: []string{"--print"},
			want: "ssh needs --host NAME",
		},
		{
			name: "host without a value",
			args: []string{"--host"},
			want: "--host needs a value",
		},
		{
			name: "host swallowing a flag",
			args: []string{"--host", "--print"},
			want: "--host needs a value",
		},
		{
			name: "empty inline host",
			args: []string{"--host="},
			want: "--host needs a machine name",
		},
		{
			name: "unknown flag",
			args: []string{"--host", "box", "--nope"},
			want: `unexpected argument "--nope"`,
		},
		{
			name: "a word that is not a flag",
			args: []string{"--host", "box", "echo"},
			want: `unexpected argument "echo"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSSHArgs(tc.args)
			if err == nil {
				t.Fatalf("parseSSHArgs(%v) was accepted", tc.args)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("parseSSHArgs(%v) error = %q, want it to contain %q", tc.args, err.Error(), tc.want)
			}
		})
	}
}

// TestSSHArgvPutsOptionsBeforeTheDestination: ssh reads its own options
// from before the destination and treats the same word after it as a
// remote command, so a port forward has to land before the host.
func TestSSHArgvPutsOptionsBeforeTheDestination(t *testing.T) {
	got := sshArgv("/tmp/cfg", "fake-box", []string{"-L", "8080:localhost:3000"})
	want := []string{"-F", "/tmp/cfg", "-L", "8080:localhost:3000", "fake-box"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sshArgv = %v, want %v", got, want)
	}
	got = sshArgv("/tmp/cfg", "fake-box", nil)
	want = []string{"-F", "/tmp/cfg", "fake-box"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sshArgv = %v, want %v", got, want)
	}
}
