package status

import (
	"errors"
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
		hashes := d.ComponentCodeHashes(c)
		lock.Set(lockfile.Record{
			Component:       name,
			Kind:            c.Kind,
			Axis:            "components",
			Version:         c.InstallVersion,
			ConfigHash:      lockfile.ConfigHash(merged),
			InstallCodeHash: hashes.Install,
			UpdateCodeHash:  hashes.Update,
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

// A lockfile written by a newer kit must not read as a match, and must not
// read as a set of ordinary records either. The version says what the
// records MEAN, so a kit that cannot read the version has to say so
// instead of reporting the fleet as it finds it.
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
	_, err := CheckDrift(d, "box")
	if err == nil {
		t.Fatal("a lockfile in an unknown format was read as ordinary records")
	}
	var unknown *lockfile.UnknownVersionError
	if !errors.As(err, &unknown) {
		t.Fatalf("error %v does not say the lockfile format is unknown", err)
	}
	if unknown.Version != 999 {
		t.Errorf("error reports version %d, want 999", unknown.Version)
	}
}

// A lockfile in the current format is read normally. The version guard
// must not turn every lockfile into an error.
func TestDriftReadsALockfileInTheCurrentFormat(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi")
	lock, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatalf("a current lockfile was rejected: %v", err)
	}
	if lock == nil {
		t.Fatal("a current lockfile was not read")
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

// TestDriftBehindNamesApplyForAChangedInstallScript: a change to the
// install script is carried by `stratum apply`, even when the component
// also has an update script. The update script does not run the changed
// code, so recommending it would send the operator to the wrong command.
func TestDriftBehindNamesApplyForAChangedInstallScript(t *testing.T) {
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
			if !strings.Contains(f.Detail, "stratum apply") {
				t.Fatalf("detail = %q, want it to name stratum apply for a changed install script", f.Detail)
			}
			// The update script did NOT change, so it must not be named:
			// telling the operator to run update for a component whose fix
			// lives in install.sh sends them to a command that will not
			// run the changed script.
			if strings.Contains(f.Detail, "stratum update") {
				t.Fatalf("detail = %q, want it not to name stratum update: only the install script changed", f.Detail)
			}
			return
		}
	}
	t.Fatalf("expected a behind finding for magpie, got %+v", rep.Findings)
}

// TestDriftBehindNamesBothVerbsWhenBothScriptsChanged: when both scripts
// changed, both commands are owed. Naming only the install verb would send
// the operator half the way, and the update would still be pending.
func TestDriftBehindNamesBothVerbsWhenBothScriptsChanged(t *testing.T) {
	dir := driftFixture(t)
	path := filepath.Join(dir, "components", "magpie", "component.toml")
	body, _ := os.ReadFile(path)
	write(t, path, strings.Replace(string(body),
		`install = "install.sh"`, `install = "install.sh"`+"\n"+`update = "update.sh"`, 1))
	write(t, filepath.Join(dir, "components", "magpie", "update.sh"),
		"#!/usr/bin/env bash\necho updating\n")
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	// The kit ships fixes for both scripts.
	write(t, filepath.Join(dir, "components", "magpie", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")
	write(t, filepath.Join(dir, "components", "magpie", "update.sh"),
		"#!/usr/bin/env bash\necho updated\n")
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
			if !strings.Contains(f.Detail, "stratum update") {
				t.Fatalf("detail = %q, want it to name stratum update too: both scripts changed", f.Detail)
			}
			return
		}
	}
	t.Fatalf("expected a behind finding for magpie, got %+v", rep.Findings)
}

// TestDriftBehindNamesUpdateForAChangedUpdateScript: a change to the
// update script is carried by `stratum update`. Re-running the install
// would install the component again rather than upgrade it, so the
// install script does not carry that fix.
func TestDriftBehindNamesUpdateForAChangedUpdateScript(t *testing.T) {
	dir := driftFixture(t)
	path := filepath.Join(dir, "components", "magpie", "component.toml")
	body, _ := os.ReadFile(path)
	write(t, path, strings.Replace(string(body),
		`install = "install.sh"`, `install = "install.sh"`+"\n"+`update = "update.sh"`, 1))
	write(t, filepath.Join(dir, "components", "magpie", "update.sh"),
		"#!/usr/bin/env bash\necho updating\n")
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	// The kit ships a fixed update script. The install script is
	// untouched, so only the update code changed.
	write(t, filepath.Join(dir, "components", "magpie", "update.sh"),
		"#!/usr/bin/env bash\necho updating fixed\n")
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Component == "magpie" && f.Kind == DriftBehind {
			if !strings.Contains(f.Detail, "stratum update") {
				t.Fatalf("detail = %q, want it to name stratum update for a changed update script", f.Detail)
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
