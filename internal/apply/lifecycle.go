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
	"io"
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

	// Writer receives the progress lines. nil means os.Stdout. A caller that
	// speaks a protocol on stdout passes its own writer, so the lines do not
	// corrupt the stream.
	Writer io.Writer

	// stdin answers the stop confirmation; nil means os.Stdin. Tests inject
	// answers here so the prompt is exercised without a terminal.
	stdin io.Reader
}

// Start powers on existing machines.
func Start(d *config.Doc, opts LifecycleOptions) error { return lifecycle(d, opts, "start") }

// Stop powers off machines. It asks first: this is the verb that can take
// the machine you are typing on out from under you.
func Stop(d *config.Doc, opts LifecycleOptions) error { return lifecycle(d, opts, "stop") }

func lifecycle(d *config.Doc, opts LifecycleOptions, verb string) error {
	w := opts.Writer
	if w == nil {
		w = os.Stdout
	}

	machines, err := lifecycleMachines(d, opts)
	if err != nil {
		return err
	}

	// Resolve every machine before changing anything. A config problem on
	// the last machine must not leave the first ones started or stopped.
	targets, skipped, err := lifecycleTargets(d, opts, machines, verb)
	if err != nil {
		return err
	}
	for _, s := range skipped {
		fmt.Fprintf(w, "[skip] %s: origin %s (%s) has no %s verb\n", s.name, s.instance, s.typ, verb)
	}

	if verb == "stop" && !opts.Yes {
		fmt.Fprintf(w, "Stop %d machine(s)? [y/N] ", len(targets))
		stdin := opts.stdin
		if stdin == nil {
			stdin = os.Stdin
		}
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return fmt.Errorf("stop cancelled")
		}
		answer := strings.ToLower(strings.TrimSpace(line))
		if answer != "y" && answer != "yes" {
			return fmt.Errorf("stop cancelled")
		}
	}

	// Prove every machine exists before asking the account to change any
	// power state: a create is apply's job, not start's, and a later
	// failure must not leave earlier machines half-changed. Exit 1 is the
	// adapter saying "absent"; any other failure means the check could not
	// be made, and guessing "absent" would point at apply wrongly.
	for _, t := range targets {
		out, code, err := runCapture(t.script, []string{"exists", t.name}, t.env)
		if err != nil {
			return fmt.Errorf("%s: origin exists: %w", t.name, err)
		}
		switch code {
		case 0:
		case 1:
			return fmt.Errorf("machine %q does not exist on origin %s; run stratum apply first", t.name, t.instance)
		default:
			// The origin's own words are error text, so every value from
			// its environment is replaced in them. The scrub comes before
			// the trim: a value at the edge of the message would not match
			// once the space around it was gone.
			return fmt.Errorf("%s: origin exists exited %d: %s", t.name, code,
				strings.TrimSpace(originScrubSet(d, t.env).scrub(out, true)))
		}
	}

	for _, t := range targets {
		out, code, err := runCapture(t.script, []string{verb, t.name}, t.env)
		if err != nil {
			return fmt.Errorf("%s: origin %s: %w", t.name, verb, err)
		}
		countInstanceVerb(d, t.instance, verb)
		if code != 0 {
			return fmt.Errorf("%s: origin %s exited %d: %s", t.name, verb, code,
				strings.TrimSpace(originScrubSet(d, t.env).scrub(out, true)))
		}
		fmt.Fprintf(w, "[ok] %s: %s on origin %s (%s)\n", t.name, verb, t.instance, t.typ)
	}

	if len(skipped) > 0 {
		fmt.Fprintf(w, "%d machine(s) %s, %d skipped.\n", len(targets), verb, len(skipped))
	} else {
		fmt.Fprintf(w, "%d machine(s) %s.\n", len(targets), verb)
	}
	return nil
}

// lifecycleTarget is one machine start/stop will act on, resolved before
// anything runs so the fleet is never left half-changed by a config error.
type lifecycleTarget struct {
	name     string
	instance string
	typ      string
	script   string
	env      map[string]string
}

// lifecycleSkip is a machine --all passes over because its origin does not
// declare the verb.
type lifecycleSkip struct {
	name     string
	instance string
	typ      string
}

func lifecycleTargets(d *config.Doc, opts LifecycleOptions, machines []string, verb string) ([]lifecycleTarget, []lifecycleSkip, error) {
	targets := make([]lifecycleTarget, 0, len(machines))
	var skipped []lifecycleSkip
	for _, name := range machines {
		m, ok := d.Config.Machines[name]
		if !ok {
			return nil, nil, fmt.Errorf("no machine named %q", name)
		}
		if m.Origin == nil {
			return nil, nil, fmt.Errorf("machine %q has no origin; stratum cannot %s it", name, verb)
		}
		instance := *m.Origin
		inst, ok := d.Config.Origins[instance]
		if !ok {
			return nil, nil, fmt.Errorf("origin %q is not declared in config.toml [origins]", instance)
		}
		plugin := d.Origins[inst.Type]
		if plugin == nil {
			return nil, nil, fmt.Errorf("origin plugin %q is not loaded", inst.Type)
		}
		if !hasVerb(plugin.Verbs, verb) {
			// --all skips what the account cannot do; naming one machine
			// explicitly is a request the origin cannot serve, so it fails.
			if opts.Host != "" {
				return nil, nil, fmt.Errorf("origin %s (%s) does not support the %q verb", instance, inst.Type, verb)
			}
			skipped = append(skipped, lifecycleSkip{name: name, instance: instance, typ: inst.Type})
			continue
		}
		script, err := originScript(d, inst.Type)
		if err != nil {
			return nil, nil, err
		}
		env, err := originEnv(d, instance, inst, m)
		if err != nil {
			return nil, nil, err
		}
		targets = append(targets, lifecycleTarget{name: name, instance: instance, typ: inst.Type, script: script, env: env})
	}
	return targets, skipped, nil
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
