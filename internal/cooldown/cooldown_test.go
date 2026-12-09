package cooldown

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndActiveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	at := now.Add(712 * time.Second)

	if err := Save(dir, "work", "machine_cooldown", at); err != nil {
		t.Fatal(err)
	}
	rec, got, ok := Active(dir, "work", now)
	if !ok {
		t.Fatal("the cooldown was not read back")
	}
	if !got.Equal(at) {
		t.Errorf("wake time = %s, want %s", got, at)
	}
	if rec.Reason != "machine_cooldown" {
		t.Errorf("reason = %q, want %q", rec.Reason, "machine_cooldown")
	}
}

// A cooldown that has already passed is not in force. The record stays on
// disk: it is evidence, and deleting it is the operator's call.
func TestAnExpiredCooldownIsNotActive(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	if err := Save(dir, "work", "machine_cooldown", now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := Active(dir, "work", now); ok {
		t.Error("an expired cooldown was read as active")
	}
	if _, err := os.Stat(Path(dir, "work")); err != nil {
		t.Error("the expired record was deleted")
	}
}

// A record that cannot be read is unknown, and unknown must not read as
// "the provider is asleep".
func TestAnUnreadableRecordIsNotACooldown(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(dir, "work"), []byte("this is not toml {{{"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, _, ok := Active(dir, "work", now); ok {
		t.Error("an unreadable record was read as a cooldown")
	}
}

// A record with no wake time cannot be acted on: the kit would not know
// when to retry.
func TestARecordWithNoWakeTimeIsNotACooldown(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(dir, "work"), []byte("reason = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, _, ok := Active(dir, "work", now); ok {
		t.Error("a record with no wake time was read as a cooldown")
	}
}

func TestListReturnsOnlyTheCooldownsInForce(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	if err := Save(dir, "work", "live", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, "old", "past", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	// A file that is not a record must be ignored, not read as one.
	if err := os.WriteFile(filepath.Join(Dir(dir), "notes.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	instances := Instances(dir, now)
	if len(instances) != 1 {
		t.Fatalf("got %d cooldowns, want 1: %v", len(instances), instances)
	}
	if instances[0].Instance != "work" {
		t.Errorf("instance = %q, want %q", instances[0].Instance, "work")
	}
}

// The two scopes are kept apart: an idle sandbox must not make the
// operator think the whole account is locked.
func TestTheTwoScopesAreSeparate(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if err := SaveMachine(dir, "box", "idle", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, "work", "locked", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if _, _, ok := ActiveMachine(dir, "box", now); !ok {
		t.Error("the machine cooldown was not read back")
	}
	if _, _, ok := Active(dir, "box", now); ok {
		t.Error("a machine cooldown was read as an instance cooldown")
	}
	if _, _, ok := Active(dir, "work", now); !ok {
		t.Error("the instance cooldown was not read back")
	}

	machines := Machines(dir, now)
	if len(machines) != 1 || machines[0].Machine != "box" {
		t.Errorf("machines = %v, want one named box", machines)
	}
	instances := Instances(dir, now)
	if len(instances) != 1 || instances[0].Instance != "work" {
		t.Errorf("instances = %v, want one named work", instances)
	}
}

func TestClearRemovesTheRecord(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if err := Save(dir, "work", "live", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	Clear(dir, "work")
	if _, _, ok := Active(dir, "work", now); ok {
		t.Error("the cooldown survived a clear")
	}
}

func TestClearMachineRemovesTheMachineRecord(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if err := SaveMachine(dir, "box", "live", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	ClearMachine(dir, "box")
	if _, _, ok := ActiveMachine(dir, "box", now); ok {
		t.Error("the machine cooldown survived a clear")
	}
}

// The record must be written atomically: a crashed apply cannot leave a
// half-written record that reads as a cooldown with no wake time.
func TestSaveIsAtomic(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, "work", "live", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "work.toml" {
			t.Errorf("a leftover file was left behind: %s", e.Name())
		}
	}
}
