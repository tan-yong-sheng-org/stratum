package status

import (
	"path/filepath"
	"testing"
)

// TestDriftReportsBehindWhenConfigAndCodeBothChanged: a component whose
// config changed and whose install script changed at the same time is
// two findings, not one. Reporting only the config change would tell the
// operator to apply, and after applying they would still be running the
// old code - so the owed `stratum update` has to be named as well.
func TestDriftReportsBehindWhenConfigAndCodeBothChanged(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")

	// The kit ships a fixed install script and a new config value.
	write(t, filepath.Join(dir, "components", "magpie", "install.sh"),
		"#!/usr/bin/env bash\necho fixed\n")
	write(t, filepath.Join(dir, "components", "magpie", "config.toml"), `
[config]
channel = "beta"
`)
	d = load(t, dir)

	rep, err := CheckDrift(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	var sawConfig, sawBehind bool
	for _, f := range rep.Findings {
		if f.Component != "magpie" {
			continue
		}
		switch f.Kind {
		case DriftConfig:
			sawConfig = true
		case DriftBehind:
			sawBehind = true
		}
	}
	if !sawConfig {
		t.Errorf("expected a config finding for magpie, got %+v", rep.Findings)
	}
	if !sawBehind {
		t.Errorf("expected a behind finding for magpie, got %+v", rep.Findings)
	}
}
