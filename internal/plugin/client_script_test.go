package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

// The t3 client's unlink.sh decides whether a link record survives. A
// response it cannot read must be an error, never an empty list: an
// empty list once deleted a live link's record. These tests run the real
// script against a fake t3 CLI so the parsing contract is enforced by
// the script itself.

// t3UnlinkScript returns the path of the t3 client's unlink script in
// the kit under test.
func t3UnlinkScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/t3/unlink.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 client unlink script is not present: %v", err)
	}
	return script
}
