package webui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestWebUIInABrowser drives the real binary in a real browser against a fake
// origin: every screen at 360, 768 and 1280 pixels in light and dark, the
// keyboard alone moving the focus, no horizontal overflow and no console
// errors. It needs Node and Chrome, and it is slow, so it only runs when
// STRATUM_E2E=1 is set.
func TestWebUIInABrowser(t *testing.T) {
	if os.Getenv("STRATUM_E2E") != "1" {
		t.Skip("set STRATUM_E2E=1 to drive the surface in a browser")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on the path")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join("e2e", "webui_e2e.mjs")
	cmd := exec.Command(node, script, root, "--shots", filepath.Join(root, "docs", "verification", "shots"))
	cmd.Env = append(os.Environ(), "STRATUM_E2E=1")
	out, err := cmd.CombinedOutput()
	t.Log("\n" + string(out))
	if err != nil {
		t.Fatalf("the browser checks failed: %v", err)
	}
}
