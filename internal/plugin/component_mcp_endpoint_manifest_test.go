package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The shipped manifests are the only place the MCP templates are written
// down for real. The endpoint tests use a hand-written agents fixture, so a
// renamed or misspelled key in a manifest would leave the suite green
// while the component could not register anything: `entries()` finds no
// template and the ownership guard then skips the agent entirely.
//
// The manifests are decoded into config.Component, the type the kit
// itself loads, so the test asserts the production TOML keys and not a
// copy of them: a tag that drifts in agentcontract.go would otherwise
// leave this suite green while the kit reads nothing.

func readShippedManifest(t *testing.T, name string) *config.Component {
	t.Helper()
	path, err := filepath.Abs("../../config/components/" + name + "/component.toml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the %s manifest is not present: %v", name, err)
	}
	var c config.Component
	if err := toml.Unmarshal(data, &c); err != nil {
		t.Fatalf("the %s manifest does not parse: %v", name, err)
	}
	if c.Agent == nil {
		t.Fatalf("the %s manifest has no [agent] contract", name)
	}
	return &c
}

// TestShippedManifestsDeclareTheMCPTemplates reads the manifests the kit
// ships and asserts each one declares the four MCP templates under the
// exact keys the component reads.
func TestShippedManifestsDeclareTheMCPTemplates(t *testing.T) {
	for _, agent := range []struct{ name, cli string }{
		{"pi", "pi"},
		{"codex", "codex"},
	} {
		c := readShippedManifest(t, agent.name)
		// The kind is load-bearing, not decorative: agent resolution skips
		// any component whose kind is not "agent" (agents.go), so a
		// manifest that keeps the four mcp_* keys but loses or mistypes
		// `kind = "agent"` would leave this suite green while pi and codex
		// stop resolving as agents and the endpoint component registers
		// nothing for them.
		if c.Kind != config.KindAgent {
			t.Errorf("the %s manifest declares kind = %v, want %v", agent.name, c.Kind, config.KindAgent)
		}
		if c.Name != agent.name {
			t.Errorf("the %s manifest declares name = %q, want %q", agent.name, c.Name, agent.name)
		}
		a := c.Agent
		for key, value := range map[string]string{
			"mcp_add":         a.MCPAdd,
			"mcp_add_command": a.MCPAddCommand,
			"mcp_remove":      a.MCPRemove,
			"mcp_login":       a.MCPLogin,
			"mcp_list":        a.MCPList,
		} {
			if value == "" {
				t.Errorf("the %s manifest does not declare %s", agent.name, key)
			}
		}
		if a.CLI != agent.cli {
			t.Errorf("the %s manifest declares cli = %q, want %q", agent.name, a.CLI, agent.cli)
		}
		// The templates name the agent's own CLI: the component runs
		// them as-is, so a template that names another CLI would
		// register the server with the wrong agent.
		for key, value := range map[string]string{
			"mcp_add":         a.MCPAdd,
			"mcp_add_command": a.MCPAddCommand,
			"mcp_remove":      a.MCPRemove,
			"mcp_login":       a.MCPLogin,
			"mcp_list":        a.MCPList,
		} {
			if value != "" && !strings.Contains(value, agent.cli+" mcp ") {
				t.Errorf("the %s manifest's %s = %q does not call the %s CLI", agent.name, key, value, agent.cli)
			}
		}
	}
}

// The agent-browser component owns a local process, so it has to tell the
// agents to start it. A manifest that lost the registration keys would
// leave the browser installed and unreachable, which is the gap issue
// #108 is about.
func TestAgentBrowserManifestDeclaresTheMCPRegistration(t *testing.T) {
	path, err := filepath.Abs("../../config/components/agent-browser/component.toml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var c config.Component
	if err := toml.Unmarshal(data, &c); err != nil {
		t.Fatalf("the agent-browser manifest does not parse: %v", err)
	}
	if c.Kind != config.KindInstall {
		t.Errorf("the agent-browser manifest declares kind = %v, want %v", c.Kind, config.KindInstall)
	}
	if c.Config["mcp_command"] != "agent-browser mcp" {
		t.Errorf("the agent-browser manifest declares mcp_command = %v, want the browser's MCP command", c.Config["mcp_command"])
	}
	if c.Config["mcp_server_name"] != "agent-browser" {
		t.Errorf("the agent-browser manifest declares mcp_server_name = %v, want the server name agents know it by", c.Config["mcp_server_name"])
	}
	if c.Config["agent_capability"] != "mcp" {
		t.Errorf("the agent-browser manifest declares agent_capability = %v, want the capability that names the agents it can reach", c.Config["agent_capability"])
	}
	agents, ok := c.Config["agents"].([]any)
	if !ok || len(agents) != 1 || agents[0] != "*" {
		t.Errorf("the agent-browser manifest declares agents = %v, want the wildcard target [\"*\"]", c.Config["agents"])
	}
}
