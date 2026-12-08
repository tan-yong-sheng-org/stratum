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
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "cloud")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "calls")
	existsCode := "exit 0"
	if !exists {
		existsCode = "exit 1"
	}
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
