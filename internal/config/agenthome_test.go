package config

import (
	"strings"
	"testing"
)

// agentHomeFixture builds a machine where T3 enables pi and a configure
// component acts on it. The fixture can vary whether T3's pi instance has
// an isolated home.
func agentHomeFixture(isolated bool) (*Doc, Machine) {
	var clientHome string
	if isolated {
		clientHome = "/home/user/.t3/userdata/providers/pi/default"
	}
	d := &Doc{
		Components: map[string]*Component{
			"pi": {Name: "pi", Kind: KindAgent, Agent: &AgentContract{
				CLI: "pi", ConfigDir: "~/.pi/agent", ClientHome: clientHome,
			}},
			"magpie-agent-routing": {
				Name: "magpie-agent-routing", Kind: KindConfigure,
				Config: map[string]any{"agents": []any{"*"}},
			},
			"t3": {
				Name: "t3", Kind: KindInstall,
				Config: map[string]any{"enable_providers": []any{"pi"}},
			},
		},
	}
	m := Machine{Components: []string{"pi", "magpie-agent-routing", "t3"}}
	return d, m
}

func TestAgentHomeGapsReportsIsolatedConfiguredT3Provider(t *testing.T) {
	d, m := agentHomeFixture(true)
	gaps := d.AgentHomeGaps(m)
	if len(gaps) != 1 {
		t.Fatalf("AgentHomeGaps = %v, want 1 gap", gaps)
	}
	gap := gaps[0]
	if gap.Agent != "pi" || gap.Client != "t3" {
		t.Fatalf("gap = %+v, want agent pi enabled by t3", gap)
	}
	if gap.Written != "~/.pi/agent" {
		t.Fatalf("gap.Written = %q, want the agent's config_dir", gap.Written)
	}
	if gap.Isolated != "/home/user/.t3/userdata/providers/pi/default" {
		t.Fatalf("gap.Isolated = %q, want the agent's client_home", gap.Isolated)
	}
}

func TestAgentHomeGapsSilentWhenT3ProviderUsesUserHome(t *testing.T) {
	d, m := agentHomeFixture(false)
	if gaps := d.AgentHomeGaps(m); len(gaps) != 0 {
		t.Fatalf("AgentHomeGaps = %v, want none", gaps)
	}
}

func TestAgentHomeGapsSilentWhenStratumDoesNotConfigureAgent(t *testing.T) {
	d, m := agentHomeFixture(true)
	// The machine installs the agent but no component acts on it, so
	// stratum maintains no home for it and there is nothing to lose.
	m.Components = []string{"pi", "t3"}
	if gaps := d.AgentHomeGaps(m); len(gaps) != 0 {
		t.Fatalf("AgentHomeGaps = %v, want none", gaps)
	}
}

func TestAgentHomeGapsSilentWhenT3DoesNotEnableAgent(t *testing.T) {
	d, m := agentHomeFixture(true)
	d.Components["t3"].Config["enable_providers"] = []any{}
	if gaps := d.AgentHomeGaps(m); len(gaps) != 0 {
		t.Fatalf("AgentHomeGaps = %v, want none", gaps)
	}
}

func TestAgentHomeGapsSilentWhenT3IsAbsent(t *testing.T) {
	d, m := agentHomeFixture(true)
	m.Components = []string{"pi", "magpie-agent-routing"}
	if gaps := d.AgentHomeGaps(m); len(gaps) != 0 {
		t.Fatalf("AgentHomeGaps = %v, want none without T3", gaps)
	}
}

func TestAgentsStratumConfiguresIncludesPackageTargets(t *testing.T) {
	d, _ := agentHomeFixture(true)
	d.Components["pi-packages"] = &Component{
		Name: "pi-packages", Kind: KindPackage, Targets: "pi",
	}
	m := Machine{Components: []string{"pi", "pi-packages"}}
	got := d.AgentsStratumConfigures(m)
	if strings.Join(got, ",") != "pi" {
		t.Fatalf("AgentsStratumConfigures = %v, want [pi]", got)
	}
}

func TestValidateAgentContractClientHomePath(t *testing.T) {
	for _, tc := range []struct {
		name    string
		home    string
		wantBad bool
	}{
		{"absolute", "/home/user/.t3/userdata/providers/pi/default", false},
		{"relative", "providers/pi/default", true},
		{"parent traversal", "../pi", true},
		{"empty segment", "providers//pi", true},
		{"backslash", `providers\pi`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &Component{Name: "pi", Kind: KindAgent, Agent: &AgentContract{ClientHome: tc.home}}
			problems := ValidateAgentContract("components/pi/component.toml", c)
			if tc.wantBad && len(problems) == 0 {
				t.Fatalf("client_home %q accepted, want a problem", tc.home)
			}
			if !tc.wantBad && len(problems) != 0 {
				t.Fatalf("client_home %q rejected: %v", tc.home, problems)
			}
		})
	}
}

// A table-form enable_providers entry names its driver in a `driver`
// key (issue #82). The isolated-home warning must still fire for it, or
// the multi-account providers that form exists for lose the warning.
func TestAgentHomeGapsAcceptsTableFormProviders(t *testing.T) {
	d, m := agentHomeFixture(true)
	d.Components["t3"].Config["enable_providers"] = []any{
		map[string]any{"driver": "pi", "environment": []any{}},
	}

	gaps := d.AgentHomeGaps(m)
	if len(gaps) != 1 {
		t.Fatalf("AgentHomeGaps = %v, want 1 gap", gaps)
	}
	if gaps[0].Agent != "pi" || gaps[0].Client != "t3" {
		t.Fatalf("gap = %+v, want agent pi enabled by t3", gaps[0])
	}
}
