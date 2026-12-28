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
	"os"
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

// execStdinCapability is the name an origin declares when its exec verb
// can carry the command's input. The name is free-form, like every other
// capability in the kit; this one is the kit's to read.
const execStdinCapability = "exec-stdin"

// kitPathExport is the PATH the tools the kit installs live under. A
// machine's own PATH does not carry those directories - the component
// install scripts put a CLI in $HOME/.local/bin, and the machine's PATH
// stops at /usr/bin - so a command named after a tool a component
// installed would not be found without it. Every script the kit runs on
// a machine carries it - exec, the component probe, the component
// install, the update, the invalidation and the delete - so one
// constant keeps them all the same.
const kitPathExport = `export PATH="$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH"`

// ExecOptions is one remote command.
type ExecOptions struct {
	Host    string        // machine name; required
	Cwd     string        // working directory on the machine; empty keeps the origin's
	Timeout time.Duration // wall-clock limit; zero means no limit
	Command []string      // argv: the program first, then its arguments

	// Stdin is the input the remote command reads. Nil means no input is
	// forwarded, which is what the MCP path wants: its own stdin is the
	// JSON-RPC protocol, and a plugin that read it would eat the session.
	//
	// It is a file, not a reader, because a file is the only shape
	// os/exec can hand to a child without a copy goroutine. A reader is
	// copied by a goroutine that Wait blocks on until the reader reaches
	// its end, so a reader that never ends leaves the command waiting
	// forever after it has already exited. A file is connected to the
	// child's descriptor directly, and the child reads it to its end on
	// its own.
	Stdin *os.File

	// LoginShell runs the command through a login shell, so the PATH a
	// login shell sets is the PATH the command sees. A caller that wants
	// the tools a component installed found needs this.
	LoginShell bool

	// StdoutCap and StderrCap override execOutputCap for this call (a nil
	// pointer means the package default). A caller whose command writes
	// more than the default - an agent's stream, which carries a whole
	// tool catalog before its first reply - raises the window here.
	StdoutCap, StderrCap *int
}

// ExecResult is what the remote command produced. Stdout and Stderr hold
// the captured streams (each bounded by the caps), ExitCode the remote
// process's status (-1 when no status exists: a timeout or a signal), and
// TimedOut a timeout. The input the command read is not in the result:
// it went to the command, not back from it.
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
	// An origin that cannot carry the input must not be told to: the bytes
	// would be dropped and the operator would never know. The origin
	// declares the trait it has in its manifest, so the kit can refuse
	// before the command runs.
	if opts.Stdin != nil && !plugin.HasCapability(execStdinCapability) {
		return ExecResult{}, fmt.Errorf(
			"origin %s (%s) cannot carry the input of a command on machine %q: it does not declare the %q capability",
			instance, inst.Type, opts.Host, execStdinCapability)
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return ExecResult{}, err
	}
	env, err := originEnv(d, instance, inst, m)
	if err != nil {
		return ExecResult{}, err
	}
	// The values the origin was handed are the ones that must not travel
	// back in an answer: an adapter that prints its environment would
	// otherwise put a credential in the agent's transcript.
	set := originScrubSet(d, env)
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
	// The tool a component installed is in the kit's own prefix, which the
	// machine's PATH does not carry: the prefix goes back before the
	// command runs, so the command the operator names is the command that
	// runs. The export sits in the command string, so it holds for a login
	// shell too - the profile runs first and may set PATH, and the export
	// follows it.
	b.WriteString(kitPathExport + "; ")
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
	if opts.StdoutCap != nil {
		outCap = *opts.StdoutCap
	}
	if opts.StderrCap != nil {
		errCap = *opts.StderrCap
	}
	var stdout, stderr cappedBuffer
	stdout.cap = outCap
	stdout.overlap = set.overlap()
	stderr.cap = errCap
	stderr.overlap = set.overlap()

	code, splitErr := runCaptureSplitTo(script, argv, env, opts.Timeout, opts.Stdin, &stdout, &stderr)
	// The script ran, so the origin saw the call: count it even when the
	// command timed out or was interrupted. A spawn failure never reached
	// the origin.
	if originRan(splitErr) {
		countInstanceVerb(d, instance, "exec")
	}
	// The origin's output is the command's output, and the origin's own
	// diagnostics. A value from the origin's environment in either is
	// replaced: this text lands in the agent transcript, and the agent has no
	// business reading the operator's key. The transcript is the durable copy,
	// so the rule holds whether the command worked or failed.
	res := ExecResult{
		Stdout:    stdout.answer(set),
		Stderr:    stderr.answer(set),
		ExitCode:  code,
		Truncated: stdout.truncated || stderr.truncated || stdout.cut || stderr.cut,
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
//
// The last overlap bytes past the cap are kept as well. The scrub runs
// before the cap is applied, so a value that straddles the cap has to be
// whole in the text the scrub sees.
type cappedBuffer struct {
	buf       bytes.Buffer
	tail      []byte
	cap       int
	overlap   int
	truncated bool
	cut       bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	room := c.cap - c.buf.Len()
	if room <= 0 {
		c.truncated = true
		c.keepTail(p)
		return len(p), nil
	}
	if len(p) > room {
		c.buf.Write(p[:room])
		c.truncated = true
		c.keepTail(p[room:])
		return len(p), nil
	}
	c.buf.Write(p)
	return len(p), nil
}

// keepTail holds on to the last overlap bytes that came past the cap.
func (c *cappedBuffer) keepTail(p []byte) {
	if c.overlap <= 0 {
		return
	}
	c.tail = append(c.tail, p...)
	if len(c.tail) > c.overlap {
		c.tail = c.tail[len(c.tail)-c.overlap:]
	}
}

// text returns the bytes the capture kept, the overlap included.
func (c *cappedBuffer) text() string {
	return c.buf.String() + string(c.tail)
}

// answer returns the text of the stream with the values that must not reach
// an agent replaced.
//
// The scrub runs before the cap is applied, so a value that straddles the
// cap is still whole and is replaced whole; the result is cut to the cap
// afterwards, so replacing a value can never grow the answer past it.
func (c *cappedBuffer) answer(set scrubSet) string {
	text := set.scrub(c.text())
	if len(text) > c.cap {
		text = trimPartialReplacement(text[:c.cap])
		c.cut = true
	}
	if c.truncated || c.cut {
		text += fmt.Sprintf("\n[stratum: output truncated at %d bytes]\n", c.cap)
	}
	return text
}

// trimPartialReplacement drops the half of a replacement marker that a cut
// left at the end of the text.
func trimPartialReplacement(text string) string {
	for i := 1; i < len(redactedValue); i++ {
		if strings.HasSuffix(text, redactedValue[:i]) {
			return text[:len(text)-i]
		}
	}
	return text
}
