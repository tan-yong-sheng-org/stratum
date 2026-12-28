// Preflight: prove every credential a machine needs resolves BEFORE the
// origin creates anything.
//
// Without this, a dead key is discovered mid-flight: the origin creates the
// machine, some components install, and only then does a secret lookup fail.
// The machine exists, half-configured, and the operator has to delete it by
// hand. Preflight moves that failure to before the first remote call.

package apply

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// preflight checks, for one machine, that every secret its components and
// secret_env need resolves, and that its origin instance carries the
// credentials its plugin declares. It returns every problem it finds, so one
// run names them all instead of stopping at the first.
//
// It never prints a secret value: resolveSecret is used only for its error,
// and the origin check looks at key PRESENCE, not content.
func preflight(d *config.Doc, name string, m config.Machine, comps []*config.Component) error {
	var problems []string

	// Component secret bindings and secret_env both resolve through the same
	// registry, so check the union once.
	seen := map[string]bool{}
	for _, c := range comps {
		for secret := range c.SecretBindings {
			if !seen[secret] {
				seen[secret] = true
				if err := preflightSecret(d, secret); err != nil {
					problems = append(problems, fmt.Sprintf("component secret %s: %v", secret, err))
				}
			}
		}
	}
	for _, secret := range m.Secrets {
		if !seen[secret] {
			seen[secret] = true
			if err := preflightSecret(d, secret); err != nil {
				problems = append(problems, fmt.Sprintf("machine secret %s: %v", secret, err))
			}
		}
	}
	for envName, secret := range m.SecretEnv {
		if !seen[secret] {
			seen[secret] = true
			if err := preflightSecret(d, secret); err != nil {
				problems = append(problems, fmt.Sprintf("secret_env %s -> %s: %v", envName, secret, err))
			}
		}
	}

	if err := preflightOrigin(d, name, m); err != nil {
		problems = append(problems, err.Error())
	}

	if len(problems) > 0 {
		return fmt.Errorf("machine %s preflight failed:\n  %s", name, strings.Join(problems, "\n  "))
	}
	return nil
}

// preflightSecret resolves one secret and rejects a template placeholder.
// The value is used only for the placeholder check and is never printed.
func preflightSecret(d *config.Doc, name string) error {
	v, err := resolveSecret(d, name)
	if err != nil {
		return err
	}
	if IsPlaceholder(v) {
		return fmt.Errorf("secret %q is still the template placeholder, not a real credential (config dir: %s)", name, d.Dir)
	}
	return nil
}

// preflightOrigin checks that the origin instance a machine uses carries the
// credentials its plugin declares in [auth].keys.
//
// A machine with no origin (ssh/address) has no plugin credentials to check:
// it is reached with the operator's own ssh setup, which apply cannot verify
// without connecting, and connecting is exactly what preflight exists to
// avoid doing too early.
func preflightOrigin(d *config.Doc, name string, m config.Machine) error {
	if m.Origin == nil {
		return nil
	}
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return fmt.Errorf("origin %q is not declared in config.toml [origins]", *m.Origin)
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil || plugin.Auth == nil {
		return nil // the plugin declares no auth keys
	}

	auth, err := loadAuth(d.Dir)
	if err != nil {
		return fmt.Errorf("cannot read auth.json for origin %s: %w", *m.Origin, err)
	}
	creds, ok := auth.Origins[*m.Origin]
	if !ok {
		creds = map[string]any{}
	}

	var missing []string
	var placeholders []string
	for _, key := range plugin.Auth.Keys {
		v, present := creds[key]
		s, isString := v.(string)
		switch {
		case !present || !isString || strings.TrimSpace(s) == "":
			missing = append(missing, key)
		case IsPlaceholder(s):
			placeholders = append(placeholders, key)
		}
	}
	if len(missing) > 0 {
		hint := ""
		if plugin.Auth.SignupURL != "" {
			hint = fmt.Sprintf("; get credentials at %s", plugin.Auth.SignupURL)
		}
		return fmt.Errorf("origin %s (%s) is missing credential(s) %s in auth.json origins.%s%s",
			*m.Origin, inst.Type, strings.Join(missing, ", "), *m.Origin, hint)
	}
	if len(placeholders) > 0 {
		return fmt.Errorf("origin %s (%s) credential(s) %s in auth.json origins.%s are still the template placeholder, not real credentials (config dir: %s)",
			*m.Origin, inst.Type, strings.Join(placeholders, ", "), *m.Origin, d.Dir)
	}
	return nil
}
