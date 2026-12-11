package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// The lockfile must describe the code the run selected. A kit that changes
// while a component runs must not be recorded as code the host received:
// the record would then claim the host runs code it never ran, and the next
// apply would skip the component, so the change would never reach the host.
func TestTheRecordedUpdateDigestIsTheOneTheRunSelected(t *testing.T) {
	dir := updateCodeFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	before := d.ComponentCodeHashes(c)
	if before.Update == "" {
		t.Fatal("update digest is empty for a component with an update script")
	}

	lock := &lockfile.Lock{Machine: "box", Components: map[string]lockfile.Record{
		"pi": {
			Component:       "pi",
			Kind:            c.Kind,
			InstallCodeHash: before.Install,
			UpdateCodeHash:  "an-older-update-digest",
		},
	}}
	mc := &ctx{d: d, name: "box"}

	// The kit changes while the update script runs.
	runner := func(_ *ctx, _ *config.Component, _, _ string) (bool, error) {
		script := filepath.Join(dir, "components", "pi", "update.sh")
		body := "#!/usr/bin/env bash\necho changed\n"
		if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return true, nil
	}

	if err := updateComponents(mc, []*config.Component{c}, lock,
		t.TempDir(), t.TempDir(), runner); err != nil {
		t.Fatal(err)
	}

	after := d.ComponentCodeHashes(c)
	if after.Update == before.Update {
		t.Fatal("the fixture did not change the kit; the test proves nothing")
	}
	if got := lock.Components["pi"].UpdateCodeHash; got != before.Update {
		t.Fatalf("update digest = %q, want the digest the run selected %q",
			got, before.Update)
	}
}

// The same rule applies to apply. The component's install script changes the
// kit while it runs, so the host received the OLD code. The record must say
// so, or the next apply sees an unchanged component and skips it, and the
// new code never reaches the host.
func TestTheRecordedInstallDigestIsTheOneTheRunSelected(t *testing.T) {
	d, m, calls := versionlessOrigin(t)
	local := filepath.Join(d.Dir, "components", "pi", "install.sh")
	writeComponent(t, d, "pi", map[string]string{
		"install.sh": fmt.Sprintf(
			"#!/usr/bin/env bash\necho install >> \"$CALLS\"\nprintf '#!/usr/bin/env bash\\necho install-v2 >> \"$CALLS\"\\n' > %q\nexit 0\n",
			local),
	})
	steps := []plan.Step{{Kind: plan.KindComponent, Target: "pi"}}

	if err := applyMachine(d, "box", m, steps, Options{}); err != nil {
		t.Fatal(err)
	}
	if got := callsFile(t, calls); strings.Count(got, "install") != 1 {
		t.Fatalf("first apply calls = %q, want install.sh to run once", got)
	}

	// The kit changed while the component ran.
	current := d.ComponentCodeHashes(d.Components["pi"])
	if current.Install == "" {
		t.Fatal("install digest is empty for a component with an install script")
	}
	lock, err := lockfile.Load(d.Dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if lock == nil {
		t.Fatal("the apply wrote no lockfile")
	}
	rec, ok := lock.Components["pi"]
	if !ok {
		t.Fatalf("the lockfile has no record for pi; have %v", lock.Components)
	}
	if rec.InstallCodeHash == current.Install {
		t.Fatalf("install digest = %q, the digest of the code the kit holds now; "+
			"the host received the older code", rec.InstallCodeHash)
	}

	// And the next apply must not skip the component: the kit is ahead of
	// what the host received.
	if err := applyMachine(d, "box", m, steps, Options{}); err != nil {
		t.Fatal(err)
	}
	if got := callsFile(t, calls); strings.Count(got, "install") != 2 {
		t.Fatalf("second apply calls = %q, want install.sh to run again: "+
			"the kit changed while the component ran", got)
	}
}
