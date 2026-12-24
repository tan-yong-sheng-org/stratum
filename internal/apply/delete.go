package apply

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// DeleteOptions narrows a delete run.
type DeleteOptions struct {
	Host           string // required: the machine to delete
	Yes            bool   // skip the confirmation prompt
	UninstallFirst bool   // run component uninstall scripts before deleting
	UninstallOnly  bool   // run component uninstall scripts and keep the machine
	Purge          bool   // uninstall scripts also remove the state they created
	Force          bool   // delete an adopted machine anyway
}

// clientRecordPresent reports whether a link record file exists for this
// machine, whatever its contents. The unlink scripts deliberately keep a
// record they cannot parse - the link state is unknown, or the
// environment id is not known - and that record is the recovery data for
// a link that may still be live. clientLinked cannot answer this: it
// requires a parseable record, so it reports exactly those kept records
// as absent.
func clientRecordPresent(d *config.Doc, client, machine string) bool {
	if !recordSafeName(machine) {
		return false
	}
	segment := d.ClientRecordSegment(client)
	if !recordSafeName(segment) {
		return false
	}
	_, err := os.Lstat(clientRecordPath(d, client, machine))
	return err == nil
}

// Delete removes a machine.
//
// The user chose direct remote deletion over a mandatory uninstall-first
// flow: deleting the VM is the authoritative act, and local/remote cleanup
// is best effort. `--uninstall-first` remains available for machines where
// a graceful teardown matters.
func Delete(d *config.Doc, opts DeleteOptions) error {
	if opts.Host == "" {
		return fmt.Errorf("delete needs --host NAME")
	}
	if opts.UninstallFirst && opts.UninstallOnly {
		return fmt.Errorf("--uninstall-first and --uninstall-only are mutually exclusive")
	}
	// --purge changes what the uninstalls do, so it needs an uninstall to
	// act on. A delete that removes the machine anyway destroys the
	// state with it, and asking for a purge there is a no-op at best.
	if opts.Purge && !opts.UninstallFirst && !opts.UninstallOnly {
		return fmt.Errorf("--purge needs --uninstall-first or --uninstall-only")
	}
	m, ok := d.Config.Machines[opts.Host]
	if !ok {
		return fmt.Errorf("no machine named %q", opts.Host)
	}
	if m.Origin == nil {
		return fmt.Errorf("machine %q has no origin; stratum cannot delete it", opts.Host)
	}

	// An adopted machine is one that already exists and may be in use -
	// a laptop, a long-lived server. Stratum did not make it and does not
	// get to destroy it by default, however the operator spelled the
	// command. The override is explicit and separate from --yes, because
	// --yes answers "did you mean to do this", not "is this machine yours
	// to destroy".
	if !opts.UninstallOnly {
		if inst, ok := d.Config.Origins[*m.Origin]; ok && inst.IsAdopted() && !opts.Force {
			return fmt.Errorf(
				"machine %q is on origin %q, which is adopted: stratum did not create it and will not delete it without --force",
				opts.Host, *m.Origin)
		}
	}

	// Confirmation. A destructive remote delete is never implicit.
	// --uninstall-only mutates the machine but does not delete it, so it
	// does not ask.
	if !opts.Yes && !opts.UninstallOnly {
		fmt.Printf("This deletes the remote machine %q on origin %q. Continue? [y/N] ", opts.Host, *m.Origin)
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return fmt.Errorf("delete cancelled")
		}
		answer := strings.ToLower(strings.TrimSpace(line))
		if answer != "y" && answer != "yes" {
			return fmt.Errorf("delete cancelled")
		}
	}

	mc, err := newCtx(d, opts.Host, m)
	if err != nil {
		return err
	}

	if opts.UninstallFirst || opts.UninstallOnly {
		if err := uninstallComponents(mc, d, m, opts.Purge); err != nil {
			return err
		}
		// The systemd drop-ins go with the components: a drop-in pointing at
		// an env file the kit no longer writes would fail the unit on its
		// next start. The units the kit wired before are removed too, so a
		// unit dropped from the config does not keep its drop-in.
		units := systemdUnitsForMachine(machineComponents(d, m), m)
		if err := teardownSystemdEnvByName(mc, systemdUnitNames(units)); err != nil {
			return err
		}
		// Kit landings (machine.env, receipt) outlive component teardown so
		// uninstall scripts can still use them; remove them last.
		if err := teardownKitLandings(mc); err != nil {
			return err
		}
		// The components are gone, so the lockfile must not keep claiming
		// they are applied. An uninstall-only run empties the lockfile but
		// keeps the file, because the machine still exists.
		if err := clearLockfile(d.Dir, opts.Host, m); err != nil {
			return err
		}
	}
	if opts.UninstallOnly {
		fmt.Printf("[ok] components uninstalled on %s; machine kept\n", opts.Host)
		return nil
	}

	// Delete on the origin. The adapter treats an absent machine as success.
	out, code, err := runCapture(mc.script, []string{"delete", opts.Host}, mc.env)
	if out != "" {
		fmt.Print(out)
		if !strings.HasSuffix(out, "\n") {
			fmt.Println()
		}
	}
	if err != nil {
		return fmt.Errorf("origin delete: %w", err)
	}
	mc.countVerb("delete")
	if code != 0 {
		return fmt.Errorf("origin delete exited %d", code)
	}
	fmt.Printf("[ok] machine %s deleted on origin %s\n", opts.Host, *m.Origin)

	// Client unlink is best effort: the remote machine is already gone, so a
	// local link failure must not turn a completed delete into an error.
	// A failed unlink keeps its client out of the sweep: the unlink
	// script preserved the record because the link state is unknown, and
	// that record holds the environment id needed to finish unlinking.
	unlinked := []string{}
	for _, clientName := range m.Clients {
		segment := d.ClientRecordSegment(clientName)
		if err := unlinkClient(d, clientName, opts.Host); err != nil {
			fmt.Printf("[warn] client %s unlink failed: %v\n", clientName, err)
			// Its record is the recovery data for a link that may still
			// be live; keep it out of the sweep.
			unlinked = append(unlinked, segment)
			continue
		}
		// The unlink scripts exit 0 when they deliberately preserve the
		// record - the link state is unknown, or the environment is
		// still linked. A record that survived a successful unlink is
		// that recovery data, so it is kept too.
		//
		// The test is for the file, not for a valid record: unlink.sh
		// keeps an unparseable record on purpose, and clientLinked
		// reports exactly that case as absent.
		if clientRecordPresent(d, clientName, opts.Host) {
			unlinked = append(unlinked, segment)
		}
	}
	// The machine is gone, so its lockfile goes with it. The record of a
	// machine that no longer exists would only mislead.
	//
	// The client link records go first, and independently: a failed
	// lockfile removal must not leave a record for a machine that no
	// longer exists, because that record makes the next apply skip the
	// link and report success while the client points at a dead host.
	// A clear that fails is reported and marked pending, so the next
	// apply retries it before it can skip on a surviving record.
	//
	// The lockfile goes even when the sweep fails: the machine is gone
	// on the origin, and the sweep's failure is a local cleanup problem
	// that the pending marker already records for the next apply.
	// Leaving the lockfile behind would report the delete as failed
	// and keep stale component state for a host that no longer exists.
	sweepErr := sweepClientRecords(d, opts.Host, unlinked...)
	lockErr := removeLockfile(d.Dir, opts.Host)
	if sweepErr != nil {
		if lockErr != nil {
			return fmt.Errorf("%w (and the lockfile could not be removed: %v)", sweepErr, lockErr)
		}
		return sweepErr
	}
	if lockErr != nil {
		return lockErr
	}
	return nil
}

// clearLockfile empties a machine's lockfile after its components were
// uninstalled. The file stays: the machine still exists, and an empty
// lockfile says "nothing is applied" honestly, which is different from
// "no record".
//
// A lockfile in a format this kit does not understand is removed instead
// of emptied. The components are already uninstalled, so the records in
// it are stale either way, and the uninstall itself has succeeded - failing
// here would report a failed uninstall after the work was done. Removing
// the file leaves the machine honestly unrecorded, and a newer kit can
// write a fresh one.
func clearLockfile(configDir, machine string, m config.Machine) error {
	lock, err := lockfile.Load(configDir, machine)
	if err != nil {
		if unknownLockfileFormat(err) {
			return removeLockfile(configDir, machine)
		}
		return err
	}
	if lock == nil {
		return nil
	}
	lock.Components = map[string]lockfile.Record{}
	return lock.Save(configDir)
}

// unknownLockfileFormat reports whether a lockfile load failed because
// the file is not a format this kit understands, as opposed to a missing
// file or a filesystem error.
func unknownLockfileFormat(err error) bool {
	var version *lockfile.UnknownVersionError
	var format *lockfile.UnknownFormatError
	return errors.As(err, &version) || errors.As(err, &format)
}

// removeLockfile deletes a machine's lockfile. A missing lockfile is not an
// error: there is nothing to remove.
func removeLockfile(configDir, machine string) error {
	err := os.Remove(lockfile.Path(configDir, machine))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// uninstallComponents runs each component's uninstall.sh on the machine, in
// reverse dependency order: what was installed last is removed first.
//
// purge asks each script to also remove the state it created (the config
// directories, the provider registrations, the borrowed library), not only
// the program. It is a separate step from the uninstall itself: without
// it the machine keeps the settings the kit wrote, and a reinstall finds
// them already there.
func uninstallComponents(mc *ctx, d *config.Doc, m config.Machine, purge bool) error {
	ordered, err := plan.OrderComponents(d, m.Components)
	if err != nil {
		return fmt.Errorf("order components for uninstall: %w", err)
	}
	for i := len(ordered) - 1; i >= 0; i-- {
		name := ordered[i]
		c := d.Components[name]
		if c == nil {
			continue
		}
		runtime := c.Runtime
		if runtime == "" {
			runtime = m.Runtime
		}
		if runtime == "" {
			runtime = d.Config.Kit.DefaultRuntime
		}
		if runtime == "podman" || runtime == "docker" {
			containerName := "stratum-" + c.Name
			script := "set -e\n" +
				"rt=" + shellQuote(runtime) + "\n" +
				"if command -v \"$rt\" >/dev/null 2>&1; then \"$rt\" rm -f " + shellQuote(containerName) + " >/dev/null 2>&1 || true; fi\n" +
				"echo \"[ok] container " + containerName + " removed\"\n"
			if err := mc.exec(script, nil); err != nil {
				return fmt.Errorf("uninstall container %s: %w", c.Name, err)
			}
			fmt.Printf("[ok] component %s container removed\n", c.Name)
			continue
		}
		if c.Kind == config.KindSync {
			if err := uninstallSync(mc, c); err != nil {
				return fmt.Errorf("uninstall sync %s: %w", c.Name, err)
			}
			continue
		}
		if c.Uninstall == "" {
			continue
		}
		compDir := "/tmp/stratum-uninstall-" + c.Name
		if err := pushComponent(mc, c, compDir); err != nil {
			return fmt.Errorf("push %s: %w", c.Name, err)
		}
		script := "set -e\n" +
			"export PATH=\"$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH\"\n" +
			"cd '" + compDir + "'\n" +
			"bash '" + c.Uninstall + "'\n"
		// Uninstall reads the same merged configuration install did: a script
		// that only removes what its config named needs the config to know
		// what that was. STRATUM_PURGE is added on top, and a package's source
		// reaches the script the same way it reaches install.sh.
		merged, err := componentConfig(mc.d, mc.m, c)
		if err != nil {
			return fmt.Errorf("component config %s: %w", c.Name, err)
		}
		extras := map[string]string{}
		if purge {
			extras["STRATUM_PURGE"] = "true"
		}
		env := componentEnv(mc.d, merged, extras)
		if c.Kind == config.KindPackage && c.Source != "" {
			applyPackageEnv(env, mc.d, mc.m, c, "remove")
		}
		if err := mc.exec(script, env); err != nil {
			return fmt.Errorf("uninstall %s: %w", c.Name, err)
		}
		if err := mc.scratchCleanup(compDir); err != nil {
			fmt.Printf("[warn] could not remove %s: %v\n", compDir, err)
		}
		fmt.Printf("[ok] component %s uninstalled\n", c.Name)
	}
	return nil
}

// unlinkClient runs the control-plane unlink script for a client.
func unlinkClient(d *config.Doc, clientName, host string) error {
	c := d.Clients[clientName]
	if c == nil || c.Scripts.Unlink == "" {
		return nil
	}
	path := c.Scripts.Unlink
	if !strings.HasPrefix(path, "/") {
		path = d.PluginDir("clients", clientName) + "/" + path
	}
	out, code, err := runCapture(path, []string{host}, map[string]string{
		"STRATUM_STATE_DIR": d.Dir,
		// The script needs the record directory itself: a
		// source-qualified client ("user/t3") keeps its records apart
		// from a same-named client from another source, and only
		// stratum knows which one this is. The script falls back to
		// the unqualified directory when the variable is absent.
		"STRATUM_CLIENT_RECORD_DIR": d.ClientRecordDir(clientName),
	})
	if out != "" {
		fmt.Print(out)
	}
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("unlink exited %d", code)
	}
	fmt.Printf("[ok] client %s unlinked\n", clientName)
	return nil
}
