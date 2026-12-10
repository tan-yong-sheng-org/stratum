package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// The shipped manifests are the only place the MCP templates are written
// down for real. The endpoint tests use a hand-written agents fixture, so a
// renamed or misspelled key in a manifest would leave the suite green
// while the component could not register anything: `entries()` finds no
// template and the ownership guard then skips the agent entirely.
//
// These tests read the manifests that ship in the kit.

type manifestAgent struct {
	CLI       string `toml:"cli"`
	MCPAdd    string `toml:"mcp_add"`
	MCPRemove string `toml:"mcp_remove"`
	MCPLogin  string `toml:"mcp_login"`
	MCPList   string `toml:"mcp_list"`
}

type manifestFile struct {
	Agent *manifestAgent `toml:"agent"`
}

func readManifest(t *testing.T, name string) *manifestAgent {
	t.Helper()
	path, err := filepath.Abs("../../config/components/" + name + "/component.toml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the %s manifest is not present: %v", name, err)
	}
	var m manifestFile
	if err := toml.Unmarshal(data, &m); err != nil {
		t.Fatalf("the %s manifest does not parse: %v", name, err)
	}
	if m.Agent == nil {
		t.Fatalf("the %s manifest has no [agent] contract", name)
	}
	return m.Agent
}

// TestShippedManifestsDeclareTheMCPTemplates reads the manifests the kit
// ships and asserts each one declares the four MCP templates under the
// exact keys the component reads.
func TestShippedManifestsDeclareTheMCPTemplates(t *testing.T) {
	for _, agent := range []struct{ name, cli string }{
		{"pi", "pi"},
		{"codex", "codex"},
	} {
		m := readManifest(t, agent.name)
		for key, value := range map[string]string{
			"mcp_add":    m.MCPAdd,
			"mcp_remove": m.MCPRemove,
			"mcp_login":  m.MCPLogin,
			"mcp_list":   m.MCPList,
		} {
			if value == "" {
				t.Errorf("the %s manifest does not declare %s", agent.name, key)
			}
		}
		if m.CLI != agent.cli {
			t.Errorf("the %s manifest declares cli = %q, want %q", agent.name, m.CLI, agent.cli)
		}
		// The templates name the agent's own CLI: the component runs
		// them as-is, so a template that names another CLI would
		// register the server with the wrong agent.
		for key, value := range map[string]string{
			"mcp_add":    m.MCPAdd,
			"mcp_remove": m.MCPRemove,
			"mcp_login":  m.MCPLogin,
			"mcp_list":   m.MCPList,
		} {
			if value != "" && !strings.Contains(value, agent.cli+" mcp ") {
				t.Errorf("the %s manifest's %s = %q does not call the %s CLI", agent.name, key, value, agent.cli)
			}
		}
	}
}
