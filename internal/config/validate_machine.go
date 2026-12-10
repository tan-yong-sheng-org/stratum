package config

import (
	"fmt"
	"strings"
)

// machineRefs checks the machines in the fleet against each other.
//
// A machine names an origin, agents, components and clients, and every one
// of those has to exist. The names that become files on disk are checked
// for the collisions a case-insensitive filesystem would cause, and the
// ones the create guard parses are checked for the shapes it cannot read.
func (d *Doc) machineRefs() []Problem {
	var problems []Problem

	cfg := d.Config

	registered := map[string]bool{}
	for name := range cfg.Secrets {
		registered[name] = true
	}

	seenMachines := map[string]string{}
	for _, name := range sortedKeys(cfg.Machines) {
		m := cfg.Machines[name]
		at := "machines." + name

		// The create guard parses an origin's list output by its first
		// character: a leading [ or { is read as JSON. A machine name
		// starting with either would be invisible to the guard (or
		// impersonate another machine), so it is rejected here rather
		// than discovered as a paid duplicate.
		if strings.HasPrefix(name, "[") || strings.HasPrefix(name, "{") {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s: machine name %q starts with %q, which the create guard's list parser treats as JSON; rename it", at, name, name[:1])})
		}
		// A machine name becomes a file name under client-links/<client>/
		// (the link record, its hash and its marker), so a name with a
		// path separator would write outside the record directory. The
		// client unlink scripts already refuse such names; the config
		// refuses them up front.
		if !plainKeyName(name) {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s: machine name %q is not a plain file name; client link records are files named after machines", at, name)})
		}

		lower := strings.ToLower(name)
		if other, dup := seenMachines[lower]; dup {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s: machine name %q differs from %q only in case; client link records are files named after machines and would collide", at, name, other)})
		} else {
			seenMachines[lower] = name
		}

		switch {
		case m.Origin == nil && m.Address == "":
			problems = append(problems, Problem{"config.toml", at + " has neither origin nor address"})
		case m.Origin != nil && m.Address != "":
			problems = append(problems, Problem{"config.toml", at + " sets both origin and address; pick one"})
		case m.Origin != nil:
			if _, ok := cfg.Origins[*m.Origin]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.origin = %q is not an origin instance", at, *m.Origin)})
			}
		}

		if len(m.OriginSettings) > 0 && m.Origin == nil {
			problems = append(problems, Problem{"config.toml",
				at + ".origin_settings needs origin; a machine reached by address has no adapter to receive them"})
		}

		for _, comp := range m.Components {
			c, ok := d.Components[comp]
			if !ok {
				continue
			}
			// runtime is overloaded: a component names the engine it runs
			// in, a machine names the engine the host has. When both name
			// one and they differ, plan would print a step the host
			// cannot run and apply would fail on it, so the mismatch is
			// refused here instead. A component that runs bare is fine on
			// any host, and an unspecified runtime on either side says
			// nothing to compare.
			if m.Runtime == "" || c.Runtime == m.Runtime {
				continue
			}
			if c.Runtime != "podman" && c.Runtime != "docker" {
				continue
			}
			problems = append(problems, Problem{"config.toml", fmt.Sprintf(
				"%s.runtime = %q but component %q requires %q", at, m.Runtime, comp, c.Runtime)})
		}

		for _, comp := range m.Components {
			if _, ok := d.Components[comp]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.components has %q but components/%s/component.toml does not exist", at, comp, comp)})
			}
		}

		for _, secret := range m.Secrets {
			if !registered[secret] {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.secrets lists %q which is not in [secrets]", at, secret)})
			}
		}

		// A machine's default_agent must name an agent the machine
		// actually installs. Otherwise the preference silently points at
		// nothing.
		//
		// The name may be the component's key ("pi", "user/pi") or the
		// agent's CLI name ("pi"). A namespaced user plugin keeps the
		// agent's identity - its CLI name - so default_agent = "pi" still
		// names it.
		if m.DefaultAgent != "" {
			// The name may be the component's key ("pi", "user/pi") or the
			// agent's CLI name ("pi"). A namespaced user plugin keeps the
			// agent's identity - its CLI name - so default_agent = "pi"
			// still names it.
			//
			// The CLI name is checked first: it is the agent's identity,
			// and a component key that happens to collide with it (the
			// built-in "pi" when the machine installs "user/pi") must not
			// shadow the check.
			if !d.hasAgentByCLIName(m, m.DefaultAgent) {
				c, ok := d.Components[m.DefaultAgent]
				switch {
				case !ok:
					problems = append(problems, Problem{"config.toml",
						fmt.Sprintf("%s.default_agent = %q does not name an agent on this machine", at, m.DefaultAgent)})
				case c.Kind != KindAgent:
					problems = append(problems, Problem{"config.toml",
						fmt.Sprintf("%s.default_agent = %q is a %q component, not an agent", at, m.DefaultAgent, c.Kind)})
				case !contains(m.Components, m.DefaultAgent):
					problems = append(problems, Problem{"config.toml",
						fmt.Sprintf("%s.default_agent = %q but that agent is not in %s.components", at, m.DefaultAgent, at)})
				}
			}
		}

		for _, envName := range sortedKeys(m.SecretEnv) {
			secretName := m.SecretEnv[envName]
			if !validEnvName(envName) {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.secret_env key %q is not a valid environment variable name", at, envName)})
			}
			if !registered[secretName] {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.secret_env.%s references %q which is not in [secrets]", at, envName, secretName)})
			}
		}

		// A variable the operator wants a systemd service to see must be
		// a real variable name, and the machine must actually have its
		// value. A name with no value would leave the service running
		// without it, silently.
		for _, envName := range m.SystemdEnv {
			if !validEnvName(envName) {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.systemd_env names %q which is not a valid environment variable name", at, envName)})
				continue
			}
			if _, ok := m.SecretEnv[envName]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.systemd_env names %q but the machine has no value for it; declare it in secret_env", at, envName)})
			}
		}

		for _, unit := range m.ServiceUnits {
			if !ValidSystemdUnitName(unit) {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.service_units names %q which is not a plain systemd unit name", at, unit)})
			}
		}

		for _, client := range m.Clients {
			if _, ok := d.Clients[client]; !ok {
				problems = append(problems, Problem{"config.toml",
					fmt.Sprintf("%s.clients has %q but clients/%s/client.toml does not exist", at, client, client)})
			}
		}

		for _, compName := range sortedKeys(m.Overrides) {
			keys := m.Overrides[compName]
			// A name is either a component or a client; both allow overrides.
			if comp, ok := d.Components[compName]; ok {
				// A name can be both a component and a client (t3 is);
				// the override table feeds both, so a key is valid when
				// either side declares it in per_machine.
				client, hasClient := d.Clients[compName]
				for _, key := range sortedKeys(keys) {
					if contains(comp.PerMachine, key) {
						continue
					}
					if hasClient && contains(client.PerMachine, key) {
						continue
					}
					problems = append(problems, Problem{"config.toml",
						fmt.Sprintf("%s.overrides.%s.%s is not in that component's per_machine list", at, compName, key)})
				}
				continue
			}
			if client, ok := d.Clients[compName]; ok {
				for _, key := range sortedKeys(keys) {
					if !contains(client.PerMachine, key) {
						problems = append(problems, Problem{"config.toml",
							fmt.Sprintf("%s.overrides.%s.%s is not in that client's per_machine list", at, compName, key)})
					}
				}
				continue
			}
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("%s.overrides.%s does not name a known component or client", at, compName)})
		}
	}

	return problems
}
