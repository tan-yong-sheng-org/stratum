package apply

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// updateCodeFixture writes a config directory with one component that has
// both an install script and an update script.
func updateCodeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, body string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("config.toml", `
[kit]
version = 1
default_runtime = "bare"

[machines.box]
address = "box@example.com"
components = ["pi"]
`)
	write("components/pi/component.toml", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"
update = "update.sh"
`)
	write("components/pi/install.sh", "#!/usr/bin/env bash\necho installing\n")
	write("components/pi/update.sh", "#!/usr/bin/env bash\necho updating\n")
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "placeholder"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A successful update must record the update code it ran. Without that,
// the drift check keeps reporting the host as behind the kit on every run,
// even though the update landed.
func TestRecordUpdatedRecordsTheUpdateCode(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	hashes := d.ComponentCodeHashes(c)
	if hashes.Update == "" {
		t.Fatal("update digest is empty for a component with an update script")
	}

	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{
		"pi": {
			Component:       "pi",
			Kind:            c.Kind,
			InstallCodeHash: hashes.Install,
			UpdateCodeHash:  "an-older-update-digest",
		},
	}}
	mc := &ctx{d: d, name: "box"}
	recordUpdated(mc, lock, c)

	rec, ok := lock.Components["pi"]
	if !ok {
		t.Fatal("the record is gone")
	}
	if rec.UpdateCodeHash != hashes.Update {
		t.Fatalf("update digest = %q, want %q", rec.UpdateCodeHash, hashes.Update)
	}
	// The install code did not change: an update does not re-install.
	if rec.InstallCodeHash != hashes.Install {
		t.Fatalf("install digest = %q, want it unchanged at %q", rec.InstallCodeHash, hashes.Install)
	}
}

// A component that was never applied has no record to update: the update
// script's own probe gate is what proves it is installed, and the lockfile
// is not the place to invent an install record.
func TestRecordUpdatedIgnoresAComponentWithNoRecord(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{}}
	mc := &ctx{d: d, name: "box"}
	recordUpdated(mc, lock, c)
	if len(lock.Components) != 0 {
		t.Fatalf("components = %+v, want no record invented", lock.Components)
	}
}

// The update must not restamp applied_at. That field says when the
// INSTALL landed, and an update does not install anything; a fresh stamp
// would claim the component was installed just now.
func TestRecordUpdatedKeepsTheAppliedAt(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{
		"pi": {
			Component: "pi",
			Kind:      c.Kind,
			AppliedAt: "2026-01-01T00:00:00Z",
		},
	}}
	mc := &ctx{d: d, name: "box"}
	recordUpdated(mc, lock, c)

	rec := lock.Components["pi"]
	if rec.AppliedAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("applied_at = %q, want it unchanged", rec.AppliedAt)
	}
}

// Apply must not advance the UPDATE digest. Apply did not run the update
// script, so recording the current update digest would claim the host runs
// update code it never ran.
//
// This matters when both scripts change: the drift check asks for
// `stratum apply` first, and if apply also stamped the new update digest
// then the update that still has to run would look done.
func TestRecordAppliedKeepsThePriorUpdateDigest(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	hashes := d.ComponentCodeHashes(c)

	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{
		"pi": {
			Component:       "pi",
			Kind:            c.Kind,
			ConfigHash:      "old",
			InstallCodeHash: "old-install",
			UpdateCodeHash:  "old-update",
		},
	}}
	mc := &ctx{d: d, name: "box"}
	recordApplied(mc, lock, c)

	rec := lock.Components["pi"]
	if rec.UpdateCodeHash != "old-update" {
		t.Fatalf("update digest = %q, want the prior %q: apply did not run the update script",
			rec.UpdateCodeHash, "old-update")
	}
	if rec.InstallCodeHash != hashes.Install {
		t.Fatalf("install digest = %q, want %q", rec.InstallCodeHash, hashes.Install)
	}
}

// A component that was NEVER applied is installed fresh, so the host runs
// the kit's current code. Recording the current update digest is the
// honest thing there.
func TestRecordAppliedRecordsTheCurrentUpdateDigestOnAFirstApply(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	hashes := d.ComponentCodeHashes(c)

	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{}}
	mc := &ctx{d: d, name: "box"}
	recordApplied(mc, lock, c)

	rec := lock.Components["pi"]
	if rec.UpdateCodeHash != hashes.Update {
		t.Fatalf("update digest = %q, want %q on a first apply", rec.UpdateCodeHash, hashes.Update)
	}
}

// A skipped update must not advance the update digest. The probe gate can
// skip a component - the host does not have it installed - and then no
// update code ran at all. Recording the digest anyway would hide the
// update drift that is still owed.
//
// The test drives updateComponents, not updateComponent: the digest is
// recorded by the loop that ran the update, so a test of the script alone
// would stay green even if the loop recorded the digest for an update that
// never ran.
func TestUpdateSkippedByTheProbeDoesNotAdvanceTheUpdateDigest(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	c.Probe = "probe.sh"

	// An origin script whose probe always fails, so the update is skipped.
	script := filepath.Join(t.TempDir(), "origin.sh")
	body := `#!/usr/bin/env bash
if [ "$1" = "exec" ]; then
  # The probe: fail, so the component is skipped.
  exit 1
fi
exit 0
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{
		"pi": {
			Component:       "pi",
			Kind:            c.Kind,
			InstallCodeHash: "an-install-digest",
			UpdateCodeHash:  "an-older-update-digest",
		},
	}}
	mc := &ctx{d: d, name: "box", script: script, env: map[string]string{}}
	if err := updateComponents(mc, []*config.Component{c}, lock,
		t.TempDir(), t.TempDir(), updateComponent); err != nil {
		t.Fatal(err)
	}
	if got := lock.Components["pi"].UpdateCodeHash; got != "an-older-update-digest" {
		t.Fatalf("update digest = %q, want the prior %q: the probe gate skipped the update, so no update code ran",
			got, "an-older-update-digest")
	}
}

// A component whose update failed must not take the digests of the
// components that already updated with it. Those updates really ran on the
// host, so throwing their digests away would make the next run update them
// a second time - and would report the host as behind the kit for code it
// already runs.
func TestAFailedUpdateKeepsTheDigestsOfTheUpdatesThatSucceeded(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	hashes := d.ComponentCodeHashes(c)

	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{
		"pi": {
			Component:       "pi",
			Kind:            c.Kind,
			InstallCodeHash: hashes.Install,
			UpdateCodeHash:  "an-older-update-digest",
		},
	}}
	mc := &ctx{d: d, name: "box"}

	// The first component updates and succeeds; the second fails.
	ran := false
	runner := func(_ *ctx, c *config.Component, _, _ string) (bool, error) {
		if c.Name == "pi" {
			ran = true
			return true, nil
		}
		return false, errors.New("update script failed")
	}

	comps := []*config.Component{c, {Name: "other", Kind: config.KindAgent}}
	err = updateComponents(mc, comps, lock, t.TempDir(), t.TempDir(), runner)
	if err == nil {
		t.Fatal("updateComponents succeeded; want the failure to be reported")
	}
	if !ran {
		t.Fatal("the first component did not update")
	}

	// The successful update is recorded on disk, even though the run
	// failed afterwards.
	written, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if written == nil {
		t.Fatal("the lockfile was not written")
	}
	rec, ok := written.Components["pi"]
	if !ok {
		t.Fatalf("the lockfile has no record for pi; have %v", written.Components)
	}
	if rec.UpdateCodeHash != hashes.Update {
		t.Fatalf("update digest = %q, want %q: the update really ran", rec.UpdateCodeHash, hashes.Update)
	}
}
