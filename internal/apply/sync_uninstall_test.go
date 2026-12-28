package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestSyncUninstallScriptRestoresBeforeDeleting(t *testing.T) {
	s := syncUninstallScript("/d", "/r", "/b")

	// The restore loop must come before the delete loop, or a backed-up file
	// is removed before its original is put back. Compare the loops' start
	// markers, not individual commands (the restore loop also removes the kit
	// copy before copying the original back).
	restore := strings.Index(s, "cp -a \"$b\" \"$d\"")
	deleteGuard := strings.Index(s, "[ ! -e \"$b\" ]")
	if restore < 0 || deleteGuard < 0 {
		t.Fatalf("script missing restore or delete step:\n%s", s)
	}
	if restore > deleteGuard {
		t.Errorf("restore (%d) must precede the delete guard (%d)", restore, deleteGuard)
	}

	// The delete step must be guarded by the absence of a backup.
	if !strings.Contains(s, "[ ! -e \"$b\" ]") {
		t.Errorf("delete step is not guarded by backup absence:\n%s", s)
	}
}

func TestSyncUninstallScriptIsIdempotentWithoutReceipt(t *testing.T) {
	s := syncUninstallScript("/d", "/r", "/b")
	if !strings.Contains(s, "[ ! -f \"$receipt\" ]") {
		t.Errorf("script does not short-circuit on a missing receipt:\n%s", s)
	}
}

func TestUninstallSyncSkipsMirror(t *testing.T) {
	// Mirror has no receipt, so there is nothing safe to remove by name. The
	// function must not attempt it.
	c := &config.Component{Name: "x", Kind: config.KindSync, Mode: "mirror"}
	mc := &ctx{d: &config.Doc{}}
	if err := uninstallSync(mc, c); err != nil {
		t.Fatalf("uninstallSync mirror = %v, want nil (no-op)", err)
	}
}

// A wildcard sync component that reaches every agent gives each agent its
// own receipt, so removing one agent's files leaves the other agent's files
// in place. A shared receipt would be deleted by the first uninstall and the
// second agent's files would be left behind with nothing naming them.
func TestUninstallSyncRemovesEachTargetIndependently(t *testing.T) {
	f := newSyncTargetFixture(t)
	mc, err := newCtx(f.doc, "box", f.machine)
	if err != nil {
		t.Fatal(err)
	}
	// Both agents declare a config directory, so both receive the bundle.
	c := bundleComponent(config.TargetAllAgents)
	c.Destination = "{target.config_dir}/bundle"
	if err := applySync(mc, c, f.runDir); err != nil {
		t.Fatal(err)
	}
	piFile := filepath.Join(f.dir, "agents", "pi", "bundle", "SKILL.md")
	codexFile := filepath.Join(f.dir, "agents", "codex", "bundle", "SKILL.md")
	piReceipt := filepath.Join(f.dir, "agents", "pi", ".stratum", "bundle.receipt")
	codexReceipt := filepath.Join(f.dir, "agents", "codex", ".stratum", "bundle.receipt")
	for _, p := range []string{piFile, codexFile, piReceipt, codexReceipt} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected %s after apply: %v", p, err)
		}
	}

	piPaths, err := resolveSyncPaths(f.doc, c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if err := uninstallSyncTo(mc, c, "pi", piPaths); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(piFile); !os.IsNotExist(err) {
		t.Errorf("pi's file survived the uninstall: %v", err)
	}
	if _, err := os.Stat(piReceipt); !os.IsNotExist(err) {
		t.Errorf("pi's receipt survived the uninstall: %v", err)
	}
	if _, err := os.Stat(codexFile); err != nil {
		t.Errorf("codex's file was removed with pi's: %v", err)
	}
	if _, err := os.Stat(codexReceipt); err != nil {
		t.Errorf("codex's receipt was removed with pi's: %v", err)
	}

	codexPaths, err := resolveSyncPaths(f.doc, c, "codex")
	if err != nil {
		t.Fatal(err)
	}
	if err := uninstallSyncTo(mc, c, "codex", codexPaths); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(codexFile); !os.IsNotExist(err) {
		t.Errorf("codex's file survived the uninstall: %v", err)
	}
	if _, err := os.Stat(codexReceipt); !os.IsNotExist(err) {
		t.Errorf("codex's receipt survived the uninstall: %v", err)
	}
}

// An agent that could not host the component was never synced into, so the
// uninstall skips it too instead of failing.
func TestUninstallSyncSkipsAnAgentThatCannotHostTheComponent(t *testing.T) {
	f := newSyncTargetFixture(t)
	mc, err := newCtx(f.doc, "box", f.machine)
	if err != nil {
		t.Fatal(err)
	}
	c := bundleComponent(config.TargetAllAgents)
	if err := applySync(mc, c, f.runDir); err != nil {
		t.Fatal(err)
	}
	if err := uninstallSync(mc, c); err != nil {
		t.Fatalf("uninstallSync = %v, want the codex target skipped", err)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "agents", "pi", "skills", "bundle", "SKILL.md")); !os.IsNotExist(err) {
		t.Errorf("pi's file survived the uninstall: %v", err)
	}
}
