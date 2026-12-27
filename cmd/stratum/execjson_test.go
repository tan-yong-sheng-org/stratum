package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// execJSONFields is the object `stratum exec --json` writes, read back by
// the tests.
type execJSONFields struct {
	Host      string `json:"host"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	TimedOut  bool   `json:"timed_out"`
	Truncated bool   `json:"truncated"`
}

// captureStderr runs fn with stderr captured.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	done := make(chan string)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				sb.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		done <- sb.String()
	}()
	fn()
	w.Close()
	os.Stderr = old
	return <-done
}

// runExecJSON runs one `stratum exec --json` and returns what the command
// wrote: stdout, stderr and the error the CLI would exit with.
func runExecJSON(t *testing.T, args []string) (string, string, error) {
	t.Helper()
	var runErr error
	var stderr string
	stdout := captureStdout(t, func() {
		stderr = captureStderr(t, func() {
			runErr = runExec(args)
		})
	})
	return stdout, stderr, runErr
}

// decodeExecJSON reads the one JSON object the command wrote. It returns the
// object and whatever followed it, so a second object is not missed.
func decodeExecJSON(t *testing.T, out string) (execJSONFields, string) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(out))
	var got execJSONFields
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("the output is not one JSON object: %v\noutput: %s", err, out)
	}
	var extra json.RawMessage
	rest := ""
	if err := dec.Decode(&extra); err != io.EOF {
		rest = out
	}
	return got, rest
}

// A command that worked: one JSON object, carrying what the remote printed
// and how it ended. The raw streams are not written to this process's
// streams as well: the object is the only output.
func TestExecJSONWritesOneObject(t *testing.T) {
	sessionFixture(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "marker"), "")

	stdout, stderr, err := runExecJSON(t, []string{
		"--host", "testbox", "--cwd", dir, "--json", "--",
		"sh", "-c", "ls marker; echo out; echo err >&2",
	})
	if err != nil {
		t.Fatalf("runExec: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the JSON object is the only output", stderr)
	}
	got, rest := decodeExecJSON(t, stdout)
	if rest != "" {
		t.Errorf("stdout carries more than the one object: %q", rest)
	}
	if got.Host != "testbox" {
		t.Errorf("host = %q, want %q", got.Host, "testbox")
	}
	// The marker file is in the directory --cwd named, so the flag still
	// reaches the remote command.
	if got.Stdout != "marker\nout\n" {
		t.Errorf("stdout = %q, want %q", got.Stdout, "marker\nout\n")
	}
	if got.Stderr != "err\n" {
		t.Errorf("stderr = %q, want %q", got.Stderr, "err\n")
	}
	if got.ExitCode != 0 {
		t.Errorf("exit_code = %d, want 0", got.ExitCode)
	}
	if got.TimedOut {
		t.Error("timed_out = true, want false")
	}
	if got.Truncated {
		t.Error("truncated = true, want false")
	}
}

// A command that runs past the timeout: the object says the run timed out,
// the CLI still exits 124, and the plain mode's timeout line is not printed
// beside the object.
func TestExecJSONSaysTheRunTimedOut(t *testing.T) {
	sessionFixture(t)
	stdout, stderr, err := runExecJSON(t, []string{
		"--host", "testbox", "--timeout", "1", "--json", "--", "sleep", "30",
	})
	if err == nil {
		t.Fatal("runExec returned no error, want the timeout status")
	}
	if got := exitCode(err); got != 124 {
		t.Errorf("exit code = %d, want 124", got)
	}
	if msg := err.Error(); msg != "" {
		t.Errorf("message = %q, want empty so main prints no timeout line", msg)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the JSON object is the only output", stderr)
	}
	got, rest := decodeExecJSON(t, stdout)
	if rest != "" {
		t.Errorf("stdout carries more than the one object: %q", rest)
	}
	if !got.TimedOut {
		t.Error("timed_out = false, want true")
	}
	// The remote never got to exit, so it has no exit status of its own.
	if got.ExitCode != -1 {
		t.Errorf("exit_code = %d, want -1", got.ExitCode)
	}
}

// A remote command that exits 124 is not a timeout: the object says so, and
// the CLI's exit code is the remote's 124 either way.
func TestExecJSONTellsARemoteExit124FromATimeout(t *testing.T) {
	sessionFixture(t)
	stdout, stderr, err := runExecJSON(t, []string{
		"--host", "testbox", "--json", "--", "sh", "-c", "exit 124",
	})
	if err == nil {
		t.Fatal("runExec returned no error, want the remote's exit code")
	}
	if got := exitCode(err); got != 124 {
		t.Errorf("exit code = %d, want 124", got)
	}
	if msg := err.Error(); msg != "" {
		t.Errorf("message = %q, want empty so main prints no line of its own", msg)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the JSON object is the only output", stderr)
	}
	got, rest := decodeExecJSON(t, stdout)
	if rest != "" {
		t.Errorf("stdout carries more than the one object: %q", rest)
	}
	if got.ExitCode != 124 {
		t.Errorf("exit_code = %d, want 124", got.ExitCode)
	}
	if got.TimedOut {
		t.Error("timed_out = true, want false")
	}
}

// A remote command killed by a signal ends without an exit status. The
// object says so, the CLI still exits 1, and the plain mode's line about a
// missing status is not printed beside the object: a script reading the
// object must not find plain text on the other stream.
func TestExecJSONSaysTheRunEndedWithoutAStatus(t *testing.T) {
	sessionFixture(t)
	stdout, stderr, err := runExecJSON(t, []string{
		"--host", "testbox", "--json", "--", "sh", "-c", "kill -TERM $$",
	})
	if err == nil {
		t.Fatal("runExec returned no error, want the status of a run without an exit status")
	}
	if got := exitCode(err); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	if msg := err.Error(); msg != "" {
		t.Errorf("message = %q, want empty so main prints no line of its own", msg)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the JSON object is the only output", stderr)
	}
	got, rest := decodeExecJSON(t, stdout)
	if rest != "" {
		t.Errorf("stdout carries more than the one object: %q", rest)
	}
	if got.ExitCode != -1 {
		t.Errorf("exit_code = %d, want -1: the run ended without an exit status", got.ExitCode)
	}
	if got.TimedOut {
		t.Error("timed_out = true, want false")
	}
}

// The flag is a switch: it takes no value, and the parser refuses one
// rather than reading it as the flag with a value nobody looks at.
func TestParseExecArgsJSON(t *testing.T) {
	a, err := parseExecArgs([]string{"--host", "box", "--json", "--", "echo"})
	if err != nil {
		t.Fatalf("parseExecArgs failed: %v", err)
	}
	if !a.JSON {
		t.Error("JSON = false, want true")
	}
	_, err = parseExecArgs([]string{"--host", "box", "--json=true", "--", "echo"})
	if err == nil {
		t.Fatal("parseExecArgs accepted --json=true, want it refused")
	}
	if !strings.Contains(err.Error(), "--json takes no value") {
		t.Errorf("error = %q, want it to say --json takes no value", err.Error())
	}
}
