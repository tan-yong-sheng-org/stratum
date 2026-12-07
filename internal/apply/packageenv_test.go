package apply

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// A package component gets the agent's own install and remove commands from
// the agent's contract, not a hardcoded CLI.

func TestPackageEnvResolvesAgentCommand(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"codex": {
			Name: "codex", Kind: config.KindAgent,
			Agent: &config.AgentContract{
				CLI:           "codex",
				Package:       "codex plugin install {source}",
				PackageRemove: "codex plugin remove {source}",
			},
		},
	}}
	m := config.Machine{Components: []string{"codex"}}
	c := &config.Component{
		Name: "codex-plugin", Kind: config.KindPackage,
		Source:  "acme/tool",
		Targets: "codex",
	}

	env := map[string]string{}
	applyPackageEnv(env, d, m, c, "install")
	if env["STRATUM_COMPONENT_SOURCE"] != "acme/tool" {
		t.Errorf("source = %q", env["STRATUM_COMPONENT_SOURCE"])
	}
	if env["STRATUM_COMPONENT_AGENT_COMMAND"] != "codex plugin install acme/tool" {
		t.Errorf("install command = %q", env["STRATUM_COMPONENT_AGENT_COMMAND"])
	}
	if env["STRATUM_COMPONENT_AGENT_CLI"] != "codex" {
		t.Errorf("agent cli = %q", env["STRATUM_COMPONENT_AGENT_CLI"])
	}

	env = map[string]string{}
	applyPackageEnv(env, d, m, c, "remove")
	if env["STRATUM_COMPONENT_AGENT_COMMAND"] != "codex plugin remove acme/tool" {
		t.Errorf("remove command = %q", env["STRATUM_COMPONENT_AGENT_COMMAND"])
	}
}

// With no package_remove template, the install template is derived by
// replacing the install verb.
func TestPackageRemoveDerivedFromInstall(t *testing.T) {
	if got := packageRemoveTemplate(&config.AgentContract{Package: "pi install --no-approve {source}"}); got != "pi remove --no-approve {source}" {
		t.Errorf("derived remove = %q", got)
	}
	// An explicit template wins.
	if got := packageRemoveTemplate(&config.AgentContract{
		Package:       "pi install {source}",
		PackageRemove: "pi uninstall {source}",
	}); got != "pi uninstall {source}" {
		t.Errorf("explicit remove = %q", got)
	}
	// No install template means no derived remove.
	if got := packageRemoveTemplate(&config.AgentContract{}); got != "" {
		t.Errorf("empty contract derived %q, want empty", got)
	}
	// No install verb means no derivation.
	if got := packageRemoveTemplate(&config.AgentContract{Package: "mycli add {source}"}); got != "" {
		t.Errorf("non-install verb derived %q, want empty", got)
	}
}

// The wildcard target resolves through the machine's default agent.
func TestPackageEnvWildcardUsesDefaultAgent(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi":    {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{Package: "pi install {source}"}},
		"codex": {Name: "codex", Kind: config.KindAgent, Agent: &config.AgentContract{Package: "codex plugin install {source}"}},
	}}
	m := config.Machine{Components: []string{"pi", "codex"}, DefaultAgent: "codex"}
	c := &config.Component{Name: "pkg", Kind: config.KindPackage, Source: "a/b", Targets: config.TargetAllAgents}

	env := map[string]string{}
	applyPackageEnv(env, d, m, c, "install")
	if env["STRATUM_COMPONENT_AGENT_COMMAND"] != "codex plugin install a/b" {
		t.Errorf("command = %q, want the default agent's", env["STRATUM_COMPONENT_AGENT_COMMAND"])
	}
}

// A machine with several agents and no default cannot install a package
// into "the agent" - it must name one.
func TestPackageEnvWildcardWithoutDefaultFails(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi":    {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{Package: "pi install {source}"}},
		"codex": {Name: "codex", Kind: config.KindAgent, Agent: &config.AgentContract{Package: "codex plugin install {source}"}},
	}}
	m := config.Machine{Components: []string{"pi", "codex"}}
	c := &config.Component{Name: "pkg", Kind: config.KindPackage, Source: "a/b", Targets: config.TargetAllAgents}

	env := map[string]string{}
	applyPackageEnv(env, d, m, c, "install")
	if _, ok := env["STRATUM_COMPONENT_AGENT_COMMAND"]; ok {
		t.Errorf("command must be unset when the target is ambiguous, got %q", env["STRATUM_COMPONENT_AGENT_COMMAND"])
	}
}

// An agent with no package template cannot host a package component.
func TestPackageEnvAgentWithoutTemplate(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{}},
	}}
	m := config.Machine{Components: []string{"pi"}}
	c := &config.Component{Name: "pkg", Kind: config.KindPackage, Source: "a/b", Targets: "pi"}

	env := map[string]string{}
	applyPackageEnv(env, d, m, c, "install")
	if _, ok := env["STRATUM_COMPONENT_AGENT_COMMAND"]; ok {
		t.Errorf("command must be unset when the agent has no template, got %q", env["STRATUM_COMPONENT_AGENT_COMMAND"])
	}
}
