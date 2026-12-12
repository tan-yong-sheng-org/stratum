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
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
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
	// linking collects fresh client links for the fleet batch. It is set
	// by applyMachines, not by the caller.
	linking *clientLinker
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

	return applyMachines(d, machines, byMachine, opts)
}

// applyMachines applies the selected machines in order.
//
// A machine whose origin is in a provider cooldown is DEFERRED: the
// machine is skipped, the rest of the fleet still runs, and the run
// reports what was deferred and when it may be retried. The run still
// fails, because a machine that was not applied is not a machine that was
// applied.
//
// Any other failure stops the run. That is the old behaviour and it
// stays: a config error on one machine is a fact about the whole fleet,
// and the operator needs to see it before the rest of the fleet runs.
func applyMachines(d *config.Doc, machines []string, byMachine map[string][]plan.Step, opts Options) error {
	linker := newClientLinker(d)
	opts.linking = linker
	err := applyMachinesLoop(d, machines, byMachine, opts)
	flushErr := linker.flush()
	if err != nil {
		if flushErr != nil {
			return fmt.Errorf("%v; client links: %v", err, flushErr)
		}
		return err
	}
	return flushErr
}

func applyMachinesLoop(d *config.Doc, machines []string, byMachine map[string][]plan.Step, opts Options) error {
	var deferred []string
	// locked holds the origin instances this run found locked, with the
	// wake time the provider gave. A locked account is every machine on
	// the instance, so the machines after the one that hit the lock are
	// deferred too, without a call.
	locked := map[string]time.Time{}
	for _, name := range machines {
		m := d.Config.Machines[name]
		// A machine already known to be cooling down is deferred
		// without touching the provider: the record exists so the
		// fleet does not hammer a sleeping sandbox on every run. A
		// machine with nothing to apply is not deferred: there is no
		// work for the provider to refuse.
		if len(byMachine[name]) > 0 {
			// A machine already known to be cooling down is deferred
			// without touching the provider: the record exists so the
			// fleet does not hammer a sleeping sandbox on every run. A
			// machine with nothing to apply is not deferred: there is no
			// work for the provider to refuse.
			//
			// The instance is empty in the machine-scope case: only one
			// sandbox is asleep, so the message must not tell the
			// operator the account is locked.
			if rec, at, ok := cooldownstate.ActiveMachine(d.Dir, name, time.Now()); ok {
				deferMachine(name, "", at, rec.Reason)
				deferred = append(deferred, name)
				continue
			}
			// A locked account is every machine on the instance, so the
			// instance record defers them all without a provider call.
			// Checking it only here, after the machine record, keeps the
			// per-sandbox case from being read as an account lock.
			if inst := originInstance(d, m); inst != "" {
				if at, ok := locked[inst]; ok {
					// The record was written when the lock was found,
					// so the reason is there to repeat.
					reason := ""
					if rec, _, ok := activeCooldown(d, inst, time.Now()); ok {
						reason = rec.Reason
					}
					deferMachine(name, inst, at, reason)
					deferred = append(deferred, name)
					continue
				}
				if rec, at, ok := activeCooldown(d, inst, time.Now()); ok {
					deferMachine(name, inst, at, rec.Reason)
					deferred = append(deferred, name)
					continue
				}
			}
		}
		err := applyMachine(d, name, m, byMachine[name], opts)
		if err == nil {
			// A success clears a stale record: the provider lifted the
			// cooldown early, or the machine was replaced.
			cooldownstate.ClearMachine(d.Dir, name)
			continue
		}
		if at, reason, scope, ok := asCooldown(err, time.Now()); ok {
			// The record lands at the scope the provider named: an
			// idle sandbox is one machine sleeping, a locked account
			// is every machine on the instance.
			if scope == "instance" {
				if rerr := recordCooldown(d, originInstance(d, m), reason, at); rerr != nil {
					fmt.Printf("[warn] could not record cooldown: %v\n", rerr)
				}
				locked[originInstance(d, m)] = at
				deferMachine(name, originInstance(d, m), at, reason)
			} else {
				if rerr := recordMachineCooldown(d, name, reason, at); rerr != nil {
					fmt.Printf("[warn] could not record cooldown: %v\n", rerr)
				}
				// Machine scope: the account is fine.
				deferMachine(name, "", at, reason)
			}
			deferred = append(deferred, name)
			continue
		}
		if qe, ok := asQuota(err); ok {
			// A quota refusal is a different fact from a cooldown:
			// the account is full, not paused. The machine is
			// deferred, but no cooldown record is written - the
			// next run checks quota again. The deferral is
			// reported at the end like a cooldown.
			//
			// It is NOT reported as a cooldown: there is no wake
			// time, and printing one would show the account as
			// cooling down until 0001-01-01.
			deferQuota(name, qe.Instance, qe.Error())
			deferred = append(deferred, name)
			continue
		}
		return fmt.Errorf("machine %s: %w", name, err)
	}
	if len(deferred) > 0 {
		return fmt.Errorf("%d machine(s) deferred: %s", len(deferred), strings.Join(deferred, ", "))
	}
	return nil
}

// originInstance is the origin instance a machine uses, or "" when it has
// none.
func originInstance(d *config.Doc, m config.Machine) string {
	if m.Origin == nil {
		return ""
	}
	return *m.Origin
}

func printSteps(steps []plan.Step) {
	for _, s := range steps {
		fmt.Printf("%-12s %-10s %-16s %s\n", s.Machine, s.Kind, s.Target, s.Detail)
	}
}
