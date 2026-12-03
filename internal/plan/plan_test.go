package plan

import (
	"reflect"
	"testing"

	"stratum/internal/config"
)

func TestOrderComponentsHonorsAfter(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi-ext-deps":          {Name: "pi-ext-deps", After: []string{"pi-extensions"}},
		"pi-extensions":        {Name: "pi-extensions", After: []string{"pi"}},
		"pi":                   {Name: "pi"},
		"magpie-agent-routing": {Name: "magpie-agent-routing"},
	}}
	got, err := OrderComponents(d, []string{"pi-ext-deps", "magpie-agent-routing", "pi-extensions", "pi"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"magpie-agent-routing", "pi", "pi-extensions", "pi-ext-deps"}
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
