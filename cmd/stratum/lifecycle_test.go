package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The options every lifecycle verb reads are read in one pass, so the
// value that follows --host is that value even when it reads like a
// flag: a machine named "-y" stays reachable as "stop --host -y".
func TestParseLifecycleArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want apply.LifecycleOptions
	}{
		{name: "a host by name", args: []string{"--host", "box"}, want: apply.LifecycleOptions{Host: "box"}},
		{name: "a host with an equals sign", args: []string{"--host=box"}, want: apply.LifecycleOptions{Host: "box"}},
		{name: "every machine", args: []string{"--all"}, want: apply.LifecycleOptions{All: true}},
		{
			name: "a machine named -y",
			args: []string{"--host", "-y"},
			want: apply.LifecycleOptions{Host: "-y"},
		},
		{
			name: "a machine named --yes",
			args: []string{"--host", "--yes"},
			want: apply.LifecycleOptions{Host: "--yes"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, unknown, err := parseLifecycleArgs(tc.args)
			if err != nil {
				t.Fatalf("parseLifecycleArgs(%v): %v", tc.args, err)
			}
			if got != tc.want {
				t.Fatalf("parseLifecycleArgs(%v) = %+v, want %+v", tc.args, got, tc.want)
			}
			if len(unknown) != 0 {
				t.Fatalf("parseLifecycleArgs(%v) left %v unclaimed", tc.args, unknown)
			}
		})
	}
}

// A --host with no value is refused with the message the other parsers
// give, so the operator is told what is missing and not that the
// argument was unexpected.
func TestParseLifecycleArgsRefusesAHostWithNoValue(t *testing.T) {
	_, _, err := parseLifecycleArgs([]string{"--host"})
	if err == nil {
		t.Fatal("parseLifecycleArgs accepted a --host with no value")
	}
	if !strings.Contains(err.Error(), "--host needs a value") {
		t.Fatalf("error = %q, want it to say %q", err.Error(), "--host needs a value")
	}
}

// An argument the shared parser does not know is left for the verb to
// claim: which flags a verb takes is the verb's own business.
func TestParseLifecycleArgsLeavesUnknownArgs(t *testing.T) {
	got, unknown, err := parseLifecycleArgs([]string{"--yes", "--host", "box"})
	if err != nil {
		t.Fatalf("parseLifecycleArgs: %v", err)
	}
	if got.Host != "box" {
		t.Errorf("parseLifecycleArgs read the host as %q, want %q", got.Host, "box")
	}
	if len(unknown) != 1 || unknown[0] != "--yes" {
		t.Errorf("parseLifecycleArgs left %v unclaimed, want [--yes]", unknown)
	}
}

// takeYes claims the confirmation flag and leaves the rest alone.
func TestTakeYes(t *testing.T) {
	yes, rest := takeYes([]string{"--yes", "--nope", "-y"})
	if !yes {
		t.Error("takeYes did not claim the confirmation flag")
	}
	if len(rest) != 1 || rest[0] != "--nope" {
		t.Errorf("takeYes left %v, want [--nope]", rest)
	}
}

// Only stop asks for confirmation. start has nothing to confirm, so it
// must not accept --yes at all: a silently ignored flag is worse than a
// rejected one, because the caller believes it did something it did not.
func TestRunStartRejectsYes(t *testing.T) {
	for _, arg := range []string{"--yes", "-y"} {
		want := fmt.Sprintf("unexpected argument %q", arg)
		err := runStart([]string{arg})
		if err == nil {
			t.Fatalf("runStart(%q) accepted the confirmation flag", arg)
		}
		if err.Error() != want {
			t.Fatalf("runStart(%q): got %v, want %q", arg, err, want)
		}
	}
}

// TestRunStopForwardsYes checks the wiring the parser alone cannot show:
// the confirmation flag has to reach the runner, or the stop still asks.
func TestRunStopForwardsYes(t *testing.T) {
	dir := configFixture(t)
	orig := stopRunner
	defer func() { stopRunner = orig }()

	var got apply.LifecycleOptions
	stopRunner = func(_ *config.Doc, opts apply.LifecycleOptions) error {
		got = opts
		return nil
	}
	if err := runStop([]string{dir, "--all", "--yes"}); err != nil {
		t.Fatalf("runStop: %v", err)
	}
	if !got.Yes {
		t.Error("runStop did not forward the confirmation flag to the runner")
	}
}

// The value that follows --host is that value, even when it reads like
// a flag: a machine named "-y" is a machine, not a confirmation.
func TestRunStopKeepsTheHostOperand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want apply.LifecycleOptions
	}{
		{
			name: "the host operand reads like the confirmation flag",
			args: []string{"--host", "-y"},
			want: apply.LifecycleOptions{Host: "-y"},
		},
		{
			name: "the host operand and the confirmation flag",
			args: []string{"--host=-y", "--yes"},
			want: apply.LifecycleOptions{Host: "-y", Yes: true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := configFixture(t)
			orig := stopRunner
			defer func() { stopRunner = orig }()

			var got apply.LifecycleOptions
			stopRunner = func(_ *config.Doc, opts apply.LifecycleOptions) error {
				got = opts
				return nil
			}
			if err := runStop(append([]string{dir}, tc.args...)); err != nil {
				t.Fatalf("runStop(%v): %v", tc.args, err)
			}
			if got != tc.want {
				t.Fatalf("runStop(%v) ran with %+v, want %+v", tc.args, got, tc.want)
			}
		})
	}
}

// configFixture writes a minimal but valid config directory and returns
// its path: the schemas the config is checked against, and a config with
// no machines in it.
//
// The kit directory is pointed at an empty one, and the user plugin
// home at an empty one as well, so a developer's own kit and plugins
// cannot decide whether this test passes.
func configFixture(t *testing.T) string {
	t.Helper()
	t.Setenv("STRATUM_KIT_DIR", t.TempDir())
	t.Setenv("STRATUM_USER_HOME", t.TempDir())
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), "[kit]\nversion = 1\n\n[origins]\n\n[machines]\n\n[secrets]\n")

	src := filepath.Join("..", "..", "config", "schema")
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, "schema", e.Name()), string(data))
	}
	return dir
}

// writeFile creates a file and its parent directories.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
