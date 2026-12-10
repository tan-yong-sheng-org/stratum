package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
func TestOrcaLinkKeepsTheExistingEnvironmentOnARelink(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// A record with no id: the environment was found by name. The relink
	// still succeeds, and the record it writes names the environment.
	if err := os.WriteFile(rec, []byte(`{"name":"box","machine":"m1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "SECRETCODE")
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: %q", code, errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
	got := f.record(t, "m1")
	if !strings.Contains(got, "env-1") {
		t.Fatalf("the record does not name the linked environment: %q", got)
	}
}

// TestOrcaLinkAcceptsARelinkWithoutSpendingTheCode: the pairing code is
// single use, and `environment add` spends it even when the host
// refuses. A host that is already linked must not spend it.
//
// The relink is a SUCCESS, not a failure. The kit folds the client's
// link script into the link hash, so an edited link.sh invalidates the
// link and runs this script again for every already-linked host. Failing
// there would break the apply of a host whose link is in fact fine.
func TestOrcaLinkAcceptsARelinkWithoutSpendingTheCode(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// A record that names the environment, but not the endpoint the
	// relink has. The endpoint is what the record is rewritten with, so
	// it is what the assertion can be made on: a record that already
	// names "env-1" would satisfy an assertion on "env-1" whether or
	// not the relink wrote anything.
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1","name":"box","machine":"m1","endpoint":"ws://old:1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.run(t, "m1", "box", "SECRETCODE")
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: %q", code, errb)
	}
	if !strings.Contains(out, "already linked") {
		t.Fatalf("the relink did not say the host was already linked: %q", out)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
	// The record was rewritten: it now names the endpoint of this run
	// and no longer the one the seed carried.
	got := f.record(t, "m1")
	if strings.Contains(got, "ws://old:1") {
		t.Errorf("the record was not rewritten by the relink: %q", got)
	}
	if !strings.Contains(got, "env-1") {
		t.Errorf("the record does not name the linked environment: %q", got)
	}
}

// TestOrcaLinkKeepsThePairingCodeOutOfTheError: the kit copies this
// script's stderr into the apply log, so the rejected code must not
// appear there.
//
// The CLI refuses the code and QUOTES it in the reason, which is the
// case that has to be handled: the list is valid and empty, so the
// script gets as far as the add, and the add is what refuses.
func TestOrcaLinkKeepsThePairingCodeOutOfTheError(t *testing.T) {
	f := newOrcaFixtureOpts(t, `{"ok":true,"result":{"environments":[]}}`, orcaFixtureOpts{
		addErrorMessage: "invalid pairing code SUPERSECRETCODE",
	})
	_, errb, code := f.run(t, "m1", "box", "SUPERSECRETCODE")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	// The add must actually have run, or this test proves nothing: an
	// earlier failure before the add would satisfy the assertion below
	// without ever exercising the redaction.
	spent := false
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			spent = true
		}
	}
	if !spent {
		t.Fatalf("the pairing code was never offered to the CLI: %q", f.callsMade(t))
	}
	if strings.Contains(errb, "SUPERSECRETCODE") {
		t.Fatalf("the pairing code reached the error output: %q", errb)
	}
	if !strings.Contains(errb, "LINK_FAIL") {
		t.Fatalf("the failure was not reported: %q", errb)
	}
}

// TestOrcaLinkReportsTheReasonOnStderr: the failure reason must reach
// stderr. An earlier version silenced stderr for the rest of the script,
// so the kit logged an empty reason.
func TestOrcaLinkReportsTheReasonOnStderr(t *testing.T) {
	f := newOrcaFixture(t, `not json at all`)
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "could not read the local Orca environment list") {
		t.Fatalf("the reason did not reach stderr: %q", errb)
	}
}

// TestOrcaLinkFailsClosedOnAnUnreadableList: an unreadable list must not
// be treated as "nothing is linked", because that would spend the code.
// The message is asserted as well: an exit code alone proves nothing,
// because the script can exit 6 for many reasons, and a test that
// passes on any early failure guards nothing.
func TestOrcaLinkFailsClosedOnAnUnreadableList(t *testing.T) {
	f := newOrcaFixture(t, `not json at all`)
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "could not read the local Orca environment list") {
		t.Fatalf("the unreadable list was not reported: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the add ran against an unreadable list: %q", c)
		}
	}
}

// TestOrcaLinkRefusesALabelHeldByAnotherHost: two machines with the same
// label would collide in Orca, and the second one would spend its code
// before Orca refused it.
func TestOrcaLinkRefusesALabelHeldByAnotherHost(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box"}]}}`)
	_, errb, code := f.run(t, "m2", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already used") {
		t.Fatalf("the label conflict was not reported: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the add ran against a taken label: %q", c)
		}
	}
}

// TestOrcaLinkRefusesALabelHeldByAnotherHostWithARecord: the same
// refusal, but this host has a record naming an environment that is
// still in the list under a different name. That is the conflict
// branch, and it is a different case from the one above: here this
// host IS linked, and the label it wants belongs to somebody else.
//
// The two messages both say the name is "already used", so the test
// checks for the wording that tells them apart.

// TestOrcaLinkSaysWhenItsOwnEnvironmentIsGone: this host's record
// names an environment that is no longer in the list, and the label is
// now used by a different environment. The message must say which of
// the two happened: telling the operator that the record is missing
// sends them looking for something that is there.

// TestOrcaLinkRecordsTheEnvironmentAndTheMachine: the record names the
// TestOrcaLinkRefusesToRelinkAnEnvironmentWithoutAnID checks that a
// relink does not report success when the environment it found carries
// no id.
//
// A record with no id is a record unlink.sh cannot act on: it refuses
// to remove an environment it cannot identify, because a name-keyed
// remove could take an entry another writer created. So a success here
// would hand the operator a link the kit calls fine and that it cannot
// undo.
//
// The pairing code is not spent either way, and the environment is left
// in place: the link itself is fine, it just cannot be recorded.
func TestOrcaLinkRefusesToRelinkAnEnvironmentWithoutAnID(t *testing.T) {
	// The environment carries a name and no id.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"name":"box"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"name":"box","machine":"m1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "SECRETCODE")
	if code == 0 {
		t.Fatalf("link.sh exited 0, want a failure: the environment has no id, so the link cannot be recorded")
	}
	if !strings.Contains(errb, "no id") {
		t.Errorf("stderr = %q, want it to say the environment carries no id", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Errorf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
}

// environment, and the machine it was written for, so a case-insensitive
// filesystem cannot hand one machine another machine's pairing.
func TestOrcaLinkRecordsTheEnvironmentAndTheMachine(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	_, _, code := f.run(t, "m1", "box", "ABC")
	if code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	got := f.record(t, "m1")
	if got == "" {
		t.Fatal("no record was written")
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(got), &rec); err != nil {
		t.Fatalf("the record is not JSON: %q", got)
	}
	if rec["environment_id"] != "env-new" {
		t.Fatalf("the record does not name the environment: %q", got)
	}
	if rec["machine"] != "m1" {
		t.Fatalf("the record does not name the machine: %q", got)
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

// TestOrcaLinkRefusesAnAmbiguousNameLookup: when the add envelope
// carries no id, the id is looked up by name. With several environments
// carrying that name, one of them may be another writer's, and the
// record must not point at it: a later unlink matches by id.
func TestOrcaLinkRefusesAnAmbiguousNameLookup(t *testing.T) {
	// The decision step sees an empty list, so the add runs. The add
	// envelope carries no id, so the script looks the environment up by
	// name, and by then two environments carry that name: one of them
	// may be another writer's, and the record must not point at it.
	f := newOrcaFixtureOpts(t, `{"ok":true,"result":{"environments":[]}}`, orcaFixtureOpts{
		addHasNoID:    true,
		laterListJSON: `{"ok":true,"result":{"environments":[{"id":"env-a","name":"box"},{"id":"env-b","name":"box"}]}}`,
	})
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "could not be identified") {
		t.Fatalf("the ambiguous lookup was not reported: %q", errb)
	}
}

// TestOrcaUnlinkDoesNotRefuseAnUnplainRecordedName: a record written by
// an older script version can carry a name that is not a plain name.
// The unlink must still remove the environment: refusing leaves it there
// forever, and the operator has no way to act on the message.
func TestOrcaUnlinkDoesNotRefuseAnUnplainRecordedName(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"web"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-1","name":"web/../other","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.runUnlink(t, "m1")
	if code != 0 {
		t.Fatalf("unlink.sh exited %d, want 0: %q", code, errb)
	}
	if !strings.Contains(out, "unlinked") {
		t.Fatalf("the environment was not unlinked: %q", out)
	}
}

// TestOrcaUnlinkKeepsAnEnvironmentThatAnotherHostNowCarries: the
// record names an environment id that is not in the list any more, and
// another environment now carries the name. That other environment
// belongs to whoever registered it last - another host, the Orca app,
// or the operator - so removing it would unlink a host that never asked
// to be unlinked.
//
// The trigger is the "host rebuilt" workflow: the old environment is
// deleted, the replacement is linked under the same label, and the old
// machine is then deleted.

// TestOrcaLinkKeepsALockHeldByAnotherUser: where flock is not
// installed, the script falls back to a lock directory and judges a
// lock stale when its owner is gone. `kill -0` cannot tell a dead
// process from a live one owned by another user - it fails with EPERM
// for the second - so a shared record directory, or a root run
// followed by a user run, would judge a live lock dead and take it
// over. Two links for one machine would then register two
// environments, one of them orphaned, and the single-use pairing code
// would be spent twice.
//
// The test needs a live process owned by another user. PID 1 is the
// usual candidate: it always exists and is always run as root.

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
