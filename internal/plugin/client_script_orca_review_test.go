package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOrcaLinkRefusesALabelHeldByAnotherHostWithARecord(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-mine","name":"web"},{"id":"env-1","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-mine","name":"web","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "already used by another Orca server") {
		t.Fatalf("the conflict with another host was not reported: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the add ran against a taken label: %q", c)
		}
	}
}

func TestOrcaLinkSaysWhenItsOwnEnvironmentIsGone(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-A","name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6", code)
	}
	if !strings.Contains(errb, "env-A") || !strings.Contains(errb, "which is gone") {
		t.Fatalf("the dead environment was not named: %q", errb)
	}
	if strings.Contains(errb, "no link record") {
		t.Fatalf("the message blamed a missing record: %q", errb)
	}
}

func TestOrcaUnlinkKeepsAnEnvironmentThatAnotherHostNowCarries(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-A","name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.runUnlink(t, "m1")
	if code != 0 {
		t.Fatalf("unlink.sh exited %d, want 0: %q", code, errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment it did not link: %q\n%s", call, out)
		}
	}
	if !strings.Contains(out, "left alone") {
		t.Fatalf("the environment that was left alone was not reported: %q", out)
	}
	// The record is what says which environment was ours. It has to
	// survive, or a later unlink would remove the other host's one.
	if _, err := os.Stat(filepath.Join(dir, "m1.json")); err != nil {
		t.Fatalf("the link record was dropped: %v", err)
	}
}

func TestOrcaUnlinkRefusesARecordThatNamesNoEnvironment(t *testing.T) {
	// The record carries no environment id, so it cannot prove which
	// environment is this host's: the one carrying the name now may
	// have been registered by another writer after this host lost its
	// own. link.sh always writes an id, so this is a legacy or
	// hand-edited record, and it is left alone rather than matched by
	// name.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runUnlink(t, "m1")
	if code != 6 {
		t.Fatalf("unlink.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "names no Orca environment id") {
		t.Fatalf("the unidentifiable record was not reported: %q", errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment the record could not identify: %q", call)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "m1.json")); err != nil {
		t.Fatalf("the record was dropped: %v", err)
	}
}

func TestOrcaUnlinkDoesNotMatchTheNameAgainstAnEnvironmentID(t *testing.T) {
	// The name is a label, not an id. If it happened to equal one
	// environment id while two environments carry the name, matching it
	// as an id would pick one of them and skip the uniqueness rule.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"box","name":"box"},{"id":"env-C","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runUnlink(t, "m1")
	if code != 6 {
		t.Fatalf("unlink.sh exited %d, want 6: %q", code, errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment by matching the name as an id: %q", call)
		}
	}
}

func TestOrcaUnlinkRefusesWhenSeveralEnvironmentsCarryTheName(t *testing.T) {
	// No record, so the name is all there is, and two environments
	// carry it. Reporting success would leave an orphan with no record,
	// so the unlink refuses and changes nothing.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"m1"},{"id":"env-C","name":"m1"}]}}`)
	_, errb, code := f.runUnlink(t, "m1")
	if code != 6 {
		t.Fatalf("unlink.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "carry the name") {
		t.Fatalf("the ambiguous name was not reported: %q", errb)
	}
	// The branch runs only without a record, so the message must say so:
	// otherwise the operator looks for a record that is not there.
	if !strings.Contains(errb, "no link record") {
		t.Fatalf("the message did not say the record is missing: %q", errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment it could not identify: %q", call)
		}
	}
}

func TestOrcaUnlinkDoesNotClaimTheNameIsUsedWhenNothingCarriesIt(t *testing.T) {
	// The record names an environment that is gone and nothing has
	// taken the name. Saying the name "is now used by another
	// environment" would send the operator looking for one.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-A","name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.runUnlink(t, "m1")
	if code != 0 {
		t.Fatalf("unlink.sh exited %d, want 0: %q", code, errb)
	}
	if strings.Contains(out, "is now used by another environment") {
		t.Fatalf("the warning named an environment that does not exist: %q", out)
	}
	if !strings.Contains(out, "already gone") {
		t.Fatalf("the gone environment was not reported: %q", out)
	}
}

func TestOrcaUnlinkNamesTheNumberOfEnvironmentsThatTookTheName(t *testing.T) {
	// The resolver counts the environments that carry the name, so the
	// warning says how many. "another environment" would send the
	// operator looking for one when two are there.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"},{"id":"env-C","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":"env-A","name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errb, code := f.runUnlink(t, "m1")
	if code != 0 {
		t.Fatalf("unlink.sh exited %d, want 0: %q", code, errb)
	}
	if !strings.Contains(out, "used by 2 environments") {
		t.Fatalf("the warning did not name the count: %q", out)
	}
	if strings.Contains(out, "another environment") {
		t.Fatalf("the warning named one environment when two carry the name: %q", out)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment it never identified: %q", call)
		}
	}
}

func TestOrcaUnlinkTreatsANullEnvironmentIDAsNoEnvironmentID(t *testing.T) {
	// A JSON null must read as an absent id, not as the text "None".
	// "None" is not in the environment list, so the record would be
	// reported as "already gone" - when in fact it names no
	// environment, and the refusal is the honest answer.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"environment_id":null,"name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runUnlink(t, "m1")
	if code != 6 {
		t.Fatalf("unlink.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "names no Orca environment id") {
		t.Fatalf("the record with no environment id was not refused: %q", errb)
	}
	if strings.Contains(errb, "None") {
		t.Fatalf("the null id was read as the text None: %q", errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment the record could not identify: %q", call)
		}
	}
}

func TestOrcaUnlinkRefusesAnEnvironmentThatHasNoID(t *testing.T) {
	// `orca-ide environment rm --environment` accepts a name as well as
	// an id, and the CLI resolves a name against its own list, where the
	// name may not be unique. So passing the name of an environment that
	// carries no id would remove whichever environment the CLI picked.
	// This host cannot prove which one is its own, so the unlink refuses.
	// With no record the name is the machine name.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"name":"m1"}]}}`)
	_, errb, code := f.runUnlink(t, "m1")
	if code != 6 {
		t.Fatalf("unlink.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "reports no id") {
		t.Fatalf("the environment with no id was not refused: %q", errb)
	}
	for _, call := range f.callsMade(t) {
		if strings.Contains(call, "environment rm") {
			t.Fatalf("unlink.sh removed an environment it could not target by id: %q", call)
		}
	}
}

func TestOrcaUnlinkKeepsTheRecordWhenTheRemovalErrorMerelyMentionsThePhrase(t *testing.T) {
	// The CLI answers `Unknown environment: <selector>` when the selector
	// names nothing, and that is the one failure that means the
	// environment is already gone. Matching the phrase instead of the
	// sentence reads any error that mentions an unknown environment as
	// "already gone" and drops the record, so a later unlink acts on a
	// stale id.
	// The first list is link.sh's decision step (nothing there yet); the
	// second is unlink.sh's, where the added environment is listed.
	f := newOrcaFixtureOpts(t, `{"ok":true,"result":{"environments":[]}}`,
		orcaFixtureOpts{
			laterListJSON:  `{"ok":true,"result":{"environments":[{"id":"env-new","name":"box"}]}}`,
			rmErrorMessage: "Unknown environment id env-new is still paired",
		})
	if _, _, code := f.run(t, "m1", "box", "ABC"); code != 0 {
		t.Fatalf("link.sh exited %d, want 0", code)
	}
	record := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if _, err := os.Stat(record); err != nil {
		t.Fatalf("link.sh wrote no record: %v", err)
	}
	_, errb, code := f.runUnlink(t, "m1")
	if code != 1 {
		t.Fatalf("unlink.sh exited %d, want 1: %q", code, errb)
	}
	if !strings.Contains(errb, "could not remove") {
		t.Fatalf("an error that only mentions the phrase was read as already gone: %q", errb)
	}
	if _, err := os.Stat(record); err != nil {
		t.Fatalf("the record was dropped for an environment that is still there: %v", err)
	}
}

func TestOrcaLinkDoesNotAdoptANameOnlyRecordAcrossEndpoints(t *testing.T) {
	// The record names the environment but carries no id, and the
	// endpoint in it does not match the environment now holding the
	// name: another host took the label after this one lost its
	// environment. A name alone is not proof, so the environment is
	// left alone and the link refuses rather than adopting a stranger's
	// entry, spending the code, or recording an id unlink would then
	// remove from the wrong host.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box","endpoints":[{"id":"ep-B","kind":"websocket","label":"WebSocket","endpoint":"ws://other:9"}],"preferredEndpointId":"ep-B"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"name":"box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "carries no id") {
		t.Fatalf("the uncorroborated name match was not reported: %q", errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent adopting a foreign environment: %q", c)
		}
	}
}
