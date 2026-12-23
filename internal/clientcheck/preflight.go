// Package preflight evaluates the read-only checks a client plugin
// declares before it is linked.
//
// A client pairs a machine with an app by running the app's CLI, so the
// link fails late and inside a shell script when the CLI is missing, too
// old, or not the build the plugin expects. The client declares those
// checks in client.toml instead, and both `stratum apply` and
// `stratum doctor` run them here, so the plan and the diagnostic cannot
// disagree about what a client needs.
//
// Every check is read-only: it looks the binary up on PATH and, for a
// version check, asks the binary for its version. Nothing here starts a
// service, mints a token, or writes state, which is what lets doctor run
// the same checks without a live host.
package clientcheck

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/version"
)

// versionTimeout bounds one --version call. A CLI that hangs when
// asked for its version must not hang the link or the doctor with it.
//
// It is a variable so a test can shorten it; nothing else changes it.
var versionTimeout = 30 * time.Second

// versionOutputCap bounds how much of a --version output the kit reads.
// A version line is a few bytes, so this is far above any of them: it
// exists so that a CLI which prints far more than its version - a help
// dump, a debug log - cannot make the kit hold an unbounded amount of
// output in memory.
//
// It is a variable so a test can shorten it; nothing else changes it.
var versionOutputCap int64 = 64 * 1024

// Severity of a finding. A blocking finding stops apply; a warning is
// reported and the link continues.
const (
	Blocking = "blocking"
	Warning  = "warning"
)

// Finding is the result of one declared check.
type Finding struct {
	// ID is the check's id from client.toml.
	ID string
	// Kind is the check's kind: binary, min_version or probe.
	Kind string
	// Severity is blocking or warning.
	Severity string
	// Failure is the exit-code class a failed probe declared: incompatible,
	// wrong_mode or no_link. Empty for the other kinds.
	Failure string
	// OK is false when the check failed.
	OK bool
	// Detail says what was found, in words an operator can act on.
	Detail string
}

// Blocking reports whether the finding stops apply.
func (f Finding) Blocking() bool { return f.Severity == Blocking }

// Check runs the checks the client declares for the LOCAL side and
// returns one finding per check, in declaration order. A client that
// declares none returns nil, which callers read as "nothing to check"
// rather than "all passed".
//
// A check that names the remote side is not run here: it needs the
// target, and the target is not reachable from the operator's machine.
func Check(c *config.ClientPlugin) []Finding {
	var out []Finding
	for _, p := range c.Preflight {
		if p.Side == SideRemote {
			continue
		}
		out = append(out, checkOne(p))
	}
	return out
}

func checkOne(p config.ClientPreflight) Finding {
	severity := p.Severity
	if severity == "" {
		severity = Blocking
	}
	f := Finding{ID: p.ID, Kind: p.Kind, Severity: severity, OK: true}

	if p.Kind == "probe" {
		return checkProbe(p, f)
	}

	// A bin is a NAME to look up on PATH, not a path to run. A value
	// that carries a path separator would let a plugin point the kit
	// at any file it can name, and the file would then be executed by
	// apply and doctor. Such a value is refused here rather than
	// passed to the lookup.
	if strings.ContainsRune(p.Bin, '/') || strings.ContainsRune(p.Bin, os.PathSeparator) {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not a command name; a bin must be looked up on PATH", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}

	path, err := lookPath(p.Bin)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not on PATH", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	if p.Kind == "binary" {
		f.Detail = path
		return f
	}

	// min_version: ask the binary and compare.
	found, err := readVersion(path)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read the version of %s: %v", p.Bin, err)
		return f
	}
	cmp, err := version.Compare(found, p.MinVersion)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not compare %s version %q with required %q", p.Bin, found, p.MinVersion)
		return f
	}
	if cmp < 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is %s, older than required %s", p.Bin, found, p.MinVersion)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	f.Detail = fmt.Sprintf("%s is %s (requires >= %s)", p.Bin, found, p.MinVersion)
	return f
}

// pathExport is the PATH prefix a preflight command runs under, so a binary
// the kit installs into is one the checks find too. Callers run checks
// through a login shell (`bash -lc`), which already sources the profile;
// this covers install locations the profile does not.
//
// The local side uses it too: the binary lookup and the probe that follows
// must see the same PATH, or a valid install is found by one and missed by
// the other.
const pathExport = `export PATH="$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH"; `

// pathDirs are the install locations the kit's scripts prepend to PATH
// before they look a binary up - the same list clientcheck.RemotePathExport
// exports on the target. A local check has to find the binary the script
// would find, so the lookup searches them after PATH.
var pathDirs = []string{".local/bin", ".bun/bin", ".magpie/bin"}

// lookPath resolves bin on PATH, then in the kit's install directories. It
// mirrors the remote preflight's PATH export, so a binary installed where
// the scripts install it is found by the same check on either side.
func lookPath(bin string) (string, error) {
	path, err := exec.LookPath(bin)
	if err == nil {
		return path, nil
	}
	home, herr := os.UserHomeDir()
	if herr != nil {
		return "", err
	}
	for _, dir := range pathDirs {
		candidate := filepath.Join(home, dir, bin)
		if info, serr := os.Stat(candidate); serr == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", err
}

// checkProbe runs a declared read-only command locally. It passes when
// the command exits 0; the command's own test decides what "ready" means
// (a service active, an address reachable, a flag the CLI supports).
//
// The command is bounded in time and output, like --version: a probe
// that hangs must not hang the link or the doctor.
func checkProbe(p config.ClientPreflight, f Finding) Finding {
	f.Failure = p.Failure
	if f.Failure == "" {
		f.Failure = FailureWrongMode
	}
	out, code, err := probeCommand(p.Command)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("probe %q could not run: %v", p.Command, err)
		return f
	}
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("probe %q exited %d: %s", p.Command, code, tail(out, probeDetailBytes))
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	f.Detail = fmt.Sprintf("probe %q passed", p.Command)
	return f
}

// The probe classes a client.toml may name, and the exit code each maps
// to. They are the same words the schema allows.
const (
	FailureIncompatible = "incompatible"
	FailureWrongMode    = "wrong_mode"
	FailureNoLink       = "no_link"
)

// probeTimeout bounds one probe command. A probe that hangs must not
// hang the link or the doctor with it.
//
// It is a variable so a test can shorten it; nothing else changes it.
var probeTimeout = 30 * time.Second

// probeOutputCap bounds how much of a probe's output the kit reads. A
// probe prints a line or two; the cap exists so a command that prints
// far more cannot make the kit hold an unbounded amount of it.
//
// It is a variable so a test can shorten it; nothing else changes it.
var probeOutputCap int64 = 64 * 1024

// probeDetailBytes is how much of a failed probe's output the finding
// carries. Enough to name the cause, not enough to flood the report.
const probeDetailBytes = 400

// TailWriter is an io.Writer that keeps only the last limit bytes
// written, so a command that prints without end cannot make the kit
// hold an unbounded amount of output. It is set as both stdout and
// stderr, so their interleaving is preserved up to the cap.
type TailWriter struct {
	// Limit is how many trailing bytes are kept.
	Limit int
	buf   []byte
}

func (w *TailWriter) Write(p []byte) (int, error) {
	if w.Limit <= 0 {
		return len(p), nil
	}
	w.buf = append(w.buf, p...)
	if len(w.buf) > 2*w.Limit {
		w.buf = append([]byte(nil), w.buf[len(w.buf)-w.Limit:]...)
	}
	return len(p), nil
}

// String returns the kept tail.
func (w *TailWriter) String() string {
	if len(w.buf) > w.Limit {
		return string(w.buf[len(w.buf)-w.Limit:])
	}
	return string(w.buf)
}

// probeCommand runs one probe command and returns its output and exit
// code. It is a variable so a test can replace it; nothing else changes
// it.
//
// The output is bounded by probeOutputCap and kept as a tail, so a probe
// that prints a banner before its answer still shows the answer. The
// timeout is classified by how the child ended: a child that exited on
// its own before the deadline reports its exit code even when the
// deadline expired as it did, while a child the deadline killed is a
// timeout.
var probeCommand = func(command string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-lc", pathExport+command)
	cmd.WaitDelay = probeTimeout
	var out TailWriter
	out.Limit = int(probeOutputCap)
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err == nil {
		return out.String(), 0, nil
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ProcessState.Exited() {
		// The child exited on its own, with or without the deadline
		// expiring as it did. Its code is the probe's answer.
		return out.String(), ee.ExitCode(), nil
	}
	if ctx.Err() != nil {
		return out.String(), -1, fmt.Errorf("did not answer within %s", probeTimeout)
	}
	return out.String(), -1, err
}

// tail returns the last n bytes of s, on a line boundary where there is
// one, so a finding names the cause rather than a fragment of it.
func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	s = s[len(s)-n:]
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	return s
}

// readVersion runs `bin --version` and returns the first version it
// prints. The output is read from stdout only: a CLI that prints its
// version on stderr is not one of the three this kit ships.
//
// The call is bounded in both directions. The output is read through a
// capped reader, so a CLI that prints far more than its version cannot
// make the kit hold an unbounded amount of it in memory, and the
// deadline is enforced against the child AND against a process that
// outlives it: CommandContext kills only the direct child, so a CLI
// that leaves a helper holding stdout open would otherwise block the
// wait forever. The pipe is closed once the deadline passes, which ends
// the read, and WaitDelay bounds the wait for the child to be reaped.
func readVersion(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), versionTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "--version")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	// A grace period for the child to be reaped after the deadline: the
	// context kills the child when it ends, and this bounds how long the
	// wait for it may take afterwards.
	cmd.WaitDelay = versionTimeout
	if err := cmd.Start(); err != nil {
		return "", err
	}

	// The read is capped. One byte past the cap is enough to know the
	// output was over it, and the cap is far above any version line, so
	// a CLI that prints its version is never affected by it.
	//
	// The read runs in its own goroutine because it has to end on its
	// own: the child may leave a helper holding stdout open, in which
	// case the read never reaches EOF on its own and only the deadline
	// can end it.
	type readResult struct {
		out []byte
		err error
	}
	reads := make(chan readResult, 1)
	go func() {
		out, rerr := io.ReadAll(io.LimitReader(stdout, versionOutputCap+1))
		reads <- readResult{out: out, err: rerr}
	}()

	var res readResult
	timedOut := false
	select {
	case res = <-reads:
	case <-ctx.Done():
		// The deadline passed. A read that has already completed is
		// preferred over the deadline: both select cases can be ready
		// at once and Go picks one at random, so without this drain a
		// version that arrives as the timeout expires would be
		// reported as a timeout and fail a working binary.
		select {
		case res = <-reads:
		default:
			// Closing the pipe ends the read, so a helper that
			// outlives the child cannot hold the kit open.
			timedOut = true
			_ = stdout.Close()
			res = <-reads
		}
	}

	overCap := int64(len(res.out)) > versionOutputCap
	if overCap {
		// The output is over the cap, so the rest of it is not read.
		// Closing the pipe releases the child, which would otherwise
		// stay blocked writing into a pipe nobody reads.
		cancel()
		_ = stdout.Close()
	}
	// Wait runs only after the read has finished: Wait closes the pipe
	// when the child exits, and a read that is still running would be
	// cut short by it.
	waitErr := cmd.Wait()

	if timedOut {
		return "", fmt.Errorf("%s --version did not answer within %s", path, versionTimeout)
	}
	if res.err != nil {
		return "", res.err
	}
	if overCap {
		// The over-cap case is reported ahead of the wait error: the
		// child was killed to stop it writing more output, so the
		// kill is a consequence of the cap, not the fault.
		return "", fmt.Errorf("%s --version printed more than %d bytes; a version line is expected", path, versionOutputCap)
	}
	// A read that completed as the deadline expired is authoritative:
	// the context killed the child only because the answer arrived at
	// the boundary, so the wait error is a consequence of that race,
	// not a fault in the binary.
	//
	// The deadline kill is told apart from a natural failure by the
	// exit code: a killed process has no exit code of its own, so the
	// wait reports -1, while a CLI that failed on its own reports the
	// code it exited with. Checking only whether the context expired
	// would accept a CLI that had already failed, because the context
	// can expire after the child exited.
	if waitErr != nil && !killedByDeadline(cmd, ctx) {
		return "", waitErr
	}
	p, err := version.Parse(string(res.out))
	if err != nil {
		return "", fmt.Errorf("no X.Y.Z version in %q", strings.TrimSpace(string(res.out)))
	}
	return p.String(), nil
}

// killedByDeadline reports whether the command was killed rather than
// having exited on its own.
//
// A process the deadline killed never got to exit, so the wait reports
// an exit code of -1 and the error is a signal. A CLI that failed on
// its own exits with a code of its own, which is a real failure and
// must not be forgiven.
//
// Both facts are needed. The signal alone says only that the process
// was killed by some signal, which a CLI may do to itself; the expired
// context alone says only that the deadline passed, which can happen
// after the child has already exited on its own. Only together do they
// say the deadline killed this child.
func killedByDeadline(cmd *exec.Cmd, ctx context.Context) bool {
	if ctx.Err() == nil {
		// The deadline had not passed, so this child was not killed by
		// it.
		return false
	}
	if cmd.ProcessState == nil {
		return false
	}
	return cmd.ProcessState.ExitCode() == -1
}
