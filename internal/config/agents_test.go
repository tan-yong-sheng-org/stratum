package config

import (
	"strings"
	"testing"
)

// agentsFixture builds a Doc with three agent components (pi, codex, claude)
// and one non-agent component, for exercising agent resolution.
func agentsFixture() *Doc {
	return &Doc{
		Components: map[string]*Component{
			"pi":     {Name: "pi", Kind: KindAgent},
			"codex":  {Name: "codex", Kind: KindAgent},
			"claude": {Name: "claude", Kind: KindAgent},
			"magpie": {Name: "magpie", Kind: KindInstall},
		},
	}
}

func TestAgentsOnMachine(t *testing.T) {
	d := agentsFixture()
	m := Machine{Components: []string{"magpie", "pi", "pi", "codex"}}
	got := d.AgentsOnMachine(m)
	want := []string{"pi", "codex"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("AgentsOnMachine = %v, want %v", got, want)
	}

	// An unknown component name is skipped, not fatal.
	m.Components = []string{"pi", "ghost"}
	if got := d.AgentsOnMachine(m); len(got) != 1 || got[0] != "pi" {
		t.Fatalf("AgentsOnMachine with unknown name = %v", got)
	}
}

func TestSortedAgents(t *testing.T) {
	d := agentsFixture()
	m := Machine{Components: []string{"codex", "pi"}}
	got := d.SortedAgents(m)
	if strings.Join(got, ",") != "codex,pi" {
		t.Fatalf("SortedAgents = %v", got)
	}
}

func TestResolveAgent(t *testing.T) {
	d := agentsFixture()

	t.Run("explicit name wins", func(t *testing.T) {
		m := Machine{Components: []string{"pi", "codex"}, DefaultAgent: "pi"}
		got, err := d.ResolveAgent(m, "codex")
		if err != nil || got != "codex" {
			t.Fatalf("got %q, %v", got, err)
		}
	})

	t.Run("default_agent wins over installed set", func(t *testing.T) {
		m := Machine{Components: []string{"pi", "codex"}, DefaultAgent: "codex"}
		got, err := d.ResolveAgent(m, "")
		if err != nil || got != "codex" {
			t.Fatalf("got %q, %v", got, err)
		}
	})

	t.Run("exactly one agent is the implicit default", func(t *testing.T) {
		m := Machine{Components: []string{"pi", "magpie"}}
		got, err := d.ResolveAgent(m, "")
		if err != nil || got != "pi" {
			t.Fatalf("got %q, %v", got, err)
		}
	})

	t.Run("several agents and no default is an error", func(t *testing.T) {
		m := Machine{Components: []string{"pi", "codex"}}
		_, err := d.ResolveAgent(m, "")
		if err == nil || !strings.Contains(err.Error(), "several coding agents") {
			t.Fatalf("expected several-agents error, got %v", err)
		}
	})

	t.Run("no agents is an error", func(t *testing.T) {
		m := Machine{Components: []string{"magpie"}}
		_, err := d.ResolveAgent(m, "")
		if err == nil || !strings.Contains(err.Error(), "no coding agent") {
			t.Fatalf("expected no-agent error, got %v", err)
		}
	})

	t.Run("default_agent may name the agent by its CLI name", func(t *testing.T) {
		// The machine installs an ejected plugin, so the built-in "pi"
		// component is not on it even though the doc knows it.
		d := &Doc{Components: map[string]*Component{
			"pi":      {Name: "pi", Kind: KindAgent},
			"user/pi": {Name: "pi", Kind: KindAgent, Agent: &AgentContract{CLI: "pi"}},
		}}
		m := Machine{Components: []string{"user/pi"}, DefaultAgent: "pi"}
		got, err := d.ResolveAgent(m, "")
		if err != nil || got != "user/pi" {
			t.Fatalf("got %q, %v", got, err)
		}
	})

	t.Run("a default agent that names no agent says which forms it takes", func(t *testing.T) {
		m := Machine{Components: []string{"pi"}, DefaultAgent: "gemini"}
		_, err := d.ResolveAgent(m, "")
		if err == nil {
			t.Fatal("expected an error for a default agent that names no agent")
		}
		if !strings.Contains(err.Error(), "component key") || !strings.Contains(err.Error(), "CLI name") {
			t.Fatalf("error = %v, want it to name both accepted forms", err)
		}
	})

	t.Run("a default agent the machine does not install is an error", func(t *testing.T) {
		m := Machine{Components: []string{"pi"}, DefaultAgent: "codex"}
		_, err := d.ResolveAgent(m, "")
		if err == nil || !strings.Contains(err.Error(), "not installed on this machine") {
			t.Fatalf("expected not-installed error, got %v", err)
		}
	})
}

func TestResolveTargets(t *testing.T) {
	d := agentsFixture()
	m := Machine{Components: []string{"pi", "codex", "magpie"}}

	t.Run("wildcard expands to installed agents", func(t *testing.T) {
		c := &Component{Name: "routing", Kind: KindConfigure, Targets: "*"}
		got, err := d.ResolveTargets(c, m)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(got, ",") != "pi,codex" {
			t.Fatalf("got %v", got)
		}
	})

	t.Run("wildcard on a machine with no agent is empty, not an error", func(t *testing.T) {
		c := &Component{Name: "routing", Kind: KindConfigure, Targets: "*"}
		got, err := d.ResolveTargets(c, Machine{Components: []string{"magpie"}})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("got %v", got)
		}
	})

	t.Run("named targets must be installed agents", func(t *testing.T) {
		c := &Component{Name: "routing", Kind: KindConfigure, Targets: "pi,codex"}
		got, err := d.ResolveTargets(c, m)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(got, ",") != "pi,codex" {
			t.Fatalf("got %v", got)
		}
	})

	t.Run("named target not installed is an error", func(t *testing.T) {
		c := &Component{Name: "routing", Kind: KindConfigure, Targets: "pi,claude"}
		_, err := d.ResolveTargets(c, m)
		if err == nil || !strings.Contains(err.Error(), "claude") {
			t.Fatalf("expected missing-agent error, got %v", err)
		}
	})

	t.Run("named target that is not an agent is an error", func(t *testing.T) {
		c := &Component{Name: "routing", Kind: KindConfigure, Targets: "magpie"}
		_, err := d.ResolveTargets(c, m)
		if err == nil || !strings.Contains(err.Error(), "not an agent") {
			t.Fatalf("expected not-an-agent error, got %v", err)
		}
	})

	t.Run("empty targets returns nothing", func(t *testing.T) {
		c := &Component{Name: "x", Kind: KindInstall}
		got, err := d.ResolveTargets(c, m)
		if err != nil || len(got) != 0 {
			t.Fatalf("got %v, %v", got, err)
		}
	})
}

func TestExpandAgentList(t *testing.T) {
	d := agentsFixture()
	m := Machine{Components: []string{"pi", "codex", "magpie"}}

	t.Run("no wildcard returns the list unchanged", func(t *testing.T) {
		got := d.ExpandAgentList([]string{"pi", "claude"}, m)
		if strings.Join(got, ",") != "pi,claude" {
			t.Fatalf("got %v", got)
		}
	})

	t.Run("wildcard expands to installed agents", func(t *testing.T) {
		got := d.ExpandAgentList([]string{"*"}, m)
		if strings.Join(got, ",") != "pi,codex" {
			t.Fatalf("got %v", got)
		}
	})

	t.Run("wildcard keeps explicit names and dedupes", func(t *testing.T) {
		got := d.ExpandAgentList([]string{"pi", "*"}, m)
		if strings.Join(got, ",") != "pi,codex" {
			t.Fatalf("got %v", got)
		}
	})

	t.Run("wildcard on a machine with no agent yields only explicit names", func(t *testing.T) {
		got := d.ExpandAgentList([]string{"*"}, Machine{Components: []string{"magpie"}})
		if len(got) != 0 {
			t.Fatalf("got %v", got)
		}
	})
}
