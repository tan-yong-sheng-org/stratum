package status

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/usage"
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

// localInvFixture declares laptop on a local origin. The local origin script
// answers the account-wide list verb with a placeholder name, because the kit
// asks for the account and there is no machine to name.
func localInvFixture(t *testing.T) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "local")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/usr/bin/env bash\nverb=\"${1:-}\"; shift\nname=\"${1:-local}\"\n" +
		"if [ \"$verb\" = list ]; then\n  echo \"$name\"\nfi\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	here := "here"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{here: {Type: "local"}},
			Machines: map[string]config.Machine{
				"laptop": {Origin: &here},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			"local": {Name: "local", Verbs: []string{"exists", "list", "exec"}},
		},
	}
}

// TestLocalOriginMachineIsNotGone proves the machine on a local origin is
// reported as present. The origin here is this computer, so the machine is
// here; a placeholder answer from its list verb must not call it gone.
func TestLocalOriginMachineIsNotGone(t *testing.T) {
	d := localInvFixture(t)
	r, err := Inventory(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Machines) != 1 {
		t.Fatalf("machines = %+v, want laptop", r.Machines)
	}
	row := r.Machines[0]
	if row.Name != "laptop" {
		t.Fatalf("machine = %q, want laptop", row.Name)
	}
	if row.State == StateMissing {
		t.Errorf("laptop state = %q, want it to be present", row.State)
	}
	if row.Remote != "local" {
		t.Errorf("laptop remote = %q, want local", row.Remote)
	}
	for _, p := range r.Problems {
		if strings.Contains(p, "laptop") {
			t.Errorf("problem = %q, want none about laptop", p)
		}
	}
	if len(r.Orphans) != 0 {
		t.Errorf("orphans = %+v, want none for a local origin", r.Orphans)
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

// TestOrphanReportKeepsListFailuresAndDropsMissingMachines drives the
// shaping --orphans performs on a real report: a declared machine missing
// from a listed origin disappears (it is not an orphan), while an origin
// that could not be listed at all stays, because it makes orphan detection
// unreliable. It also pins the JSON shape, so removing the filter or
// inverting it fails here.
func TestOrphanReportKeepsListFailuresAndDropsMissingMachines(t *testing.T) {
	d := invFixture(t)
	// A second origin whose list verb fails: ghost is missing on acct,
	// and acct2 cannot be listed at all.
	brokenDir := filepath.Join(d.Dir, "origins", "broken")
	if err := os.MkdirAll(brokenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(brokenDir, "origin.sh"),
		[]byte("#!/usr/bin/env bash\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	acct2 := "acct2"
	d.Config.Origins[acct2] = config.Origin{Type: "broken"}
	d.Config.Machines["down"] = config.Machine{Origin: &acct2}
	d.Origins["broken"] = &config.OriginPlugin{Name: "broken", Verbs: []string{"exists", "list"}}

	r, err := Inventory(d, "")
	if err != nil {
		t.Fatal(err)
	}
	before := append([]string(nil), r.Problems...)
	var missing, failed bool
	for _, p := range before {
		if MissingMachineProblem(p) {
			missing = true
		}
		if strings.Contains(p, "origin acct2:") {
			failed = true
		}
	}
	if !missing || !failed {
		t.Fatalf("fixture problems = %q, want a missing machine and a list failure", before)
	}

	OrphanReport(r)
	if len(r.Machines) != 0 || len(r.Graph) != 0 || len(r.Checks) != 0 {
		t.Errorf("orphan report kept tables: machines=%d graph=%d checks=%d",
			len(r.Machines), len(r.Graph), len(r.Checks))
	}
	for _, p := range r.Problems {
		if MissingMachineProblem(p) {
			t.Errorf("orphan report kept a missing-machine problem: %q", p)
		}
	}
	if len(r.Problems) != 1 || !strings.Contains(r.Problems[0], "origin acct2:") {
		t.Errorf("problems = %q, want only the acct2 list failure", r.Problems)
	}
	if r.Summary != "1 orphan(s)." {
		t.Errorf("summary = %q, want 1 orphan(s).", r.Summary)
	}
	if r.Next == "" {
		t.Error("next is empty with an orphan present")
	}

	body, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "is missing on origin") {
		t.Errorf("JSON kept the missing-machine problem: %s", body)
	}
	if !strings.Contains(string(body), "origin acct2:") {
		t.Errorf("JSON dropped the list failure: %s", body)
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

// The report carries the origin verb counts, and the orphan report drops
// them: the tally is fleet-wide, and an orphan scan is about stray
// machines.
func TestInventoryCarriesTheOriginUsageAndOrphanReportDropsIt(t *testing.T) {
	d := invFixture(t)
	if err := usage.Count(d.Dir, "acct", "push"); err != nil {
		t.Fatal(err)
	}
	r, err := Inventory(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.OriginUsage) != 1 {
		t.Fatalf("origin usage = %+v, want one instance", r.OriginUsage)
	}
	if got := r.OriginUsage[0].Verbs["push"]; got != 1 {
		t.Fatalf("push count = %d, want 1", got)
	}
	OrphanReport(r)
	if len(r.OriginUsage) != 0 {
		t.Fatalf("orphan report kept %d origin usage rows, want none", len(r.OriginUsage))
	}
}
