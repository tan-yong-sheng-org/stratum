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
//   - the record's code hash matches the digest of the kit's code for it,
//     and that digest is non-empty. The config hash says what the component
//     was told to do; the code hash says what the kit does. A kit release
//     that fixes a component's script changes no config, so without this
//     the fix would never reach the hosts.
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
// codeHash is the digest of the kit's code for the component: its declared
// version and the content of the scripts the kit runs. It is passed in for
// the same reason.
func shouldSkip(c *config.Component, rec *lockfile.Record, hash, codeHash string, explicit, force bool) bool {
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
	// The same rule for the code digest: a record written before this
	// field existed, or one written when the digest could not be
	// computed, must not read as "the host is up to date".
	if rec.CodeHash == "" || codeHash == "" {
		return false
	}
	return rec.CodeHash == codeHash
}
