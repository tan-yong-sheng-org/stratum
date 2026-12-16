package status

import (
	"os"
	"syscall"
	"testing"
)

// TestMain moves the package's temporary directory out of /tmp.
//
// The digest-tool trust rule refuses a tool with an untrusted
// ancestor, and /tmp is world-writable, so a fixture created by
// t.TempDir() can never pass the rule. The fixtures therefore live
// under the user's home, whose ancestors (the home directory, /home
// and /) are owned by the test user or the reference principal and
// are not group or other writable - the same shape a real host has.
func TestMain(m *testing.M) {
	// t.TempDir() honours the process umask, and the default umask
	// leaves fixture directories group-writable, which the trust rule
	// refuses. Tighten it so fixture directories are not writable by
	// group or other; tests that need a writable fixture chmod it
	// explicitly.
	syscall.Umask(0o027)
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" {
		if base, err := os.MkdirTemp(home, ".stratum-status-test-"); err == nil {
			defer os.RemoveAll(base)
			os.Setenv("TMPDIR", base)
		}
	}
	os.Exit(m.Run())
}
