// The run flow: make sure the origin exists, then walk the ordered steps
// and run each one on the machine.

package apply

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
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

	// Origin first. A create means the host the steps below run against is
	// brand new, which invalidates the previous apply record.
	created, err := ensureOrigin(d, name, m, opts)
	if err != nil {
		return err
	}
	if created {
		// A recreated machine is a new host: every recorded link
		// describes the host that is gone, so no record may keep apply
		// from linking again. This runs before any step that can fail,
		// so a later failure still leaves every record invalidated. The
		// records themselves survive as recovery data for a link whose
		// unlink failed on the old host.
		if err := invalidateClientLinks(d, name); err != nil {
			return err
		}
	}

	mc, err := newCtx(d, name, m)
	if err != nil {
		return err
	}
	mc.linking = opts.linking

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
	// The lockfile is the record of what was actually applied. It is loaded
	// before the run so a failed apply leaves the previous record intact,
	// and updated only after the run succeeds. A create is the exception:
	// the record belongs to the old host and is cleared before anything runs.
	lock, err := prepareLock(mc.d, name, mc.m, created)
	if err != nil {
		return err
	}

	// The client link records are handled here, after the lockfile reset
	// and before anything links. A created machine is a new host, and
	// its records were already invalidated when the create was seen (so
	// that a later failure cannot leave a link that would be skipped):
	// the records stay as recovery data, only their hash sidecars are
	// gone. Only the retry signal needs handling here, and it is dropped
	// because invalidating every record covers the sweep it asked for.
	//
	// A pending sweep from an earlier delete still runs: it clears the
	// records of clients whose unlink did not fail, and keeps the ones
	// whose unlink did (their records are the recovery data for a link
	// that may still be live).
	//
	// It runs after prepareLock on purpose: a failed sweep must not
	// leave the previous host's lockfile in place, or the retry would
	// report every component as installed on a host that never saw
	// them.
	//
	// A pending sweep remembers the clients whose records must survive
	// (a client whose unlink failed still holds a live link), so its
	// keep list is loaded and passed to the sweep below.
	keep, err := pendingSweepKeep(d, name)
	if err != nil {
		return err
	}
	// The marker and its contents are two different facts: a failed
	// sweep with nothing to preserve writes an empty marker, and that
	// still means a sweep is owed. The retry is driven by the marker's
	// presence, not by the keep list it carries.
	pending := false
	if _, err := os.Lstat(sweepPendingPath(d, name)); err == nil {
		pending = true
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check sweep-pending marker: %w", err)
	}
	if created {
		// The records were already invalidated when the create was
		// seen (invalidateClientLinks, before any step that can fail),
		// and their recovery data stays on disk. Only the retry signal
		// is dropped: invalidating every record covers the sweep the
		// marker asked for, so a later pending sweep would delete the
		// records this path just preserved.
		if err := clearSweepPending(d, name); err != nil {
			return err
		}
	} else if pending {
		if err := sweepClientRecords(d, name, keep...); err != nil {
			return err
		}
	}

	for _, c := range comps {
		// The code digests are captured BEFORE the component runs, so the
		// lockfile records the code this run selected, not whatever the
		// kit happens to hold when the record is written.
		//
		// They are captured LAZILY: the skip decision only needs the
		// install digest, and only when the record's config hash already
		// matches. A no-op apply used to read and hash every component's
		// scripts - and for a sync component with a local archive, its
		// whole tree - only to skip it. The digest is computed here, at
		// the moment the run needs it, and before the component runs, so
		// the two properties hold at once.
		var installHash string
		var captured bool
		// captureInstall records the digest of the install code this run
		// selected. It is called before the component runs, so a kit that
		// changes mid-run is not recorded as code the host received.
		//
		// It is only called when the run needs it: the skip decision asks
		// for it only after the record's config hash already matches, and
		// a component that will run asks for it on the way in. A no-op
		// apply therefore hashes nothing for the components it skips.
		captureInstall := func() string {
			if !captured {
				installHash = mc.d.InstallCodeHash(c)
				captured = true
			}
			return installHash
		}
		if skipped(mc, lock, c, opts, captureInstall) {
			fmt.Printf("[skip] component %s unchanged since last apply\n", c.Name)
			continue
		}
		// A component that invalidates another one has to say whether it
		// actually changed anything. The marker is cleared before the
		// component runs and written by the component itself when it
		// changed something, so a no-op run invalidates nothing.
		if len(c.Invalidates) > 0 {
			if err := clearChangeMarker(mc, runDir, c.Name); err != nil {
				return fmt.Errorf("component %s: %w", c.Name, err)
			}
		}
		// The component is about to run, so the digest is captured NOW,
		// before it does. A kit that changes while the component runs must
		// not be recorded as the code the host received.
		captureInstall()
		if err := applyComponent(mc, c, runDir, secretsDir); err != nil {
			return fmt.Errorf("component %s: %w", c.Name, err)
		}
		// The component is recorded as applied only after the invalidation
		// it caused has succeeded. A failed restart that had already been
		// recorded would make the next apply skip this component and never
		// retry the restart, leaving the daemon stale for good.
		if len(c.Invalidates) > 0 {
			changed := changedSinceLastApply(mc, runDir, c.Name)
			if err := invalidate(mc, c, changed, runDir, lock); err != nil {
				// The component's own change landed but the invalidation
				// it caused did not. The next apply has to re-run the
				// component and retry the restart, so its record cannot
				// read as "unchanged" any more.
				//
				// The record is KEPT, and only the install digest is
				// cleared. Dropping the record would throw away the
				// update digest the host last ran: the retry would then
				// look like a first apply and seed the CURRENT update
				// digest, claiming the host runs update code that never
				// ran and hiding the update that is still owed.
				markInvalidationOwed(lock, c.Name)
				if err := lock.Save(mc.d.Dir); err != nil {
					fmt.Printf("[warn] could not record the failed invalidation of %s: %v\n", c.Name, err)
				}
				return fmt.Errorf("component %s: %w", c.Name, err)
			}
		}
		recordApplied(mc, lock, c, captureInstall())
	}
	// The systemd environment is wired in after the components run, so the
	// units the drop-ins name exist by then. It runs before the lockfile
	// is written: a failed wiring must not be recorded as an applied
	// machine, so the next apply retries it.
	if err := applySystemdEnv(mc, comps, runDir); err != nil {
		return fmt.Errorf("systemd environment: %w", err)
	}
	// The lockfile is written as soon as the components are done, before
	// the clients run. A client link is a separate concern from what is on
	// the host: if the link fails, the components ARE installed, and a
	// lockfile that denied that would be wrong. A component failure above
	// returns before this point, so the lockfile never claims a component
	// that did not install.
	if err := lock.Save(mc.d.Dir); err != nil {
		return fmt.Errorf("write lockfile: %w", err)
	}
	for _, s := range steps {
		if s.Kind == plan.KindClient {
			if err := applyClient(mc, s.Target, runDir, opts.Force); err != nil {
				return fmt.Errorf("client %s: %w", s.Target, err)
			}
		}
	}
	fmt.Printf("[ok] machine %s applied\n", name)
	return nil
}

// recordApplied writes one component's applied state into the lockfile.
//
// The config hash covers the component's MERGED configuration - the
// per-machine settings merged with the component's own - because that is
// what the install script actually saw. A secret value is not part of it:
// a rotated secret must not look like config drift, and a secret must
// never reach a file.
//
// The install code hash is the digest of the code `stratum apply` runs, so
// it is recorded here. The UPDATE code hash is not simply the current one:
// apply did not run the update script, so recording the current update
// digest would claim the host runs update code it never ran. The prior
// update digest is carried over instead, and it is `stratum update` that
// replaces it - when the update actually succeeds.
//
// The hashes are the ones captured before the component ran, so a kit that
// changes while a component runs does not get recorded as code the host
// received.
//
// That difference matters when both scripts change. The drift check
// reports the install side first and asks for `stratum apply`; apply runs
// the install and would then have recorded the NEW update digest too, so
// the update that still has to run would look done. Carrying the old
// digest over keeps the update owed.
func recordApplied(mc *ctx, lock *lockfile.Lock, c *config.Component, installCodeHash string) {
	merged, err := componentConfig(mc.d, mc.m, c)
	// The update digest the host last actually ran.
	//
	// A component that was never applied has none, and apply installs it
	// fresh, so the host runs the kit's current code and the current
	// update digest is the honest one to record. Only that first case
	// needs the digest computed, so it is computed there and nowhere
	// else.
	//
	// A component that WAS applied keeps the digest it had. Apply did not
	// run the update script, so recording the current update digest would
	// claim the host runs update code it never ran.
	prior, applied := lock.Components[c.Name]
	priorUpdate := prior.UpdateCodeHash
	if !applied {
		priorUpdate = mc.d.UpdateCodeHash(c)
	}
	if err != nil {
		// The merged config could not be built, so there is no hash to
		// record. The component still applied; record what is known.
		lock.Set(lockfile.Record{
			Component:       c.Name,
			Kind:            c.Kind,
			Axis:            "components",
			Version:         c.InstallVersion,
			ConfigHash:      "",
			InstallCodeHash: installCodeHash,
			UpdateCodeHash:  priorUpdate,
		})
		return
	}
	version := c.InstallVersion
	if version == "" {
		version = c.Version
	}
	lock.Set(lockfile.Record{
		Component:       c.Name,
		Kind:            c.Kind,
		Axis:            "components",
		Version:         version,
		ConfigHash:      lockfile.ConfigHash(merged),
		InstallCodeHash: installCodeHash,
		UpdateCodeHash:  priorUpdate,
	})
}

// markInvalidationOwed records that a component's invalidation failed and
// has to be retried by the next apply.
//
// The record is kept and the install code digest is cleared. The install
// digest is what the skip rule reads to decide "unchanged", and an empty
// digest is "unknown", and unknown never reads as unchanged - so the next
// apply re-runs the component and retries the invalidation.
//
// The invalidation marker is set as well, so the drift report can say the
// host still needs the retry. The record alone cannot say so: its config
// hash still matches, so without the marker the machine reads as clean.
//
// The update digest is deliberately left alone. The component's own change
// landed, but the invalidation it caused did not, and the update digest
// says what update code the host last RAN. Dropping the record would lose
// that digest, and the retry would then look like a first apply: it would
// seed the CURRENT update digest and claim the host runs update code that
// never ran, hiding the update that is still owed.
func markInvalidationOwed(lock *lockfile.Lock, component string) {
	rec, ok := lock.Components[component]
	if !ok {
		// The component was never recorded, so there is nothing to
		// keep. It has no record and no skip rule to defeat.
		return
	}
	rec.InstallCodeHash = ""
	rec.InvalidationOwed = true
	// The record is written directly rather than through Set: Set stamps
	// a fresh applied_at, and that would claim the component was
	// installed just now when it was not.
	lock.Components[component] = rec
}

// prepareLock loads a machine's apply record, clearing it first when the
// origin has just created the machine.
//
// A created host is empty by definition, so nothing the previous record says
// holds on it. Left in place, the record makes skipped() report every
// component as already installed on a machine that has never seen them, and
// apply finishes having installed only the components whose config changed.
// The cleared record is written immediately, before the first component
// runs, so a failure halfway through leaves a lockfile that claims only what
// actually installed rather than one that skips the rest on the next run.
func prepareLock(d *config.Doc, name string, m config.Machine, created bool) (*lockfile.Lock, error) {
	lock, err := lockfile.Load(d.Dir, name)
	if err != nil {
		// A host the origin just created is empty by definition, so a
		// lockfile this kit cannot read has no usable record to keep. The
		// fresh lockfile below replaces it instead of leaving the new host
		// unapplyable.
		if !created || !unknownLockfileFormat(err) {
			return nil, err
		}
	}
	if created {
		lock = &lockfile.Lock{Machine: name}
	} else if lock == nil {
		lock = &lockfile.Lock{Machine: name}
	}
	lock.Machine = name
	if m.Origin != nil {
		lock.Origin = *m.Origin
	}
	lock.KitVersion = d.Config.Kit.Version
	if created {
		if err := lock.Save(d.Dir); err != nil {
			return nil, fmt.Errorf("reset lockfile after create: %w", err)
		}
	}
	return lock, nil
}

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

// stageSecrets pushes file bindings and writes exec.env for env bindings.
