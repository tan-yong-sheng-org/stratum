package status

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
)

// TestMain moves the package's temporary directory out of /tmp.
//
// The digest-tool trust rule refuses a tool with an untrusted
// ancestor, and /tmp is world-writable, so a fixture created by
// t.TempDir() can never pass the rule. The fixtures therefore live
// under a per-user directory whose ancestors (the directory itself,
// /run/user, /run and /) are owned by the test user or the reference
// principal and are not group or other writable - the same shape a
// real host has.
//
// The base must also carry no extended ACL: the trust rule refuses a
// mode field with a "+" suffix, because an ACL can grant write access
// the mode bits do not show. XDG_RUNTIME_DIR is the per-user tmpfs
// systemd-logind provides and has exactly that clean shape; the home
// directory is the fallback, and it is rejected when it carries an
// ACL (as a libvirt or container setup often gives it).
func TestMain(m *testing.M) {
	// t.TempDir() honours the process umask, and the default umask
	// leaves fixture directories group-writable, which the trust rule
	// refuses. Tighten it so fixture directories are not writable by
	// group or other; tests that need a writable fixture chmod it
	// explicitly.
	syscall.Umask(0o027)
	if base := cleanTempBase(); base != "" {
		defer os.RemoveAll(base)
		os.Setenv("TMPDIR", base)
	}
	os.Exit(m.Run())
}

// cleanTempBase returns a fresh directory under the first candidate
// whose ancestors the trust rule accepts, or "" when none does.
func cleanTempBase() string {
	uid := currentUID()
	ref := referenceOwner()
	for _, candidate := range []string{os.Getenv("XDG_RUNTIME_DIR"), homeDir()} {
		if candidate == "" || candidate == "/" {
			continue
		}
		if !cleanAncestor(candidate, uid, ref) {
			continue
		}
		if base, err := os.MkdirTemp(candidate, ".stratum-status-test-"); err == nil {
			return base
		}
	}
	return ""
}

// referenceOwner is the owner of / as the target namespace sees it,
// read the same way the trust rule reads it.
func referenceOwner() string {
	out, err := exec.Command("ls", "-ldn", "/").Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(out))
	if len(fields) < 9 {
		return ""
	}
	return fields[2]
}

// cleanAncestor reports whether path is a directory owned by uid (or
// the reference principal) that is not group or other writable and
// carries no extended ACL.
func cleanAncestor(path, uid, ref string) bool {
	st, err := os.Stat(path)
	if err != nil || !st.IsDir() {
		return false
	}
	out, err := exec.Command("ls", "-ldn", path).Output()
	if err != nil {
		return false
	}
	fields := strings.Fields(string(out))
	if len(fields) < 9 {
		return false
	}
	mode, owner := fields[0], fields[2]
	// A "+" suffix is an extended ACL; a "." suffix is a SELinux
	// context with no ACL and is not a reason to refuse.
	if strings.HasSuffix(mode, "+") {
		return false
	}
	if owner != uid && owner != ref {
		return false
	}
	// Group-write is position 6 and other-write position 9 of the mode
	// field, counting the type character as position 1.
	if len(mode) >= 6 && mode[5] == 'w' {
		return false
	}
	if len(mode) >= 9 && mode[8] == 'w' {
		return false
	}
	return true
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
