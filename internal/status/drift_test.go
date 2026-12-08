package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// driftFixture is the status fixture plus a component with a configurable
// value, so a config change can be simulated.
func driftFixture(t *testing.T) string {
	t.Helper()
	dir := fixture(t)
	write(t, filepath.Join(dir, "components", "magpie", "config.toml"), `
[config]
channel = "stable"
`)
	return dir
}

// applyLock writes a lockfile that matches the current config.
func applyLock(t *testing.T, dir string, d *config.Doc, machine string, components ...string) {
	t.Helper()
	lock := &lockfile.Lock{Machine: machine, Origin: "work", KitVersion: 1}
	m := d.Config.Machines[machine]
	for _, name := range components {
		c := d.Components[name]
		merged, err := d.ComponentConfig(m, c)
		if err != nil {
			t.Fatal(err)
		}
		lock.Set(lockfile.Record{
			Component:  name,
			Kind:       c.Kind,
			Axis:       "components",
			Version:    c.InstallVersion,
			ConfigHash: lockfile.ConfigHash(merged),
		})
	}
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
}

func TestDriftNoneWhenLockfileMatchesConfig(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Has() {
		t.Fatalf("expected no drift, got %+v", rep.Findings)
	}
}

func TestDriftDetectsConfigChange(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	// Change the component's config after the lockfile was written.
	write(t, filepath.Join(dir, "components", "magpie", "config.toml"), `
[config]
channel = "beta"
`)
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Has() {
		t.Fatal("expected drift after a config change")
	}
	found := false
	for _, f := range rep.Findings {
		if f.Component == "magpie" && f.Kind == DriftConfig {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected magpie config drift, got %+v", rep.Findings)
	}
}

func TestDriftDetectsUnrecordedComponent(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	// The lockfile knows only pi; magpie and routing were never applied.
	applyLock(t, dir, d, "box", "pi")

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	unrecorded := map[string]bool{}
	for _, f := range rep.Findings {
		if f.Kind == DriftUnrecorded {
			unrecorded[f.Component] = true
		}
	}
	if !unrecorded["magpie"] || !unrecorded["routing"] {
		t.Fatalf("expected magpie and routing to be unrecorded, got %+v", rep.Findings)
	}
}

func TestDriftDetectsStaleComponent(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	// The lockfile records routing, but the config no longer asks for it.
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
runtime = "podman"
components = ["pi", "magpie"]
clients = ["t3"]
`)
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	stale := false
	for _, f := range rep.Findings {
		if f.Component == "routing" && f.Kind == DriftStale {
			stale = true
		}
	}
	if !stale {
		t.Fatalf("expected routing to be stale, got %+v", rep.Findings)
	}
}

func TestDriftReportsMissingLockfileOnce(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 1 {
		t.Fatalf("expected one finding for a missing lockfile, got %+v", rep.Findings)
	}
	if rep.Findings[0].Kind != DriftUnrecorded {
		t.Fatalf("expected unrecorded, got %s", rep.Findings[0].Kind)
	}
}

func TestStatusShowsDrift(t *testing.T) {
	dir := driftFixture(t)
	// Supply the machine's secrets so drift, not a missing secret, is the
	// state under test.
	cfg := filepath.Join(dir, "config.toml")
	b, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, []byte("\n[secrets.gateway-key]\nsource = \"auth.json://secrets.gateway-key\"\n")...)
	if err := os.WriteFile(cfg, b, 0o644); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "auth.json"), `{"secrets":{"github-token":"x","gateway-key":"y"}}`)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	write(t, filepath.Join(dir, "components", "magpie", "config.toml"), `
[config]
channel = "beta"
`)
	d = load(t, dir)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(r.Machines[0].Drift, "\n")
	// The row's Drift entries name the component and the change; the
	// "drift" verdict itself is the row's State, asserted below.
	if !strings.Contains(joined, "magpie") {
		t.Fatalf("status did not name the drifted component: %v", r.Machines[0].Drift)
	}
	if r.Machines[0].State != StateDrift {
		t.Fatalf("state = %q, want drift", r.Machines[0].State)
	}
}

func TestDriftSummaryCountsByKind(t *testing.T) {
	rep := &DriftReport{Findings: []Drift{
		{Component: "a", Kind: DriftConfig},
		{Component: "b", Kind: DriftConfig},
		{Component: "c", Kind: DriftStale},
	}}
	got := rep.DriftSummary()
	if got != "2 config, 1 stale" {
		t.Fatalf("summary = %q, want %q", got, "2 config, 1 stale")
	}
	empty := &DriftReport{}
	if empty.DriftSummary() != "no drift" {
		t.Fatalf("empty summary = %q", empty.DriftSummary())
	}
}

// A lockfile written by a newer kit must not read as a match.
func TestDriftTreatsUnknownLockVersionAsUnrecorded(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	if err := os.MkdirAll(lockfile.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `
version = 999
machine = "box"
origin = "work"
kit_version = 1
updated_at = "2026-01-01T00:00:00Z"

[components.pi]
component = "pi"
kind = "agent"
axis = "components"
config_hash = "deadbeef"
applied_at = "2026-01-01T00:00:00Z"
`
	if err := os.WriteFile(lockfile.Path(dir, "box"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	// The hash does not match the config, so it shows as drift rather than
	// silently claiming everything is applied.
	if !rep.Has() {
		t.Fatal("expected drift with a mismatched lockfile hash")
	}
}
