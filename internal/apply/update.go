// Update: move already-installed components to a newer upstream version.
//
// Update is a different intent from apply: apply makes the host match the
// config, update makes it newer than it is. It shares ordering, preflight,
// origin handling and secret staging with apply, but filters to components
// that declare an `update` script and runs that instead of install.sh.
//
// A component is updated only when its probe passes first (it is present and
// healthy). install.sh stays the "not there yet" path; update.sh assumes the
// component exists. After update.sh runs, the probe runs again - a probe
// failure after a successful script is the real failure signal.

package apply

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// UpdateOptions narrows an update run.
type UpdateOptions struct {
	Host      string // only this machine
	Component string // only this component on each selected machine
	DryRun    bool   // print what would update, change nothing
	// AllowUnlisted names a machine the operator asserts is disposable,
	// so the create guard (ADR-011) may create past it.
	AllowUnlisted []string
}

// RunUpdate updates the selected machines.
func RunUpdate(d *config.Doc, opts UpdateOptions) error {
	steps, err := plan.Build(d, plan.Options{Host: opts.Host})
	if err != nil {
		return err
	}

	var machines []string
	byMachine := map[string][]plan.Step{}
	for _, s := range steps {
		if s.Kind != plan.KindComponent {
			continue
		}
		if _, ok := byMachine[s.Machine]; !ok {
			machines = append(machines, s.Machine)
		}
		byMachine[s.Machine] = append(byMachine[s.Machine], s)
	}

	for _, name := range machines {
		m := d.Config.Machines[name]
		if err := updateMachine(d, name, m, byMachine[name], opts); err != nil {
			return fmt.Errorf("machine %s: %w", name, err)
		}
	}
	return nil
}

// updateCandidates resolves the ordered components that declare an update
// script, applying the --component filter. Components without `update` are
// skipped silently: they have no upgrade path, which is not an error.
func updateCandidates(d *config.Doc, steps []plan.Step, only string) ([]*config.Component, error) {
	var comps []*config.Component
	for _, s := range steps {
		if s.Kind != plan.KindComponent {
			continue
		}
		if only != "" && s.Target != only {
			continue
		}
		c := d.Components[s.Target]
		if c == nil {
			return nil, fmt.Errorf("component %q is not loaded", s.Target)
		}
		if c.Update == "" {
			continue
		}
		comps = append(comps, c)
	}
	return comps, nil
}

func updateMachine(d *config.Doc, name string, m config.Machine, steps []plan.Step, opts UpdateOptions) error {
	comps, err := updateCandidates(d, steps, opts.Component)
	if err != nil {
		return err
	}
	if len(comps) == 0 {
		return nil
	}

	if opts.DryRun {
		for _, c := range comps {
			fmt.Printf("%-12s would update %s\n", name, c.Name)
		}
		return nil
	}

	// Preflight: prove every credential this machine needs resolves BEFORE
	// the origin creates anything, same as apply.
	if err := preflight(d, name, m, comps); err != nil {
		return err
	}
	// UpdateOptions has no Force: an update never re-runs unchanged
	// components, so the literal below is complete today. If Options
	// grows a field UpdateOptions also has, pass it here explicitly -
	// a partial literal drops it silently.
	created, err := ensureOrigin(d, name, m, Options{AllowUnlisted: opts.AllowUnlisted})
	if err != nil {
		return err
	}
	if created {
		// update re-runs update.sh on installed components; an empty host
		// has none. The lockfile belongs to the old host, so it is reset
		// first: a failure must not leave the old host's record claiming
		// the components are installed. Every client link record is
		// invalidated for the same reason (the skip signal describes the
		// host that is gone); the records themselves stay as recovery
		// data, and the invalidation runs before prepareLock so a failure
		// there still leaves the new host unable to skip a link.
		if err := invalidateClientLinks(d, name); err != nil {
			return err
		}
		if err := clearSweepPending(d, name); err != nil {
			return err
		}
		if _, err := prepareLock(d, name, m, true); err != nil {
			return err
		}
		return fmt.Errorf("machine %s was missing and has been created on %s; run `stratum apply --host %s` to provision it before updating", name, *m.Origin, name)
	}

	mc, err := newCtx(d, name, m)
	if err != nil {
		return err
	}

	runID, err := randomID()
	if err != nil {
		return err
	}
	runDir := "/tmp/stratum-" + runID
	secretsDir := runDir + "/secrets"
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

	// The lockfile is loaded so a successful update can record the update
	// code it ran. An update does not re-install the component, so the
	// record's install digest is left alone: the install code on the host
	// did not change.
	lock, err := prepareLock(mc.d, name, m, false)
	if err != nil {
		return err
	}

	if err := updateComponents(mc, comps, lock, runDir, secretsDir, updateComponent); err != nil {
		return err
	}
	// The systemd environment is wired in after the components update, so
	// the units the drop-ins name exist by then. An update can change the
	// values a service reads, so the drop-ins are rewritten and the units
	// the kit owns are restarted - the same way an apply does it.
	if err := applySystemdEnv(mc, comps, runDir); err != nil {
		return fmt.Errorf("systemd environment: %w", err)
	}
	if err := lock.Save(mc.d.Dir); err != nil {
		return fmt.Errorf("record the update in the lockfile: %w", err)
	}
	return nil
}

// updateComponents updates each component in turn and records the update
// digest of the ones whose update script actually ran.
//
// The runner is a parameter so the recording can be tested without a
// remote machine: it is called with the component and reports whether the
// update script ran.
func updateComponents(mc *ctx, comps []*config.Component, lock *lockfile.Lock, runDir, secretsDir string,
	run func(*ctx, *config.Component, string, string) (bool, error)) error {
	for _, c := range comps {
		// The update digest is captured BEFORE the update script runs, so
		// the lockfile records the code this run selected, not whatever the
		// kit happens to hold when the record is written. Only the update
		// digest is needed here, so only it is computed.
		updateHash := mc.d.UpdateCodeHash(c)
		ran, err := run(mc, c, runDir, secretsDir)
		if err != nil {
			// The updates that already succeeded are recorded before the
			// failure is reported. Their digests describe code that really
			// ran on the host, and throwing them away would make the next
			// run update those components a second time - and the host
			// would be reported as behind the kit for code it already
			// runs.
			if err := lock.Save(mc.d.Dir); err != nil {
				fmt.Printf("[warn] could not record the updates that succeeded: %v\n", err)
			}
			return fmt.Errorf("component %s: %w", c.Name, err)
		}
		// The update digest is recorded only after the update script
		// actually ran. A failed update leaves the old digest in place, so
		// the host is still reported as behind the kit until an update
		// actually lands - and so is a component the probe gate skipped,
		// where no update code ran at all.
		if ran {
			recordUpdated(lock, c, updateHash)
		}
	}
	return nil
}

// recordUpdated records that a component's update code was run.
//
// Only the update digest changes. The install digest describes the code
// `stratum apply` runs, and an update did not run it, so that digest
// still says what the host runs. The config hash is untouched too: an
// update moves the host forward, it does not change what it was told to
// do.
//
// A component that is not in the lockfile gets no record: it was never
// applied, so there is nothing to update. The update script's own probe
// gate is what proves it is installed.
func recordUpdated(lock *lockfile.Lock, c *config.Component, updateHash string) {
	rec, ok := lock.Components[c.Name]
	if !ok {
		return
	}
	rec.UpdateCodeHash = updateHash
	// The record is written directly rather than through Set: Set stamps a
	// fresh applied_at, and that would claim the component was installed
	// just now when it was only updated. applied_at says when the install
	// landed, and the install did not land again.
	lock.Components[c.Name] = rec
}

// updateComponent runs one component's update.sh, gated on its probe.
//
// It reports whether the update script actually ran. The probe gate can
// skip the component - the host does not have it installed - and a skip
// did not run any update code, so the update digest must not advance.
func updateComponent(mc *ctx, c *config.Component, runDir, secretsDir string) (bool, error) {
	if c.Kind == config.KindSync || c.Kind == config.KindConfigure {
		// Validation forbids update on these kinds; this is a defensive guard.
		return false, fmt.Errorf("kind %q cannot be updated", c.Kind)
	}
	runtime := c.Runtime
	if runtime == "" {
		runtime = mc.m.Runtime
	}
	if runtime == "" {
		runtime = mc.d.Config.Kit.DefaultRuntime
	}
	if runtime != "bare" {
		return false, fmt.Errorf("runtime %q is not supported by update", runtime)
	}

	// Gate on the probe: update only an installed, healthy component.
	ok, out, err := mc.probe(c)
	if err != nil {
		return false, fmt.Errorf("probe: %w", err)
	}
	if !ok {
		fmt.Printf("[skip] %s: probe failed, not installed or unhealthy; run apply first\n", c.Name)
		if out != "" {
			fmt.Printf("       probe: %s\n", strings.TrimSpace(out))
		}
		return false, nil
	}

	merged, err := componentConfig(mc.d, mc.m, c)
	if err != nil {
		return false, err
	}

	compDir := runDir + "/components/" + c.Name
	if err := pushComponent(mc, c, compDir); err != nil {
		return false, err
	}

	env := map[string]string{"STRATUM_SECRETS_DIR": secretsDir}
	for k, v := range merged {
		env["STRATUM_COMPONENT_"+envKey(k)] = envValue(v)
	}
	if c.Kind == config.KindPackage && c.Source != "" {
		applyPackageEnv(env, mc.d, mc.m, c, "install")
	}

	script := buildUpdateScript(compDir, c, secretsDir)
	if err := mc.exec(script, env); err != nil {
		return false, fmt.Errorf("update.sh: %w", err)
	}

	// Re-probe: a probe failure after a successful update is the real signal.
	ok, out, err = mc.probe(c)
	if err != nil {
		return false, fmt.Errorf("post-update probe: %w", err)
	}
	if !ok {
		return false, fmt.Errorf("post-update probe failed: %s", strings.TrimSpace(out))
	}
	fmt.Printf("[ok] %s updated\n", c.Name)
	return true, nil
}

// buildUpdateScript mirrors buildRemoteScript but runs update.sh instead of
// install.sh, with the same install_version argument.
func buildUpdateScript(compDir string, c *config.Component, secretsDir string) string {
	var sb strings.Builder
	sb.WriteString("set -e\n")
	sb.WriteString("export PATH=\"$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH\"\n")
	sb.WriteString("cd '" + compDir + "'\n")
	sb.WriteString("if [ -f '" + secretsDir + "/exec.env' ]; then . '" + secretsDir + "/exec.env'; fi\n")
	sb.WriteString("bash '" + c.Update + "'")
	if c.InstallVersion != "" {
		sb.WriteString(" '" + c.InstallVersion + "'")
	}
	sb.WriteString("\n")
	return sb.String()
}
