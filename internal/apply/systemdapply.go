package apply

import (
	"fmt"
	"os"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// applySystemdEnv wires the machine's environment into the systemd units
// that run on it.
//
// It writes the systemd-format copy of the environment, installs the
// drop-in for each unit, and restarts the units the kit owns.
//
// It is a no-op when the machine has no units to wire, or when it has no
// variables to hand over. A machine that asks for neither gets no
// systemd file and no drop-in, so nothing changes for it.
func applySystemdEnv(mc *ctx, comps []*config.Component, runDir string) error {
	units := systemdUnitsForMachine(comps, mc.m)
	if len(units) == 0 {
		return nil
	}
	for _, u := range units {
		if !config.ValidSystemdUnitName(u.name) {
			return fmt.Errorf("unit %q is not a plain systemd unit name", u.name)
		}
	}
	names, values, err := systemdEnvSelection(mc.d, mc.m)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		// No variable is opted in. There is nothing to hand a service, so
		// the kit writes no env file. Any drop-in from an earlier apply is
		// removed, because a drop-in pointing at a file that no longer
		// exists would fail the unit on its next start.
		return teardownSystemdEnv(mc, units)
	}

	content := systemdEnvFile(values, names)
	tmp, err := writeTemp(content)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)

	remoteTmp := runDir + "/secrets/" + kitSystemdEnvFile
	if err := mc.push(tmp, remoteTmp); err != nil {
		return fmt.Errorf("push %s: %w", kitSystemdEnvFile, err)
	}
	script := systemdEnvInstallScript(remoteTmp) + systemdInstallScript(units)
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("install systemd environment: %w", err)
	}
	fmt.Printf("[ok] systemd environment written with %d var(s) for %d unit(s)\n", len(names), len(units))
	return nil
}

// teardownSystemdEnv removes the kit's drop-ins and the systemd env file.
//
// It runs when there is nothing to wire: a machine that no longer names
// a unit, or that no longer opts a variable in, must not keep a drop-in
// pointing at an env file the kit no longer writes.
func teardownSystemdEnv(mc *ctx, units []systemdUnit) error {
	if len(units) == 0 {
		return nil
	}
	script := systemdTeardownScript(units) +
		"rm -f \"$HOME/" + kitLandingDir + "/" + kitSystemdEnvFile + "\"\n"
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("remove systemd environment: %w", err)
	}
	fmt.Printf("[ok] systemd environment removed from %s\n", mc.name)
	return nil
}

// systemdEnvInstallScript renders the script that installs the env file.
//
// The file is installed with mode 0600, the same as `machine.env`: it
// holds the same secret values, so it must not be readable by anyone
// else on the host.
//
// The staged copy is chmodded too, because the scratch directory is
// shared with the secret staging and the file travels through it.
func systemdEnvInstallScript(remoteTmp string) string {
	return "set -e\n" +
		"dir=\"$HOME/" + kitLandingDir + "\"\n" +
		"mkdir -p \"$dir\"\n" +
		"install -m 600 '" + remoteTmp + "' \"$dir/" + kitSystemdEnvFile + "\"\n" +
		"chmod 600 '" + remoteTmp + "'\n"
}

// systemdEnvNames lists the variables the machine hands to systemd, for
// the kit's own output.
//
// The names are safe to print; the values are not.
func systemdEnvNames(m config.Machine) string {
	names := append([]string(nil), m.SystemdEnv...)
	if len(names) == 0 {
		return ""
	}
	return strings.Join(names, ", ")
}

// machineComponents returns the components a machine applies, in plan
// order, so the systemd step can read the unit each one owns.
func machineComponents(d *config.Doc, m config.Machine) []*config.Component {
	ordered, err := plan.OrderComponents(d, m.Components)
	if err != nil {
		ordered = m.Components
	}
	out := make([]*config.Component, 0, len(ordered))
	for _, name := range ordered {
		if c := d.Components[name]; c != nil {
			out = append(out, c)
		}
	}
	return out
}
