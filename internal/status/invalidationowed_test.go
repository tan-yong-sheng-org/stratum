package status

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// A component whose change landed but whose invalidation failed has to be
// visible as a finding. Its config hash still matches, so the record alone
// reads as clean, and a machine whose dependent service still runs the old
// code would report no drift.
func TestDriftReportsAnOwedInvalidation(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	lock, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if lock == nil {
		t.Fatal("the fixture wrote no lockfile")
	}
	rec := lock.Components["pi"]
	rec.InvalidationOwed = true
	lock.Components["pi"] = rec
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range rep.Findings {
		if f.Component == "pi" && f.Kind == DriftInvalidationOwed {
			found = true
		}
	}
	if !found {
		t.Fatalf("findings = %+v, want an owed invalidation for pi", rep.Findings)
	}
}

// The marker is cleared by the apply that succeeds, so a healthy machine
// reports no drift.
func TestDriftReportsNothingWhenNoInvalidationIsOwed(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Kind == DriftInvalidationOwed {
			t.Fatalf("findings = %+v, want no owed invalidation", rep.Findings)
		}
	}
}

// The marker must survive a save and load: it is written by one apply and
// read by the next one.
func TestTheInvalidationMarkerSurvivesTheLockfile(t *testing.T) {
	dir := t.TempDir()
	lock := &lockfile.Lock{Machine: "box"}
	lock.Set(lockfile.Record{Component: "pi", Kind: "agent", ConfigHash: "h"})
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}

	read, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if read == nil {
		t.Fatal("the lockfile was not written")
	}
	if read.Components["pi"].InvalidationOwed {
		t.Fatal("a fresh record says an invalidation is owed")
	}

	rec := read.Components["pi"]
	rec.InvalidationOwed = true
	read.Components["pi"] = rec
	if err := read.Save(dir); err != nil {
		t.Fatal(err)
	}

	again, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if !again.Components["pi"].InvalidationOwed {
		t.Fatal("the invalidation marker did not survive a save and load")
	}
	if _, err := os.Stat(lockfile.Path(dir, "box")); err != nil {
		t.Fatal(err)
	}
}

// An owed invalidation and a changed config are two findings, not one. The
// component must be reported for both: the retry it owes AND the fact that
// a re-apply would change the host.
func TestDriftReportsAnOwedInvalidationAndAChangedConfig(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	// Change magpie's overlay AFTER the apply, so the merged config no
	// longer matches the recorded hash, and owe an invalidation on top.
	write(t, filepath.Join(dir, "components", "magpie", "config.toml"), `
[config]
channel = "beta"
`)

	lock, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	rec := lock.Components["magpie"]
	rec.InvalidationOwed = true
	lock.Components["magpie"] = rec
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	var owed, configDrift bool
	for _, f := range rep.Findings {
		if f.Component != "magpie" {
			continue
		}
		if f.Kind == DriftInvalidationOwed {
			owed = true
		}
		if f.Kind == DriftConfig {
			configDrift = true
		}
	}
	if !owed {
		t.Fatal("the owed invalidation is not reported")
	}
	if !configDrift {
		t.Fatal("the config change on top of the owed invalidation is not reported")
	}
}
