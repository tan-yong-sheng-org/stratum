package apply

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// writePluginScript writes an executable plugin script into dir and returns
// its path.
func writePluginScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// processGone reports whether pid is no longer running. A zombie counts as
// gone: the process is dead, only its exit status is uncollected.
func processGone(pid int) bool {
	err := syscall.Kill(pid, 0)
	if err == nil {
		// The process still answers a signal 0. A zombie answers too, so
		// the state in /proc decides.
		data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			return false
		}
		// The state is the field after the command, and the command ends
		// at the last ')'.
		i := strings.LastIndex(string(data), ")")
		if i < 0 {
			return false
		}
		fields := strings.Fields(string(data)[i+1:])
		if len(fields) == 0 {
			return false
		}
		return fields[0] == "Z"
	}
	return errors.Is(err, syscall.ESRCH)
}

// readPID reads a pid out of the file a plugin wrote.
func readPID(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("pid file holds %q: %v", data, err)
	}
	return pid
}

// shrinkWaitDelay shortens the bound on the wait for a plugin's output and
// restores it when the test ends. The tests here mutate a package variable,
// so they must not run in parallel.
func shrinkWaitDelay(t *testing.T, d time.Duration) {
	t.Helper()
	previous := pluginWaitDelay
	pluginWaitDelay = d
	t.Cleanup(func() { pluginWaitDelay = previous })
}

// shrinkOriginCallTimeout shortens the bound on one origin call and restores
// it when the test ends.
func shrinkOriginCallTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	previous := originCallTimeout
	originCallTimeout = d
	t.Cleanup(func() { originCallTimeout = previous })
}

// killGrandchild kills a process a plugin left behind and waits for it to
// go, so the test does not leak it.
func killGrandchild(t *testing.T, pid int) {
	t.Helper()
	_ = syscall.Kill(pid, syscall.SIGKILL)
	deadline := time.Now().Add(5 * time.Second)
	for !processGone(pid) {
		if time.Now().After(deadline) {
			t.Errorf("grandchild %d is still running", pid)
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestAPluginThatLeavesAGrandchildHoldingStdoutDoesNotWedgeTheCaller proves
// the caller gets an answer when the plugin exits but a grandchild it
// spawned keeps the output pipe open. The copy of the pipe blocks until the
// last writer closes it, so without a bound on that wait the caller would
// wait for the grandchild instead of for the plugin.
//
// The plugin has no timeout here: the bound on the wait for the output is
// what has to hold on its own.
func TestAPluginThatLeavesAGrandchildHoldingStdoutDoesNotWedgeTheCaller(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "grandchild.pid")
	script := writePluginScript(t, dir, "origin.sh",
		"#!/usr/bin/env bash\nsleep 30 &\necho $! > "+pidFile+"\necho ready\nexit 0\n")
	shrinkWaitDelay(t, 300*time.Millisecond)

	var stdout, stderr bytes.Buffer
	type result struct {
		code int
		err  error
	}
	done := make(chan result, 1)
	go func() {
		code, err := runCaptureSplitTo(script, nil, nil, 0, nil, &stdout, &stderr)
		done <- result{code: code, err: err}
	}()

	var got result
	select {
	case got = <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("the call did not return: it waited for the grandchild")
	}

	if !errors.Is(got.err, exec.ErrWaitDelay) {
		t.Fatalf("err = %v, want exec.ErrWaitDelay", got.err)
	}
	if got.code != -1 {
		t.Errorf("code = %d, want -1", got.code)
	}
	if !strings.Contains(stdout.String(), "ready") {
		t.Errorf("stdout = %q, want it to hold the plugin's output", stdout.String())
	}

	// The plugin is gone but its grandchild is not: clean it up.
	killGrandchild(t, readPID(t, pidFile))
}

// TestAHungOriginCallIsBoundedAndStillCounted proves an origin call that
// never returns is cut short instead of wedging the caller, and that the
// call is still counted: the provider saw it before it was cut off.
func TestAHungOriginCallIsBoundedAndStillCounted(t *testing.T) {
	shrinkOriginCallTimeout(t, 300*time.Millisecond)
	c, d := usageFixture(t, "#!/usr/bin/env bash\nsleep 30\n")

	_, _, err := c.captureOrigin([]string{"push"})
	if err == nil {
		t.Fatal("the call returned no error, want the deadline")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want it to wrap context.DeadlineExceeded", err)
	}
	if got := tallyFor(t, d, "acct").Verbs["push"]; got != 1 {
		t.Errorf("push tally = %d, want 1: the provider metered the call", got)
	}
}

// TestATimeoutKillsTheGrandchildThePluginLeftBehind proves the timeout
// takes the whole process group down, so a plugin cannot leave a grandchild
// running after it was cut short.
func TestATimeoutKillsTheGrandchildThePluginLeftBehind(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "grandchild.pid")
	script := writePluginScript(t, dir, "origin.sh",
		"#!/usr/bin/env bash\nsleep 30 &\necho $! > "+pidFile+"\necho ready\nsleep 30\n")
	shrinkWaitDelay(t, 300*time.Millisecond)

	var stdout, stderr bytes.Buffer
	code, err := runCaptureSplitTo(script, nil, nil, 300*time.Millisecond, nil, &stdout, &stderr)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want it to wrap context.DeadlineExceeded", err)
	}
	if code != -1 {
		t.Errorf("code = %d, want -1", code)
	}

	pid := readPID(t, pidFile)
	deadline := time.Now().Add(5 * time.Second)
	for !processGone(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("grandchild %d outlived the timeout", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
