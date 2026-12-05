// Running one component: merge its settings, build the remote script,
// push it and run it.

package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"stratum/internal/config"
)

func applyComponent(mc *ctx, c *config.Component, runDir, secretsDir string) error {
	switch c.Kind {
	case config.KindSync:
		return applySync(mc, c, runDir)
	}
	runtime := c.Runtime
	if runtime == "" {
		runtime = mc.m.Runtime
	}
	if runtime == "" {
		runtime = mc.d.Config.Kit.DefaultRuntime
	}
	if runtime == "podman" || runtime == "docker" {
		return applyContainer(mc, c, runtime)
	}
	if runtime != "bare" {
		return fmt.Errorf("runtime %q is not supported by apply", runtime)
	}
	if c.Install == "" {
		return fmt.Errorf("component has no install script")
	}

	merged, err := componentConfig(mc.d, mc.m, c)
	if err != nil {
		return err
	}

	compDir := runDir + "/components/" + c.Name
	if err := pushComponent(mc, c, compDir); err != nil {
		return err
	}

	env := map[string]string{"STRATUM_SECRETS_DIR": secretsDir}
	for k, v := range merged {
		env["STRATUM_COMPONENT_"+envKey(k)] = envValue(v)
	}
	// A package's source is not a [config] key, so it would not reach the
	// script through the merge above. Pass it explicitly: the script installs
	// exactly this spec and nothing else.
	if c.Kind == config.KindPackage && c.Source != "" {
		applyPackageEnv(env, mc.d, mc.m, c, "install")
	}
	script := buildRemoteScript(compDir, c, secretsDir)
	if err := mc.exec(script, env); err != nil {
		return fmt.Errorf("install.sh: %w", err)
	}
	if c.Kind == config.KindPackage {
		fmt.Printf("[ok] package %s installed via %s\n", c.Name, c.Targets)
	} else {
		fmt.Printf("[ok] component %s installed\n", c.Name)
	}
	return nil
}

// packageCommand resolves the command that installs a package, from the
// target agent's contract.
//
// The target may be the wildcard, in which case the machine's default agent
// answers. With no default and several agents, the caller gets an error
// rather than a guess: installing into the wrong agent is worse than not
// installing.
//
// `verb` selects which template is used: "install" or "remove".
func packageCommand(d *config.Doc, m config.Machine, c *config.Component, verb string) (string, error) {
	agentName, err := packageTarget(d, m, c)
	if err != nil {
		return "", err
	}
	if agentName == "" {
		return "", nil
	}
	target := d.Components[agentName]
	if target == nil || target.Agent == nil {
		return "", fmt.Errorf("package target %q is not an agent component", agentName)
	}

	template := target.Agent.Package
	if verb == "remove" {
		template = packageRemoveTemplate(target.Agent)
	}
	if template == "" {
		return "", fmt.Errorf("agent %q has no %s template", agentName, verb)
	}
	return strings.ReplaceAll(template, "{source}", c.Source), nil
}

// packageRemoveTemplate picks the agent's removal template, deriving one
// from the install template when the agent does not declare a separate one.
//
// The derivation covers the common shape `cli install [flags] {source}` ->
// `cli remove [flags] {source}`. An agent whose verbs do not match must
// declare `package_remove`.
func packageRemoveTemplate(a *config.AgentContract) string {
	if a.PackageRemove != "" {
		return a.PackageRemove
	}
	if a.Package == "" {
		return ""
	}
	fields := strings.Fields(a.Package)
	if len(fields) < 2 {
		return ""
	}
	// Replace the first occurrence of "install" with "remove". The verb is
	// almost always the second word, right after the executable.
	for i, f := range fields {
		if f == "install" {
			fields[i] = "remove"
			return strings.Join(fields, " ")
		}
	}
	return ""
}

// packageAgentCLI returns the executable name of the agent a package
// targets, so a script can check that the agent is installed.
func packageAgentCLI(d *config.Doc, m config.Machine, c *config.Component) string {
	agentName, err := packageTarget(d, m, c)
	if err != nil || agentName == "" {
		return ""
	}
	target := d.Components[agentName]
	if target == nil {
		return ""
	}
	return target.Agent.EffectiveCLI(target.Name)
}

// applyPackageEnv fills the package environment for a component, for
// install, update and delete alike. verb is "install" or "remove".
func applyPackageEnv(env map[string]string, d *config.Doc, m config.Machine, c *config.Component, verb string) {
	env["STRATUM_COMPONENT_SOURCE"] = c.Source
	cmd, err := packageCommand(d, m, c, verb)
	if err != nil {
		// A package with no resolvable agent command cannot run; leaving the
		// variable unset makes the script fail loudly rather than guessing.
		return
	}
	if cmd != "" {
		env["STRATUM_COMPONENT_AGENT_COMMAND"] = cmd
		env["STRATUM_COMPONENT_AGENT_CLI"] = packageAgentCLI(d, m, c)
	}
}

// packageTarget resolves which agent a package component installs into.
func packageTarget(d *config.Doc, m config.Machine, c *config.Component) (string, error) {
	if c.Targets == config.TargetAllAgents {
		return d.ResolveAgent(m, "")
	}
	targets, err := d.ResolveTargets(c, m)
	if err != nil {
		return "", err
	}
	if len(targets) == 0 {
		return "", fmt.Errorf("package component %q has no target agent", c.Name)
	}
	return targets[0], nil
}

// componentConfig merges manifest [config], components/<name>/config.toml
// [config], and machine overrides (per_machine keys only).
//
// The `agents` key is expanded against the agent-kind components installed on
// this machine when it contains the wildcard "*". That is what lets one
// configure component serve a fleet whose machines carry different agent
// sets: the component names the wildcard once, and the kit resolves it per
// machine. Every other key is passed through untouched.
func componentConfig(d *config.Doc, m config.Machine, c *config.Component) (map[string]any, error) {
	merged := map[string]any{}
	for k, v := range c.Config {
		merged[k] = v
	}

	path := filepath.Join(d.PluginDir("components", c.Name), "config.toml")
	if _, err := os.Stat(path); err == nil {
		var overlay struct {
			Config map[string]any `toml:"config"`
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if err := toml.Unmarshal(data, &overlay); err != nil {
			return nil, fmt.Errorf("components/%s/config.toml: %w", c.Name, err)
		}
		for k, v := range overlay.Config {
			merged[k] = v
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	for k, v := range m.Overrides[c.Name] {
		if !contains(c.PerMachine, k) {
			continue
		}
		merged[k] = v
	}

	if list, ok := merged["agents"].([]any); ok {
		names := d.ExpandAgentList(stringList(list), m)
		merged["agents"] = names
		// The agent names are component names; a script that has to run the
		// agent's own CLI needs the executable name, which the contract
		// declares and which may differ from the component name.
		merged["agent_clis"] = agentCLIs(d, names)
	}
	return merged, nil
}

// agentCLIs returns the executable name of each named agent, in order.
// An agent with no contract falls back to its component name, which is the
// common case.
func agentCLIs(d *config.Doc, names []string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		c := d.Components[name]
		if c == nil || c.Agent == nil {
			out = append(out, name)
			continue
		}
		out = append(out, c.Agent.EffectiveCLI(name))
	}
	return out
}

// stringList converts a TOML array value to []string, dropping non-strings.
func stringList(items []any) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func buildRemoteScript(compDir string, c *config.Component, secretsDir string) string {
	var sb strings.Builder
	sb.WriteString("set -e\n")
	sb.WriteString("export PATH=\"$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH\"\n")
	sb.WriteString("cd '" + compDir + "'\n")
	sb.WriteString("if [ -f '" + secretsDir + "/exec.env' ]; then . '" + secretsDir + "/exec.env'; fi\n")
	sb.WriteString("bash '" + c.Install + "'")
	if c.InstallVersion != "" {
		sb.WriteString(" '" + c.InstallVersion + "'")
	}
	sb.WriteString("\n")
	return sb.String()
}

func pushComponent(mc *ctx, c *config.Component, remoteDir string) error {
	localDir := mc.d.PluginDir("components", c.Name)
	entries, err := os.ReadDir(localDir)
	if err != nil {
		return err
	}
	if err := mc.mkdir([]string{remoteDir}); err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := mc.push(filepath.Join(localDir, e.Name()), remoteDir+"/"+e.Name()); err != nil {
			return fmt.Errorf("push %s: %w", e.Name(), err)
		}
	}
	return nil
}

// resolveSecret resolves a [secrets] registry entry to its value.
