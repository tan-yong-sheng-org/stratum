package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for the review findings of the second Kody round. Each one fails
// without the fix it names.

// TestOrcaLinkDoesNotRefuseWhenTheOfferCarriesNoEndpoint: an offer line
// with no tab leaves ENDPOINT empty. Comparing the empty offer against
// the recorded endpoint refused every already-linked host, so the link
// hash could not be applied to a host whose link is in fact fine.
func TestOrcaLinkDoesNotRefuseWhenTheOfferCarriesNoEndpoint(t *testing.T) {
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box","endpoints":[{"id":"ep-1","kind":"websocket","label":"WebSocket","endpoint":"ws://host:1"}],"preferredEndpointId":"ep-1"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1","name":"box","machine":"m1","endpoint":"ws://host:1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// The offer carries no endpoint at all: only the pairing URL.
	_, errb, code := f.runStdin(t, "m1", "box", "ABC", "orca://pair?code=ABC\n")
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: %q", code, errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
}

// TestOrcaLinkCorroboratesAgainstAnyOfTheEndpoints: an environment can
// carry several endpoints. The record's endpoint is whichever one the
// pairing offer carried, so a comparison against a single chosen
// endpoint refuses a valid relink.
func TestOrcaLinkCorroboratesAgainstAnyOfTheEndpoints(t *testing.T) {
	// The record's endpoint is the second of two; the preferred
	// endpoint id names an entry that is not in the list, so no
	// single endpoint may be picked by position.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box","endpoints":[{"id":"ep-1","kind":"websocket","label":"WebSocket","endpoint":"ws://host:1"},{"id":"ep-2","kind":"https","label":"HTTPS","endpoint":"ws://host:2"}],"preferredEndpointId":"ep-missing"}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// The record carries the second endpoint and no id.
	if err := os.WriteFile(rec, []byte(`{"name":"box","endpoint":"ws://host:2","machine":"m1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runStdin(t, "m1", "box", "ABC", "orca://pair?code=ABC\tws://host:2\n")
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

// TestOrcaLinkCorroboratesAgainstANonFirstEndpoint: the record's endpoint
// matches the SECOND entry in the environment's endpoints list, not the
// first. The first entry carries no id and a different URL, so a
// corroboration that only looked at the first endpoint (or only at the
// preferred one) would refuse the link and spend the pairing code.
//
// This guards ordering, not id filtering: _env_endpoints returns every
// endpoint's URL, with or without an id, so an idless entry's URL does
// satisfy the comparison. What must not happen is the match being tied
// to one position.
func TestOrcaLinkCorroboratesAgainstANonFirstEndpoint(t *testing.T) {
	// The first endpoint has no id and the wrong URL; the second one
	// has an id and the URL the record carries.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-1","name":"box","endpoints":[{"kind":"websocket","label":"WebSocket","endpoint":"ws://other:9"},{"id":"ep-2","kind":"https","label":"HTTPS","endpoint":"ws://host:1"}]}]}}`)
	rec := filepath.Join(f.state, "client-links", "orca", "m1.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"name":"box","endpoint":"ws://host:1","machine":"m1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.runStdin(t, "m1", "box", "ABC", "orca://pair?code=ABC\tws://host:1\n")
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: %q", code, errb)
	}
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			t.Fatalf("the pairing code was spent on an already-linked host: %q", c)
		}
	}
}

// TestOrcaLinkDecidesWithoutMktemp: the list of environments is handed
// to the decision step through a temporary file. Creating that file
// used to need mktemp, and without it the decision was skipped and the
// link blamed the Orca list - so a host without mktemp could never be
// linked at all.
func TestOrcaLinkDecidesWithoutMktemp(t *testing.T) {
	// An empty environment list and no record, so the decision is
	// "add" and the link proceeds to register.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[]}}`)
	_, errb, code := f.runWithPath(t, "m1", "box", "ABC", f.pathWithoutFlock(t, "mktemp"))
	if code != 0 {
		t.Fatalf("link.sh exited %d, want 0: %q", code, errb)
	}
	if strings.Contains(errb, "could not read the local Orca environment list") {
		t.Fatalf("the link blamed the Orca list for a missing tool: %q", errb)
	}
	if strings.Contains(errb, "could not decide") {
		t.Fatalf("the link could not decide without mktemp: %q", errb)
	}
	registered := false
	for _, c := range f.callsMade(t) {
		if strings.Contains(c, "environment add") {
			registered = true
		}
	}
	if !registered {
		t.Fatalf("the link did not register the environment without mktemp: %v", f.callsMade(t))
	}
}

// TestOrcaLinkNamesTheLabelHolderAfterALabelChange: the record names
// the environment, the label was changed on the machine, so the record's
// name and the label differ. The refusal must name the label's holder
// as the holder of the name and not as the recorded environment.
func TestOrcaLinkNamesTheLabelHolderAfterALabelChange(t *testing.T) {
	// The record names "old-box" and carries no id; the label is
	// "box", held by another environment.
	f := newOrcaFixture(t, `{"ok":true,"result":{"environments":[{"id":"env-B","name":"box","endpoints":[{"id":"ep-B","kind":"websocket","label":"WebSocket","endpoint":"ws://other:9"}],"preferredEndpointId":"ep-B"}]}}`)
	dir := filepath.Join(f.state, "client-links", "orca")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{"name":"old-box","endpoint":"ws://host:1","machine":"m1"}`
	if err := os.WriteFile(filepath.Join(dir, "m1.json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errb, code := f.run(t, "m1", "box", "ABC")
	if code != 6 {
		t.Fatalf("link.sh exited %d, want 6: %q", code, errb)
	}
	if !strings.Contains(errb, "'old-box'") {
		t.Fatalf("the refusal did not name the recorded environment: %q", errb)
	}
	if !strings.Contains(errb, "the name 'box'") {
		t.Fatalf("the refusal did not name the label's holder: %q", errb)
	}
}
