package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// snapFixture wires one origin whose adapter implements the snapshot
// verb, recording every call so the test can prove which verb ran with
// which arguments.
func snapFixture(t *testing.T, verbs []string) (*config.Doc, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "cloud")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "calls")
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  snapshot) echo \"$@\" >> \"$CALLS\"; echo 'snap-123' ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CALLS", marker)

	cloud := "cloud"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{
				cloud: {Type: "cloud"},
			},
			Machines: map[string]config.Machine{
				"box": {Origin: &cloud},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			"cloud": {Name: "cloud", Verbs: verbs},
		},
	}
	return d, marker
}

func TestSnapshotSaveCallsOriginSnapshotSave(t *testing.T) {
	d, marker := snapFixture(t, []string{"exists", "snapshot"})
	if err := SnapshotSave(d, SnapshotOptions{Host: "box"}); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(calls))
	if got != "snapshot save box" {
		t.Fatalf("origin calls = %q, want %q", got, "snapshot save box")
	}
}

func TestSnapshotSavePassesTheSnapshotName(t *testing.T) {
	d, marker := snapFixture(t, []string{"exists", "snapshot"})
	if err := SnapshotSave(d, SnapshotOptions{Host: "box", Name: "warm"}); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(calls))
	if got != "snapshot save box warm" {
		t.Fatalf("origin calls = %q, want %q", got, "snapshot save box warm")
	}
}

func TestSnapshotListCallsOriginSnapshotList(t *testing.T) {
	d, marker := snapFixture(t, []string{"exists", "snapshot"})
	if err := SnapshotList(d, SnapshotOptions{Host: "box"}); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(calls))
	if got != "snapshot list" {
		t.Fatalf("origin calls = %q, want %q", got, "snapshot list")
	}
}

func TestSnapshotRefusesAnOriginWithoutTheVerb(t *testing.T) {
	d, _ := snapFixture(t, []string{"exists"})
	err := SnapshotSave(d, SnapshotOptions{Host: "box"})
	if err == nil {
		t.Fatal("snapshot save without a snapshot verb should fail")
	}
	if !strings.Contains(err.Error(), "does not support") {
		t.Fatalf("error = %v, want a refusal naming the missing verb", err)
	}
}

func TestSnapshotRefusesAnUnknownMachine(t *testing.T) {
	d, _ := snapFixture(t, []string{"exists", "snapshot"})
	err := SnapshotSave(d, SnapshotOptions{Host: "ghost"})
	if err == nil {
		t.Fatal("snapshot save for an unknown machine should fail")
	}
	if !strings.Contains(err.Error(), `no machine named "ghost"`) {
		t.Fatalf("error = %v, want the unknown machine named", err)
	}
}

func TestSnapshotRefusesWithoutAHost(t *testing.T) {
	d, _ := snapFixture(t, []string{"exists", "snapshot"})
	err := SnapshotSave(d, SnapshotOptions{})
	if err == nil {
		t.Fatal("snapshot save without --host should fail")
	}
	if !strings.Contains(err.Error(), "--host") {
		t.Fatalf("error = %v, want the missing host named", err)
	}
}
