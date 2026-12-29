// The apply record: what a machine actually runs, and what is still
// owed when a run fails.

package apply

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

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
