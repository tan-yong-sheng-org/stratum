package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOrcaLinkRefusesALabelHeldByAnotherHostWithARecord(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-mine","name":"web"},{"id":"env-1","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-mine","name":"web","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already used by another Orca server") {
		t.Fatalf("the conflict with another host was not reported: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the add ran against a taken label: %q", c)
		}
	}
}

func TestOrcaLinkSaysWhenItsOwnEnvironmentIsGone(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-A","name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "env-A") || !strings.Contains(errb, "which is gone") {
		t.Fatalf("the dead environment was not named: %q", errb)
	}
	if strings.Contains(errb, "no link record") {
		t.Fatalf("the message blamed a missing record: %q", errb)
	}
}

func TestOrcaUnlinkKeepsAnEnvironmentThatAnotherHostNowCarries(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-A","name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.runUnlink(t, "m1")
	if code != 0 {
		t.Fatalf("unlink.sh exited %d, want 0: %q", code, errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment it did not link: %q\n%s", call, out)
		}
	}
	if !strings.Contains(out, "left alone") {
		t.Fatalf("the environment that was left alone was not reported: %q", out)
	}
	// The record is what says which environment was ours. It has to
	// survive, or a later unlink would remove the other host's one.
	if _, err := os.Stat(filepath.Join(dir, "m1.json")); err != nil {
		t.Fatalf("the link record was dropped: %v", err)
	}
}

func TestOrcaUnlinkFallsBackToTheNameWhenTheRecordNamesNoEnvironment(t *testing.T) {
	// A record that carries no environment id leaves the name as the
	// only selector. That is the case the name fallback is FOR: there
	// is no id to contradict it, so the environment is removed.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.runUnlink(t, "m1")
	if code != 0 {
		t.Fatalf("unlink.sh exited %d, want 0: %q", code, errb)
	}
	removed := false
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm --environment env-B") {
			removed = true
		}
	}
	if !removed {
		t.Fatalf("the environment the record named was not removed: %q\n%s", out, errb)
	}
}

func TestOrcaLinkKeepsALockHeldByAnotherUser(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// PID 1 is alive, and it does not belong to this user.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() == 0 {
		t.Skip("running as root, so PID 1 is not owned by another user")
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithoutFlock(t))
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the lock held by another user was taken over: %q", errb)
	}
	// The pairing code must not have been spent.
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			t.Fatalf("link.sh registered an environment while the lock was held: %q", call)
		}
	}
}
