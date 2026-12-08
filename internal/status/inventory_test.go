package status

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// invFixture declares box and ghost on one cloud origin. The adapter reports
// box running and stray stopped, so box is present, ghost is missing and stray
// is an orphan.
func invFixture(t *testing.T) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "cloud")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/usr/bin/env bash\nif [ \"$1\" = list ]; then\n  echo '{\"machines\":[{\"name\":\"box\",\"state\":\"running\"},{\"name\":\"stray\",\"state\":\"stopped\"}]}'\nfi\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cloud := "acct"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{cloud: {Type: "cloud"}},
			Machines: map[string]config.Machine{
				"box":   {Origin: &cloud},
				"ghost": {Origin: &cloud},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			"cloud": {Name: "cloud", Verbs: []string{"exists", "list"}},
		},
	}
	return d
}

func TestInventoryMatchesRemoteAndFindsOrphans(t *testing.T) {
	d := invFixture(t)
	r, err := Inventory(d, "")
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]MachineRow{}
	for _, m := range r.Machines {
		byName[m.Name] = m
	}
	if got := byName["box"].Remote; got != "running" {
		t.Errorf("box remote = %q, want running", got)
	}
	if got := byName["box"].State; got != StateOK {
		t.Errorf("box state = %q, want ok", got)
	}
	if got := byName["ghost"].State; got != StateMissing {
		t.Errorf("ghost state = %q, want missing", got)
	}
	if len(r.Orphans) != 1 {
		t.Fatalf("orphans = %+v, want stray", r.Orphans)
	}
	if r.Orphans[0].Name != "stray" || r.Orphans[0].State != "stopped" {
		t.Errorf("orphan = %+v, want stray stopped", r.Orphans[0])
	}
}

// TestInventoryHostFilterDoesNotInventOrphans proves --host narrows the
// table only: the account is still compared against every declared machine
// on that origin, so the sibling "ghost" is missing, not an orphan.
func TestInventoryHostFilterDoesNotInventOrphans(t *testing.T) {
	d := invFixture(t)
	r, err := Inventory(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Machines) != 1 || r.Machines[0].Name != "box" {
		t.Fatalf("machines = %+v, want only box", r.Machines)
	}
	for _, o := range r.Orphans {
		if o.Name == "ghost" {
			t.Fatalf("ghost reported as orphan under --host box: %+v", r.Orphans)
		}
	}
	if len(r.Orphans) != 1 || r.Orphans[0].Name != "stray" {
		t.Fatalf("orphans = %+v, want only stray", r.Orphans)
	}
}

func TestInventoryUnknownWhenOriginCannotList(t *testing.T) {
	d := invFixture(t)
	d.Origins["cloud"].Verbs = []string{"exists"}
	r, err := Inventory(d, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range r.Machines {
		if m.Remote != "unknown" {
			t.Errorf("%s remote = %q, want unknown", m.Name, m.Remote)
		}
	}
	if len(r.Orphans) != 0 {
		t.Errorf("orphans = %+v, want none without a list verb", r.Orphans)
	}
}

func TestParseRemoteListAcceptsWrappedAndBare(t *testing.T) {
	for _, body := range []string{
		`[{"name":"a","state":"running"}]`,
		`{"servers":[{"label":"a","status":"running"}]}`,
		`{"data":[{"id":"a","powerState":"running"}]}`,
	} {
		list, err := parseRemoteList([]byte(body))
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		if len(list) != 1 || list[0].Name != "a" || list[0].State != "running" {
			t.Errorf("%s parsed as %+v", body, list)
		}
	}
}

// TestParseRemoteListAcceptsPlainText: the local origin answers `list` with
// one machine name per line, not JSON. Rejecting that shape made inventory
// fail for healthy fleets.
func TestParseRemoteListAcceptsPlainText(t *testing.T) {
	list, err := parseRemoteList([]byte("box\nstray\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "box" || list[1].Name != "stray" {
		t.Fatalf("plain list = %+v", list)
	}
}

// TestParseRemoteListRejectsUnknownShapes: a payload with no recognizable
// list must be an error, not an empty account - an empty account would read
// as "nothing exists" and invite recreation.
func TestParseRemoteListRejectsUnknownShapes(t *testing.T) {
	for _, body := range []string{
		`{"unexpected":{"nested":[]}}`,
		`{"count":3}`,
	} {
		if _, err := parseRemoteList([]byte(body)); err == nil {
			t.Errorf("%s: want an unrecognized-payload error", body)
		}
	}
}

// TestParseRemoteListRejectsBrokenJSON: output that opens like JSON but
// does not parse is a broken provider response. Falling back to the plain
// list would turn JSON tokens into machine names - a false orphan or a
// false "missing" - so it must be an error instead.
func TestParseRemoteListRejectsBrokenJSON(t *testing.T) {
	for _, body := range []string{
		`{"machines": [`,
		`[{"name":"a"`,
		`[not json]`,
	} {
		if _, err := parseRemoteList([]byte(body)); err == nil {
			t.Errorf("%s: want a parse error", body)
		}
	}
}

// TestMissingMachineProblem: --orphans keeps origin-listing failures (they
// make orphan detection unreliable) but drops declared-machine absences.
func TestMissingMachineProblem(t *testing.T) {
	if !MissingMachineProblem("machine box is missing on origin cloud") {
		t.Error("missing-machine entry not recognized")
	}
	for _, p := range []string{
		"origin cloud: list exited 1",
		"origin cloud is not declared",
		"origin cloud: list output: invalid JSON",
	} {
		if MissingMachineProblem(p) {
			t.Errorf("%q should not be treated as a missing-machine entry", p)
		}
	}
}

// TestInventoryMissingMachineIsAProblem: the exit-code contract says a
// missing machine is nonzero, so inventory must record a problem.
func TestInventoryMissingMachineIsAProblem(t *testing.T) {
	d := invFixture(t)
	r, err := Inventory(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Failed() {
		t.Fatal("inventory with a missing machine should fail")
	}
}
