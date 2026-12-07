package apply

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestComponentConfigExpandsAgentWildcard(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi":    {Name: "pi", Kind: config.KindAgent},
			"codex": {Name: "codex", Kind: config.KindAgent},
		},
	}
	m := config.Machine{Components: []string{"pi", "codex", "routing"}}
	c := &config.Component{
		Name: "routing", Kind: config.KindConfigure,
		Config: map[string]any{"agents": []any{"*"}, "group": "hub/group/router-coding"},
	}
	got, err := componentConfig(d, m, c)
	if err != nil {
		t.Fatal(err)
	}
	agents, ok := got["agents"].([]string)
	if !ok {
		t.Fatalf("agents is %T, want []string", got["agents"])
	}
	if len(agents) != 2 || agents[0] != "pi" || agents[1] != "codex" {
		t.Fatalf("agents = %v", agents)
	}
	if got["group"] != "hub/group/router-coding" {
		t.Fatalf("group = %v", got["group"])
	}
}

func TestComponentConfigLeavesNonAgentListsAlone(t *testing.T) {
	d := &config.Doc{Dir: t.TempDir(), Components: map[string]*config.Component{}}
	m := config.Machine{Components: []string{"pi"}}
	c := &config.Component{
		Name: "x", Kind: config.KindConfigure,
		Config: map[string]any{"paths": []any{"*", "/etc/foo"}},
	}
	got, err := componentConfig(d, m, c)
	if err != nil {
		t.Fatal(err)
	}
	paths, ok := got["paths"].([]any)
	if !ok || len(paths) != 2 {
		t.Fatalf("paths = %v (%T)", got["paths"], got["paths"])
	}
}
