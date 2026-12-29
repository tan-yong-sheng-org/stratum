// The run flow: make sure the origin exists, then walk the ordered steps
// and run each one on the machine.

package apply

import (
	"fmt"
	"os"

	"github.com/tan-yong-sheng/stratum/internal/config"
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

// stageSecrets pushes file bindings and writes exec.env for env bindings.
