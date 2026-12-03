// The run flow: make sure the origin exists, then walk the ordered steps
// and run each one on the machine.

package apply

import (
	"fmt"
	"strings"

	"stratum/internal/config"
	"stratum/internal/plan"
)

func applyMachine(d *config.Doc, name string, m config.Machine, steps []plan.Step, opts Options) error {
	// Resolve components in plan order. This is pure config work, so it can
	// happen before the origin is touched.
	var comps []*config.Component
	for _, s := range steps {
		if s.Kind != plan.KindComponent {
			continue
		}
		if opts.Component != "" && s.Target != opts.Component {
			continue
		}
		c := d.Components[s.Target]
		if c == nil {
			return fmt.Errorf("component %q is not loaded", s.Target)
		}
		comps = append(comps, c)
	}

	// Preflight: prove every credential this machine needs resolves BEFORE
	// the origin creates anything. A dead key must fail here, not after a
	// machine exists and half the components have run.
	if err := preflight(d, name, m, comps); err != nil {
		return err
	}

	// Origin first.
	if err := ensureOrigin(d, name, m); err != nil {
		return err
	}

	mc, err := newCtx(d, name, m)
	if err != nil {
		return err
	}

	runID, err := randomID()
	if err != nil {
		return err
	}
	runDir := "/tmp/stratum-" + runID
	secretsDir := runDir + "/secrets"
	// The scratch dir holds staged secrets; remove it when apply ends, on
	// every path, success or failure.
	defer func() {
		if err := mc.scratchCleanup(runDir); err != nil {
			fmt.Printf("[warn] could not remove scratch %s: %v\n", runDir, err)
		}
	}()

	if err := stageSecrets(mc, comps, secretsDir, runDir); err != nil {
		return err
	}
	if err := applySecretEnv(mc, secretsDir); err != nil {
		return err
	}
	for _, c := range comps {
		if err := applyComponent(mc, c, runDir, secretsDir); err != nil {
			return fmt.Errorf("component %s: %w", c.Name, err)
		}
	}
	for _, s := range steps {
		if s.Kind == plan.KindClient {
			if err := applyClient(mc, s.Target, runDir); err != nil {
				return fmt.Errorf("client %s: %w", s.Target, err)
			}
		}
	}
	fmt.Printf("[ok] machine %s applied\n", name)
	return nil
}

// ensureOrigin makes sure the machine exists on its origin.
func ensureOrigin(d *config.Doc, name string, m config.Machine) error {
	if m.Origin == nil {
		return nil // ssh/address machines are assumed reachable
	}
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return fmt.Errorf("origin %q is not declared in config.toml [origins]", *m.Origin)
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	for _, verb := range []string{"exists", "exec", "push"} {
		if !hasVerb(plugin.Verbs, verb) {
			return fmt.Errorf("origin %s (%s) does not support the %q verb apply needs", *m.Origin, inst.Type, verb)
		}
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return err
	}
	env, err := originEnv(d, *m.Origin, inst, m)
	if err != nil {
		return err
	}

	_, code, err := runCapture(script, []string{"exists", name}, env)
	if err != nil {
		return fmt.Errorf("origin exists: %w", err)
	}
	if code == 0 {
		fmt.Printf("[ok] origin has machine %s\n", name)
		return nil
	}
	if code != 1 {
		return fmt.Errorf("origin exists returned exit %d", code)
	}
	if !hasVerb(plugin.Verbs, "create") {
		return fmt.Errorf("origin %s (%s) cannot create machines (no create verb)", *m.Origin, inst.Type)
	}

	args := []string{"create", name}
	merged := config.MergeOriginSettings(inst, m.OriginSettings)
	for _, k := range []string{"template", "snapshot", "auto_suspend", "vcpus", "mem_mib"} {
		if v, ok := merged[k]; ok {
			args = append(args, "--"+strings.ReplaceAll(k, "_", "-"), v)
		}
	}
	args = append(args, "--meta", "stratum="+name)
	if _, code, err := runCapture(script, args, env); err != nil {
		return fmt.Errorf("origin create: %w", err)
	} else if code != 0 {
		return fmt.Errorf("origin create exited %d", code)
	}
	fmt.Printf("[ok] created machine %s on origin %s\n", name, inst.Type)
	return nil
}

// stageSecrets pushes file bindings and writes exec.env for env bindings.
