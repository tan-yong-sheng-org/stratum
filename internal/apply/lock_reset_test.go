package apply

import (
	"errors"
	"os"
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

// A host the origin just created is empty, so a lockfile this kit cannot
// read has no usable record. Apply must replace it instead of aborting after
// the host was already created; an existing host still fails closed.
func TestPrepareLockReplacesAnUnreadableLockfileAfterCreate(t *testing.T) {
	cases := map[string]string{
		"unknown version": `
version = 999
machine = "build-runner"
`,
		"undecodable": "version = [",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(lockfile.Dir(dir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(lockfile.Path(dir, "build-runner"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			d := &config.Doc{Dir: dir, Config: &config.Config{}}
			origin := "work"
			m := config.Machine{Origin: &origin}

			if _, err := prepareLock(d, "build-runner", m, false); err == nil {
				t.Fatal("an existing host accepted an unreadable lockfile")
			} else {
				var version *lockfile.UnknownVersionError
				var format *lockfile.UnknownFormatError
				if !errors.As(err, &version) && !errors.As(err, &format) {
					t.Fatalf("error %v does not say the lockfile format is unknown", err)
				}
			}

			fresh, err := prepareLock(d, "build-runner", m, true)
			if err != nil {
				t.Fatalf("prepareLock failed on a created host: %v", err)
			}
			if fresh == nil || len(fresh.Components) != 0 {
				t.Fatalf("created host kept an unreadable record: %+v", fresh)
			}
			onDisk, err := lockfile.Load(dir, "build-runner")
			if err != nil {
				t.Fatalf("the replacement lockfile is unreadable: %v", err)
			}
			if onDisk == nil || onDisk.Version != lockfile.LockVersion {
				t.Fatalf("the replacement lockfile is not current: %+v", onDisk)
			}
		})
	}
}
