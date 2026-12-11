package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stackFixture extends fixture with a [stacks] enabled list and returns the
// directory. The caller writes stacks/<name>/stack.toml.
func stackFixture(t *testing.T, enabled string) string {
	t.Helper()
	dir := fixture(t)
	cfg := readFile(t, filepath.Join(dir, "config.toml"))
	writeFile(t, filepath.Join(dir, "config.toml"), cfg+enabled)
	return dir
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestStackCreatesMachinesFromDefaults(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["fleet"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["box-a", "box-b"]
components = ["pi"]
clients = ["t3"]
default_agent = "pi"
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"box-a", "box-b"} {
		m, ok := d.Config.Machines[name]
		if !ok {
			t.Fatalf("stack did not create machine %q; have %v", name, d.Config.Machines)
		}
		if m.Origin == nil || *m.Origin != "work" {
			t.Fatalf("%s.origin = %v, want work", name, m.Origin)
		}
		if len(m.Components) != 1 || m.Components[0] != "pi" {
			t.Fatalf("%s.components = %v, want [pi]", name, m.Components)
		}
		if len(m.Clients) != 1 || m.Clients[0] != "t3" {
			t.Fatalf("%s.clients = %v, want [t3]", name, m.Clients)
		}
		if m.DefaultAgent != "pi" {
			t.Fatalf("%s.default_agent = %q, want pi", name, m.DefaultAgent)
		}
	}

	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("validate problems: %v", problems)
	}
}

func TestStackMemberOverrideReplacesAndMerges(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["fleet"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["box-a", "box-b"]
components = ["pi"]

[machines.box-a]
components = []
default_agent = "pi"

[machines.box-b]
origin = "work"
components = ["pi"]

[env]
SHARED = "1"

[machines.box-a.env]
EXTRA = "2"
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	// box-a replaces the inherited component list with an empty one.
	a := d.Config.Machines["box-a"]
	if len(a.Components) != 0 {
		t.Fatalf("box-a.components = %v, want empty (override replaces)", a.Components)
	}
	// box-b inherits the stack default.
	b := d.Config.Machines["box-b"]
	if len(b.Components) != 1 || b.Components[0] != "pi" {
		t.Fatalf("box-b.components = %v, want [pi]", b.Components)
	}
	// env merges: box-a gets both the stack default and its own key.
	if a.Env["SHARED"] != "1" || a.Env["EXTRA"] != "2" {
		t.Fatalf("box-a.env = %v, want SHARED=1 and EXTRA=2", a.Env)
	}
	if b.Env["SHARED"] != "1" {
		t.Fatalf("box-b.env = %v, want SHARED=1", b.Env)
	}
}

func TestStackContributesToDeclaredMachine(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["extra"]
`)
	// The fixture's machines.box already declares components = ["pi"].
	writeFile(t, filepath.Join(dir, "stacks", "extra", "stack.toml"), `
name = "extra"
version = "1.0.0"
min_kit_version = 1
members = ["box"]
components = ["pi"]
clients = ["t3"]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	m := d.Config.Machines["box"]
	// pi must not be duplicated, and the stack's client must be added.
	if len(m.Components) != 1 || m.Components[0] != "pi" {
		t.Fatalf("box.components = %v, want [pi] (deduped)", m.Components)
	}
	if len(m.Clients) != 1 || m.Clients[0] != "t3" {
		t.Fatalf("box.clients = %v, want [t3]", m.Clients)
	}

	// Provenance: box's pi is owned by both config.toml and the stack.
	owners := d.Provenance.Owners(Ref{Kind: ProvComponent, Machine: "box", Target: "pi"})
	if len(owners) != 2 || owners[0] != "config.toml" || owners[1] != "extra" {
		t.Fatalf("pi owners = %v, want [config.toml extra]", owners)
	}
	// box itself stays config.toml-owned: a contributing stack does not own
	// the machine's origin or address, so it must not appear on the origin
	// step.
	machineOwners := d.Provenance.Owners(Ref{Kind: ProvMachine, Machine: "box"})
	if len(machineOwners) != 1 || machineOwners[0] != "config.toml" {
		t.Fatalf("box owners = %v, want [config.toml]", machineOwners)
	}

	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("validate problems: %v", problems)
	}
}

func TestTwoStacksDedupeSharedComponent(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["a", "b"]
`)
	for _, s := range []string{"a", "b"} {
		writeFile(t, filepath.Join(dir, "stacks", s, "stack.toml"), `
name = "`+s+`"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["box"]
components = ["pi"]
`)
	}

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := d.Config.Machines["box"]
	if len(m.Components) != 1 {
		t.Fatalf("box.components = %v, want [pi] once", m.Components)
	}
	owners := d.Provenance.Owners(Ref{Kind: ProvComponent, Machine: "box", Target: "pi"})
	if len(owners) != 3 { // config.toml + a + b
		t.Fatalf("pi owners = %v, want 3 entries", owners)
	}
}

func TestStackOriginConflictIsAnError(t *testing.T) {
	dir := stackFixture(t, `
[origins.other]
type = "instabox"

[stacks]
enabled = ["a", "b"]
`)
	// Stack a creates fresh with origin work; stack b tries to give it another.
	// The fixture's machines.box is hand-declared, so it cannot be used here:
	// a stack never sets the origin of a machine config.toml owns.
	writeFile(t, filepath.Join(dir, "stacks", "a", "stack.toml"), `
name = "a"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["fresh"]
components = ["pi"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "b", "stack.toml"), `
name = "b"
version = "1.0.0"
min_kit_version = 1
origin = "other"
members = ["fresh"]
components = ["pi"]
`)

	if _, err := Load(dir); err == nil {
		t.Fatal("expected an origin conflict error, got nil")
	} else if !strings.Contains(err.Error(), "conflicts with") {
		t.Fatalf("error = %v, want an origin conflict", err)
	}
}

func TestDisabledStackContributesNothing(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = []
`)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["box-a"]
components = ["pi"]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d.Config.Machines["box-a"]; ok {
		t.Fatal("disabled stack created a machine")
	}
	if d.Provenance != nil {
		t.Fatal("disabled stack left provenance behind")
	}
	if len(d.Stacks) != 0 {
		t.Fatalf("Stacks = %v, want empty", d.Stacks)
	}
}

func TestStackValidationProblems(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["fleet"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "wrong-name"
version = "1.0.0"
min_kit_version = 1
members = ["box"]
components = ["no-such-component"]

[machines.not-a-member]
components = ["pi"]
`)

	problems := Validate(dir)
	joined := ""
	for _, p := range problems {
		joined += p.String() + "\n"
	}
	for _, want := range []string{
		`name = "wrong-name" does not match its directory "fleet"`,
		`machines.not-a-member is not in members`,
		`names "no-such-component", which is not a component`,
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("validate problems missing %q:\n%s", want, joined)
		}
	}
}

func TestStackMinKitVersionTooNew(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["fleet"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 99
members = ["box-a"]
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.String(), "min_kit_version = 99 is newer than this kit") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a min_kit_version problem, got %v", problems)
	}
}

// A stack member may set the same per-machine fields a machine in
// config.toml may, including the systemd pair. Two things must hold: the
// stack schema accepts them (or validate rejects a stack the merge code
// reads), and the merge carries them onto the member.
func TestStackMemberOverrideAcceptsSystemdFields(t *testing.T) {
	dir := stackFixture(t, `
[stacks]
enabled = ["fleet"]
`)
	copySchemas(t, dir)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["box-a"]
components = ["pi"]

[machines.box-a]
systemd_env = ["TOKEN"]
service_units = ["agent.service"]
`)

	// Load does not validate, so check the schema directly. Without this
	// the test would pass with the two fields removed from the schema.
	schemas, problems := loadSchemas(SchemaDir(dir))
	if len(problems) != 0 {
		t.Fatalf("schema load: %v", problems)
	}
	if problems := schemas.validateTOML(dir, "stack.schema.json", "stacks/fleet/stack.toml"); len(problems) != 0 {
		t.Fatalf("the stack schema rejected systemd_env/service_units: %v", problems)
	}

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := d.Config.Machines["box-a"]
	if !ok {
		t.Fatalf("stack did not create machine box-a; have %v", d.Config.Machines)
	}
	if len(m.SystemdEnv) != 1 || m.SystemdEnv[0] != "TOKEN" {
		t.Errorf("box-a.systemd_env = %v, want [TOKEN]", m.SystemdEnv)
	}
	if len(m.ServiceUnits) != 1 || m.ServiceUnits[0] != "agent.service" {
		t.Errorf("box-a.service_units = %v, want [agent.service]", m.ServiceUnits)
	}
}
