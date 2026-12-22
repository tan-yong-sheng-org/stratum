package apply

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/usage"
)

// usageFixture writes a fake origin script and returns a context pointed at
// it. The script answers every verb, so a call that ran is distinguishable
// from a call that never happened.
func usageFixture(t *testing.T, script string) (*ctx, *config.Doc) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "origin.sh")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	d := &config.Doc{Dir: dir}
	inst := "acct"
	mc := &ctx{
		d:      d,
		name:   "box",
		m:      config.Machine{Origin: &inst},
		script: path,
		env:    map[string]string{},
	}
	return mc, d
}

// tallyFor returns the tally of one origin instance.
func tallyFor(t *testing.T, d *config.Doc, instance string) usage.Tally {
	t.Helper()
	tallies, err := usage.Read(d.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tally := range tallies {
		if tally.Instance == instance {
			return tally
		}
	}
	t.Fatalf("no tally for instance %q in %+v", instance, tallies)
	return usage.Tally{}
}

// The tally is the number an upkeep arrangement is priced on, so a call that
// reached the origin must be counted, and it must be counted against the
// instance it was made for.
func TestACountedVerbIsTalliedAgainstItsInstance(t *testing.T) {
	mc, d := usageFixture(t, "#!/usr/bin/env bash\necho ok\n")
	if _, code, err := mc.captureOrigin([]string{"push", "box", "--", "echo hi"}); err != nil || code != 0 {
		t.Fatalf("captureOrigin = code %d, err %v; want a clean run", code, err)
	}
	tally := tallyFor(t, d, "acct")
	if tally.Instance != "acct" {
		t.Errorf("tally instance = %q, want acct", tally.Instance)
	}
	if got := tally.Verbs["push"]; got != 1 {
		t.Fatalf("push count = %d, want 1: a push that reached the origin must be metered", got)
	}
}

// A call the provider refused still reached the provider, so it is still
// metered. Counting only the successes would understate the bill.
func TestAFailedOriginCallIsStillCounted(t *testing.T) {
	mc, d := usageFixture(t, "#!/usr/bin/env bash\necho refused\nexit 3\n")
	if _, code, err := mc.captureOrigin([]string{"start", "box"}); err != nil || code != 3 {
		t.Fatalf("captureOrigin = code %d, err %v; want exit 3 and no error", code, err)
	}
	if got := tallyFor(t, d, "acct").Verbs["start"]; got != 1 {
		t.Fatalf("start count = %d, want 1: the provider saw the call", got)
	}
}

// A read-only query does not move the provider's meter, so it is left out:
// counting it would bury the numbers that matter.
func TestAReadOnlyVerbIsNotTallied(t *testing.T) {
	mc, d := usageFixture(t, "#!/usr/bin/env bash\necho ok\n")
	if _, _, err := mc.captureOrigin([]string{"list", "box"}); err != nil {
		t.Fatal(err)
	}
	tallies, err := usage.Read(d.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 0 {
		t.Fatalf("tallies = %+v, want none: list is a read", tallies)
	}
}

// A machine with no origin has no instance to count against, so nothing is
// written.
func TestAMachineWithoutAnOriginIsNotTallied(t *testing.T) {
	mc, d := usageFixture(t, "#!/usr/bin/env bash\necho ok\n")
	mc.m.Origin = nil
	if _, _, err := mc.captureOrigin([]string{"push", "box"}); err != nil {
		t.Fatal(err)
	}
	tallies, err := usage.Read(d.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 0 {
		t.Fatalf("tallies = %+v, want none", tallies)
	}
}

// The tally lives under the config dir, beside the lockfiles, so a fleet's
// counts travel with the config and not with the machine.
func TestTheTallyLivesUnderTheConfigDir(t *testing.T) {
	mc, d := usageFixture(t, "#!/usr/bin/env bash\necho ok\n")
	if _, _, err := mc.captureOrigin([]string{"exec", "box", "--", "echo hi"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(usage.Path(d.Dir, "acct")); err != nil {
		t.Fatalf("tally file: %v; want a tally under %s", err, d.Dir)
	}
}

// The snapshot verb has a read half and a write half. Only the write half
// stores something at the provider, so only it may be counted. If the read
// half were counted, the number a partner is priced on would be inflated by
// every listing.
func TestASnapshotListIsNotTallied(t *testing.T) {
	d, _ := snapFixture(t, []string{"exists", "snapshot"})
	if err := SnapshotList(d, SnapshotOptions{Host: "box"}); err != nil {
		t.Fatalf("SnapshotList: %v", err)
	}
	tallies, err := usage.Read(d.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 0 {
		t.Fatalf("snapshot list was tallied: %+v", tallies)
	}
}

// The `stratum exec` verb is the most metered call of all, and it reaches
// the origin through its own entry point, not through the machine context.
// It must be counted too, or the number a partner is priced on is wrong.
func TestTheExecVerbIsTallied(t *testing.T) {
	d, _ := fakeExecDoc(t, "exists", "exec")
	if _, err := Exec(d, ExecOptions{Host: "box", Command: []string{"true"}}); err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if got := tallyFor(t, d, "work1").Verbs["exec"]; got != 1 {
		t.Fatalf("exec count = %d, want 1", got)
	}
}

// The remote client preflight runs on the target through the origin script,
// so it is one exec invocation the provider metered and the tally has to
// carry it.
func TestThePreflightExecIsTallied(t *testing.T) {
	mc, d := usageFixture(t, "#!/usr/bin/env bash\necho ok\n")
	if _, code, err := mc.capturePreflight("true"); err != nil || code != 0 {
		t.Fatalf("capturePreflight = code %d, err %v; want a clean run", code, err)
	}
	if got := tallyFor(t, d, "acct").Verbs["exec"]; got != 1 {
		t.Fatalf("exec count = %d, want 1", got)
	}
}

// An origin call that was cut short after its script started still reached the
// provider, so the tally has to carry it. A call that never started did not.
func TestOriginRanReportsWhetherTheScriptReachedTheOrigin(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"no error", nil, true},
		{"a plain error", errors.New("boom"), false},
		{"a bare cancel", context.Canceled, false},
		{"a started call cut short", &originStartedError{err: context.Canceled}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := originRan(tc.err); got != tc.want {
				t.Fatalf("originRan(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// The wrapper marks a started call without hiding why the call ended: the
// reason stays findable with errors.Is, and the message stays the same.
func TestTheStartedCallErrorKeepsItsReason(t *testing.T) {
	err := &originStartedError{err: context.DeadlineExceeded}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("the deadline is no longer findable with errors.Is")
	}
	if err.Error() != context.DeadlineExceeded.Error() {
		t.Fatalf("message = %q, want %q", err.Error(), context.DeadlineExceeded.Error())
	}
}
