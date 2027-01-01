// Exec runs one command on one machine through the origin's exec verb.
//
// It is the machine-level half of the remote shell: the origin receives
// `exec <machine> -- <argv>` in its own argv shape (see remoteexec.Argv),
// stdout and stderr stay apart, and the remote exit code comes back as
// data rather than as a local error. A timeout is its own outcome, so a
// caller can tell "the command failed" from "the command was cut off".

package apply

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/remoteexec"
)

// execOutputCap bounds each captured stream, stdout and stderr separately.
// Over the cap the stream keeps its first execOutputCap bytes and gets a
// one-line marker on that same stream. It is a variable so tests can
// shrink it, as clientcheck does for its probe caps.
var execOutputCap = 64 * 1024

// ExecOptions is one remote command.
type ExecOptions struct {
	Host    string        // machine name; required
	Cwd     string        // working directory on the machine; empty keeps the origin's
	Timeout time.Duration // wall-clock limit; zero means no limit
	Command []string      // argv: the program first, then its arguments

	// LoginShell runs the command through a login shell, so the PATH a
	// login shell sets is the PATH the command sees. A caller that wants
	// the tools a component installed found needs this.
	LoginShell bool

	// stdoutCap and stderrCap override execOutputCap for this call (a nil
	// pointer means the package default).
	stdoutCap, stderrCap *int
}

// ExecResult is what the remote command produced. Stdout and Stderr hold
// the captured streams (each bounded by the caps), ExitCode the remote
// process's status (-1 when no status exists: a timeout or a signal), and
// TimedOut a timeout. No stdin is forwarded: commands that need input get
// it from the command line, a file, or a here-doc.
type ExecResult struct {
	Stdout    string
	Stderr    string
	ExitCode  int
	TimedOut  bool
	Truncated bool
}

// Exec runs opts.Command on opts.Host. A non-zero remote exit code or a
// timeout is reported in the result with a nil error; an error means the
// command could not be started or its outcome is unknown.
func Exec(d *config.Doc, opts ExecOptions) (ExecResult, error) {
	if opts.Host == "" {
		return ExecResult{}, fmt.Errorf("exec needs a host")
	}
	if len(opts.Command) == 0 {
		return ExecResult{}, fmt.Errorf("exec needs a command")
	}
	if opts.Timeout < 0 {
		return ExecResult{}, fmt.Errorf("timeout cannot be negative")
	}
	m, ok := d.Config.Machines[opts.Host]
	if !ok {
		return ExecResult{}, fmt.Errorf("no machine named %q", opts.Host)
	}
	if m.Origin == nil {
		return ExecResult{}, fmt.Errorf("machine %q has no origin; stratum cannot exec on it", opts.Host)
	}
	// Config validation rejects a machine whose origin is not declared, so
	// inst is always present for a validated document.
	instance := *m.Origin
	inst := d.Config.Origins[instance]
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return ExecResult{}, fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	if !hasVerb(plugin.Verbs, "exec") {
		return ExecResult{}, fmt.Errorf("origin %s (%s) does not support the %q verb", instance, inst.Type, "exec")
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return ExecResult{}, err
	}
	env, err := originEnv(d, instance, inst, m)
	if err != nil {
		return ExecResult{}, err
	}
	// An API-backed origin (instabox, sandscale) cuts a command off at its
	// own default unless STRATUM_ORIGIN_EXEC_TIMEOUT says otherwise. Pass the
	// caller's limit through so the adapter never cuts a command the caller
	// allowed to run longer; the client-side cut below is still the one that
	// reports a timeout. With no limit, the adapter's own default applies.
	if opts.Timeout > 0 {
		env["STRATUM_ORIGIN_EXEC_TIMEOUT"] = strconv.FormatInt(int64(opts.Timeout/time.Second), 10)
	}

	// One shell string either way: the origin's exec runs it with bash -c.
	// Every word is quoted individually so the client shell never splits
	// or expands an argument; shell syntax goes through an explicit
	// `bash -c '...'` command instead.
	var b strings.Builder
	if opts.Cwd != "" {
		// `cd --` ends the builtin's option parsing, so a directory that starts
		// with a dash is a directory and not a flag. A lone "-" is the one
		// operand bash reads as a word: it means the previous directory, so
		// it is written as "./-" to name the directory called "-".
		b.WriteString("cd -- " + shellQuote(remoteCwd(opts.Cwd)) + " && ")
	}
	for i, w := range opts.Command {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(shellQuote(w))
	}
	// The login shell keeps the profile, so a tool a component installed
	// is on the PATH the command sees. It still runs the loader-clearing
	// program first, so the shell itself is born unmapped.
	shellArgv := remoteexec.Argv(inst.Type, b.String())
	if opts.LoginShell {
		shellArgv = remoteexec.LoginArgv(inst.Type, b.String())
	}
	argv := append([]string{"exec", opts.Host, "--"}, shellArgv...)

	outCap, errCap := execOutputCap, execOutputCap
	if opts.stdoutCap != nil {
		outCap = *opts.stdoutCap
	}
	if opts.stderrCap != nil {
		errCap = *opts.stderrCap
	}
	var stdout, stderr cappedBuffer
	stdout.cap = outCap
	stderr.cap = errCap

	code, splitErr := runCaptureSplitTo(script, argv, env, opts.Timeout, &stdout, &stderr)
	res := ExecResult{
		Stdout:    stdout.text(),
		Stderr:    stderr.text(),
		ExitCode:  code,
		Truncated: stdout.truncated || stderr.truncated,
	}
	if splitErr != nil {
		if errors.Is(splitErr, context.DeadlineExceeded) {
			res.TimedOut = true
			res.ExitCode = -1
			return res, nil
		}
		return res, fmt.Errorf("origin %s (%s): %w", instance, inst.Type, splitErr)
	}
	return res, nil
}

// remoteCwd is the directory the remote cd is given. A lone "-" is the one
// operand bash reads as a word: it means the previous directory, so it is
// written as "./-" to name the directory called "-". Every other path is
// left as it is, absolute or relative.
func remoteCwd(dir string) string {
	if dir == "-" {
		return "./-"
	}
	return dir
}

// cappedBuffer keeps at most cap bytes and remembers whether anything was
// dropped. Bytes past the cap are discarded as they arrive rather than
// buffered and cut later, so a runaway command cannot exhaust local memory.
type cappedBuffer struct {
	buf       bytes.Buffer
	cap       int
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	room := c.cap - c.buf.Len()
	if room <= 0 {
		c.truncated = true
		return len(p), nil
	}
	if len(p) > room {
		c.buf.Write(p[:room])
		c.truncated = true
		return len(p), nil
	}
	c.buf.Write(p)
	return len(p), nil
}

// text returns the kept bytes followed by the truncation marker when the
// stream overflowed.
func (c *cappedBuffer) text() string {
	if !c.truncated {
		return c.buf.String()
	}
	return c.buf.String() + "\n[stratum: output truncated at " + fmt.Sprint(c.cap) + " bytes]\n"
}
