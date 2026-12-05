package plan

import (
	"reflect"
	"strings"
	"testing"

	"stratum/internal/config"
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
