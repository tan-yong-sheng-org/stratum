// Package apply executes the ordered steps plan.Build produces: it ensures the
// origin exists, stages secrets on the target, and runs each bare component's
// installer. It never prints secret values.
//
// The work is spread over files by responsibility:
//
//	apply.go      this file: the entry points
//	machine.go    the run flow over the ordered steps
//	context.go    talking to the machine (push, exec, capture)
//	component.go  running one component
//	secrets.go    staging secret values and secret_env
//	landings.go   what the kit leaves on the target, and the teardown
//	origin.go     calling an origin plugin
//	auth.go       the auth file (secret values) and its helpers
//	sync.go       kind = "sync": make a tree match a source
//	client.go     kind = "client": link a control-plane app to a host
//	container.go  container runtimes (podman, docker)
//	delete.go     tearing a machine down
package apply

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// Options narrows an apply run.
type Options struct {
	Host      string // only this machine
	Component string // only this component on each selected machine
	DryRun    bool   // print the plan, change nothing
	Force     bool   // re-run every component, even unchanged ones
	// AllowUnlisted names a machine the operator asserts is disposable.
	// The create guard (ADR-011) refuses to create while an origin holds
	// a machine the config does not name; this flag is how the operator
	// overrides that refusal, naming the machine rather than switching
	// the guard off for everything.
	AllowUnlisted []string
}

// Run applies the selected machines.
func Run(d *config.Doc, opts Options) error {
	steps, err := plan.Build(d, plan.Options{Host: opts.Host})
	if err != nil {
		return err
	}
	if opts.DryRun {
		printSteps(steps)
		return nil
	}

	var machines []string
	byMachine := map[string][]plan.Step{}
	for _, s := range steps {
		if _, ok := byMachine[s.Machine]; !ok {
			machines = append(machines, s.Machine)
		}
		byMachine[s.Machine] = append(byMachine[s.Machine], s)
	}

	for _, name := range machines {
		m := d.Config.Machines[name]
		if err := applyMachine(d, name, m, byMachine[name], opts); err != nil {
			return fmt.Errorf("machine %s: %w", name, err)
		}
	}
	return nil
}

func printSteps(steps []plan.Step) {
	for _, s := range steps {
		fmt.Printf("%-12s %-10s %-16s %s\n", s.Machine, s.Kind, s.Target, s.Detail)
	}
}
