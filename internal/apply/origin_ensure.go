// Origin setup for the apply flow: make sure the machine exists on
// its origin before any step runs against it.

package apply

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
)

// ensureOrigin makes sure the machine exists on its origin. It reports
// whether this call created the machine, which is the signal that the host
// is new and any previous apply record no longer describes it.
//
// A create that the provider refused because of a cooldown returns a
// *cooldownErr, not a plain error: the apply loop must be able to tell a
// deferral from a hard failure without reading the message text, or one
// cooling-down sandbox aborts the whole fleet.
func ensureOrigin(d *config.Doc, name string, m config.Machine, opts Options) (bool, error) {
	if m.Origin == nil {
		return false, nil // ssh/address machines are assumed reachable
	}
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return false, fmt.Errorf("origin %q is not declared in config.toml [origins]", *m.Origin)
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return false, fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	for _, verb := range []string{"exists", "exec", "push"} {
		if !hasVerb(plugin.Verbs, verb) {
			return false, fmt.Errorf("origin %s (%s) does not support the %q verb apply needs", *m.Origin, inst.Type, verb)
		}
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return false, err
	}
	env, err := originEnv(d, *m.Origin, inst, m)
	if err != nil {
		return false, err
	}

	_, code, err := runCapture(script, []string{"exists", name}, env)
	if err != nil {
		return false, fmt.Errorf("origin exists: %w", err)
	}
	if code == 0 {
		fmt.Printf("[ok] origin has machine %s\n", name)
		return false, nil
	}
	if code != 1 {
		return false, fmt.Errorf("origin exists returned exit %d", code)
	}
	if !hasVerb(plugin.Verbs, "create") {
		return false, fmt.Errorf("origin %s (%s) cannot create machines (no create verb)", *m.Origin, inst.Type)
	}
	// A provider cooldown recorded earlier is a create that cannot succeed
	// yet. Say so instead of sending it. Both scopes count: a locked
	// account refuses every create on the origin, and a machine that is
	// asleep refuses its own create.
	if c, at, ok := activeCooldown(d, *m.Origin, time.Now()); ok {
		return false, errors.New(cooldownMessage(d, *m.Origin, at, c.Reason))
	}
	if c, at, ok := cooldownstate.ActiveMachine(d.Dir, name, time.Now()); ok {
		return false, errors.New(machineCooldownMessage(d, name, at, c.Reason))
	}
	// The guard and the create must be atomic against another apply
	// process. The identity lock is exclusive per origin instance and
	// machine name; the provider gate below is only a pacing semaphore,
	// so it cannot serialize two applies for the same machine. Holding
	// the identity lock from the exists re-check through the create
	// means a second apply blocks, then re-lists and sees the machine
	// this one just made.
	identity, err := acquireIdentity(d, *m.Origin, name)
	if err != nil {
		return false, err
	}
	defer identity.release()

	// Re-check under the lock: another apply may have created the
	// machine while this one waited for the slot.
	_, code, err = runCapture(script, []string{"exists", name}, env)
	if err != nil {
		return false, fmt.Errorf("origin exists: %w", err)
	}
	if code == 0 {
		fmt.Printf("[ok] origin has machine %s\n", name)
		return false, nil
	}
	if code != 1 {
		return false, fmt.Errorf("origin exists returned exit %d", code)
	}

	// The create guard (ADR-011). "exists <name> says no" also means
	// "this origin holds a machine under a different name". Creating here
	// would make a second paid machine and orphan the first. Guarded
	// before the create, on owned origins only, and before the provider
	// gate so a slow inventory call does not hold a pacing slot other
	// origins need. The identity lock above already serializes this
	// machine against a concurrent apply, so the guard does not need
	// the gate's protection.
	if err := guardCreate(d, *m.Origin, m, name, opts.AllowUnlisted); err != nil {
		return false, err
	}

	// Quota preflight (issue #87): refuse before create when the account
	// is at its machine limit. Typed so the apply loop defers this
	// machine and continues with the fleet. An origin without the
	// usage verb skips this, exactly like the guard's list check.
	if hasVerb(plugin.Verbs, "usage") {
		if err := checkQuota(d, *m.Origin, inst.Type, script, env, name); err != nil {
			return false, err
		}
	}

	gate, err := acquireCreate(d, inst.Type)
	if err != nil {
		return false, err
	}

	args := []string{"create", name}
	merged := config.MergeOriginSettings(inst, m.OriginSettings)
	for _, k := range []string{"template", "snapshot", "auto_suspend", "vcpus", "mem_mib"} {
		if v, ok := merged[k]; ok {
			args = append(args, "--"+strings.ReplaceAll(k, "_", "-"), v)
		}
	}
	args = append(args, "--meta", "stratum="+name)
	// Installs run after the slot is released.
	out, code, err := runCapture(script, args, env)
	gate.release()
	if err != nil {
		return false, fmt.Errorf("origin create: %w", err)
	}
	// The origin was asked to create, so the create is counted even when the
	// provider refused it: the call reached the provider and was metered.
	countInstanceVerb(d, originInstance(d, m), "create")
	if code != 0 {
		detail := lastLine(out)
		if at, scope, ok := cooldownWakeTime(out, time.Now()); ok {
			// The reason is the provider's own wording, not the kit's
			// marker line: the operator wants to read what the
			// provider said, not the kit's summary of it.
			reason := cooldownReason(out)
			if reason == "" {
				reason = lastLine(out)
			}
			// The record lands at the scope the provider named. A
			// machine-scoped cooldown must not be written as an
			// account-wide lock: that would refuse creation for
			// every other machine on the origin and tell doctor the
			// whole account is locked.
			var rerr error
			if scope == "machine" {
				rerr = recordMachineCooldown(d, name, reason, at)
			} else {
				rerr = recordCooldown(d, *m.Origin, reason, at)
			}
			if rerr != nil {
				fmt.Printf("[warn] could not record cooldown: %v\n", rerr)
			}
			// A typed error, so the apply loop defers this machine
			// instead of aborting the fleet. The message is the one
			// the operator reads; the fields are what the loop needs.
			return false, &cooldownErr{
				Machine:  name,
				Instance: *m.Origin,
				Scope:    scope,
				What:     "create",
				RetryAt:  at,
				Reason:   reason,
			}
		}
		if detail != "" {
			return false, fmt.Errorf("origin create exited %d: %s", code, detail)
		}
		return false, fmt.Errorf("origin create exited %d", code)
	}
	clearCooldown(d, *m.Origin)
	cooldownstate.ClearMachine(d.Dir, name)
	fmt.Printf("[ok] created machine %s on origin %s\n", name, inst.Type)
	return true, nil
}
