// The agent portable paths a configure component needs.
//
// A component that converges the control plane's portable context into each
// agent (skills, dotfiles) needs to know, per targeted agent, where that
// agent's directories live and whether its home is isolated. The agent
// contract declares those paths; this file passes them to the component
// script as JSON, the same way applyAgentMCPEnv passes the MCP templates,
// so the script never names an agent or learns a config layout.

package apply

import (
	"encoding/json"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// agentPaths is one targeted agent's directory-shaped portable paths.
//
// Only directory-shaped capabilities are carried: skills, dotfiles and
// extensions are directories a tree can be copied into. ConfigPath and
// ConfigDir are file/state-shaped and stay out of this slice; a component
// that needs them reads the contract another way.
type agentPaths struct {
	Name          string `json:"name"`
	CLI           string `json:"cli"`
	Isolated      bool   `json:"isolated"`
	ClientHome    string `json:"client_home,omitempty"`
	SkillsDir     string `json:"skills_dir,omitempty"`
	DotfilesDir   string `json:"dotfiles_dir,omitempty"`
	ExtensionsDir string `json:"extensions_dir,omitempty"`
}

// applyAgentPathsEnv passes the directory-shaped portable paths of every
// agent this component targets, as JSON in STRATUM_COMPONENT_AGENT_PATHS.
//
// An agent whose home is isolated (AgentContract.ClientHome) is marked
// isolated and carries the home path, rather than being skipped here: the
// script decides per category, because a skills_dir OUTSIDE the isolated
// home is still read by the agent, and only a destination inside it is
// invisible. An agent with no directory-shaped paths is omitted - there is
// nothing to converge into.
func applyAgentPathsEnv(env map[string]string, d *config.Doc, merged map[string]any) {
	names, _ := merged["agents"].([]string)
	clis, _ := merged["agent_clis"].([]string)
	var out []agentPaths
	for i, name := range names {
		c := d.Components[name]
		if c == nil || c.Agent == nil {
			continue
		}
		a := c.Agent
		ap := agentPaths{
			Name:          name,
			CLI:           a.EffectiveCLI(name),
			Isolated:      a.IsolatesHome(),
			ClientHome:    a.ClientHome,
			SkillsDir:     a.SkillsDir,
			DotfilesDir:   a.DotfilesDir,
			ExtensionsDir: a.ExtensionsDir,
		}
		if i < len(clis) && clis[i] != "" {
			ap.CLI = clis[i]
		}
		if ap.SkillsDir == "" && ap.DotfilesDir == "" && ap.ExtensionsDir == "" {
			continue
		}
		out = append(out, ap)
	}
	if len(out) == 0 {
		return
	}
	data, err := json.Marshal(out)
	if err != nil {
		return
	}
	env["STRATUM_COMPONENT_AGENT_PATHS"] = string(data)
}
