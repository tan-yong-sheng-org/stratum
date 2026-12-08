package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// lifeFixture wires two origins: one that supports start/stop and one that
// does not. The supporting adapter records every verb call, so the test can
// prove what ran and what did not.
func lifeFixture(t *testing.T, exists bool) (*config.Doc, string) {
	t.Helper()
	existsCode := "exit 0"
	if !exists {
		existsCode = "exit 1"
	}
	return lifeFixtureWithExists(t, existsCode)
}

// lifeFixtureWithExists is lifeFixture with the adapter's exists exit code
// spelled out, so a test can cover "the check could not be made" (exit 2)
// apart from "the machine is absent" (exit 1).
func lifeFixtureWithExists(t *testing.T, existsCode string) (*config.Doc, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "cloud")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "calls")
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) " + existsCode + " ;;\n  start|stop) echo \"$1 $2\" >> \"$CALLS\" ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CALLS", marker)

	cloud := "cloud"
	local := "here"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{
				cloud: {Type: "cloud"},
				local: {Type: "plain"},
			},
			Machines: map[string]config.Machine{
				"box":  {Origin: &cloud},
				"tiny": {Origin: &local},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			"cloud": {Name: "cloud", Verbs: []string{"exists", "start", "stop"}},
			"plain": {Name: "plain", Verbs: []string{"exists"}},
		},
	}
	return d, marker
}

func TestStartRunsOriginStart(t *testing.T) {
	d, marker := lifeFixture(t, true)
	if err := Start(d, LifecycleOptions{Host: "box"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(marker)
	if got := strings.TrimSpace(string(b)); got != "start box" {
		t.Fatalf("origin calls = %q, want %q", got, "start box")
	}
}

func TestStartRefusesMissingMachine(t *testing.T) {
	d, marker := lifeFixture(t, false)
	err := Start(d, LifecycleOptions{Host: "box"})
	if err == nil || !strings.Contains(err.Error(), "run stratum apply first") {
		t.Fatalf("start = %v, want a run-apply-first refusal", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("start ran against a machine that does not exist")
	}
}

func TestStartAllSkipsOriginsWithoutTheVerb(t *testing.T) {
	d, marker := lifeFixture(t, true)
	if err := Start(d, LifecycleOptions{All: true}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(marker)
	if got := strings.TrimSpace(string(b)); got != "start box" {
		t.Fatalf("origin calls = %q, want only start box", got)
	}
}

func TestStartHostFailsWhenOriginLacksTheVerb(t *testing.T) {
	d, _ := lifeFixture(t, true)
	err := Start(d, LifecycleOptions{Host: "tiny"})
	if err == nil || !strings.Contains(err.Error(), "does not support") {
		t.Fatalf("start on a plain origin = %v, want a verb refusal", err)
	}
}

func TestStopSendsStopAfterConfirmation(t *testing.T) {
	d, marker := lifeFixture(t, true)
	if err := Stop(d, LifecycleOptions{Host: "box", Yes: true}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(marker)
	if got := strings.TrimSpace(string(b)); got != "stop box" {
		t.Fatalf("origin calls = %q, want %q", got, "stop box")
	}
}

func TestLifecycleNeedsAChoice(t *testing.T) {
	d, _ := lifeFixture(t, true)
	if err := Start(d, LifecycleOptions{}); err == nil {
		t.Fatal("start with neither --host nor --all should fail")
	}
}

// TestStartDoesNotCallAnExistsFailureAbsent: exit 1 means "the provider
// does not know this machine"; exit 2 means the check itself failed. The
// second must not be reported as absence, which would send the operator
// to apply on a machine that may already exist.
func TestStartDoesNotCallAnExistsFailureAbsent(t *testing.T) {
	d, marker := lifeFixtureWithExists(t, "echo \"api down\"; exit 2")
	err := Start(d, LifecycleOptions{Host: "box"})
	if err == nil {
		t.Fatal("start should fail when the existence check fails")
	}
	if strings.Contains(err.Error(), "run stratum apply first") {
		t.Fatalf("start = %v, want a check failure, not an absence", err)
	}
	if !strings.Contains(err.Error(), "origin exists exited 2") {
		t.Fatalf("start = %v, want the adapter exit code named", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("start ran after a failed existence check")
	}
}

// TestStopValidatesEveryMachineBeforeStopping: a config error on a later
// machine must not leave earlier machines already stopped.
func TestStopValidatesEveryMachineBeforeStopping(t *testing.T) {
	d, marker := lifeFixture(t, true)
	nowhere := "nowhere"
	d.Config.Machines["ghost"] = config.Machine{Origin: &nowhere}
	err := Stop(d, LifecycleOptions{All: true, Yes: true})
	if err == nil {
		t.Fatal("stop should fail on an undeclared origin")
	}
	if !strings.Contains(err.Error(), "not declared") {
		t.Fatalf("stop = %v, want the undeclared origin named", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		b, _ := os.ReadFile(marker)
		t.Fatalf("stop ran before validating every machine: %q", strings.TrimSpace(string(b)))
	}
}
