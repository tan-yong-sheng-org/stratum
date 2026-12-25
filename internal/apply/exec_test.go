package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/remoteexec"
)

// fakeExecDoc is a document with one machine, "box", on an origin instance
// "work1" of type "fake". writeFakeOrigin installs the fake origin script
// under the document directory and returns the argv log path.
func fakeExecDoc(t *testing.T, verbs ...string) (*config.Doc, string) {
	t.Helper()
	dir := t.TempDir()
	log := writeFakeOrigin(t, dir)
	instance := "work1"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: verbs},
		},
	}
	return d, log
}

// TestExecFindsAToolTheKitInstalled proves the exec path carries the kit's
// own prefix: a tool a component installed in $HOME/.local/bin is found by
// its name, even though the machine's own PATH does not carry that
// directory.
func TestExecFindsAToolTheKitInstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "kit-tool"), []byte("#!/usr/bin/env bash\necho kit-tool-ran\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	d, _ := fakeExecDoc(t, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"kit-tool"}})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, stderr = %q; the tool in %s was not on the PATH", res.ExitCode, res.Stderr, bin)
	}
	if res.Stdout != "kit-tool-ran\n" {
		t.Errorf("Stdout = %q, want the tool's output", res.Stdout)
	}
}

func TestExecKeepsStreamsAndExitCodeApart(t *testing.T) {
	d, log := fakeExecDoc(t, "exists", "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"sh", "-c", "echo to-out; echo to-err >&2; exit 7"}})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.TimedOut {
		t.Error("a plain non-zero exit was reported as a timeout")
	}
	if res.ExitCode != 7 {
		t.Errorf("ExitCode = %d, want 7", res.ExitCode)
	}
	if res.Stdout != "to-out\n" {
		t.Errorf("Stdout = %q, want only the stdout line", res.Stdout)
	}
	if res.Stderr != "to-err\n" {
		t.Errorf("Stderr = %q, want only the stderr line", res.Stderr)
	}
	if res.Truncated {
		t.Error("Truncated set on short output")
	}

	// A shell-parsed origin receives the issue #109 argv shape: the
	// @program@ marker followed by one program word.
	calls := readArgvLog(t, log)
	if len(calls) != 1 {
		t.Fatalf("origin exec calls = %d, want 1", len(calls))
	}
	if len(calls[0]) != 2 || calls[0][0] != remoteexec.ProgramMarker {
		t.Errorf("recorded argv = %q, want [@program@, program]", calls[0])
	}
}

func TestExecZeroExit(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"echo", "hi"}})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode != 0 || res.Stdout != "hi\n" || res.Stderr != "" || res.TimedOut || res.Truncated {
		t.Errorf("res = %+v, want exit 0 and stdout hi", res)
	}
}

func TestExecCwdAndQuoting(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	// A cwd with a space, a single quote, a semicolon and a command
	// substitution. None of it may act on the remote shell.
	dir := filepath.Join(t.TempDir(), "a b'c; touch pwned $(touch pwned)")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	arg := `it's; echo $((1+1)) $(id) ` + "`id`"
	res, err := Exec(d, ExecOptions{
		Host:    "box",
		Cwd:     dir,
		Command: []string{"sh", "-c", `cd .. && pwd; printf '%s' "$1"`, "sh", arg},
	})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, stderr = %q", res.ExitCode, res.Stderr)
	}
	lines := strings.SplitN(res.Stdout, "\n", 2)
	if len(lines) != 2 || lines[0] != filepath.Dir(dir) {
		t.Fatalf("cwd not applied: stdout = %q, want first line %q", res.Stdout, filepath.Dir(dir))
	}
	if lines[1] != arg {
		t.Errorf("argument = %q, want it passed through untouched: %q", lines[1], arg)
	}
	// If the cwd or the argument had been expanded, `touch pwned` would
	// have run somewhere under the test's temp dir or the working dir.
	if _, err := os.Stat("pwned"); err == nil {
		t.Fatal("shell syntax in the argument or cwd ran: ./pwned exists")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "pwned")); err == nil {
		t.Fatal("shell syntax in the argument or cwd ran: a pwned file exists")
	}
}

func TestExecCwdStartingWithDashIsADirectory(t *testing.T) {
	d, log := fakeExecDoc(t, "exec")
	// The remote cwd is relative, so it only starts with a dash when the
	// origin's own working directory is the one holding the "-p" directory.
	t.Chdir(t.TempDir())
	if err := os.Mkdir("-p", 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := Exec(d, ExecOptions{Host: "box", Cwd: "-p", Command: []string{"pwd"}})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, stderr = %q; the cwd was parsed as a cd option", res.ExitCode, res.Stderr)
	}
	if !strings.HasSuffix(res.Stdout, "/-p\n") {
		t.Errorf("Stdout = %q, want the pwd of the -p directory", res.Stdout)
	}

	// The recorded program is quoted for the outer shell, so pin only the
	// part that does not depend on that quoting: the cd must end its
	// option parsing before the directory.
	calls := readArgvLog(t, log)
	if len(calls) != 1 || len(calls[0]) != 2 || !strings.Contains(calls[0][1], "cd -- ") {
		t.Errorf("script = %q, want a cd that ends options before the directory", calls)
	}
}

func TestExecCwdNamedDashIsADirectory(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	// "-" is bash's own word for the previous directory, so a cwd of "-"
	// has to name the directory called "-" and not move to the previous
	// one. The remote cwd is relative, so the origin's working directory
	// is the one holding that directory.
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("-", 0o755); err != nil {
		t.Fatal(err)
	}
	// The origin's shell prints the resolved path, so the expectation is
	// the resolved parent too. The comparison is exact: a suffix check
	// would also pass for the previous directory when that one happened
	// to be named "-", which is the case the test is about.
	parent, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}

	res, err := Exec(d, ExecOptions{Host: "box", Cwd: "-", Command: []string{"pwd"}})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, stderr = %q", res.ExitCode, res.Stderr)
	}
	if want := filepath.Join(parent, "-") + "\n"; res.Stdout != want {
		t.Errorf("Stdout = %q, want %q", res.Stdout, want)
	}
}

func TestExecForwardsItsTimeoutToTheOrigin(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	// The API-backed origins cut a command off at their own default unless
	// this variable moves it; the caller's limit must win over an inherited
	// value, so start from a different one.
	t.Setenv("STRATUM_ORIGIN_EXEC_TIMEOUT", "600")

	res, err := Exec(d, ExecOptions{
		Host:    "box",
		Timeout: 90 * time.Second,
		Command: []string{"sh", "-c", `printf %s "$STRATUM_ORIGIN_EXEC_TIMEOUT"`},
	})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.Stdout != "90" {
		t.Errorf("STRATUM_ORIGIN_EXEC_TIMEOUT = %q, want the caller's 90", res.Stdout)
	}
}

func TestExecTimeout(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	start := time.Now()
	res, err := Exec(d, ExecOptions{
		Host:    "box",
		Timeout: 300 * time.Millisecond,
		Command: []string{"sh", "-c", "echo before; sleep 30"},
	})
	if err != nil {
		t.Fatalf("a timeout is an outcome, not an error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("Exec took %s; the timeout did not stop the command", elapsed)
	}
	if !res.TimedOut {
		t.Fatal("TimedOut = false, want true")
	}
	if res.ExitCode != -1 {
		t.Errorf("ExitCode = %d, want -1 on timeout", res.ExitCode)
	}
	if res.Stdout != "before\n" {
		t.Errorf("Stdout = %q, want the output printed before the cut-off", res.Stdout)
	}
}

func TestExecTruncatesEachStreamAtItsOwnCap(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	outCap, errCap := 16, 8
	res, err := Exec(d, ExecOptions{
		Host:      "box",
		Command:   []string{"sh", "-c", "printf '0123456789abcdefghij'; printf 'ABCDEFGHIJKL' >&2"},
		stdoutCap: &outCap,
		stderrCap: &errCap,
	})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if !res.Truncated {
		t.Error("Truncated = false, want true")
	}
	wantOut := "0123456789abcdef\n[stratum: output truncated at 16 bytes]\n"
	if res.Stdout != wantOut {
		t.Errorf("Stdout = %q, want %q", res.Stdout, wantOut)
	}
	wantErr := "ABCDEFGH\n[stratum: output truncated at 8 bytes]\n"
	if res.Stderr != wantErr {
		t.Errorf("Stderr = %q, want %q", res.Stderr, wantErr)
	}
	if res.ExitCode != 0 {
		t.Errorf("ExitCode = %d, want 0", res.ExitCode)
	}
}

func TestExecShortOutputIsNotTruncated(t *testing.T) {
	d, _ := fakeExecDoc(t, "exec")
	n := 5
	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printf", "12345"}, stdoutCap: &n, stderrCap: &n})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.Truncated || res.Stdout != "12345" {
		t.Errorf("res = %+v, want exactly the 5 bytes and no marker", res)
	}
}

func TestExecDefaultCapIsSixtyFourKiB(t *testing.T) {
	if execOutputCap != 64*1024 {
		t.Fatalf("execOutputCap = %d, want 65536", execOutputCap)
	}
	d, _ := fakeExecDoc(t, "exec")
	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"sh", "-c", "head -c 70000 /dev/zero | tr '\\0' x"}})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	marker := "\n[stratum: output truncated at 65536 bytes]\n"
	if !res.Truncated {
		t.Fatal("Truncated = false on 70000 bytes of output")
	}
	if len(res.Stdout) != 65536+len(marker) || !strings.HasSuffix(res.Stdout, marker) {
		t.Errorf("len(Stdout) = %d, want the 65536-byte cap plus the marker", len(res.Stdout))
	}
	if res.Stderr != "" {
		t.Errorf("Stderr = %q, want the marker on stdout only", res.Stderr)
	}
}

func TestExecRefusesUnusableInvocations(t *testing.T) {
	d, _ := fakeExecDoc(t, "exists")
	plain := "plain"
	d.Config.Origins[plain] = config.Origin{Type: "plain"}
	d.Config.Machines["tiny"] = config.Machine{Origin: &plain}
	d.Config.Machines["loose"] = config.Machine{}

	for _, tc := range []struct {
		name string
		opts ExecOptions
		want string
	}{
		{"no host", ExecOptions{Command: []string{"true"}}, "exec needs a host"},
		{"no command", ExecOptions{Host: "box"}, "exec needs a command"},
		{"negative timeout", ExecOptions{Host: "box", Command: []string{"true"}, Timeout: -time.Second}, "timeout cannot be negative"},
		{"missing machine", ExecOptions{Host: "nope", Command: []string{"true"}}, `no machine named "nope"`},
		{"no origin", ExecOptions{Host: "loose", Command: []string{"true"}}, "has no origin"},
		{"plugin not loaded", ExecOptions{Host: "tiny", Command: []string{"true"}}, `origin plugin "plain" is not loaded`},
		{"no exec verb", ExecOptions{Host: "box", Command: []string{"true"}}, `does not support the "exec" verb`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Exec(d, tc.opts)
			if err == nil {
				t.Fatal("Exec succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}
		})
	}
}

// stdinFile returns a file holding the given input, positioned at its
// start. The contract takes a file, not a reader, so the input is
// handed over the way the CLI hands it over: a descriptor the child
// reads to its end.
func stdinFile(t *testing.T, content string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write the input file: %v", err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open the input file: %v", err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// TestExecRefusesAnOriginThatCannotCarryTheInput: an origin whose manifest
// does not declare the exec-stdin capability is refused when the caller
// gives the command some input. The refusal names the origin and the
// machine, and the origin is not called at all.
func TestExecRefusesAnOriginThatCannotCarryTheInput(t *testing.T) {
	d, log := fakeExecDoc(t, "exists", "exec")

	_, err := Exec(d, ExecOptions{
		Host:    "box",
		Command: []string{"cat"},
		Stdin:   stdinFile(t, "a line of input\n"),
	})
	if err == nil {
		t.Fatal("Exec succeeded, want a refusal: the origin cannot carry the input")
	}
	for _, want := range []string{"work1", "fake", "box", "exec-stdin"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to name %q", err.Error(), want)
		}
	}
	if calls := readArgvLog(t, log); len(calls) != 0 {
		t.Errorf("origin exec calls = %d, want 0: the command must not run", len(calls))
	}
}

// TestExecForwardsTheInputToAnOriginThatCarriesIt: an origin that declares
// the exec-stdin capability gets the input, and the remote command reads it
// to its end the way ssh hands stdin to a remote command.
func TestExecForwardsTheInputToAnOriginThatCarriesIt(t *testing.T) {
	d, _ := fakeExecDoc(t, "exists", "exec")
	d.Origins["fake"].Capabilities = []string{"exec-stdin"}

	res, err := Exec(d, ExecOptions{
		Host:    "box",
		Command: []string{"cat"},
		Stdin:   stdinFile(t, "a line of input\n"),
	})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, stderr = %q", res.ExitCode, res.Stderr)
	}
	if res.Stdout != "a line of input\n" {
		t.Errorf("Stdout = %q, want the input read back by the command", res.Stdout)
	}
}

// TestCappedBufferMarker checks the marker goes on its own line even when
// the kept bytes do not end in a newline.
func TestCappedBufferMarker(t *testing.T) {
	c := cappedBuffer{cap: 3}
	c.Write([]byte("ab"))
	c.Write([]byte("cdef"))
	if got := c.text(); got != "abc" {
		t.Errorf("text() = %q", got)
	}
	if got := c.answer(scrubSet{}); got != "abc\n[stratum: output truncated at 3 bytes]\n" {
		t.Errorf("answer() = %q", got)
	}
	if !c.truncated {
		t.Error("truncated = false")
	}

	// Exactly at the cap is not truncation.
	full := cappedBuffer{cap: 3}
	full.Write([]byte("abc"))
	if full.text() != "abc" || full.truncated {
		t.Errorf("text() = %q truncated=%v, want abc and false", full.text(), full.truncated)
	}
	if got := full.answer(scrubSet{}); got != "abc" {
		t.Errorf("answer() = %q", got)
	}
}
