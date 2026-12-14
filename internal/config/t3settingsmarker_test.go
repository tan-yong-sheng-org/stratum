package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// These tests cover the ownership MARKER's shape: the version, the base
// directory the fleet value was written into, and the refusal to read a
// marker this stratum does not understand.
//
// The marker is a table whose top-level keys are metadata. The first
// marker held the per-key entries at the top level, so every top-level
// key read as an owned SETTING: a marker that added a key would have
// been read as a fleet-owned setting named after it, and the converge
// would have written that key into settings.json.

// A marker must record its version, or a future shape change is read as
// an owned setting.
func TestSettingsConvergeRecordsTheMarkerVersion(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}

	record := readOwnedRecord(t, dir)
	if record["version"] != float64(2) {
		t.Fatalf("the marker version is %v, want 2", record["version"])
	}
	if _, ok := record["owned"]; !ok {
		t.Fatalf("the marker has no owned table: %v", record)
	}
}

// The version and the base directory are METADATA, not owned settings.
// The converge writes only the keys in OWNED, so a marker whose
// metadata leaked into the owned table would put "version" into
// settings.json.
func TestSettingsConvergeKeepsTheMarkerMetadataOutOfTheSettings(t *testing.T) {
	_, settingsPath, pyPath := t3RecordFixture(t, `{}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}

	settings := readSettings(t, settingsPath)
	for _, key := range []string{"version", "base_dir", "owned"} {
		if _, ok := settings[key]; ok {
			t.Fatalf("the settings hold the marker's %q key: %v", key, settings)
		}
	}
}

// The marker must name the base directory the fleet value was written
// into. The uninstall resolves the settings directory from the systemd
// drop-in while the install resolves it from the environment, and the
// two can disagree: when they do, the uninstall cleans up one directory
// and the fleet value stays in the other, and the run reports success.
func TestSettingsConvergeRecordsTheBaseDirectory(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)
	base := filepath.Join(dir, "base")

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`,
		"STRATUM_T3_BASE_DIR="+base)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}

	record := readOwnedRecord(t, dir)
	if record["base_dir"] != base {
		t.Fatalf("the marker names base_dir %v, want %q", record["base_dir"], base)
	}
}

// A marker written by a NEWER stratum may hold entries this reader
// cannot interpret. Treating them as "not owned" would make the removal
// leave the fleet's credential in place while reporting success - the
// exact failure the marker exists to prevent. An unknown version is
// refused, not guessed at.
func TestSettingsConvergeRefusesAMarkerItCannotRead(t *testing.T) {
	for _, version := range []any{float64(1), float64(99), "2"} {
		dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)
		record := map[string]any{
			"version":  version,
			"base_dir": dir,
			"owned":    map[string]any{},
		}
		writeOwnedRecord(t, dir, record)

		out, code := t3RecordRun(t, pyPath, settingsPath,
			`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
		if code != 13 {
			t.Fatalf("a marker with version %v was accepted with exit %d, want 13: %s", version, code, out)
		}
	}
}

// A marker whose base directory is missing cannot tell the removal
// where the fleet value is, so it is refused for the same reason.
func TestSettingsConvergeRefusesAMarkerWithoutABaseDirectory(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)
	writeOwnedRecord(t, dir, map[string]any{
		"version": float64(2),
		"owned":   map[string]any{},
	})

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 13 {
		t.Fatalf("a marker without a base directory was accepted with exit %d, want 13: %s", code, out)
	}
}

// The removal must refuse an unreadable marker too: it is the same
// evidence about who wrote the value.
func TestSettingsRemovalRefusesAMarkerItCannotRead(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)
	writeOwnedRecord(t, dir, map[string]any{
		"version":  float64(99),
		"base_dir": dir,
		"owned":    map[string]any{},
	})

	out, code := t3RecordRun(t, pyPath, settingsPath, "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	if code != 13 {
		t.Fatalf("the removal accepted a marker it cannot read with exit %d, want 13: %s", code, out)
	}
}

// readOwnedRecord reads the ownership marker from the fixture dir.
//
// The marker is a v2 table: the version, the base directory, and the
// `owned` table of per-key entries. The per-key entries are what the
// ownership tests care about, so `ownedMarkerEntries` unwraps them.
func readOwnedRecord(t *testing.T, dir string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("cannot read the ownership marker: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("the ownership marker is not JSON: %v", err)
	}
	return parsed
}

// ownedMarkerEntries unwraps the `owned` table of a v2 ownership
// marker, so the ownership tests can read the per-key entries without
// knowing the marker's shape.
func ownedMarkerEntries(t *testing.T, record map[string]any) map[string]any {
	t.Helper()
	if len(record) == 0 {
		// No marker at all: there is nothing of stratum's recorded.
		return map[string]any{}
	}
	entries, ok := record["owned"].(map[string]any)
	if !ok {
		t.Fatalf("the marker has no owned table: %v", record)
	}
	return entries
}

// writeOwnedRecord writes an ownership marker into the fixture dir.
func writeOwnedRecord(t *testing.T, dir string, record map[string]any) {
	t.Helper()
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".stratum-owned-settings")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// readSettings reads the settings file as a table.
func readSettings(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("the settings file is not JSON: %v", err)
	}
	return parsed
}
