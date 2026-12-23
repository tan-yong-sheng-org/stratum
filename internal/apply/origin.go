// Calling an origin plugin: find its script, hand it the instance's
// credentials, and read back what it printed.

package apply

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// pluginWaitDelay bounds how long the CLI waits for a plugin's output
// after the plugin itself is gone. A grandchild that inherited the output
// pipe keeps the pipe open, so the read would block until that grandchild
// exits. The bound applies to every plugin call, with or without a
// timeout: without it a plugin that leaves a grandchild behind wedges the
// caller for good.
var pluginWaitDelay = 5 * time.Second

func resolveSecret(d *config.Doc, name string) (string, error) {
	reg, ok := d.Config.Secrets[name]
	if !ok {
		return "", fmt.Errorf("secret %q is not in the [secrets] registry", name)
	}
	src := reg.Source
	if src == "" {
		src = "auth.json://secrets." + name
	}
	switch {
	case strings.HasPrefix(src, "auth.json://"):
		rest := strings.TrimPrefix(src, "auth.json://")
		parts := strings.SplitN(rest, ".", 2)
		if len(parts) != 2 || parts[0] != "secrets" {
			return "", fmt.Errorf("unsupported auth.json source %q", src)
		}
		auth, err := loadAuth(d.Dir)
		if err != nil {
			return "", err
		}
		v, ok := auth.Secrets[parts[1]]
		if !ok || v == "" {
			return "", fmt.Errorf("auth.json secrets.%s is empty or missing", parts[1])
		}
		return v, nil
	case strings.HasPrefix(src, "env://"):
		return os.Getenv(strings.TrimPrefix(src, "env://")), nil
	case strings.HasPrefix(src, "file://"):
		b, err := os.ReadFile(strings.TrimPrefix(src, "file://"))
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	default:
		return "", fmt.Errorf("secret source %q is not supported by apply", src)
	}
}

// --- remote/origin helpers ------------------------------------------------

func originScript(d *config.Doc, pluginType string) (string, error) {
	if d.Origins[pluginType] == nil {
		return "", fmt.Errorf("no origin plugin %q", pluginType)
	}
	path := filepath.Join(d.PluginDir("origins", pluginType), "origin.sh")
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("origin %s adapter %s: %w", pluginType, path, err)
	}
	return path, nil
}

func originEnv(d *config.Doc, instance string, inst config.Origin, m config.Machine) (map[string]string, error) {
	env := map[string]string{}
	auth, err := loadAuth(d.Dir)
	if err != nil {
		return nil, err
	}
	if instAuth, ok := auth.Origins[instance]; ok {
		for k, v := range instAuth {
			if s, ok := v.(string); ok && s != "" {
				env[strings.ToUpper(inst.Type)+"_"+envKey(k)] = s
			}
		}
	}
	for k, v := range config.MergeOriginSettings(inst, m.OriginSettings) {
		env["STRATUM_ORIGIN_"+envKey(k)] = v
	}
	return env, nil
}

// runCapture runs an origin.sh verb with extra env, returning stdout and exit code.
func runCapture(script string, args []string, extraEnv map[string]string) (string, int, error) {
	return runCaptureTimeout(script, args, extraEnv, 0)
}

// runCaptureCleanEnv is runCapture with the loader variables stripped from
// the environment the origin script inherits. The dynamic loader and libc
// act on LD_* and GLIBC_TUNABLES before the first instruction of the
// process runs, so a trust rule that clears them from inside the shell it
// launched is too late: the library is already mapped and can influence the
// checks the rule performs. The kit teardown uses this path because its
// output decides a deletion.
func runCaptureCleanEnv(script string, args []string, extraEnv map[string]string) (string, int, error) {
	return runCaptureImpl(script, args, extraEnv, 0, true)
}

// runCaptureTimeout is runCapture with an optional wall-clock limit. A
// timeout kills the plugin and returns the context error, so callers
// that need a bounded wait (the create guard's list) fail closed instead
// of hanging on a stuck vendor API.
func runCaptureTimeout(script string, args []string, extraEnv map[string]string, timeout time.Duration) (string, int, error) {
	return runCaptureImpl(script, args, extraEnv, timeout, false)
}

func runCaptureImpl(script string, args []string, extraEnv map[string]string, timeout time.Duration, cleanEnv bool) (string, int, error) {
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, "bash", append([]string{script}, args...)...)
	base := os.Environ()
	if cleanEnv {
		base = stripLoaderEnv(base)
	}
	cmd.Env = base
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	// The startup variables go last, so neither the CLI's own environment
	// nor an extra entry can hand the shell a startup file to source.
	cmd.Env = stripStartupEnv(cmd.Env)
	if timeout > 0 {
		killProcessGroup(cmd)
	}
	// Killing the plugin is not enough: a grandchild that inherited the
	// output pipe would hold CombinedOutput open until it exits. WaitDelay
	// bounds that wait, with or without a timeout.
	cmd.WaitDelay = pluginWaitDelay
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return string(out), -1, ctx.Err()
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return string(out), ee.ExitCode(), nil
		}
		return string(out), -1, err
	}
	return string(out), 0, nil
}

// stripLoaderEnv drops the variables the dynamic loader and libc act on
// before main() runs: every LD_* variable and GLIBC_TUNABLES. They are
// removed rather than emptied because the loader reads the variable and
// acts on it if it is present at all.
func stripLoaderEnv(env []string) []string {
	return stripEnv(env, func(key string) bool {
		return strings.HasPrefix(key, "LD_") || key == "GLIBC_TUNABLES"
	})
}

// stripStartupEnv drops the variables a shell reads before the script's
// first line: BASH_ENV and ENV name a file the shell sources at startup,
// so one that reaches the plugin's environment runs code before the
// plugin decides what to do. They are removed rather than emptied because
// the shell reads them only if they are present at all.
func stripStartupEnv(env []string) []string {
	return stripEnv(env, func(key string) bool {
		return key == "BASH_ENV" || key == "ENV"
	})
}

// stripEnv drops the entries whose key the predicate rejects and keeps
// the order of the rest.
func stripEnv(env []string, drop func(key string) bool) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		key := kv
		if i := strings.IndexByte(key, '='); i >= 0 {
			key = key[:i]
		}
		if drop(key) {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// killProcessGroup makes the command a process-group leader and kills
// the whole group when the context fires. exec.CommandContext kills
// only the direct child, so a plugin that spawned a stuck grandchild
// would outlive the timeout; the group kill takes it down with the
// plugin.
//
// It is applied only where a timeout is set. On the timeout path the
// context is what ends the plugin, so the group must die with it. On the
// no-timeout path the plugin stays in the CLI's process group: a
// "stratum exec" agent then gets the terminal's Ctrl+C directly, which a
// separate process group would cut off and replace with a hard kill.
func killProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}

// runCaptureSplit is runCaptureTimeout with stderr kept apart from
// stdout. The create guard parses stdout as the origin's inventory, so a
// diagnostic the plugin prints on stderr must not be able to corrupt
// it; callers that only need stdout+exit code use runCaptureTimeout,
// which merges the streams as before.
func runCaptureSplit(script string, args []string, extraEnv map[string]string, timeout time.Duration) (stdout, stderr string, code int, err error) {
	var outBuf, errBuf bytes.Buffer
	code, err = runCaptureSplitTo(script, args, extraEnv, timeout, nil, &outBuf, &errBuf)
	return outBuf.String(), errBuf.String(), code, err
}

// originStartedError marks an origin call that was cut short after its
// script had already started. The provider metered that invocation, so the
// tally has to count it; the wrapped error keeps the reason the call ended
// and stays findable with errors.Is.
type originStartedError struct {
	err error
}

func (e *originStartedError) Error() string { return e.err.Error() }

func (e *originStartedError) Unwrap() error { return e.err }

// runCaptureSplitTo is runCaptureSplit with the caller's writers, so a
// caller can bound how much it keeps (Exec caps each stream). The loader
// variables are stripped from the environment the plugin inherits, for
// the reason runCaptureCleanEnv strips them: the loader acts before the
// script's first instruction, so clearing them from inside the shell the
// plugin runs would be too late.
//
// stdin is the input the plugin reads. A nil stdin is the null device,
// which is what every caller but Exec wants: a plugin that reads its
// input must not take the operator's bytes by accident.
//
// A stdin that is a file is connected to the child's descriptor directly.
// Any other reader would be copied by a goroutine that Wait blocks on
// until the reader reaches its end, so a reader that never ends would
// leave the wait hanging after the command has already exited.
func runCaptureSplitTo(script string, args []string, extraEnv map[string]string, timeout time.Duration, stdin *os.File, stdoutW, stderrW io.Writer) (code int, err error) {
	// The timeout path isolates the plugin in its own process group, so
	// Ctrl+C no longer reaches it directly; tie the context to SIGINT
	// so an interrupt still cancels the context and kills the group.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, "bash", append([]string{script}, args...)...)
	cmd.Env = stripLoaderEnv(os.Environ())
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	// The startup variables go last, so neither the CLI's own environment
	// nor an extra entry can hand the shell a startup file to source.
	cmd.Env = stripStartupEnv(cmd.Env)
	cmd.Stdout = stdoutW
	cmd.Stderr = stderrW
	// A nil *os.File must not be assigned: it becomes a non-nil io.Reader
	// that hands the child a bad descriptor instead of the null device.
	if stdin != nil {
		cmd.Stdin = stdin
	}
	if timeout > 0 {
		killProcessGroup(cmd)
	}
	// A grandchild that inherited the output pipe keeps the read open
	// after the plugin is gone, so the wait for the output is bounded
	// even when no timeout fires.
	cmd.WaitDelay = pluginWaitDelay
	err = cmd.Run()
	if err != nil {
		if ctx.Err() != nil {
			// The context fired. A process state means the script had
			// already started, so the origin saw the call before it was cut
			// short; the tally counts it. No process state means the script
			// never ran, so there is nothing to count.
			if cmd.ProcessState != nil {
				return -1, &originStartedError{err: ctx.Err()}
			}
			return -1, ctx.Err()
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), nil
		}
		return -1, err
	}
	return 0, nil
}

// --- small helpers --------------------------------------------------------
