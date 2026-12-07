package apply

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// A machine the origin just created carries none of the previous record's
// components. Keeping that record makes skipped() skip every component and
// apply report success on a bare host, so a create must clear it - in memory
// and on disk, because a mid-run failure must not resurrect it.
func TestPrepareLockClearsRecordAfterCreate(t *testing.T) {
	dir := t.TempDir()
	old := &lockfile.Lock{
		Machine: "build-runner",
		Origin:  "work",
		Components: map[string]lockfile.Record{
			"magpie": {Component: "magpie", Kind: "install", Axis: "components", ConfigHash: "abc"},
		},
	}
	if err := old.Save(dir); err != nil {
		t.Fatal(err)
	}

	d := &config.Doc{Dir: dir, Config: &config.Config{}}
	origin := "work"
	m := config.Machine{Origin: &origin}

	// An existing host keeps its record: this is the idempotent path and
	// must not start re-running every component.
	kept, err := prepareLock(d, "build-runner", m, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept.Components) != 1 {
		t.Fatalf("existing host lost its record: %+v", kept.Components)
	}

	// A create clears it.
	fresh, err := prepareLock(d, "build-runner", m, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(fresh.Components) != 0 {
		t.Fatalf("recreated host kept %d applied component(s): %+v", len(fresh.Components), fresh.Components)
	}

	// And the cleared record is on disk, so even an apply that dies on its
	// first component leaves a lockfile that claims nothing.
	onDisk, err := lockfile.Load(dir, "build-runner")
	if err != nil {
		t.Fatal(err)
	}
	if onDisk == nil {
		t.Fatal("prepareLock removed the lockfile instead of clearing it")
	}
	if len(onDisk.Components) != 0 {
		t.Fatalf("disk still records %d applied component(s): %+v", len(onDisk.Components), onDisk.Components)
	}
	if onDisk.Origin != "work" {
		t.Fatalf("cleared record lost its origin: %q", onDisk.Origin)
	}
}
