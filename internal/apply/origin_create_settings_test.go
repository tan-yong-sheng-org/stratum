package apply

import (
	"os"
	"strings"
	"testing"
)

// A machine can be created from a snapshot: the operator names the
// snapshot in the machine's origin_settings and the kit hands it to the
// origin's create verb as --snapshot. The origin is the only thing that
// knows what a snapshot means for its provider, so the kit passes the
// name and nothing else.
//
// These tests pin the kit half of that contract. The adapter half - the
// origin turning --snapshot into the provider's own field - is pinned in
// internal/plugin.

// createArgs reads the arguments the fake origin's create verb was
// called with, one per line.
func createArgs(t *testing.T, marker string) []string {
	t.Helper()
	raw, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("the create did not run: %v", err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// hasArg reports whether the argument list holds the flag and its value
// next to each other, in that order.
func hasArg(args []string, flag, value string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag && args[i+1] == value {
			return true
		}
	}
	return false
}

// hasFlag reports whether the argument list holds the flag at all.
func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func TestEnsureOriginPassesTheSnapshotToTheCreate(t *testing.T) {
	d, m, marker := fakeOriginMachine(t, `printf '%s\n' "$@" > "$STRATUM_TEST_MARKER"`)
	t.Setenv("STRATUM_TEST_MARKER", marker)
	m.OriginSettings = map[string]any{"snapshot": "snap-123"}

	if _, err := ensureOrigin(d, "box", m, Options{}); err != nil {
		t.Fatal(err)
	}
	args := createArgs(t, marker)
	if !hasArg(args, "--snapshot", "snap-123") {
		t.Errorf("the create did not carry the snapshot: %v", args)
	}
}

func TestEnsureOriginLetsTheMachineSnapshotWinOverTheInstance(t *testing.T) {
	d, m, marker := fakeOriginMachine(t, `printf '%s\n' "$@" > "$STRATUM_TEST_MARKER"`)
	t.Setenv("STRATUM_TEST_MARKER", marker)

	instance := *m.Origin
	inst := d.Config.Origins[instance]
	inst.Settings = map[string]any{"snapshot": "snap-from-the-instance"}
	d.Config.Origins[instance] = inst
	m.OriginSettings = map[string]any{"snapshot": "snap-from-the-machine"}

	if _, err := ensureOrigin(d, "box", m, Options{}); err != nil {
		t.Fatal(err)
	}
	args := createArgs(t, marker)
	if !hasArg(args, "--snapshot", "snap-from-the-machine") {
		t.Errorf("the machine's snapshot did not win: %v", args)
	}
	if hasArg(args, "--snapshot", "snap-from-the-instance") {
		t.Errorf("the instance's snapshot was passed too: %v", args)
	}
}

func TestEnsureOriginSendsNoSnapshotWhenNoneIsAskedFor(t *testing.T) {
	d, m, marker := fakeOriginMachine(t, `printf '%s\n' "$@" > "$STRATUM_TEST_MARKER"`)
	t.Setenv("STRATUM_TEST_MARKER", marker)

	if _, err := ensureOrigin(d, "box", m, Options{}); err != nil {
		t.Fatal(err)
	}
	if args := createArgs(t, marker); hasFlag(args, "--snapshot") {
		t.Errorf("the create carried a snapshot nobody asked for: %v", args)
	}
}

func TestEnsureOriginPassesTheTemplateToTheCreate(t *testing.T) {
	d, m, marker := fakeOriginMachine(t, `printf '%s\n' "$@" > "$STRATUM_TEST_MARKER"`)
	t.Setenv("STRATUM_TEST_MARKER", marker)
	m.OriginSettings = map[string]any{"template": "tpl-123"}

	if _, err := ensureOrigin(d, "box", m, Options{}); err != nil {
		t.Fatal(err)
	}
	args := createArgs(t, marker)
	if !hasArg(args, "--template", "tpl-123") {
		t.Errorf("the create did not carry the template: %v", args)
	}
}
