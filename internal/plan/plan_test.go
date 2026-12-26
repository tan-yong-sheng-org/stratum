package plan

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestOrderComponentsHonorsAfter(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi-packages":          {Name: "pi-packages", After: []string{"pi"}},
		"pi":                   {Name: "pi"},
		"magpie-agent-routing": {Name: "magpie-agent-routing"},
	}}
	got, err := OrderComponents(d, []string{"pi-packages", "magpie-agent-routing", "pi"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"magpie-agent-routing", "pi", "pi-packages"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderComponentsIgnoresEdgesOutsideMachine(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"a": {Name: "a", After: []string{"not-on-machine"}},
		"b": {Name: "b"},
	}}
	got, err := OrderComponents(d, []string{"b", "a"})
	if err != nil {
		t.Fatal(err)
	}
	// Both have no in-machine edges; alphabetical order is the tiebreak.
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderComponentsDetectsCycle(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"a": {Name: "a", After: []string{"b"}},
		"b": {Name: "b", After: []string{"a"}},
	}}
	if _, err := OrderComponents(d, []string{"a", "b"}); err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestComponentDetailResolvesWildcardTargets(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi":    {Name: "pi", Kind: config.KindAgent},
		"codex": {Name: "codex", Kind: config.KindAgent},
	}}
	m := config.Machine{Components: []string{"pi", "codex"}}

	c := &config.Component{Name: "pkgs", Kind: config.KindPackage, Source: "git:x", Targets: "*"}
	got := componentDetail(d, c, m, "bare")
	if !strings.Contains(got, "via pi,codex") {
		t.Fatalf("wildcard not resolved: %q", got)
	}

	// A machine with no agent says so, rather than printing a bare "*".
	m.Components = []string{}
	got = componentDetail(d, c, m, "bare")
	if !strings.Contains(got, "via no agent on this machine") {
		t.Fatalf("empty machine not reported: %q", got)
	}

	// A named target is shown as written.
	c.Targets = "pi"
	got = componentDetail(d, c, config.Machine{Components: []string{"pi"}}, "bare")
	if !strings.Contains(got, "via pi") || strings.Contains(got, "no agent") {
		t.Fatalf("named target mishandled: %q", got)
	}
}

// A wildcard sync runs once per agent on the machine, and the agents do not
// all declare the same directories. The plan says which agents are left out,
// so the operator sees it before the apply does it.
func TestComponentDetailNamesTheSkippedAgents(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{
			SkillsDir: "~/.pi/agent/skills",
			ConfigDir: "~/.pi/agent",
		}},
		"codex": {Name: "codex", Kind: config.KindAgent, Agent: &config.AgentContract{
			ConfigDir: "~/.codex",
		}},
	}}
	m := config.Machine{Components: []string{"pi", "codex"}}

	c := &config.Component{Name: "team", Kind: config.KindSync, Source: "archive:team",
		Destination: "{target.skills_dir}", Targets: config.TargetAllAgents, Mode: "copy"}

	got := componentDetail(d, c, m, "bare")
	if !strings.Contains(got, "skipped: codex (no skills_dir)") {
		t.Fatalf("skipped agent not reported: %q", got)
	}

	// Every agent declares the place, so nothing is left out.
	c.Destination = "{target.config_dir}"
	got = componentDetail(d, c, m, "bare")
	if strings.Contains(got, "skipped") {
		t.Fatalf("agent skipped that declares the place: %q", got)
	}

	// A named target is not skipped: the operator asked for that agent, so a
	// destination it cannot take is an error to report, not to paper over.
	c.Destination = "{target.skills_dir}"
	c.Targets = "codex"
	got = componentDetail(d, c, m, "bare")
	if strings.Contains(got, "skipped") {
		t.Fatalf("named target skipped: %q", got)
	}
}

func TestBuildReportsStackOwners(t *testing.T) {
	dir := t.TempDir()
	write := func(path, body string) {
		t.Helper()
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("config.toml", `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["pi"]

[stacks]
enabled = ["fleet"]
`)
	write("origins/instabox/origin.toml", `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	write("components/pi/component.toml", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
install = "install.sh"
`)
	write("stacks/fleet/stack.toml", `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
origin = "work"
members = ["box", "fresh"]
components = ["pi"]
`)

	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	steps, err := Build(d, Options{})
	if err != nil {
		t.Fatal(err)
	}

	ownersOf := func(machine, kind, target string) []string {
		for _, s := range steps {
			if s.Machine == machine && string(s.Kind) == kind && s.Target == target {
				return s.Owners
			}
		}
		t.Fatalf("no step for %s %s %s", machine, kind, target)
		return nil
	}

	// box's pi is hand-declared AND contributed by the stack.
	if got := ownersOf("box", "component", "pi"); !reflect.DeepEqual(got, []string{"config.toml", "fleet"}) {
		t.Fatalf("box pi owners = %v, want [config.toml fleet]", got)
	}
	// fresh's pi comes only from the stack.
	if got := ownersOf("fresh", "component", "pi"); !reflect.DeepEqual(got, []string{"fleet"}) {
		t.Fatalf("fresh pi owners = %v, want [fleet]", got)
	}
	// fresh itself is created by the stack.
	if got := ownersOf("fresh", "origin", "work"); !reflect.DeepEqual(got, []string{"fleet"}) {
		t.Fatalf("fresh origin owners = %v, want [fleet]", got)
	}
}

// TestOriginStepSaysWhetherTheOriginCanSnapshot pins the plan's snapshot
// visibility: the origin step has to say whether the origin can capture a
// machine, so a fleet mixing snapshot-capable and plain origins is visible.
// The detail is matched in full, because "snapshots" is a substring of
// "no snapshots" and a loose match would accept either answer.
func TestOriginStepSaysWhetherTheOriginCanSnapshot(t *testing.T) {
	originDetail := func(t *testing.T, capabilities string) string {
		t.Helper()
		dir := t.TempDir()
		write := func(path, body string) {
			t.Helper()
			full := filepath.Join(dir, path)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("config.toml", `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
`)
		write("origins/instabox/origin.toml", `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "snapshot"
]`+capabilities)

		d, err := config.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		steps, err := Build(d, Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range steps {
			if st.Kind == KindOrigin {
				return st.Detail
			}
		}
		t.Fatalf("steps = %v, want an origin step", steps)
		return ""
	}

	got := originDetail(t, "\ncapabilities = [\"snapshots\"]\n")
	if !strings.Contains(got, "(snapshots)") || strings.Contains(got, "(no snapshots)") {
		t.Fatalf("origin step detail = %q, want it to say (snapshots)", got)
	}

	got = originDetail(t, "\n")
	if !strings.Contains(got, "(no snapshots)") {
		t.Fatalf("origin step detail = %q, want it to say (no snapshots)", got)
	}
}

// TestComponentDetailShowsTheInvalidationEdge: a configure component that
// invalidates another one says so in the plan, so the dependency is
// visible before apply and not only after it.
func TestComponentDetailShowsTheInvalidationEdge(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"router": {Name: "router", Kind: config.KindConfigure, Program: "magpie",
			Invalidates: []string{"t3"}},
		"t3": {Name: "t3", Kind: config.KindInstall},
	}}
	got := componentDetail(d, d.Components["router"], config.Machine{}, "bare")
	if !strings.Contains(got, "invalidates t3") {
		t.Fatalf("detail = %q, want the invalidation edge", got)
	}
	// A component that invalidates nothing does not carry the words.
	plain := componentDetail(d, d.Components["t3"], config.Machine{}, "bare")
	if strings.Contains(plain, "invalidates") {
		t.Fatalf("detail = %q, want no invalidation edge", plain)
	}
}

func TestBuildNotesIsolatedAgentHomeOnT3Step(t *testing.T) {
	d := &config.Doc{
		Components: map[string]*config.Component{
			"pi": {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{
				CLI: "pi", ConfigDir: "~/.pi/agent", ClientHome: "/home/user/.t3/userdata/providers/pi/default",
			}},
			"magpie-agent-routing": {
				Name: "magpie-agent-routing", Kind: config.KindConfigure,
				Config: map[string]any{"agents": []any{"*"}},
			},
			"t3": {Name: "t3", Kind: config.KindInstall,
				Config: map[string]any{"enable_providers": []any{"pi"}}},
		},
		Config: &config.Config{
			Machines: map[string]config.Machine{
				"box": {Components: []string{"pi", "magpie-agent-routing", "t3"}},
			},
		},
	}

	steps, err := Build(d, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var t3Step *Step
	for i := range steps {
		if steps[i].Kind == KindComponent && steps[i].Target == "t3" {
			t3Step = &steps[i]
		}
	}
	if t3Step == nil {
		t.Fatalf("no T3 component step in %v", steps)
	}
	for _, want := range []string{"isolated agent home", "pi", "~/.pi/agent", "/home/user/.t3/userdata/providers/pi/default"} {
		if !strings.Contains(t3Step.Detail, want) {
			t.Fatalf("T3 step detail = %q, want %q", t3Step.Detail, want)
		}
	}
}

func TestBuildOmitsIsolatedAgentHomeNoteForSharedT3Home(t *testing.T) {
	d := &config.Doc{
		Components: map[string]*config.Component{
			"pi": {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{CLI: "pi"}},
			"t3": {Name: "t3", Kind: config.KindInstall,
				Config: map[string]any{"enable_providers": []any{"pi"}}},
		},
		Config: &config.Config{
			Machines: map[string]config.Machine{
				"box": {Components: []string{"pi", "t3"}},
			},
		},
	}

	steps, err := Build(d, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		if s.Target == "t3" && strings.Contains(s.Detail, "isolated agent home") {
			t.Fatalf("T3 step detail = %q, want no isolated-home note", s.Detail)
		}
	}
}
