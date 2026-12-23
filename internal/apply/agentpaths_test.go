package apply

import (
	"encoding/json"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestApplyAgentPathsEnvPassesDirectoryPaths(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"pi": {
				Name: "pi", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					Capabilities: []string{"skills", "dotfiles"},
					SkillsDir:    "~/.pi/agent/skills",
					DotfilesDir:  "~/.pi/agent/dotfiles",
				},
			},
			// An agent with only file-shaped paths (no directory-shaped
			// portable paths) is omitted: there is nothing to converge into.
			"codex": {
				Name: "codex", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					Capabilities: []string{"mcp"},
					ConfigPath:   "~/.codex/config.toml",
				},
			},
		},
	}
	merged := map[string]any{
		"agents":     []string{"pi", "codex"},
		"agent_clis": []string{"pi", "codex"},
	}
	env := map[string]string{}
	applyAgentPathsEnv(env, d, merged)
	raw := env["STRATUM_COMPONENT_AGENT_PATHS"]
	if raw == "" {
		t.Fatal("STRATUM_COMPONENT_AGENT_PATHS is empty")
	}
	var got []agentPaths
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("env is not JSON: %v (%q)", err, raw)
	}
	if len(got) != 1 {
		t.Fatalf("got %d agents, want 1 (codex has no dir paths): %+v", len(got), got)
	}
	ap := got[0]
	if ap.Name != "pi" || ap.CLI != "pi" || ap.Isolated {
		t.Fatalf("agent = %+v", ap)
	}
	if ap.SkillsDir != "~/.pi/agent/skills" || ap.DotfilesDir != "~/.pi/agent/dotfiles" {
		t.Fatalf("paths = %+v", ap)
	}
}

func TestApplyAgentPathsEnvMarksIsolatedHome(t *testing.T) {
	d := &config.Doc{
		Dir: t.TempDir(),
		Components: map[string]*config.Component{
			"hermes": {
				Name: "hermes", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					Capabilities: []string{"skills"},
					SkillsDir:    "~/.hermes/skills",
					ClientHome:   "~/.hermes/client",
				},
			},
		},
	}
	env := map[string]string{}
	applyAgentPathsEnv(env, d, map[string]any{"agents": []string{"hermes"}, "agent_clis": []string{"hermes"}})
	raw := env["STRATUM_COMPONENT_AGENT_PATHS"]
	if raw == "" {
		t.Fatal("STRATUM_COMPONENT_AGENT_PATHS is empty")
	}
	var got []agentPaths
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("env is not JSON: %v", err)
	}
	if len(got) != 1 || !got[0].Isolated {
		t.Fatalf("isolated agent not marked: %+v", got)
	}
}

func TestApplyAgentPathsEnvEmptyWhenNoAgents(t *testing.T) {
	d := &config.Doc{Dir: t.TempDir(), Components: map[string]*config.Component{}}
	env := map[string]string{}
	applyAgentPathsEnv(env, d, map[string]any{"agents": []string{"pi"}})
	if _, ok := env["STRATUM_COMPONENT_AGENT_PATHS"]; ok {
		t.Fatal("no agents with paths must not set the env")
	}
}
