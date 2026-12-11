package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
	// The environment list carries the endpoint Orca prefers, the way the
	// real `environment list --json` does. The record names the
	// environment but not its id; the endpoint corroborates that the
	// environment holding the name is the one the record describes, so
	// the relink recovers the lost id instead of refusing.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box","endpoints":[{"id":"ep-1","kind":"websocket","label":"WebSocket","endpoint":"ws://host:1"}],"preferredEndpointId":"ep-1"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// A record with no id but the endpoint the link was made with. The
	// relink still succeeds, and the record it writes names the
	// environment.
	if err := os.WriteFile(rec, []byte(`{"name":"box","endpoint":"ws://host:1","machine":"m1"}`), 0o600); err != nil {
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

// TestOrcaLinkRefusesARelinkThatOffersADifferentEndpoint: the pairing
// code is single use, and `environment add` spends it even when the
// host refuses. A host that is already linked must not spend it.
//
// A relink that offers a DIFFERENT endpoint is refused: the environment
// in Orca is still paired to the address the record names, so recording
// this run's endpoint would claim a pairing Orca was never given. The
// code is not spent and the record is left alone; the operator unlinks
// and links again to move the host. A relink that offers the SAME
// endpoint is the success case, covered by
// TestOrcaLinkKeepsTheExistingEnvironmentOnARelink.
func TestOrcaLinkRefusesARelinkThatOffersADifferentEndpoint(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// The record names the environment and the endpoint it was paired
	// with; this run's pairing offer carries a different endpoint.
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1","name":"box","machine":"m1","endpoint":"ws://old:1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "SECRETCODE")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "ws://old:1") || !strings.Contains(errb, "ws://host:1") {
		t.Fatalf("the refusal did not name both endpoints: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
	// The record still names the endpoint Orca actually holds.
	got := f.record(t, "m1")
	if !strings.Contains(got, "ws://old:1") {
		t.Errorf("the record was rewritten with an endpoint Orca was never given: %q", got)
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
