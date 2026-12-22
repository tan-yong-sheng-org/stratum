package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/apply"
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
			name: "an option value after the separator",
			args: []string{"--host", "box", "--", "-p", "2222"},
			want: sshArgs{Host: "box", Args: []string{"-p", "2222"}},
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
// value, a flag that takes none, and a word after the separator that ssh
// would read as its destination are each refused.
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
			name: "host with an empty value",
			args: []string{"--host="},
			want: "--host needs a machine name",
		},
		{
			name: "an unknown flag",
			args: []string{"--host", "box", "--session"},
			want: `unexpected argument "--session"`,
		},
		{
			name: "print with a value",
			args: []string{"--host", "box", "--print=false"},
			want: "--print takes no value",
		},
		{
			name: "a word after the separator",
			args: []string{"--host", "box", "--", "otherhost"},
			want: `the argument "otherhost" after -- would be the ssh destination`,
		},
		{
			name: "a word after the separator and an option",
			args: []string{"--host", "box", "--", "-v", "otherhost"},
			want: `the argument "otherhost" after -- would be the ssh destination`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSSHArgs(tc.args)
			if err == nil {
				t.Fatalf("parseSSHArgs(%v) must be refused", tc.args)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("parseSSHArgs(%v) error = %q, want it to contain %q",
					tc.args, err.Error(), tc.want)
			}
		})
	}
}

// TestSSHArgvPutsOptionsBeforeTheDestination: ssh reads its options from
// before the destination, so the operator's options go there and the
// destination goes last.
func TestSSHArgvPutsOptionsBeforeTheDestination(t *testing.T) {
	got := sshArgv("/tmp/config", "fake-box", []string{"-p", "2222"})
	want := []string{"-F", "/tmp/config", "-p", "2222", "fake-box"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sshArgv = %v, want %v", got, want)
	}
}

// fakeSSHScript stands in for the operator's ssh client: it records the
// command line it was given, the mode of the config file it was pointed
// at and that file's path, then exits with the code it is given. The
// contract is checked without a host and without whatever ssh client
// this machine happens to have.
const fakeSSHScript = `#!/usr/bin/env bash
printf '%s\n' "$@" > "$STRATUM_FAKE_SSH_ARGS"
stat -c '%a' "$2" > "$STRATUM_FAKE_SSH_MODE"
printf '%s\n' "$2" > "$STRATUM_FAKE_SSH_PATH"
exit "${STRATUM_FAKE_SSH_EXIT:-0}"
`

// TestSSHSessionRunsTheOperatorSSH: the block goes into a file of its own
// that only its owner can read, ssh is pointed at it with the operator's
// own options before the destination, ssh's exit code is stratum's, and
// the file is gone when the session ends.
func TestSSHSessionRunsTheOperatorSSH(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	argsFile := filepath.Join(dir, "args")
	modeFile := filepath.Join(dir, "mode")
	pathFile := filepath.Join(dir, "path")
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(fakeSSHScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STRATUM_FAKE_SSH_ARGS", argsFile)
	t.Setenv("STRATUM_FAKE_SSH_MODE", modeFile)
	t.Setenv("STRATUM_FAKE_SSH_PATH", pathFile)
	t.Setenv("STRATUM_FAKE_SSH_EXIT", "42")

	block := apply.SSHBlock{Block: "Host fake-box\n  HostName 10.0.0.1\n", Host: "fake-box"}
	err := sshSession(block, []string{"-p", "2222"})
	var coded interface{ ExitCode() int }
	if !errors.As(err, &coded) {
		t.Fatalf("sshSession returned %v, want ssh's own exit code", err)
	}
	if coded.ExitCode() != 42 {
		t.Errorf("sshSession exit code = %d, want ssh's own code 42", coded.ExitCode())
	}

	raw, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read the recorded command line: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("ssh was given %v, want the config file, the options and the destination", lines)
	}
	if lines[0] != "-F" {
		t.Errorf("ssh argv[0] = %q, want %q", lines[0], "-F")
	}
	if lines[2] != "-p" || lines[3] != "2222" {
		t.Errorf("ssh argv = %v, want the operator's options before the destination", lines)
	}
	if lines[4] != "fake-box" {
		t.Errorf("ssh argv[4] = %q, want the destination %q", lines[4], "fake-box")
	}

	mode, err := os.ReadFile(modeFile)
	if err != nil {
		t.Fatalf("read the recorded mode: %v", err)
	}
	if got := strings.TrimSpace(string(mode)); got != "600" {
		t.Errorf("the ssh config file mode = %q, want %q", got, "600")
	}

	path, err := os.ReadFile(pathFile)
	if err != nil {
		t.Fatalf("read the recorded config path: %v", err)
	}
	if _, err := os.Stat(strings.TrimSpace(string(path))); !os.IsNotExist(err) {
		t.Errorf("the ssh config file is still there after the session: %v", err)
	}
}
