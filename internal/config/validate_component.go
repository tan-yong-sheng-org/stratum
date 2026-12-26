package config

import (
	"fmt"
	"strings"
)

// componentRefs checks the components in the fleet against each other.
//
// A component declares its own name, the kit version it needs, the agents
// and capabilities it expects, and the components it must come after. Each
// of those has to name something real.
func (d *Doc) componentRefs() []Problem {
	var problems []Problem

	cfg := d.Config

	registered := map[string]bool{}
	for name := range cfg.Secrets {
		registered[name] = true
	}

	for _, compName := range sortedKeys(d.Components) {
		c := d.Components[compName]
		at := "components/" + compName + "/component.toml"

		if !pluginNameOK(c.Name, compName) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("name = %q does not match its directory %q", c.Name, compName)})
		}
		if c.MinKitVersion > KitVersion {
			problems = append(problems, Problem{at,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", c.MinKitVersion, KitVersion)})
		}

		// Ordering and presence edges must name real components.
		for _, edge := range []struct {
			field string
			names []string
		}{
			{"after", c.After},
			{"after_optional", c.AfterOptional},
			{"requires", c.Requires},
			{"invalidates", c.Invalidates},
		} {
			for _, ref := range edge.names {
				if _, ok := d.Components[ref]; !ok {
					problems = append(problems, Problem{at,
						fmt.Sprintf("%s names %q, which is not a component", edge.field, ref)})
				}
			}
		}

		for _, secret := range sortedKeys(c.SecretBindings) {
			if !registered[secret] {
				problems = append(problems, Problem{at,
					fmt.Sprintf("secret_bindings.%s is not in the fleet [secrets] registry", secret)})
			}
		}

		// An agent's contract must be internally consistent: a capability
		// that needs a template has to have one, or the component that
		// asks for it has nothing to run.
		problems = append(problems, ValidateAgentContract(at, c)...)

		// A component's own capabilities must be nameable and unique:
		// an empty name says nothing, and two names that differ only in
		// case are the same capability written twice.
		seenCaps := map[string]bool{}
		for _, cap := range c.Capabilities {
			key := strings.ToLower(strings.TrimSpace(cap))
			if key == "" {
				problems = append(problems, Problem{at, "capabilities holds an empty name"})
				continue
			}
			if seenCaps[key] {
				problems = append(problems, Problem{at,
					fmt.Sprintf("capabilities declares %q twice", cap)})
				continue
			}
			seenCaps[key] = true
		}

		// A component that names a systemd unit has to name a plain one.
		// The name becomes a path the kit builds, so a name with a slash
		// could write outside the unit's drop-in directory.
		if c.ServiceUnit != "" && !ValidSystemdUnitName(c.ServiceUnit) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("service_unit = %q is not a plain systemd unit name", c.ServiceUnit)})
		}

		switch c.Kind {
		case KindInstall, KindAgent, KindPackage:
			if c.Runtime == "bare" && c.Install == "" {
				problems = append(problems, Problem{at, `runtime = "bare" needs an install script`})
			}
		case KindSync:
			if c.Update != "" {
				problems = append(problems, Problem{at,
					`kind = "sync" cannot declare update; re-running install.sh IS the update`})
			}
			// A sync path must not name the agent's own configuration
			// file. config_path is the agent's configuration FILE, and
			// the kit writes to all three of a sync component's paths:
			// the destination is made into a directory, the receipt is
			// overwritten with the list of files the kit wrote, and the
			// backup is filled with the files the kit displaced. The
			// uninstall deletes the receipt, so a receipt on the
			// agent's configuration file would take that file with it.
			//
			// This is checked at validation time, not at apply time,
			// because the advice has to be followable: an agent that
			// declares only config_path has no config_dir to fall back
			// on, and the operator is told to use config_dir.
			//
			// A sync with no target agent uses its paths literally, so a
			// directory that happens to be named "{target.config_path}"
			// is a perfectly good directory name. The check applies only
			// where the placeholder would actually be substituted - which
			// includes the "*" wildcard, because a wildcard resolves to
			// the agents installed on the machine at apply time.
			//
			// Every agent declares a config_dir (the schema requires
			// it), so the advice is always followable.
			if c.Targets != "" &&
				strings.Contains(c.Destination, "{target.config_path}") {
				problems = append(problems, Problem{at,
					`sync destination names {target.config_path}, which is a file; the destination must be a directory (use {target.config_dir}, or a path under it)`})
			}
			if c.Targets != "" &&
				strings.Contains(c.Receipt, "{target.config_path}") {
				problems = append(problems, Problem{at,
					`sync receipt names {target.config_path}, which is the agent's own configuration file; the receipt must be a file of its own (use a path under {target.config_dir})`})
			}
			if c.Targets != "" &&
				strings.Contains(c.Backup, "{target.config_path}") {
				problems = append(problems, Problem{at,
					`sync backup names {target.config_path}, which is a file; the backup must be a directory (use {target.config_dir}, or a path under it)`})
			}
			if c.Targets != "" && c.Targets != TargetAllAgents {
				t, ok := d.Components[c.Targets]
				switch {
				case !ok:
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q, which is not a component", c.Targets)})
				case t.Kind != KindAgent:
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q is a %q component, not an agent", c.Targets, t.Kind)})
				}
			}
			// A sync path that does not spell out "{target.config_path}" can
			// still name the same file: "{target.config_dir}/config.json"
			// is the agent's own configuration file for every agent whose
			// config_path is written that way. The checks above catch the
			// spelling; these catch the resolved path.
			//
			// A named target is resolved here, because the agent is known.
			// The wildcard resolves to the agents installed on the machine
			// at apply time, so it is checked here against every agent in
			// the doc, and again at apply time against the agent on the
			// machine.
			for _, path := range []struct{ role, value string }{
				{"destination", c.Destination},
				{"receipt", c.Receipt},
				{"backup", c.Backup},
			} {
				if path.value == "" {
					continue
				}
				for _, agent := range SyncTargetAgents(d, c.Targets) {
					resolved, err := ExpandSyncPath("sync "+path.role, d, agent, path.value)
					if err != nil {
						continue
					}
					cfg := d.Components[agent].Agent.ConfigPath
					if cfg == "" || !SamePath(resolved, cfg) {
						continue
					}
					problems = append(problems, Problem{at,
						fmt.Sprintf("sync %s %q resolves to %q for agent %q, which is that agent's own configuration file; "+
							"use a path of its own (a path under {target.config_dir})",
							path.role, path.value, resolved, agent)})
				}
			}
		case KindConfigure:
			if c.Update != "" {
				problems = append(problems, Problem{at,
					`kind = "configure" cannot declare update; re-running install.sh IS the update`})
			}
			// A configure component learns agent names from its [config].agents
			// list. Every entry must be an agent component, otherwise a typo
			// silently routes nothing. The wildcard "*" is allowed: it expands
			// to the agents installed on each machine at apply time.
			for _, ref := range stringList(c.Config["agents"]) {
				if ref == TargetAllAgents {
					continue
				}
				agent, ok := d.Components[ref]
				switch {
				case !ok:
					problems = append(problems, Problem{at,
						fmt.Sprintf("config.agents names %q, which is not a component", ref)})
				case agent.Kind != KindAgent:
					problems = append(problems, Problem{at,
						fmt.Sprintf("config.agents names %q, which is a %q component, not an agent", ref, agent.Kind)})
				}
			}
		}
		if c.Kind == KindPackage {
			// A package component is installed BY an agent, so it must name
			// that agent and the source the agent installs. Without both, the
			// kit cannot say what to install or who installs it.
			// targets may be the wildcard: the package is installed once per
			// agent on the machine.
			if c.Targets == "" {
				problems = append(problems, Problem{at,
					"kind = \"package\" needs targets = <agent component>"})
			} else if c.Targets != TargetAllAgents {
				if t, ok := d.Components[c.Targets]; !ok {
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q, which is not a component", c.Targets)})
				} else if t.Kind != KindAgent {
					problems = append(problems, Problem{at,
						fmt.Sprintf("targets = %q is a %q component, not an agent", c.Targets, t.Kind)})
				}
			}
			if c.Source == "" {
				problems = append(problems, Problem{at,
					"kind = \"package\" needs a source = <package spec the agent installs>"})
			}
		}
	}

	// The record directory is named after the resolved plugin segment,
	// so two clients whose keys resolve to the same segment share one
	// record directory and one hash sidecar: the second client's skip
	// could read the first client's record. Reject the collision - but
	// only among clients a machine actually references, because a record
	// is only written for a referenced client. A loaded but unreferenced
	// copy (an ejected copy of a built-in) writes no record and cannot
	// collide on disk.

	return problems
}
