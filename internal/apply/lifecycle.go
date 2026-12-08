// Start and stop are the origin's lifecycle verbs, exposed through the kit.
//
// They never create and never delete: a missing machine is an error pointing
// at apply, so "start" cannot silently provision something the operator did
// not ask for. That keeps the verbs cheap and unsurprising: the account's
// power state is the only thing they change.

package apply

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// LifecycleOptions narrows a start or stop run.
type LifecycleOptions struct {
	Host string // one machine by name
	All  bool   // every machine the config declares
	Yes  bool   // skip the stop confirmation
}

// Start powers on existing machines.
func Start(d *config.Doc, opts LifecycleOptions) error { return lifecycle(d, opts, "start") }

// Stop powers off machines. It asks first: this is the verb that can take
// the machine you are typing on out from under you.
func Stop(d *config.Doc, opts LifecycleOptions) error { return lifecycle(d, opts, "stop") }

func lifecycle(d *config.Doc, opts LifecycleOptions, verb string) error {
	machines, err := lifecycleMachines(d, opts)
	if err != nil {
		return err
	}

	if verb == "stop" && !opts.Yes {
		fmt.Printf("Stop %d machine(s)? [y/N] ", len(machines))
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return fmt.Errorf("stop cancelled")
		}
		answer := strings.ToLower(strings.TrimSpace(line))
		if answer != "y" && answer != "yes" {
			return fmt.Errorf("stop cancelled")
		}
	}

	ran, skipped := 0, 0
	for _, name := range machines {
		m, ok := d.Config.Machines[name]
		if !ok {
			return fmt.Errorf("no machine named %q", name)
		}
		if m.Origin == nil {
			return fmt.Errorf("machine %q has no origin; stratum cannot %s it", name, verb)
		}
		instance := *m.Origin
		inst, ok := d.Config.Origins[instance]
		if !ok {
			return fmt.Errorf("origin %q is not declared in config.toml [origins]", instance)
		}
		plugin := d.Origins[inst.Type]
		if plugin == nil {
			return fmt.Errorf("origin plugin %q is not loaded", inst.Type)
		}
		if !hasVerb(plugin.Verbs, verb) {
			// --all skips what the account cannot do; naming one machine
			// explicitly is a request the origin cannot serve, so it fails.
			if opts.Host != "" {
				return fmt.Errorf("origin %s (%s) does not support the %q verb", instance, inst.Type, verb)
			}
			fmt.Printf("[skip] %s: origin %s (%s) has no %s verb\n", name, instance, inst.Type, verb)
			skipped++
			continue
		}
		script, err := originScript(d, inst.Type)
		if err != nil {
			return err
		}
		env, err := originEnv(d, instance, inst, m)
		if err != nil {
			return err
		}

		// Prove the machine exists before asking the account to change its
		// power state: a create is apply's job, not start's.
		if _, code, err := runCapture(script, []string{"exists", name}, env); err != nil {
			return fmt.Errorf("%s: origin exists: %w", name, err)
		} else if code != 0 {
			return fmt.Errorf("machine %q does not exist on origin %s; run stratum apply first", name, instance)
		}

		out, code, err := runCapture(script, []string{verb, name}, env)
		if err != nil {
			return fmt.Errorf("%s: origin %s: %w", name, verb, err)
		}
		if code != 0 {
			return fmt.Errorf("%s: origin %s exited %d: %s", name, verb, code, strings.TrimSpace(out))
		}
		fmt.Printf("[ok] %s: %s on origin %s (%s)\n", name, verb, instance, inst.Type)
		ran++
	}

	if skipped > 0 {
		fmt.Printf("%d machine(s) %s, %d skipped.\n", ran, verb, skipped)
	} else {
		fmt.Printf("%d machine(s) %s.\n", ran, verb)
	}
	return nil
}

func lifecycleMachines(d *config.Doc, opts LifecycleOptions) ([]string, error) {
	switch {
	case opts.Host != "" && opts.All:
		return nil, fmt.Errorf("--host and --all are mutually exclusive")
	case opts.Host != "":
		if _, ok := d.Config.Machines[opts.Host]; !ok {
			return nil, fmt.Errorf("no machine named %q", opts.Host)
		}
		return []string{opts.Host}, nil
	case opts.All:
		names := make([]string, 0, len(d.Config.Machines))
		for name := range d.Config.Machines {
			names = append(names, name)
		}
		sort.Strings(names)
		return names, nil
	default:
		return nil, fmt.Errorf("needs --host NAME or --all")
	}
}
