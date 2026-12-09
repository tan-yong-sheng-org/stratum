package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// doctorFixture writes a config directory that passes validation, so the
// doctor checks after the config one actually run.
func doctorFixture(t *testing.T) string {
	t.Helper()
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
components = ["pi"]
`)
	write(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install_version = "latest"
install = "install.sh"
`)
	write(t, filepath.Join(dir, "components", "pi", "install.sh"),
		"#!/usr/bin/env bash\necho installing\n")
	// The fixture is its own kit directory (ADR-002), so the component code
	// it ships is the code doctor hashes. Without this the check would read
	// the repository's components and the fixture's edit would be invisible.
	for _, axis := range []string{"origins", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "placeholder"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestDoctorReportsAHostBehindTheKit: doctor must report a host running
// older component code, so a merged fix is visible without applying it.
func TestDoctorReportsAHostBehindTheKit(t *testing.T) {
	dir := doctorFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	// The kit ships a fixed install script; the config is untouched.
	write(t, filepath.Join(dir, "components", "pi", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range r.Checks {
		if c.Subject == "kit version" {
			found = true
			if c.State != StateDrift {
				t.Fatalf("kit version check = %+v, want drift", c)
			}
			if len(c.Details) == 0 {
				t.Fatal("kit version check has no details")
			}
			if !strings.Contains(c.Details[0], "stratum apply") {
				t.Fatalf("detail = %q, want it to name the verb", c.Details[0])
			}
		}
	}
	if !found {
		t.Fatalf("expected a kit version check, got %+v", r.Checks)
	}
}

// TestDoctorHasNoKitVersionCheckWhenEveryHostIsCurrent: a fleet that is up
// to date should not get a check that says nothing.
func TestDoctorHasNoKitVersionCheckWhenEveryHostIsCurrent(t *testing.T) {
	dir := doctorFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.Subject == "kit version" {
			t.Fatalf("unexpected kit version check: %+v", c)
		}
	}
}

// TestDoctorFailsOnAnUnreadableLockfile: a lockfile that cannot be read
// is not the same as no lockfile. Swallowing the error would let a
// malformed file suppress the kit version check and report a fleet with
// no drift that in fact does not know what it runs.
func TestDoctorFailsOnAnUnreadableLockfile(t *testing.T) {
	dir := doctorFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	// Corrupt the lockfile so it cannot be parsed.
	if err := os.WriteFile(lockfile.Path(dir, "box"), []byte("this is not toml [[["), 0o644); err != nil {
		t.Fatal(err)
	}

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.Subject == "kit version" {
			if c.State != StateFailed {
				t.Fatalf("kit version check state = %q, want fail", c.State)
			}
			return
		}
	}
	t.Fatalf("expected a kit version check, got %+v", r.Checks)
}

// TestDoctorKeepsTheFailureWhenAnotherMachineIsBehind: a failure is not
// downgraded to drift. A lockfile that cannot be read means the fleet's
// state is not fully known, and a later behind finding on ANOTHER machine
// must not overwrite that failure - otherwise doctor exits successfully
// over a fleet it could not read.
func TestDoctorKeepsTheFailureWhenAnotherMachineIsBehind(t *testing.T) {
	dir := doctorFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	// A second machine, with a lockfile that cannot be parsed. It is named
	// so that it sorts BEFORE box: the check walks the machines in order,
	// and the unreadable one has to come first for this to be the case
	// where a later drift finding would overwrite the failure.
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
components = ["pi"]

[machines.aaa]
address = "aaa@example"
components = ["pi"]
`)
	if err := os.WriteFile(lockfile.Path(dir, "aaa"), []byte("this is not toml [[["), 0o644); err != nil {
		t.Fatal(err)
	}

	// The kit ships a fixed install script, so the readable machine is
	// behind. The unreadable one must keep the check in the failed state.
	write(t, filepath.Join(dir, "components", "pi", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")

	r, err := Doctor(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.Subject == "kit version" {
			if c.State != StateFailed {
				t.Fatalf("kit version check state = %q, want fail: a lockfile could not be read", c.State)
			}
			if !r.Failed() {
				t.Fatal("report does not report a failure over a fleet it could not read")
			}
			return
		}
	}
	t.Fatalf("expected a kit version check, got %+v", r.Checks)
}

// TestDoctorIgnoresAComponentTheMachineNoLongerRuns: a record for a
// component that is no longer in the machine's config is stale, and
// reporting it as behind would ask for an update of something nobody runs
// any more.
//
// The component is still in the kit - it is simply not assigned to this
// machine any more. A check that scans the whole lockfile would report
// it; a check that scans the machine's own components does not.
func TestDoctorIgnoresAComponentTheMachineNoLongerRuns(t *testing.T) {
	dir := doctorFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")

	// The kit ships a second component that this machine does not run.
	write(t, filepath.Join(dir, "components", "other", "component.toml"), `
name = "other"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install_version = "latest"
install = "install.sh"
`)
	write(t, filepath.Join(dir, "components", "other", "install.sh"),
		"#!/usr/bin/env bash\necho installing\n")

	// The lockfile knows it, from a time when the machine ran it.
	lock, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	lock.Set(lockfile.Record{
		Component:       "other",
		Kind:            "install",
		Axis:            "components",
		InstallCodeHash: "an-older-install-digest",
	})
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.Subject == "kit version" {
			t.Fatalf("unexpected kit version check for a component that is no longer configured: %+v", c)
		}
	}
}
