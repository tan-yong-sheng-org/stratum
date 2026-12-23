package apply

import (
	"encoding/json"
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

func TestComponentConfigFiltersAgentsByCapability(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi":         {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{Capabilities: []string{"mcp", "skills"}}},
			"codex":      {Name: "codex", Kind: config.KindAgent, Agent: &config.AgentContract{Capabilities: []string{"mcp"}}},
			"plain":      {Name: "plain", Kind: config.KindAgent, Agent: &config.AgentContract{Capabilities: []string{"skills"}}},
			"undeclared": {Name: "undeclared", Kind: config.KindAgent},
		},
	}
	m := config.Machine{Components: []string{"pi", "codex", "plain", "undeclared", "routing"}}
	c := &config.Component{
		Name: "routing", Kind: config.KindConfigure,
		Config: map[string]any{"agents": []any{"*"}, "agent_capability": "mcp"},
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
		t.Fatalf("agents = %v, want [pi codex]", agents)
	}
}

func TestComponentConfigWithoutCapabilityKeepsEveryAgent(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi":    {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{Capabilities: []string{"mcp"}}},
			"plain": {Name: "plain", Kind: config.KindAgent, Agent: &config.AgentContract{}},
		},
	}
	m := config.Machine{Components: []string{"pi", "plain", "routing"}}
	c := &config.Component{
		Name: "routing", Kind: config.KindConfigure,
		Config: map[string]any{"agents": []any{"*"}},
	}
	got, err := componentConfig(d, m, c)
	if err != nil {
		t.Fatal(err)
	}
	agents := got["agents"].([]string)
	if len(agents) != 2 {
		t.Fatalf("agents = %v, want both", agents)
	}
}

func TestApplyAgentMCPEnvPassesTemplates(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi": {
				Name: "pi", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					Capabilities: []string{"mcp"},
					MCPAdd:       "pi mcp add {name} --url {url}",
					MCPRemove:    "pi mcp remove {name}",
					MCPLogin:     "pi mcp login {name}",
					MCPList:      "pi mcp list --json",
				},
			},
			"plain": {Name: "plain", Kind: config.KindAgent, Agent: &config.AgentContract{}},
		},
	}
	merged := map[string]any{
		"agents":     []string{"pi", "plain"},
		"agent_clis": []string{"pi", "plain"},
	}
	env := map[string]string{}
	applyAgentMCPEnv(env, d, merged)
	raw := env["STRATUM_COMPONENT_AGENT_MCP"]
	if raw == "" {
		t.Fatal("STRATUM_COMPONENT_AGENT_MCP is empty")
	}
	var got []agentMCP
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("env is not JSON: %v (%q)", err, raw)
	}
	if len(got) != 1 {
		t.Fatalf("got %d agents, want 1: %+v", len(got), got)
	}
	if got[0].Name != "pi" || got[0].CLI != "pi" || got[0].Add == "" || got[0].Login == "" {
		t.Fatalf("agent = %+v", got[0])
	}
}

// A stdio server is qualified by the command template, not by the URL one:
// an agent that can only take a command still has to be told about the
// browser.
func TestApplyAgentMCPEnvPassesAnAgentQualifiedByTheCommandTemplateAlone(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi": {
				Name: "pi", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					Capabilities:  []string{"mcp"},
					MCPAddCommand: "pi mcp add {name} -- {command}",
					MCPRemove:     "pi mcp remove {name}",
					MCPList:       "pi mcp list --json",
				},
			},
		},
	}
	merged := map[string]any{
		"agents":     []string{"pi"},
		"agent_clis": []string{"pi"},
	}
	env := map[string]string{}
	applyAgentMCPEnv(env, d, merged)
	raw := env["STRATUM_COMPONENT_AGENT_MCP"]
	if raw == "" {
		t.Fatal("STRATUM_COMPONENT_AGENT_MCP is empty")
	}
	var got []agentMCP
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("env is not JSON: %v (%q)", err, raw)
	}
	if len(got) != 1 {
		t.Fatalf("got %d agents, want 1: %+v", len(got), got)
	}
	if got[0].CommandAdd != "pi mcp add {name} -- {command}" {
		t.Fatalf("command_add = %q", got[0].CommandAdd)
	}
}

func TestApplyAgentMCPEnvOmitsAgentsWithoutTemplates(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"plain": {Name: "plain", Kind: config.KindAgent, Agent: &config.AgentContract{Capabilities: []string{"mcp"}}},
		},
	}
	env := map[string]string{}
	applyAgentMCPEnv(env, d, map[string]any{"agents": []string{"plain"}, "agent_clis": []string{"plain"}})
	if _, ok := env["STRATUM_COMPONENT_AGENT_MCP"]; ok {
		t.Fatal("an agent with no mcp_add must not be passed to the script")
	}
}

func TestComponentEnvSharesConfigAcrossInstallAndUninstall(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi": {
				Name: "pi", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					Capabilities: []string{"mcp"},
					MCPAdd:       "pi mcp add {name} --url {url}",
					MCPRemove:    "pi mcp remove {name}",
					MCPList:      "pi mcp list --json",
				},
			},
		},
	}
	merged := map[string]any{
		"agents":     []string{"pi"},
		"agent_clis": []string{"pi"},
		"group":      "hub/group/router-coding",
	}

	install := componentEnv(d, merged, map[string]string{"STRATUM_SECRETS_DIR": "/sec"})
	if install["STRATUM_COMPONENT_GROUP"] != "hub/group/router-coding" {
		t.Fatalf("config missing from install env: %v", install)
	}
	if install["STRATUM_SECRETS_DIR"] != "/sec" {
		t.Fatalf("secrets dir missing: %v", install)
	}
	if install["STRATUM_COMPONENT_AGENT_MCP"] == "" {
		t.Fatal("agent MCP templates missing from install env")
	}

	// Uninstall gets the same configuration, so a script removes what its
	// config named rather than whatever a default would have said.
	uninstall := componentEnv(d, merged, map[string]string{"STRATUM_PURGE": "true"})
	if uninstall["STRATUM_COMPONENT_GROUP"] != install["STRATUM_COMPONENT_GROUP"] {
		t.Fatal("uninstall env lost the component config")
	}
	if uninstall["STRATUM_COMPONENT_AGENT_MCP"] != install["STRATUM_COMPONENT_AGENT_MCP"] {
		t.Fatal("uninstall env lost the agent MCP templates")
	}
	if uninstall["STRATUM_PURGE"] != "true" {
		t.Fatalf("purge missing: %v", uninstall)
	}
}
