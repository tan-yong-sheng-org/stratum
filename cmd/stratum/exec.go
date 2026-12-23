package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

// execArgs is one parsed `stratum exec` invocation.
type execArgs struct {
	Dir     string
	Host    string
	Cwd     string
	Timeout time.Duration
	Command []string
}

// runExec runs one command on one machine. The remote's stdout and stderr
// go to this process's own streams byte for byte, and the remote's exit
// code becomes this process's exit code. A timeout exits 124 after one
// line on stderr; a local or origin failure exits 1 with the usual
// "stratum: ..." line.
func runExec(args []string) error {
	a, err := parseExecArgs(args)
	if err != nil {
		return err
	}
	doc, err := loadValidatedDoc(a.Dir)
	if err != nil {
		return err
	}
	res, err := apply.Exec(doc, apply.ExecOptions{
		Host:    a.Host,
		Cwd:     a.Cwd,
		Timeout: a.Timeout,
		Command: a.Command,
		Stdin:   execStdin(),
	})
	if err != nil {
		return err
	}
	// Everything the remote printed is written even when the command
	// timed out: it is the evidence of what ran before the cut-off.
	// A failed write is reported rather than dropped: from here on the
	// output is the only evidence, and a short copy would read as a
	// successful run of a command that printed less.
	if _, err := os.Stdout.WriteString(res.Stdout); err != nil {
		return fmt.Errorf("write the remote stdout: %w", err)
	}
	if _, err := os.Stderr.WriteString(res.Stderr); err != nil {
		return fmt.Errorf("write the remote stderr: %w", err)
	}
	// The timeout line is printed by main on stderr. Start it on a line of
	// its own when the remote's last stderr byte was not a newline; the
	// remote's own bytes stay unchanged.
	if res.TimedOut && res.Stderr != "" && !strings.HasSuffix(res.Stderr, "\n") {
		if _, err := os.Stderr.WriteString("\n"); err != nil {
			return fmt.Errorf("write the remote stderr: %w", err)
		}
	}
	return execOutcome(a.Host, a.Timeout, res)
}

// execStdin returns the operator's input when there is input to forward.
//
// No character device is forwarded. A terminal is where the operator
// types, and a remote command must not read it. /dev/null is the empty
// end of a pipe. A data device such as /dev/zero is left out for the
// same reason: it has no end, so a command that reads to its end would
// wait for one that never comes. So an origin that cannot carry input
// is never asked to.
//
// A regular file that has already been read to its end carries none
// either. Forwarding it would refuse an origin that cannot carry input
// for bytes that are not there.
//
// The file itself is the test for that, not its size: a procfs file
// such as /proc/cpuinfo reports a size of zero and still reads as
// text, so a size of zero proves nothing. One byte is read and the
// position is put back, and a read that finds nothing means the file
// is empty or spent.
//
// A read that fails says nothing about whether the file has bytes
// left, so it is not read as emptiness: the input is handed over
// instead. The same holds for a position that could not be put back,
// which costs the one byte already read and nothing more.
//
// A pipe, a socket or a file with content is forwarded, and the remote
// command reads it to its end the way ssh reads it.
//
// An input that cannot be classified is not dropped on a guess: it is
// handed over and the origin decides whether it can carry it.
func execStdin() *os.File {
	info, err := os.Stdin.Stat()
	if err != nil {
		return os.Stdin
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	if info.Mode().IsRegular() {
		offset, err := os.Stdin.Seek(0, io.SeekCurrent)
		if err != nil {
			return os.Stdin
		}
		var one [1]byte
		n, err := os.Stdin.Read(one[:])
		if err != nil && !errors.Is(err, io.EOF) {
			// The read failed, which says nothing about whether the
			// file has bytes left: hand the input over rather than
			// drop it on a guess. The end of the file is not a
			// failure, it is the answer.
			return os.Stdin
		}
		if n == 0 {
			return nil
		}
		if _, err := os.Stdin.Seek(offset, io.SeekStart); err != nil {
			// The position could not be put back, so the input is
			// handed over from where the file now stands: the one
			// byte read is lost and the rest is not.
			return os.Stdin
		}
	}
	return os.Stdin
}

// execOutcome maps a finished command to the CLI's error. A zero exit is
// nil; a timeout is exit 124 with one line; a remote non-zero exit passes
// its code through with no message. A negative code means the remote
// command has no exit status at all (killed by a signal, or a transport
// error): os.Exit would cut that to a meaningless 255, so it is exit 1
// with a line of its own.
func execOutcome(host string, timeout time.Duration, res apply.ExecResult) error {
	if res.TimedOut {
		return exitStatus{Code: 124, Msg: "remote command timed out after " + timeout.String()}
	}
	if res.ExitCode < 0 {
		return fmt.Errorf("remote command on %s ended without an exit status", host)
	}
	if res.ExitCode != 0 {
		// No message: the remote's own stderr already says why it failed.
		return exitStatus{Code: res.ExitCode}
	}
	return nil
}

// parseExecArgs reads `[dir] --host NAME [--cwd DIR] [--timeout SECONDS] --
// COMMAND [ARG...]`. The first literal `--` ends the flags, and every word
// after it is part of the remote command untouched, even when it starts
// with a dash.
func parseExecArgs(args []string) (execArgs, error) {
	var a execArgs
	var rest []string
	a.Dir, rest = splitDir(args)
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if arg == "--" {
			a.Command = rest[i+1:]
			break
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		// value returns the flag's value from "--flag=VALUE" or from the
		// next word. Like allowUnlistedName, a next word that looks like a
		// flag is refused, so "--host --cwd /x" cannot swallow a flag as a
		// machine name.
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if i+1 >= len(rest) || strings.HasPrefix(rest[i+1], "-") {
				return "", fmt.Errorf("%s needs a value", name)
			}
			i++
			return rest[i], nil
		}
		switch name {
		case "--host":
			v, err := value()
			if err != nil {
				return a, err
			}
			if v == "" {
				return a, fmt.Errorf("--host needs a machine name")
			}
			a.Host = v
		case "--cwd":
			v, err := value()
			if err != nil {
				return a, err
			}
			if v == "" {
				return a, fmt.Errorf("--cwd needs a directory")
			}
			a.Cwd = v
		case "--timeout":
			v, err := value()
			if err != nil {
				return a, err
			}
			secs, err := strconv.Atoi(v)
			if err != nil || secs <= 0 {
				return a, fmt.Errorf("--timeout needs whole seconds greater than 0, got %q", v)
			}
			// time.Duration counts nanoseconds in an int64, so anything past
			// 9223372036 seconds would wrap into a negative (no) limit.
			if int64(secs) > math.MaxInt64/int64(time.Second) {
				return a, fmt.Errorf("--timeout is too large: %q seconds overflows the limit", v)
			}
			a.Timeout = time.Duration(secs) * time.Second
		default:
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	if a.Host == "" {
		return a, fmt.Errorf("exec needs --host NAME")
	}
	if len(a.Command) == 0 {
		return a, fmt.Errorf("exec needs a command after --")
	}
	return a, nil
}
