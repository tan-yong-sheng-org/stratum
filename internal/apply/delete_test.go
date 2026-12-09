package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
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

// TestClientRecordPresentFindsAnUnparseableRecord: the unlink scripts
// keep a record they cannot parse on purpose, and that record is the
// recovery data for a link that may still be live. The keep decision
// must find it.
func TestClientRecordPresentFindsAnUnparseableRecord(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte("not json at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("an unparseable record must not read as a link")
	}
	if !clientRecordPresent(d, "t3", "dev-box") {
		t.Fatal("an unparseable record must still be found on disk")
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

// An uninstall empties the lockfile because the components are gone. A
// lockfile in a format this kit does not understand cannot be emptied
// safely, and the uninstall has already happened, so the file is removed
// instead of failing a run whose work succeeded.
func TestClearLockfileRemovesAnUnknownVersionLockfile(t *testing.T) {
	dir := t.TempDir()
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
config_hash = "abc"
applied_at = "2026-01-01T00:00:00Z"
`
	path := lockfile.Path(dir, "box")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	origin := "work"
	if err := clearLockfile(dir, "box", config.Machine{Origin: &origin}); err != nil {
		t.Fatalf("clearLockfile failed on an unknown lockfile: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the unknown lockfile was left behind: %v", err)
	}
}

// A lockfile that cannot even be decoded is also unknown. The uninstall
// already happened, so the file is removed rather than failing the run.
func TestClearLockfileRemovesAnUndecodableLockfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(lockfile.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	path := lockfile.Path(dir, "box")
	if err := os.WriteFile(path, []byte("version = ["), 0o644); err != nil {
		t.Fatal(err)
	}
	origin := "work"
	if err := clearLockfile(dir, "box", config.Machine{Origin: &origin}); err != nil {
		t.Fatalf("clearLockfile failed on an undecodable lockfile: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the undecodable lockfile was left behind: %v", err)
	}
}

// A lockfile in the current format is emptied, not removed. The file
// stays, because the machine still exists.
func TestClearLockfileEmptiesACurrentLockfile(t *testing.T) {
	dir := t.TempDir()
	lock := &lockfile.Lock{Machine: "box"}
	lock.Set(lockfile.Record{Component: "pi"})
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	origin := "work"
	if err := clearLockfile(dir, "box", config.Machine{Origin: &origin}); err != nil {
		t.Fatal(err)
	}
	got, err := lockfile.Load(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("the lockfile was removed instead of emptied")
	}
	if len(got.Components) != 0 {
		t.Fatalf("the lockfile still records %d component(s)", len(got.Components))
	}
}
