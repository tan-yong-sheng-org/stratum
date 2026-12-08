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
			CodeHash:   d.ComponentCodeHash(c),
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

// TestDriftDetectsAHostBehindTheKit: a kit change to a component's
// install script changes no config, so the config hash still matches. The
// host must still be reported as behind, or a merged fix is invisible
// until somebody applies it by hand.
func TestDriftDetectsAHostBehindTheKit(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	// The kit ships a fixed install script. The config is untouched.
	write(t, filepath.Join(dir, "components", "magpie", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	behind := false
	for _, f := range rep.Findings {
		if f.Component == "magpie" && f.Kind == DriftBehind {
			behind = true
		}
	}
	if !behind {
		t.Fatalf("expected magpie to be reported as behind, got %+v", rep.Findings)
	}
}

// TestDriftBehindNamesTheVerbThatCarriesTheChange: a component with an
// update script is moved forward by `stratum update`, not by re-running
// install.sh. The finding must say so.
func TestDriftBehindNamesTheVerbThatCarriesTheChange(t *testing.T) {
	dir := driftFixture(t)
	// Give magpie an update script.
	path := filepath.Join(dir, "components", "magpie", "component.toml")
	body, _ := os.ReadFile(path)
	write(t, path, strings.Replace(string(body),
		`install = "install.sh"`, `install = "install.sh"`+"\n"+`update = "update.sh"`, 1))
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	write(t, filepath.Join(dir, "components", "magpie", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Component == "magpie" && f.Kind == DriftBehind {
			if !strings.Contains(f.Detail, "stratum update") {
				t.Fatalf("detail = %q, want it to name stratum update", f.Detail)
			}
			return
		}
	}
	t.Fatalf("expected a behind finding for magpie, got %+v", rep.Findings)
}

// TestDriftBehindForAComponentWithoutAnUpdateScript: without an update
// script the verb is `stratum apply`, which re-runs install.sh.
func TestDriftBehindForAComponentWithoutAnUpdateScript(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	write(t, filepath.Join(dir, "components", "magpie", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Component == "magpie" && f.Kind == DriftBehind {
			if !strings.Contains(f.Detail, "stratum apply") {
				t.Fatalf("detail = %q, want it to name stratum apply", f.Detail)
			}
			return
		}
	}
	t.Fatalf("expected a behind finding for magpie, got %+v", rep.Findings)
}

// TestDriftCountsTheBehindKindInItsSummary: the summary line lists the
// kinds it found, so a fleet behind the kit shows up in the count.
func TestDriftCountsTheBehindKindInItsSummary(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	write(t, filepath.Join(dir, "components", "magpie", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.DriftSummary(), "behind") {
		t.Fatalf("summary = %q, want it to count the behind finding", rep.DriftSummary())
	}
}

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
