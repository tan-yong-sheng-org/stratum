// Invalidation: when one component changes state another component's
// running daemon read at boot, the daemon has to be restarted to see it.
//
// The kit's component contract had no vocabulary for this. It had ordering
// edges (after, after_optional) and a presence contract (requires), but
// nothing that said "my change invalidates that component's cached state".
// The result was a fleet that reported a healthy machine as broken, or
// worse, a broken machine as healthy.
//
// The shape:
//
//   - a component declares `invalidates = ["other"]`. It is a consequence
//     edge, not a sequence edge: it does not join the ordering sort,
//     because "t3 must be restarted" says nothing about which component
//     runs first.
//   - the mutating component says whether it changed anything. A no-op
//     routing run must not bounce the T3 server, so a configure component
//     that changed nothing invalidates nothing. The kit hands the
//     component a marker file and the component writes it when it changed
//     something.
//   - the invalidated component is restarted through its own `restart`
//     script. A component with no restart script, or one that is not
//     installed on this machine, is left alone. A missing target is not an
//     error, in the same spirit as after_optional.

package apply

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// changeMarkerEnv is the env var that carries the change marker path to a
// component's script. The kit creates the file's parent directory and
// removes the file before the component runs; the component writes to it
// when it actually changed something.
const changeMarkerEnv = "STRATUM_CHANGE_MARKER"

// changeMarkerPath is the marker's path on the machine, inside the apply's
// own run directory. The marker only has to outlive one component run, so
// it does not need a home directory of its own.
func changeMarkerPath(runDir, component string) string {
	return runDir + "/changed/" + component
}

// changedMarkerEnv is the environment entry that tells a component where
// to record that it changed something.
func changedMarkerEnv(runDir, component string) string {
	return changeMarkerEnv + "=" + changeMarkerPath(runDir, component)
}

// invalidate runs the invalidation pass for one component.
//
// The mutating component has already run. changed says whether it changed
// anything. When it did not, nothing is invalidated: a no-op apply stays
// cheap and a healthy daemon is not bounced for nothing.
//
// The invalidated components are restarted in the order they are named, so
// a component that invalidates two others restarts them predictably.
//
// lock is the record of what was applied on this machine. It says which
// components stratum believes are here; a component that is not in it is
// checked with its probe before being restarted.
func invalidate(mc *ctx, c *config.Component, changed bool, runDir string, lock *lockfile.Lock) error {
	if len(c.Invalidates) == 0 || !changed {
		return nil
	}
	for _, name := range c.Invalidates {
		target := mc.d.Components[name]
		if target == nil {
			// The validator rejects an unknown name, so this can only
			// happen for a component that was removed between the
			// validate and the apply. Nothing to restart.
			continue
		}
		if target.Restart == "" {
			// The component cannot be restarted, so it cannot be
			// invalidated either. Say so rather than pretending.
			fmt.Printf("[skip] component %s invalidates %s, which has no restart script\n", c.Name, name)
			continue
		}
		if !installedHere(mc, target, lock) {
			// The component is not on this machine. Its daemon does not
			// exist, so there is no cached state to refresh, and running
			// its restart script would fail the apply over software that
			// was never installed.
			fmt.Printf("[skip] component %s invalidates %s, which is not installed here\n", c.Name, name)
			continue
		}
		if err := restartComponent(mc, target, runDir); err != nil {
			return fmt.Errorf("invalidate %s: %w", name, err)
		}
	}
	return nil
}

// installedHere reports whether a component is present on the machine.
//
// The lockfile is the kit's own record of what it applied, so it is the
// cheapest answer. A component that was installed by hand, or whose
// lockfile was lost, is not in it - and it is still there, with a daemon
// that caches state. So a component that is not in the lockfile is
// checked with its probe, the same gate `stratum update` uses.
//
// A component with no probe cannot be checked, so the lockfile is all
// there is: absent from it means absent from the machine.
func installedHere(mc *ctx, c *config.Component, lock *lockfile.Lock) bool {
	if lock != nil && lock.Has(c.Name) {
		return true
	}
	if c.Probe == "" {
		return false
	}
	ok, _, err := mc.probe(c)
	if err != nil {
		return false
	}
	return ok
}

// restartComponent runs a component's restart script on the machine.
//
// A component that is not installed on this machine is left alone: the
// invalidation is about a running daemon's cached state, and a component
// that is not installed has no cached state to refresh.
func restartComponent(mc *ctx, c *config.Component, runDir string) error {
	remoteDir := runDir + "/restart/" + c.Name
	if err := mc.mkdir([]string{remoteDir}); err != nil {
		return err
	}
	if err := pushComponent(mc, c, remoteDir); err != nil {
		return err
	}
	script := buildRestartScript(remoteDir, c)
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("restart.sh: %w", err)
	}
	fmt.Printf("[ok] component %s restarted\n", c.Name)
	return nil
}

// buildRestartScript builds the remote command that runs a component's
// restart script.
//
// The script is optional in the sense that the caller checks for it, but
// the build has to fail loudly rather than run an empty command: a
// component that declares a restart script and does not ship one is a
// broken component, not a component to skip.
func buildRestartScript(remoteDir string, c *config.Component) string {
	return "set -e\n" +
		"export PATH=\"$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH\"\n" +
		"cd '" + remoteDir + "'\n" +
		"bash '" + c.Restart + "'\n"
}

// clearChangeMarker removes the marker before a component runs, so a
// component that changes nothing leaves no trace of the previous run.
func clearChangeMarker(mc *ctx, runDir, component string) error {
	return mc.exec("mkdir -p '"+runDir+"/changed' && rm -f '"+changeMarkerPath(runDir, component)+"'", nil)
}

// changedSinceLastApply reports whether the component changed something
// during the run that just happened.
//
// The marker is the component's own declaration: a configure or sync
// component that changed something writes it. A component that changed
// nothing leaves no marker, so the invalidation pass stays quiet.
func changedSinceLastApply(mc *ctx, runDir, component string) bool {
	out, err := mc.capture("test -f '" + changeMarkerPath(runDir, component) + "' && echo changed")
	if err != nil {
		return false
	}
	return out != ""
}

// invalidatedComponents returns, for each component, the components that
// invalidate it. It is used by the plan and status output so the
// dependency is visible before apply, not only after it.
func invalidatedComponents(d *config.Doc, names []string) map[string][]string {
	out := map[string][]string{}
	for _, name := range names {
		c := d.Components[name]
		if c == nil {
			continue
		}
		for _, target := range c.Invalidates {
			out[target] = append(out[target], name)
		}
	}
	return out
}
