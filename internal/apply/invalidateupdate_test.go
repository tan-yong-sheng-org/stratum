package apply

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// A failed invalidation must not lose the record of the update code the
// host last ran.
//
// The mutating component's own change landed, but the invalidation it
// caused did not, so the next apply has to re-run the component and retry
// the restart. If that retry looked like a first apply, it would seed the
// CURRENT update digest and the lockfile would claim the host runs update
// code that never ran - hiding the update that is still owed.
//
// So the record is kept across the failure, and the retry carries the
// PRIOR update digest forward.
func TestAFailedInvalidationKeepsTheUpdateDigestOwed(t *testing.T) {
	d, m, calls := updateDigestInvalidationOrigin(t)
	steps := []plan.Step{
		{Kind: plan.KindComponent, Target: "t3"},
		{Kind: plan.KindComponent, Target: "router"},
	}

	// The first apply succeeds and records both components. The router's
	// update digest is the current one: the host ran that update code.
	if err := applyMachine(d, "box", m, steps, Options{}); err != nil {
		t.Fatalf("the first apply failed: %v", err)
	}
	lock, err := lockfile.Load(d.Dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if lock == nil || !lock.Has("router") {
		t.Fatal("the first apply did not record the router as applied")
	}
	hashes := d.ComponentCodeHashes(d.Components["router"])
	if hashes.Update == "" {
		t.Fatal("the router has no update digest")
	}
	first := lock.Components["router"]
	if first.UpdateCodeHash != hashes.Update {
		t.Fatalf("update digest = %q, want %q after the first apply",
			first.UpdateCodeHash, hashes.Update)
	}

	// The update code changes, so the host is now behind the kit on the
	// update side. The digest recorded for the host stays the old one:
	// that is what the host actually runs.
	setRouterUpdateBody(t, d, "#!/usr/bin/env bash\necho updating v2\n")
	oldDigest := hashes.Update
	if newDigest := d.ComponentCodeHashes(d.Components["router"]).Update; newDigest == oldDigest {
		t.Fatal("the changed update script left the update digest unchanged")
	}

	// The second apply's restart fails. The invalidation is owed and the
	// apply fails.
	setRestartExit(t, d, 3)
	if err := applyMachine(d, "box", m, steps, Options{Force: true}); err == nil {
		t.Fatal("the apply succeeded although the restart failed")
	}

	lock, err = lockfile.Load(d.Dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	rec, ok := lock.Components["router"]
	if !ok {
		t.Fatal("the failed invalidation dropped the router's record")
	}
	if rec.UpdateCodeHash != oldDigest {
		t.Fatalf("update digest = %q, want the prior %q: apply did not run the update script, so the host still runs the old one",
			rec.UpdateCodeHash, oldDigest)
	}
	if !rec.InvalidationOwed {
		t.Fatal("the failed invalidation left no marker: the drift report would read the machine as clean")
	}

	// The retry must carry the prior digest forward, not seed the current
	// one. The update code changed, so seeding the current digest would
	// claim the host runs update code it never ran.
	setRestartExit(t, d, 0)
	if err := applyMachine(d, "box", m, steps, Options{}); err != nil {
		t.Fatalf("the retry apply failed: %v", err)
	}
	lock, err = lockfile.Load(d.Dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	rec, ok = lock.Components["router"]
	if !ok {
		t.Fatal("the retry apply did not record the router as applied")
	}
	if rec.UpdateCodeHash != oldDigest {
		t.Fatalf("update digest after the retry = %q, want the prior %q: apply did not run the update script",
			rec.UpdateCodeHash, oldDigest)
	}
	if rec.InstallCodeHash == "" {
		t.Fatal("the retry apply left the install digest empty")
	}
	if rec.InvalidationOwed {
		t.Fatal("the successful retry left the invalidation marker set")
	}
	_ = calls
}

// updateDigestInvalidationOrigin builds a Doc like failingRestartOrigin,
// but the mutating component also has an update script, so the lockfile
// records an update digest for it.
func updateDigestInvalidationOrigin(t *testing.T) (*config.Doc, config.Machine, string) {
	t.Helper()
	d, m, calls := failingRestartOrigin(t)

	// The router gets an update script, so the lockfile records an
	// update digest for it.
	d.Components["router"].Update = "update.sh"
	dir := filepath.Join(d.Dir, "components", "router")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "#!/usr/bin/env bash\necho updating v1\n"
	if err := os.WriteFile(filepath.Join(dir, "update.sh"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return d, m, calls
}

// setRouterUpdateBody rewrites the router's update.sh, so a test can
// change the update code and watch the digest move.
func setRouterUpdateBody(t *testing.T, d *config.Doc, body string) {
	t.Helper()
	path := filepath.Join(d.PluginDir("components", "router"), "update.sh")
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestMarkInvalidationOwedWithoutARecord: a component that has no record
// has nothing to keep. The failed invalidation must not invent one: an
// empty record would read as "applied" to a reader that only checks for
// presence.
func TestMarkInvalidationOwedWithoutARecord(t *testing.T) {
	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{}}
	markInvalidationOwed(lock, "ghost")
	if _, ok := lock.Components["ghost"]; ok {
		t.Fatal("markInvalidationOwed created a record for a component that has none")
	}
}
