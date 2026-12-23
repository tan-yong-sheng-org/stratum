package config

import (
	"strings"
	"testing"
)

// --- HasCapability ---------------------------------------------------------

func TestAgentHasCapability(t *testing.T) {
	a := &AgentContract{Capabilities: []string{"route", "Packages", "  hooks  "}}
	for _, want := range []string{"route", "packages", "hooks", "ROUTE", "Packages"} {
		if !a.HasCapability(want) {
			t.Errorf("HasCapability(%q) = false, want true", want)
		}
	}
	for _, want := range []string{"", "skills", "mcp"} {
		if a.HasCapability(want) {
			t.Errorf("HasCapability(%q) = true, want false", want)
		}
	}
	var nilAgent *AgentContract
	if nilAgent.HasCapability("route") {
		t.Error("a nil contract must not claim a capability")
	}
}

// --- EffectiveCLI ----------------------------------------------------------

func TestAgentEffectiveCLI(t *testing.T) {
	if got := (&AgentContract{CLI: "codex"}).EffectiveCLI("codex-cli"); got != "codex" {
		t.Errorf("EffectiveCLI = %q, want %q", got, "codex")
	}
	if got := (&AgentContract{}).EffectiveCLI("codex-cli"); got != "codex-cli" {
		t.Errorf("EffectiveCLI with no cli = %q, want the component name", got)
	}
	var nilAgent *AgentContract
	if got := nilAgent.EffectiveCLI("codex-cli"); got != "codex-cli" {
		t.Errorf("EffectiveCLI on nil = %q, want the component name", got)
	}
}

// --- AgentCapableNames -----------------------------------------------------

func TestAgentCapableNames(t *testing.T) {
	d := Doc{Components: map[string]*Component{
		"pi":    {Name: "pi", Kind: KindAgent, Agent: &AgentContract{Capabilities: []string{"route", "packages"}}},
		"codex": {Name: "codex", Kind: KindAgent, Agent: &AgentContract{Capabilities: []string{"route"}}},
		"t3":    {Name: "t3", Kind: KindInstall},
	}}
	m := Machine{Components: []string{"pi", "codex", "t3"}}

	got := d.AgentCapableNames(m, "route")
	if len(got) != 2 || got[0] != "pi" || got[1] != "codex" {
		t.Errorf("route providers = %v, want [pi codex] in component order", got)
	}
	got = d.AgentCapableNames(m, "packages")
	if len(got) != 1 || got[0] != "pi" {
		t.Errorf("packages providers = %v, want [pi]", got)
	}
	if got := d.AgentCapableNames(m, "skills"); len(got) != 0 {
		t.Errorf("skills providers = %v, want none", got)
	}
}

func TestAgentCapabilitiesReport(t *testing.T) {
	d := Doc{Components: map[string]*Component{
		"pi":    {Name: "pi", Kind: KindAgent, Agent: &AgentContract{Capabilities: []string{"route", "packages"}}},
		"codex": {Name: "codex", Kind: KindAgent, Agent: &AgentContract{Capabilities: []string{"route"}}},
	}}
	m := Machine{Components: []string{"pi", "codex"}}

	report := d.AgentCapabilities(m)
	// Sorted by capability name: packages, route.
	if len(report) != 2 {
		t.Fatalf("report has %d entries, want 2: %+v", len(report), report)
	}
	if report[0].Capability != "packages" || len(report[0].Providers) != 1 || report[0].Providers[0] != "pi" {
		t.Errorf("first entry = %+v, want packages provided by pi", report[0])
	}
	if report[1].Capability != "route" || len(report[1].Providers) != 2 {
		t.Errorf("second entry = %+v, want route provided by pi and codex", report[1])
	}
}

// --- ValidateAgentContract -------------------------------------------------

func TestValidateAgentContractRequiresTemplate(t *testing.T) {
	at := "components/bad/component.toml"
	c := &Component{
		Name: "bad", Kind: KindAgent,
		Agent: &AgentContract{Capabilities: []string{"route", "packages"}},
	}
	problems := ValidateAgentContract(at, c)
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2: %+v", len(problems), problems)
	}
	for _, p := range problems {
		if p.File != at {
			t.Errorf("problem location = %q, want %q", p.File, at)
		}
	}
}

func TestValidateAgentContractPassesUnknownCapabilities(t *testing.T) {
	c := &Component{
		Name: "x", Kind: KindAgent,
		Agent: &AgentContract{Capabilities: []string{"teleport", "route"}, Route: "x {group}"},
	}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("unknown capability must not be checked, got %+v", problems)
	}
}

func TestValidateAgentContractIgnoresNonAgents(t *testing.T) {
	c := &Component{Name: "t3", Kind: KindInstall}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("a non-agent has no contract to check, got %+v", problems)
	}
}

func TestValidateAgentContractIgnoresNilAgent(t *testing.T) {
	c := &Component{Name: "x", Kind: KindAgent}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("an agent with no contract has nothing to check, got %+v", problems)
	}
}

func TestValidateAgentContractSkillsRequiresSkillsDir(t *testing.T) {
	c := &Component{
		Name: "bad", Kind: KindAgent,
		Agent: &AgentContract{Capabilities: []string{"skills"}},
	}
	problems := ValidateAgentContract("at", c)
	if len(problems) != 1 {
		t.Fatalf("got %d problems, want 1: %+v", len(problems), problems)
	}
	if !strings.Contains(problems[0].Msg, "skills_dir") {
		t.Errorf("problem = %q, want it to name skills_dir", problems[0].Msg)
	}
}

func TestValidateAgentContractSkillsAcceptsSkillsDir(t *testing.T) {
	c := &Component{
		Name: "ok", Kind: KindAgent,
		Agent: &AgentContract{
			Capabilities: []string{"skills"},
			SkillsDir:    "~/.pi/agent/skills",
		},
	}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("skills with a skills_dir must validate, got %+v", problems)
	}
}

// The hooks check accepts a config_path OR a config_dir, so the
// message has to name both. An agent that resolves its hooks from a
// config directory is told otherwise that the only fix is a
// config_path, which the check does not actually require.
func TestValidateAgentContractHooksRequiresConfigPath(t *testing.T) {
	c := &Component{
		Name: "bad", Kind: KindAgent,
		Agent: &AgentContract{Capabilities: []string{"hooks"}},
	}
	problems := ValidateAgentContract("at", c)
	if len(problems) != 1 {
		t.Fatalf("got %d problems, want 1: %+v", len(problems), problems)
	}
	for _, want := range []string{"config_path", "config_dir"} {
		if !strings.Contains(problems[0].Msg, want) {
			t.Errorf("problem = %q, want it to name %s", problems[0].Msg, want)
		}
	}
}

func TestValidateAgentContractHooksAcceptsConfigPath(t *testing.T) {
	c := &Component{
		Name: "ok", Kind: KindAgent,
		Agent: &AgentContract{
			Capabilities: []string{"hooks"},
			ConfigPath:   "~/.pi/agent/config.json",
		},
	}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("hooks with a config_path must validate, got %+v", problems)
	}
}

// A config directory holds a config file, so it is as good as a config
// path for the hooks capability.
func TestValidateAgentContractHooksAcceptsConfigDir(t *testing.T) {
	c := &Component{
		Name: "ok", Kind: KindAgent,
		Agent: &AgentContract{
			Capabilities: []string{"hooks"},
			ConfigDir:    "~/.pi/agent",
		},
	}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("hooks with a config_dir must validate, got %+v", problems)
	}
}

// --- MCP templates ---------------------------------------------------------

func TestValidateAgentContractMCPTemplates(t *testing.T) {
	cases := []struct {
		name  string
		agent *AgentContract
		want  int
	}{
		{
			name:  "complete set passes",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAdd: "a {name} {url}", MCPRemove: "r {name}", MCPLogin: "l {name}", MCPList: "ls"},
			want:  0,
		},
		{
			name:  "a stdio add template alone passes",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAddCommand: "a {name} -- {command}", MCPRemove: "r {name}", MCPList: "ls"},
			want:  0,
		},
		{
			name:  "both add templates pass",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAdd: "a {name} {url}", MCPAddCommand: "a {name} -- {command}", MCPRemove: "r {name}", MCPList: "ls"},
			want:  0,
		},
		{
			name:  "a stdio add template without remove",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAddCommand: "a {name} -- {command}", MCPList: "ls"},
			want:  1,
		},
		{
			name:  "a stdio add template without list",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAddCommand: "a {name} -- {command}", MCPRemove: "r {name}"},
			want:  1,
		},
		{
			name:  "add without remove",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAdd: "a {name} {url}", MCPList: "ls"},
			want:  1,
		},
		{
			name:  "add without list",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPAdd: "a {name} {url}", MCPRemove: "r {name}"},
			want:  1,
		},
		{
			name:  "remove without add",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPRemove: "r {name}"},
			want:  1,
		},
		{
			name:  "remove without any add",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPRemove: "r {name}", MCPList: "ls"},
			want:  2,
		},
		{
			name:  "a stdio add template without the capability",
			agent: &AgentContract{Capabilities: []string{"route"}, Route: "r {group}", MCPAddCommand: "a {name} -- {command}", MCPRemove: "r {name}", MCPList: "ls"},
			want:  1,
		},
		{
			name:  "login without add",
			agent: &AgentContract{Capabilities: []string{"mcp"}, MCPLogin: "l {name}"},
			want:  1,
		},
		{
			name:  "templates without the capability",
			agent: &AgentContract{Capabilities: []string{"route"}, Route: "r {name}", MCPAdd: "a {name} {url}", MCPRemove: "r {name}", MCPList: "ls"},
			want:  1,
		},
		{
			name:  "capability alone is fine",
			agent: &AgentContract{Capabilities: []string{"mcp"}},
			want:  0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &Component{Name: "x", Kind: KindAgent, Agent: tc.agent}
			if got := len(ValidateAgentContract("at", c)); got != tc.want {
				t.Errorf("got %d problems, want %d: %+v", got, tc.want, ValidateAgentContract("at", c))
			}
		})
	}
}

// TestValidateAgentContractRejectsBadConfigPaths: the two path lists are
// keyed by the SAME canonical key the drift probe uses, so a path declared
// portable as "config.json" and machine-local as "~/.pi/agent/config.json"
// is a conflict even though the spellings differ. Keying them by their
// raw spelling would let that manifest pass validation, and the probe
// would then drop the portable entry silently: the path would never be
// hashed, never reported, and the fleet would read clean.
func TestValidateAgentContractRejectsBadConfigPaths(t *testing.T) {
	c := &Component{
		Name: "pi", Kind: KindAgent,
		Agent: &AgentContract{
			ConfigDir:         "~/.pi/agent",
			PortablePaths:     []string{"", "config.json", "../escape", "skills/"},
			MachineLocalPaths: []string{"sessions", "skills"},
		},
	}

	problems := ValidateAgentContract("at", c)
	var got []string
	for _, p := range problems {
		got = append(got, p.Msg)
	}
	joined := strings.Join(got, "\n")
	for _, want := range []string{"empty path", ".. segment", "both portable and machine-local"} {
		if !strings.Contains(joined, want) {
			t.Errorf("problems missing %q:\n%s", want, joined)
		}
	}
}

// TestValidateAgentContractRejectsAPathDeclaredUnderTwoSpellings: the
// conflict check must survive a different spelling of the same path.
func TestValidateAgentContractRejectsAPathDeclaredUnderTwoSpellings(t *testing.T) {
	c := &Component{
		Name: "pi", Kind: KindAgent,
		Agent: &AgentContract{
			ConfigDir:         "~/.pi/agent",
			PortablePaths:     []string{"config.json"},
			MachineLocalPaths: []string{"~/.pi/agent/config.json"},
		},
	}

	problems := ValidateAgentContract("at", c)
	var joined []string
	for _, p := range problems {
		joined = append(joined, p.Msg)
	}
	if len(joined) == 0 {
		t.Fatalf("a path declared portable and machine-local under two spellings must be reported")
	}
	if !strings.Contains(strings.Join(joined, "\n"), "both portable and machine-local") {
		t.Fatalf("problems = %v, want the both-lists conflict", joined)
	}
}

func TestValidateAgentContractAcceptsCleanConfigPaths(t *testing.T) {
	c := &Component{
		Name: "pi", Kind: KindAgent,
		Agent: &AgentContract{
			PortablePaths:     []string{"config.json", "skills/", "~/.pi/agent/AGENTS.md"},
			MachineLocalPaths: []string{"sessions", "projects/"},
		},
	}
	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("clean paths must validate, got %+v", problems)
	}
}
