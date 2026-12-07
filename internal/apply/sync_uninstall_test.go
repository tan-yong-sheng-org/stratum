package apply

import (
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
