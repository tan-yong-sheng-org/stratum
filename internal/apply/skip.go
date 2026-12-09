// Skip decisions: when a component's install step can be skipped because
// the machine already has exactly what the config asks for.
//
// The rule is deliberately narrow. Skipping is only safe when the applied
// record proves the component is already in the declared state:
//
//   - the lockfile has a record for it (it was applied at least once),
//   - the record's kind is the same kind (a component that became a
//     different kind of thing must re-run),
//   - the record's config hash matches the hash of the config as it is
//     NOW, and that hash is non-empty (an empty hash is "unknown", and
//     unknown is never "unchanged"),
//   - the record's install code hash matches the digest of the code
//     `stratum apply` runs for it, and that digest is non-empty. The
//     config hash says what the component was told to do; the code hash
//     says what the kit does. A kit release that fixes a component's
//     install script changes no config, so without this the fix would
//     never reach the hosts.
//
// The rule is about the INSTALL step only. A component's update code has
// its own digest, tracked separately, and a change to it is carried by
// `stratum update` - not by re-running the install, which would install
// the component again rather than upgrade it.
//
// Two cases bypass the check entirely:
//
//   - an explicit `--component` names the component; an operator who asks
//     for one component by name wants it run, not reasoned about,
//   - `--force` re-runs everything.
//
// And two kinds always run. `configure` and `sync` are convergence steps:
// their whole job is to make the host match the config right now, they are
// cheap, and a host someone edited behind stratum's back is repaired by
// re-running them. Skipping them would turn `apply` into "install what is
// missing", which it is not.

package apply

import (
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// shouldSkip reports whether a component's install step may be skipped.
//
// merged is the component's merged configuration (what the install script
// would receive). hash is lockfile.ConfigHash(merged); it is passed in
// rather than recomputed so the caller hashes once.
//
// installCodeHash is the digest of the code `stratum apply` runs for the
// component. It is passed in for the same reason.
func shouldSkip(c *config.Component, rec *lockfile.Record, hash, installCodeHash string, explicit, force bool) bool {
	return skipComponent(c, rec, hash, func() string { return installCodeHash }, explicit, force)
}

// skipComponent is shouldSkip with the code digest behind a function, so a
// caller can ask for the digest only when the decision actually needs it.
//
// The digest is not free: it reads the component's scripts, and for a sync
// component with a local archive it reads the whole tree. A no-op apply
// used to pay that for every component it then skipped. The checks that
// do not need the digest come first, and only the last one asks.
func skipComponent(c *config.Component, rec *lockfile.Record, hash string, installCodeHash func() string, explicit, force bool) bool {
	if force || explicit {
		return false
	}
	// Convergence steps always run: they enforce state, they do not
	// merely install it.
	if c.Kind == config.KindConfigure || c.Kind == config.KindSync {
		return false
	}
	if rec == nil {
		return false
	}
	if rec.Kind != c.Kind {
		return false
	}
	// An empty record hash means the hash could not be computed when the
	// component was applied. "Unknown" must never read as "unchanged".
	if rec.ConfigHash == "" || hash == "" {
		return false
	}
	if rec.ConfigHash != hash {
		return false
	}
	// The install code digest is compared only when there is a digest to
	// compare. Every kind that reaches this point installs code of its
	// own - an install script, a recipe, or a container image - so an
	// empty digest here means the code could not be read, which is
	// unknown, and unknown never reads as "the host is up to date". A
	// component with no install code of its own is either a kind that
	// always runs (configure) or one whose apply fails before a record
	// exists, so it never reaches this comparison.
	if rec.InstallCodeHash == "" {
		return false
	}
	digest := installCodeHash()
	if digest == "" {
		return false
	}
	return rec.InstallCodeHash == digest
}

// skipped reports whether the component's install step can be skipped this
// run, and is the one place the pure shouldSkip rule is applied to a live
// run: the current merged config is hashed here, and the previous record is
// read from the lockfile the run is building on.
//
// opts.Component is treated as explicit: naming a component asks for it to
// run, so `apply --component pi` always installs pi even when the lockfile
// says it is unchanged. That is the partial-operation semantic operators
// expect from the flag.
func skipped(mc *ctx, lock *lockfile.Lock, c *config.Component, opts Options, installCodeHash func() string) bool {
	merged, err := componentConfig(mc.d, mc.m, c)
	if err != nil {
		// Without a merged config there is no hash, and "no hash" is
		// not "unchanged".
		return false
	}
	var prev *lockfile.Record
	if rec, ok := lock.Components[c.Name]; ok {
		prev = &rec
	}
	return skipComponent(c, prev, lockfile.ConfigHash(merged),
		installCodeHash, opts.Component != "", opts.Force)
}
