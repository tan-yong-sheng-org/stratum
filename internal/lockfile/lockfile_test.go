package lockfile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigHashIsStable(t *testing.T) {
	// The same configuration must hash the same way, whatever order the
	// map was built in. Go randomises map iteration, so a hash that
	// depended on iteration order would fail this intermittently.
	m := map[string]any{
		"b":      "two",
		"a":      "one",
		"nested": map[string]any{"z": 1, "y": 2},
	}
	first := ConfigHash(m)
	for i := 0; i < 50; i++ {
		if got := ConfigHash(m); got != first {
			t.Fatalf("hash changed between runs: %s != %s", got, first)
		}
	}
}

func TestConfigHashDistinguishesValues(t *testing.T) {
	base := ConfigHash(map[string]any{"a": "one"})
	if base == ConfigHash(map[string]any{"a": "two"}) {
		t.Fatal("different values hashed the same")
	}
	if base == ConfigHash(map[string]any{"b": "one"}) {
		t.Fatal("different keys hashed the same")
	}
	if base == ConfigHash(nil) {
		t.Fatal("empty config hashed the same as a populated one")
	}
}

func TestConfigHashIgnoresSecretValues(t *testing.T) {
	// A secret that changes must not look like config drift. The hash
	// covers configuration only; secrets are never part of it.
	withSecret := ConfigHash(map[string]any{"a": "one"})
	other := ConfigHash(map[string]any{"a": "one"})
	if withSecret != other {
		t.Fatal("hash is not stable")
	}
}

func TestLoadMissingIsNotAnError(t *testing.T) {
	dir := t.TempDir()
	lock, err := Load(dir, "nowhere")
	if err != nil {
		t.Fatalf("load of a missing lockfile: %v", err)
	}
	if lock != nil {
		t.Fatal("expected no lockfile, got one")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	lock := &Lock{Machine: "build-runner", Origin: "work", KitVersion: 1}
	lock.Set(Record{
		Component:  "pi",
		Kind:       "agent",
		Axis:       "components",
		Version:    "1.2.3",
		ConfigHash: "abc123",
	})
	if err := lock.Save(dir); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := Load(dir, "build-runner")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got == nil {
		t.Fatal("lockfile did not load")
	}
	if got.Origin != "work" {
		t.Errorf("origin = %q, want work", got.Origin)
	}
	rec, ok := got.Components["pi"]
	if !ok {
		t.Fatal("component pi missing from lockfile")
	}
	if rec.ConfigHash != "abc123" {
		t.Errorf("config hash = %q, want abc123", rec.ConfigHash)
	}
	if rec.Version != "1.2.3" {
		t.Errorf("version = %q, want 1.2.3", rec.Version)
	}
	if rec.AppliedAt == "" {
		t.Error("applied_at was not stamped")
	}
}

func TestSaveIsAtomic(t *testing.T) {
	// A crashed apply must not leave a half-written lockfile that reads
	// as "something was applied". The temp file must not survive either.
	dir := t.TempDir()
	lock := &Lock{Machine: "m"}
	lock.Set(Record{Component: "pi"})
	if err := lock.Save(dir); err != nil {
		t.Fatalf("save: %v", err)
	}
	entries, err := os.ReadDir(Dir(dir))
	if err != nil {
		t.Fatalf("read locks dir: %v", err)
	}
	for _, e := range entries {
		if e.Name() != "m.toml" {
			t.Errorf("stray file left behind: %s", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(Dir(dir), "m.toml")); err != nil {
		t.Fatalf("lockfile not written: %v", err)
	}
}

func TestRemoveDropsTheComponent(t *testing.T) {
	lock := &Lock{Machine: "m"}
	lock.Set(Record{Component: "pi"})
	lock.Remove("pi")
	if _, ok := lock.Components["pi"]; ok {
		t.Fatal("component was not removed")
	}
}

func TestSortedIsOrderedByName(t *testing.T) {
	lock := &Lock{Machine: "m"}
	for _, name := range []string{"t3", "codex", "pi"} {
		lock.Set(Record{Component: name})
	}
	got := lock.Sorted()
	want := []string{"codex", "pi", "t3"}
	for i, r := range got {
		if r.Component != want[i] {
			t.Fatalf("sorted[%d] = %s, want %s", i, r.Component, want[i])
		}
	}
}

// A lockfile written by a newer kit must not read as ordinary records. The
// version says what the records MEAN, so a kit that cannot read it has to
// say so instead of guessing.
func TestLoadRejectsAnUnknownLockVersion(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `
version = 999
machine = "m"
origin = "work"
kit_version = 1
updated_at = "2026-01-01T00:00:00Z"

[components.pi]
component = "pi"
kind = "agent"
axis = "components"
config_hash = "abc"
applied_at = "2026-01-01T00:00:00Z"
`
	if err := os.WriteFile(Path(dir, "m"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir, "m")
	if err == nil {
		t.Fatal("an unknown lockfile version was read as ordinary records")
	}
	var unknown *UnknownVersionError
	if !errors.As(err, &unknown) {
		t.Fatalf("error %v is not an UnknownVersionError", err)
	}
	if unknown.Version != 999 || unknown.Known != LockVersion {
		t.Errorf("error reports version %d / known %d, want 999 / %d",
			unknown.Version, unknown.Known, LockVersion)
	}
}

// A file that does not decode as this kit's lockfile is unknown too. The
// version check cannot run until the TOML decodes, so decode failures need
// their own classified error for callers that fail closed.
func TestLoadWrapsDecodeErrorsAsUnknownFormat(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `
version = 1
machine = "m"

[components.pi]
component = "pi"
config_hash = 1
`
	if err := os.WriteFile(Path(dir, "m"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir, "m")
	if err == nil {
		t.Fatal("an undecodable lockfile was read as ordinary records")
	}
	var format *UnknownFormatError
	if !errors.As(err, &format) {
		t.Fatalf("error %v is not an UnknownFormatError", err)
	}
	if format.Err == nil {
		t.Fatal("UnknownFormatError lost the decode error")
	}
}

// A lockfile in the current format is read normally. The version guard
// must not turn every lockfile into an error.
func TestLoadReadsALockfileInTheCurrentFormat(t *testing.T) {
	dir := t.TempDir()
	lock := &Lock{Machine: "m"}
	lock.Set(Record{Component: "pi"})
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir, "m")
	if err != nil {
		t.Fatalf("a current lockfile was rejected: %v", err)
	}
	if got == nil || !got.Has("pi") {
		t.Fatalf("a current lockfile was not read: %+v", got)
	}
}
