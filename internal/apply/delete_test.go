package apply

import (
	"os"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func testDoc(t *testing.T) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/auth.json", []byte(`{"secrets":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	origin := "work"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{"work": {Type: "instabox"}},
			Machines: map[string]config.Machine{
				"build-runner": {Origin: &origin, Components: []string{"pi"}},
			},
		},
		Origins:    map[string]*config.OriginPlugin{"instabox": {Name: "instabox"}},
		Components: map[string]*config.Component{},
		Clients:    map[string]*config.ClientPlugin{},
	}
}

func TestDeleteRequiresHost(t *testing.T) {
	d := testDoc(t)
	err := Delete(d, DeleteOptions{Host: "", Yes: true})
	if err == nil || !strings.Contains(err.Error(), "--host") {
		t.Fatalf("expected --host error, got %v", err)
	}
}

func TestDeleteUnknownHost(t *testing.T) {
	d := testDoc(t)
	err := Delete(d, DeleteOptions{Host: "nope", Yes: true})
	if err == nil || !strings.Contains(err.Error(), "no machine named") {
		t.Fatalf("expected unknown machine error, got %v", err)
	}
}

func TestDeleteRejectsMachineWithoutOrigin(t *testing.T) {
	d := testDoc(t)
	d.Config.Machines["plain"] = config.Machine{Address: "user@host"}
	err := Delete(d, DeleteOptions{Host: "plain", Yes: true})
	if err == nil || !strings.Contains(err.Error(), "no origin") {
		t.Fatalf("expected no-origin error, got %v", err)
	}
}

func TestDeleteCancelledByPrompt(t *testing.T) {
	d := testDoc(t)
	// stdin is empty in tests, so the prompt reads EOF -> cancelled.
	err := Delete(d, DeleteOptions{Host: "build-runner"})
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("expected cancel error, got %v", err)
	}
}

func TestDeleteRefusesAdoptedMachineWithoutForce(t *testing.T) {
	d := testDoc(t)
	d.Config.Origins["work"] = config.Origin{Type: "instabox", Lifecycle: config.LifecycleAdopted}

	err := Delete(d, DeleteOptions{Host: "build-runner", Yes: true})
	if err == nil || !strings.Contains(err.Error(), "adopted") {
		t.Fatalf("expected adopted refusal, got %v", err)
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Fatalf("error should name the override, got %v", err)
	}
}

func TestDeleteAllowsOwnedMachine(t *testing.T) {
	// An owned origin with no explicit lifecycle must behave exactly as it
	// did before the field existed: the delete proceeds to the adapter.
	d := testDoc(t)
	err := Delete(d, DeleteOptions{Host: "build-runner", Yes: true})
	if err == nil {
		t.Fatalf("expected the adapter to fail (no real origin), got nil")
	}
	if strings.Contains(err.Error(), "adopted") {
		t.Fatalf("owned machine wrongly refused: %v", err)
	}
}

func TestDeleteUninstallOnlyIsAllowedOnAdoptedMachine(t *testing.T) {
	// Uninstalling components does not destroy the machine, so an adopted
	// origin must not block it.
	d := testDoc(t)
	d.Config.Origins["work"] = config.Origin{Type: "instabox", Lifecycle: config.LifecycleAdopted}
	err := Delete(d, DeleteOptions{Host: "build-runner", Yes: true, UninstallOnly: true})
	if err == nil {
		t.Fatalf("expected the adapter to fail, got nil")
	}
	if strings.Contains(err.Error(), "adopted") {
		t.Fatalf("adopted machine wrongly refused for uninstall-only: %v", err)
	}
}
