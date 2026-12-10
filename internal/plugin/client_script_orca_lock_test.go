package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// TestOrcaLinkKeepsTheExistingEnvironmentOnARelink checks that a
// relink does not register a second environment. The pairing code is
// single use, and the CLI refuses a second add against a host that is
// already paired - so the add would spend the code and get nothing.
//
// The environment that is already there is kept, and the record names
// it, so a later unlink still finds it.
// TestOrcaLinkRefusesWhileTheLabelLockIsHeld: two machines carrying the
// same label would both see the label free and both call environment
// add, so the second one spends its pairing code before Orca refuses it.
func TestOrcaLinkRefusesWhileTheLabelLockIsHeld(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".label-box.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A pid that is alive, so the lock is not reclaimed as stale.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte(itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "other-machine", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the held label lock was not reported: %q", errb)
	}
}

// A lock with NO user id - an older lock, written before the uid was
// recorded - is the one case hidepid reaches: the foreign pid is hidden
// from ps, so it looks gone and the lock is taken over as stale.
//
// This is the case the hiding ps shim exists for, so the shim has to
// answer for the caller's own pid. A shim that compared against its own
// $$ failed every -p, including `ps -p $$` inside link.sh, and the script
// then took the "process table cannot be read" branch: the hidepid case
// was never simulated, and this test passed without any ps shim at all.
func TestOrcaLinkTakesOverAnOlderLockUnderHidepid(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A pid that is certainly gone as far as ps is concerned: the
	// maximum pid is far below this. No uid file: this is an older lock.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte("4194304"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithHidingPs(t))
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: %q", code, errb)
	}
	if strings.Contains(errb, "process table cannot be read") {
		t.Fatalf("the hiding ps was read as a process table that cannot answer: %q", errb)
	}
	if strings.Contains(errb, "already running") {
		t.Fatalf("the stale lock was left alone: %q", errb)
	}
	// The lock is gone: the stale one was renamed away, a fresh one was
	// written in its place, and the script released it on the way out.
	// A lock left alone would still be there.
	if _, err := os.Stat(lockDir); !os.IsNotExist(err) {
		t.Fatalf("the stale lock was not taken over: %v", err)
	}
	// The pairing code was spent on a fresh registration, which is the
	// point of taking the stale lock over.
	sawAdd := false
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			sawAdd = true
		}
	}
	if !sawAdd {
		t.Fatal("link.sh did not register an environment after taking the stale lock over")
	}
}

func TestOrcaLinkKeepsALockHeldByAnotherUser(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// PID 1 is alive, and it does not belong to this user.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() == 0 {
		t.Skip("running as root, so PID 1 is not owned by another user")
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithoutFlock(t))
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the lock held by another user was taken over: %q", errb)
	}
	// The pairing code must not have been spent.
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			t.Fatalf("link.sh registered an environment while the lock was held: %q", call)
		}
	}
}

// TestOrcaLinkRefusesAMachineNamedLikeALabelLock: the machine lock and
// the label lock live in different namespaces, so a machine whose name
// looks like a label lock key cannot collide with it. Without the
// prefixes a machine named "label-web" took the very lock directory the
// label "web" takes, and refused itself.
//
// This has to run WITHOUT flock. The machine lock uses a .flock file
// when flock is available and only falls back to a .lock directory
// when it is not, while the label lock is always a directory. So with
// flock present the machine lock is .machine-label-web.flock and can
// never collide with .label-web.lock, and the test would pass even
// with the namespace prefixes removed.
func TestOrcaLinkRefusesAMachineNamedLikeALabelLock(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	// The label lock for the label "web" is held by another run.
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".label-web.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte(itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	// The machine is named like that label lock key, but it is a
	// different lock, so the link is not refused by its own name.
	_, _, code := f.runWithPath(t, "label-web", "other", "ABC", f.pathWithoutFlock(t))
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: the machine lock collided with the label lock", code)
	}
}

// A lock held by another user is left alone even when the process table
// cannot see that user's processes.
//
// A /proc mounted with hidepid hides another user's processes from ps,
// so `ps -p <foreign pid>` answers "no such process" for a process that
// is very much alive. The lock records the owner's user id next to the
// pid, so this case is decidable without asking ps at all.
func TestOrcaUnlinkKeepsALockHeldByAnotherUserUnderHidepid(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte("4194304"), 0o600); err != nil {
		t.Fatal(err)
	}
	otherUID := strconv.Itoa(os.Getuid() + 1)
	if err := os.WriteFile(filepath.Join(lockDir, "uid"), []byte(otherUID), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runUnlinkWithPath(t, "m1", "box", f.pathWithHidingPs(t))
	if code != 6 {
		t.Fatalf("unlink.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "another user") {
		t.Fatalf("the lock held by another user was taken over: %q", errb)
	}
	if _, err := os.Stat(filepath.Join(lockDir, "pid")); err != nil {
		t.Fatalf("the lock held by another user was taken over: %v", err)
	}
}

// TestOrcaLinkWithoutMachineNameTakesTheLabelLock: the record is keyed
// by machine, so a link without a machine name writes none and has no
// record for an unlink to race over. It still takes the label lock,
// which serializes it against another link using the same label.
func TestOrcaLinkWithoutMachineNameTakesTheLabelLock(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".label-box.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte(itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the held label lock was not reported: %q", errb)
	}
}

func TestOrcaLinkKeepsALockWhenPsCannotAnswerForAProcess(t *testing.T) {
	// `ps -p` exits non-zero both for "no such process" and for "cannot
	// answer": BusyBox ps has no -p option, and a /proc mounted with
	// hidepid hides other users' processes. Reading the second as the
	// first takes over a lock whose owner is alive, which is how one
	// machine ends up with two environments and a spent code.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A live pid: the test binary itself owns the lock.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithBrokenPs(t))
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "process table cannot be read") {
		t.Fatalf("a ps that cannot answer was read as proof the owner is dead: %q", errb)
	}
	// The lock is still there: it was left alone, not renamed away.
	if _, err := os.Stat(filepath.Join(lockDir, "pid")); err != nil {
		t.Fatalf("the lock held by a live process was taken over: %v", err)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			t.Fatalf("link.sh registered an environment while the lock was held: %q", call)
		}
	}
}

// TestOrcaLinkRefusesWhileTheMachineLockDirectoryIsHeld: where flock is
// not installed, the script falls back to a lock directory. Nothing
// else exercises that path, and it is where the machine lock and the
// label lock used to collide.
func TestOrcaLinkRefusesWhileTheMachineLockDirectoryIsHeld(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte(itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	// The script only falls back to the lock directory when flock is
	// not on PATH, so a PATH is built without it.
	shim := f.pathWithoutFlock(t)
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", shim)
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the held lock was not reported: %q", errb)
	}
}

// TestOrcaLinkRefusesWhileTheMachineLockIsHeld: two runs for one
// machine would otherwise both register an environment.
func TestOrcaLinkRefusesWhileTheMachineLockIsHeld(t *testing.T) {
	if _, err := exec.LookPath("flock"); err != nil {
		// Without flock the script falls back to a lock directory, and
		// this test holds a flock, so it would not be testing the path
		// the script takes.
		t.Skip("flock is not installed")
	}
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The lock the script takes is a flock on this file, the same
	// primitive the kit's own create gate uses.
	lock, err := os.OpenFile(filepath.Join(dir, ".machine-m1.flock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Skipf("cannot take the lock: %v", err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the held lock was not reported: %q", errb)
	}
}

// A lock held by ANOTHER user is left alone even when the process table
// cannot see that user's processes.
//
// A /proc mounted with hidepid hides another user's processes from ps,
// so `ps -p <foreign pid>` answers "no such process" for a process that
// is very much alive. The lock records the owner's user id next to the
// pid, so this case is decidable without asking ps at all.
func TestOrcaLinkKeepsALockHeldByAnotherUserUnderHidepid(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A pid that is certainly gone as far as ps is concerned: the
	// maximum pid is far below this.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte("4194304"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The lock belongs to another user, so it is not ours to take.
	otherUID := strconv.Itoa(os.Getuid() + 1)
	if err := os.WriteFile(filepath.Join(lockDir, "uid"), []byte(otherUID), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithHidingPs(t))
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "another user") {
		t.Fatalf("the lock held by another user was taken over: %q", errb)
	}
	// The lock is still there: it was left alone, not renamed away.
	if _, err := os.Stat(filepath.Join(lockDir, "pid")); err != nil {
		t.Fatalf("the lock held by another user was taken over: %v", err)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			t.Fatalf("link.sh registered an environment while the lock was held: %q", call)
		}
	}
}

func TestOrcaLinkKeepsALockWhenTheProcessTableCannotBeRead(t *testing.T) {
	// The staleness check needs the process table. Without ps a dead pid
	// cannot be told from a live process owned by another user, so the
	// lock is left alone rather than taken over: taking it over is how
	// one machine ends up with two environments and a spent code.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A pid that is certainly gone: the maximum pid is far below this.
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte("4194304"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithoutFlock(t, "ps"))
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	// The message must not say "wait for it to finish": without ps the
	// lock will never clear on its own. It names the directory to remove
	// instead.
	if !strings.Contains(errb, "process table cannot be read") {
		t.Fatalf("the lock was taken over without a process table: %q", errb)
	}
	if strings.Contains(errb, "wait for it to finish") {
		t.Fatalf("the failure told the operator to wait for a lock that cannot clear: %q", errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			t.Fatalf("link.sh registered an environment without a process table: %q", call)
		}
	}
}

// TestOrcaLinkRefusesWhenMachineNameEqualsLabel: the machine lock is a
// flock file and the label lock is a lock directory, so under one name
// they must still exclude each other.
func TestOrcaLinkRefusesWhenMachineNameEqualsLabel(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".label-same.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, "pid"), []byte(itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "same", "same", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the held label lock was not reported: %q", errb)
	}
}

// A lock with no pid is left alone, and the operator is told which
// directory to look at.
//
// The pid is written right after mkdir, so a missing pid means either a
// run that is mid-acquire or an older lock - neither is proof that the
// owner is gone. The message must not say "wait for it to finish":
// there is no pid to wait for, so the run may never finish, and the
// operator has to look at the directory.
func TestOrcaLinkNamesALockThatHasNoPid(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	lockDir := filepath.Join(dir, ".machine-m1.lock")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// No pid file at all: the lock was made by a run that died before
	// it wrote one, or by an older lock format.
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithoutFlock(t))
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "has no pid") {
		t.Fatalf("the pid-less lock was not reported as such: %q", errb)
	}
	if !strings.Contains(errb, lockDir) {
		t.Fatalf("the message does not name the lock directory: %q", errb)
	}
	if strings.Contains(errb, "wait for it to finish") {
		t.Fatalf("the failure told the operator to wait for a lock with no owner: %q", errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment add") {
			t.Fatalf("link.sh registered an environment against a held lock: %q", call)
		}
	}
}
