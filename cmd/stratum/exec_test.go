package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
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
		{"timeout overflows a duration", []string{"--host", "box", "--timeout", "9223372037", "--", "echo"}, `--timeout is too large: "9223372037" seconds overflows the limit`},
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

// execOutcome maps a finished command to the CLI's error: zero is nil, a
// timeout is 124 with one line, a remote exit passes its code through
// silently, and a negative code (no exit status: killed by a signal or a
// transport error) is exit 1 with a line, never a raw negative code.
func TestExecOutcome(t *testing.T) {
	tests := []struct {
		name       string
		timeout    time.Duration
		res        apply.ExecResult
		wantCode   int
		wantMsg    string
		wantNoLine bool
	}{
		{"zero exit", 0, apply.ExecResult{}, 0, "", false},
		{"remote exit", 0, apply.ExecResult{ExitCode: 7}, 7, "", true},
		{"timeout", 30 * time.Second, apply.ExecResult{TimedOut: true, ExitCode: -1}, 124, "remote command timed out after 30s", false},
		{"no exit status", 0, apply.ExecResult{ExitCode: -1}, 1, "remote command on box ended without an exit status", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := execOutcome("box", tc.timeout, tc.res)
			if tc.wantCode == 0 {
				if err != nil {
					t.Fatalf("execOutcome = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("execOutcome = nil, want code %d", tc.wantCode)
			}
			if got := exitCode(err); got != tc.wantCode {
				t.Errorf("exitCode = %d, want %d", got, tc.wantCode)
			}
			if tc.wantNoLine {
				if err.Error() != "" {
					t.Errorf("message = %q, want empty so main prints no stratum line", err.Error())
				}
				return
			}
			if err.Error() != tc.wantMsg {
				t.Errorf("message = %q, want %q", err.Error(), tc.wantMsg)
			}
		})
	}
}

// TestExecStdinForwardsOnlyRealInput: a pipe, a socket or a file with
// content carries the operator's input to the remote command; a terminal,
// /dev/null, an empty file and a file already read to its end do not. A
// terminal is where the operator types, and the other three carry
// nothing, so an origin that cannot carry input is not asked to.
func TestExecStdinForwardsOnlyRealInput(t *testing.T) {
	dir := t.TempDir()

	filled := filepath.Join(dir, "filled")
	if err := os.WriteFile(filled, []byte("a line of input\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	// A file the operator has already read to its end carries nothing:
	// the descriptor sits at the end, so there is no byte left to read.
	spent := mustOpen(t, filled)
	if _, err := io.Copy(io.Discard, spent); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		file *os.File
		want bool
	}{
		{"pipe", r, true},
		{"socket", socketFile(t, dir), true},
		{"file with content", mustOpen(t, filled), true},
		{"empty file", mustOpen(t, empty), false},
		{"file already read", spent, false},
		{"null device", null, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := os.Stdin
			os.Stdin = tc.file
			t.Cleanup(func() { os.Stdin = old })

			got := execStdin()
			if (got != nil) != tc.want {
				t.Errorf("execStdin() = %v, want forwarded = %t", got, tc.want)
			}
		})
	}
}

// mustOpen opens a file for the test and fails the test when it cannot.
func mustOpen(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// TestExecStdinForwardsAFileWhoseSizeLies: a procfs file reports a size
// of zero and still reads as text, so the size cannot be the test for
// "is there anything to read". A rule that believes the size drops the
// input on the floor, and the remote command reads nothing.
func TestExecStdinForwardsAFileWhoseSizeLies(t *testing.T) {
	const path = "/proc/self/cmdline"
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("no procfs to test with: %v", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Skipf("cannot stat the procfs file: %v", err)
	}
	if info.Size() != 0 {
		t.Skipf("the procfs file reports a size of %d, not the zero this case is about", info.Size())
	}
	content, err := os.ReadFile(path)
	if err != nil || len(content) == 0 {
		t.Skipf("the procfs file reads as nothing here: %v", err)
	}

	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = old })

	got := execStdin()
	if got == nil {
		t.Fatal("execStdin() = nil, want the procfs input forwarded")
	}
	// The byte the check read was put back, so the remote command still
	// reads the file from its start.
	var one [1]byte
	n, err := got.Read(one[:])
	if err != nil || n != 1 {
		t.Fatalf("read from the forwarded input = %d bytes, %v; want 1 byte", n, err)
	}
	if one[0] != content[0] {
		t.Errorf("first forwarded byte = %q, want %q", one[0], content[0])
	}
}

// TestExecStdinHandsOverInputThatFailsToRead: a read that fails says
// nothing about whether the file has bytes left, so it is not read as
// emptiness. An input dropped on that guess never reaches the remote
// command and the operator is not told. /proc/self/mem is a regular
// file that reports a size of zero and fails the read outside the
// mapped memory, which is exactly this case.
func TestExecStdinHandsOverInputThatFailsToRead(t *testing.T) {
	const path = "/proc/self/mem"
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("no procfs to test with: %v", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Skipf("cannot stat the procfs file: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Skip("the procfs file is not a regular file here")
	}
	// Far past the end of this process's memory, so the read fails.
	const beyond = 1 << 40
	if _, err := f.Seek(beyond, io.SeekStart); err != nil {
		t.Skipf("cannot seek the procfs file: %v", err)
	}
	var one [1]byte
	if n, err := f.Read(one[:]); err == nil || n != 0 {
		t.Skipf("the read here does not fail: %d bytes, %v", n, err)
	}
	if _, err := f.Seek(beyond, io.SeekStart); err != nil {
		t.Skipf("cannot seek the procfs file: %v", err)
	}

	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = old })

	if got := execStdin(); got == nil {
		t.Fatal("execStdin() = nil, want the input handed over rather than dropped")
	}
}

// socketFile returns one end of a connected unix socket as a file, so the
// test can stand a socket in for the operator's stdin.
func socketFile(t *testing.T, dir string) *os.File {
	t.Helper()
	path := filepath.Join(dir, "sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		c, err := l.Accept()
		if err == nil {
			c.Close()
		}
	}()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	f, err := conn.(*net.UnixConn).File()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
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
