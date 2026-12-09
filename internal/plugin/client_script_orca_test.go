package plugin

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// orcaFixture runs the real orca link.sh against a fake orca-ide CLI.
//
// The orca plugin drives a third-party CLI whose JSON envelopes carry
// the environment list, so the fixture emits those envelopes and records
// what the script asked the CLI to do. That is what makes the tests
// below real: the script under test is the shipped shell script, not a
// reimplementation of it.
type orcaFixture struct {
	dir   string
	home  string
	state string
	bin   string
	// calls records every orca-ide invocation, one per line.
	calls string
	// addHasNoID makes the add envelope carry no environment id, so
	// the script has to look the environment up by name.
	addHasNoID bool
	// laterListJSON is the environment list the fake CLI answers with
	// from the second list call on. The first call is the decision
	// step's, so this makes the list change under the script.
	laterListJSON string
}

// orcaFixtureOpts changes what the fake orca-ide answers.
type orcaFixtureOpts struct {
	// addHasNoID makes the add envelope carry no environment id.
	addHasNoID bool
	// laterListJSON is the list the CLI answers with from the second
	// list call on.
	laterListJSON string
}

// newOrcaFixture builds a fixture whose fake orca-ide answers with the
// given environment list envelope and accepts an add.
func newOrcaFixture(t *testing.T, listJSON string) *orcaFixture {
	t.Helper()
	return newOrcaFixtureOpts(t, listJSON, orcaFixtureOpts{})
}

// newOrcaFixtureOpts builds a fixture with the given options. The
// options change what the fake CLI answers, so the shim is written after
// they are known.
func newOrcaFixtureOpts(t *testing.T, listJSON string, opts orcaFixtureOpts) *orcaFixture {
	t.Helper()
	f := &orcaFixture{dir: t.TempDir(), addHasNoID: opts.addHasNoID, laterListJSON: opts.laterListJSON}
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.dir, "state")
	f.calls = filepath.Join(f.dir, "calls")
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(bin, "orca-ide")
	addEnv := `{"ok":true,"result":{"environment":{"id":"env-new","name":"box"}}}`
	if f.addHasNoID {
		addEnv = `{"ok":true,"result":{"environment":{"name":"box"}}}`
	}
	listBody := "  \"environment list\") printf '%s\\n' '" + listJSON + "'; exit 0 ;;\n"
	if f.laterListJSON != "" {
		// The list changes between the decision step and the lookup.
		listBody = "  \"environment list\") " +
			"n=$(cat " + f.calls + ".lists 2>/dev/null | wc -l); " +
			"echo x >> " + f.calls + ".lists; " +
			"if [ \"$n\" -ge 1 ]; then printf '%s\\n' '" + f.laterListJSON + "'; " +
			"else printf '%s\\n' '" + listJSON + "'; fi; exit 0 ;;\n"
	}
	body := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >> " + f.calls + "\n" +
		"case \"$1 $2\" in\n" +
		listBody +
		"  \"environment add\") printf '%s\\n' '" + addEnv + "'; exit 0 ;;\n" +
		"  \"environment rm\") printf '%s\\n' '{\"ok\":true,\"result\":{}}'; exit 0 ;;\n" +
		"esac\n" +
		"exit 2\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.bin = bin
	return f
}

// run executes link.sh with a pairing line on stdin.
func (f *orcaFixture) run(t *testing.T, machine, label, code string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", label, "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader("orca://pair?code=" + code + "\tws://host:1\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// runWithPath executes link.sh with the given PATH, so a test can
// exercise a path the script takes only when a tool is absent.
func (f *orcaFixture) runWithPath(t *testing.T, machine, label, code, path string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", label, "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+path,
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader("orca://pair?code=" + code + "\tws://host:1\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// runUnlink executes unlink.sh for the given machine.
func (f *orcaFixture) runUnlink(t *testing.T, machine string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/unlink.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running unlink.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// callsMade returns the orca-ide invocations the script made.
func (f *orcaFixture) callsMade(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(f.calls)
	if err != nil {
		return nil
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// record returns the link record for a machine, or "".
func (f *orcaFixture) record(t *testing.T, machine string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, "client-links", "orca", machine+".json"))
	if err != nil {
		return ""
	}
	return string(data)
}

// TestOrcaLinkRefusesARelinkWithoutSpendingTheCode: the pairing code is
// single use, and `environment add` spends it even when the host
// refuses. A host that is already linked must be refused before the
// add, so the code survives and the environment is kept.
func TestOrcaLinkRefusesARelinkWithoutSpendingTheCode(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1","name":"box","machine":"m1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "SECRETCODE")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already linked") {
		t.Fatalf("the refusal does not say the host is already linked: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
}

// TestOrcaLinkKeepsThePairingCodeOutOfTheError: the kit copies this
// script's stderr into the apply log, so the rejected code must not
// appear there.
func TestOrcaLinkKeepsThePairingCodeOutOfTheError(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":false,"error":{"message":"invalid pairing code SUPERSECRETCODE"}}`)
	_, errb, code := f.run(t, "m1", "box", "SUPERSECRETCODE")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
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
func TestOrcaLinkFailsClosedOnAnUnreadableList(t *testing.T) {
	f := newOrcaFixture(t, `not json at all`)
	_, _, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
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

// TestOrcaLinkRecordsTheEnvironmentAndTheMachine: the record names the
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
	_, _, code := f.run(t, "label-web", "other", "ABC")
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
		addHasNoID:   true,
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
	// not on PATH, so a PATH is built without it. Every other tool the
	// script uses is symlinked into a directory of its own, because the
	// directory that holds flock usually holds those tools too.
	shim := filepath.Join(f.dir, "shimbin")
	if err := os.MkdirAll(shim, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"cat", "chmod", "cksum", "cut", "mkdir", "mv", "python3", "rm"} {
		found, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not installed", tool)
		}
		if err := os.Symlink(found, filepath.Join(shim, tool)); err != nil {
			t.Fatal(err)
		}
	}
	// The fake CLI is on PATH too, or the script cannot run at all.
	if err := os.Symlink(filepath.Join(f.bin, "orca-ide"), filepath.Join(shim, "orca-ide")); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", shim)
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "already running") {
		t.Fatalf("the held lock was not reported: %q", errb)
	}
}
