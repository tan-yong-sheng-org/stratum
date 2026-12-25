// Running one component: merge its settings, build the remote script,
// push it and run it.

package apply

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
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

	env := componentEnv(mc.d, merged, map[string]string{"STRATUM_SECRETS_DIR": secretsDir})
	// A component that invalidates another one tells the kit whether it
	// changed anything, by writing the marker file the kit names here.
	if len(c.Invalidates) > 0 {
		env[changeMarkerEnv] = changeMarkerPath(runDir, c.Name)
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

// componentEnv is the environment every component script runs with: the
// merged config as STRATUM_COMPONENT_*, the targeted agents' MCP templates,
// and whatever the caller adds on top (STRATUM_SECRETS_DIR on install,
// STRATUM_PURGE on uninstall). Install and uninstall share it so a script
// reads the same configuration on the way out as it did on the way in.
func componentEnv(d *config.Doc, merged map[string]any, extras map[string]string) map[string]string {
	env := map[string]string{}
	for k, v := range merged {
		env["STRATUM_COMPONENT_"+envKey(k)] = envValue(v)
	}
	applyAgentMCPEnv(env, d, merged)
	applyAgentPathsEnv(env, d, merged)
	for k, v := range extras {
		env[k] = v
	}
	return env
}

// agentMCP is one targeted agent's MCP command templates, as the component
// script receives them.
type agentMCP struct {
	Name string `json:"name"`
	CLI  string `json:"cli"`
	Add  string `json:"add,omitempty"`
	// CommandAdd is the agent's stdio add template: the one that takes a
	// command to start the server, not a URL. An agent may declare both
	// shapes; a component asks for the one it needs.
	CommandAdd string `json:"command_add,omitempty"`
	Remove     string `json:"remove,omitempty"`
	Login      string `json:"login,omitempty"`
	List       string `json:"list,omitempty"`
}

// applyAgentMCPEnv passes the MCP command templates of every agent this
// component targets, as JSON in STRATUM_COMPONENT_AGENT_MCP.
//
// The templates are the agent's own vocabulary - `pi mcp add`, `codex mcp
// add`, and whatever a plugin declares - so the component script never names
// an agent and never learns a config format. An agent with no templates is
// omitted: it declared the capability but not how to act on it, and the
// script reports that rather than guessing.
func applyAgentMCPEnv(env map[string]string, d *config.Doc, merged map[string]any) {
	names, _ := merged["agents"].([]string)
	clis, _ := merged["agent_clis"].([]string)
	var out []agentMCP
	for i, name := range names {
		c := d.Components[name]
		if c == nil || c.Agent == nil {
			continue
		}
		a := c.Agent
		if a.MCPAdd == "" && a.MCPAddCommand == "" {
			continue
		}
		cli := name
		if i < len(clis) {
			cli = clis[i]
		}
		out = append(out, agentMCP{
			Name:       name,
			CLI:        cli,
			Add:        a.MCPAdd,
			CommandAdd: a.MCPAddCommand,
			Remove:     a.MCPRemove,
			Login:      a.MCPLogin,
			List:       a.MCPList,
		})
	}
	if len(out) == 0 {
		return
	}
	data, err := json.Marshal(out)
	if err != nil {
		return
	}
	env["STRATUM_COMPONENT_AGENT_MCP"] = string(data)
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
	if target == nil {
		return "", fmt.Errorf("package target %q names neither an agent component key nor the CLI name of an agent installed on this machine", agentName)
	}
	if target.Agent == nil {
		return "", fmt.Errorf("package target %q is an agent component with no [agent] contract", agentName)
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

// componentConfig returns the merged configuration for one component on one
// machine. The merge itself lives in the config package, so the installer,
// the plan and the drift check all see the same result.
func componentConfig(d *config.Doc, m config.Machine, c *config.Component) (map[string]any, error) {
	return d.ComponentConfig(m, c)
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
	sb.WriteString("cd " + shellQuote(compDir) + "\n")
	sb.WriteString("if [ -f " + shellQuote(secretsDir+"/exec.env") + " ]; then . " + shellQuote(secretsDir+"/exec.env") + "; fi\n")
	sb.WriteString("bash " + shellQuote(c.Install))
	if c.InstallVersion != "" {
		sb.WriteString(" " + shellQuote(c.InstallVersion))
	}
	sb.WriteString("\n")
	return sb.String()
}

func pushComponent(mc *ctx, c *config.Component, remoteDir string) error {
	localDir := mc.d.PluginDir("components", c.Key())
	if err := mc.mkdir([]string{remoteDir}); err != nil {
		return err
	}
	// Every FILE is pushed, including the ones in subdirectories. A
	// manifest may name a script in a subdirectory (`scripts/setup.sh`), and
	// that script runs from the component directory on the host, so its
	// subdirectory has to exist there too. Skipping directories would leave
	// the declared script behind and the install would fail on the host.
	files, err := collectFiles(localDir)
	if err != nil {
		return err
	}
	// The paths come back under the RESOLVED root, because a symlinked
	// component directory is resolved before the walk. The relative path
	// is taken against the same root, or a symlinked root would push
	// every file under a name the host does not expect.
	root, err := filepath.EvalSymlinks(localDir)
	if err != nil {
		return fmt.Errorf("component directory %s cannot be read: %w", localDir, err)
	}
	for _, f := range files {
		rel, err := filepath.Rel(root, f)
		if err != nil {
			return err
		}
		remote := remoteDir + "/" + filepath.ToSlash(rel)
		if dir := filepath.ToSlash(filepath.Dir(rel)); dir != "." {
			if err := mc.mkdir([]string{remoteDir + "/" + dir}); err != nil {
				return err
			}
		}
		if err := mc.push(f, remote); err != nil {
			return fmt.Errorf("push %s: %w", rel, err)
		}
	}
	// Restore the executable bits the origin's file API dropped.
	//
	// An origin's files endpoint uploads content, not mode, so a pushed
	// script lands non-executable. The kit always invokes the entry script
	// through `bash`, so install and uninstall still work - but a script
	// that calls a sibling directly (`exec "$(dirname "$0")/install.sh"`)
	// fails with permission denied. Chmod the local script names back to
	// executable on the target so a component's own internal calls behave
	// the same on every origin.
	return mc.chmodExecutables(remoteDir, files, root)
}

// collectFiles lists every regular file under dir, recursively.
//
// The paths are returned in a stable order so a push is deterministic and
// a failure is reproducible.
//
// A symlink to a regular file is listed under its own path, so the origin
// pushes the CONTENT it points at. The digest of a component's code reads
// through symlinks too, so the host ends up with the bytes the digest
// covers. A symlink to anything else - a directory, a device - is an
// error rather than a skip: the kit cannot reproduce it on the host, and
// skipping it silently would leave the host running different code than
// the digest describes.
//
// The ROOT is resolved before the walk. A component directory can itself
// be a symlink - a kit checked out next to the real one, a component
// shared from another tree - and WalkDir does not follow a symlinked
// root, so the walk would report the link and nothing under it. The
// strictness above applies to the files INSIDE the tree, not to the tree
// itself.
func collectFiles(dir string) ([]string, error) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, fmt.Errorf("component directory %s cannot be read: %w", dir, err)
	}
	// The root has to be a DIRECTORY. A regular file at the component root
	// would be collected as the single entry "." and pushed to remoteDir/.,
	// which fails on the remote side instead of being rejected here.
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("component directory %s cannot be read: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("component path %s is not a directory", dir)
	}
	var out []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type().IsRegular() {
			out = append(out, path)
			return nil
		}
		if d.Type()&fs.ModeSymlink == 0 {
			return fmt.Errorf("component file %s is not a regular file", path)
		}
		// A symlink is pushed by its path, and the origin reads the file
		// at that path - so the content that lands is the content the
		// link points at. That is only true when the target is a regular
		// file.
		target, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("component symlink %s cannot be read: %w", path, err)
		}
		if !target.Mode().IsRegular() {
			// Report the LINK, not its target. An absolute target would
			// put a private local filesystem path into the error text.
			return fmt.Errorf("component symlink %s points at a target that is not a regular file",
				path)
		}
		out = append(out, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// chmodExecutables marks the pushed shell scripts executable on the target.
func (c *ctx) chmodExecutables(remoteDir string, files []string, localDir string) error {
	cmd := chmodExecutablesCommand(remoteDir, files, localDir)
	if cmd == "" {
		return nil
	}
	return c.exec(cmd, nil)
}

// chmodExecutablesCommand builds the chmod command for the shell scripts
// among the pushed files. It returns "" when there is nothing to chmod.
//
// The files are the paths that were pushed, absolute on this machine. A
// script in a subdirectory is pushed too, so it needs its executable bit
// back as well; the chmod path keeps the subdirectory, because that is
// where the file landed.
func chmodExecutablesCommand(remoteDir string, files []string, localDir string) string {
	var names []string
	for _, f := range files {
		if !strings.HasSuffix(f, ".sh") {
			continue
		}
		rel, err := filepath.Rel(localDir, f)
		if err != nil {
			continue
		}
		names = append(names, filepath.ToSlash(rel))
	}
	if len(names) == 0 {
		return ""
	}
	args := make([]string, 0, len(names))
	for _, n := range names {
		args = append(args, shellQuote(remoteDir+"/"+n))
	}
	return "chmod +x " + strings.Join(args, " ")
}

// resolveSecret resolves a [secrets] registry entry to its value.
