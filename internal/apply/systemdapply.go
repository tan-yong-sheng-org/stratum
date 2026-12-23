package apply

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// applySystemdEnv wires the machine's environment into the systemd units
// that run on it.
//
// It writes the systemd-format copy of the environment, installs the
// drop-in for each unit, and restarts the units the kit owns - but only
// when something actually changed.
//
// It is a no-op when the machine has no units to wire, or when it has no
// variables to hand over. A machine that asks for neither gets no
// systemd file and no drop-in, so nothing changes for it.
func applySystemdEnv(mc *ctx, comps []*config.Component, runDir string) error {
	units := systemdUnitsForMachine(comps, mc.m)
	if len(units) == 0 {
		// No unit to wire. But an earlier apply may have wired one that
		// the config no longer names, and its drop-in would point at an
		// env file this apply does not write - which fails the unit on
		// its next start. So the earlier wiring is torn down. The teardown
		// reads the kit's record itself, so the units the kit remembers
		// are the ones it removes.
		prior := readSystemdState(mc)
		if len(prior.Units) == 0 {
			return nil
		}
		return teardownSystemdEnvByName(mc, nil)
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
		//
		// The units the kit remembers are the ones to remove, not only
		// the ones the config names now: a unit that was wired before
		// and dropped from the config keeps a drop-in, and the env file
		// this apply is about to delete is the file it points at.
		return teardownSystemdEnvByName(mc, systemdUnitNames(units))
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

	// The prior state is read ON THE TARGET, inside the same script
	// that writes it. Reading it here, over a separate round trip,
	// would leave a window: two applies that overlap can both read
	// the same record and then each write its own, so a unit the
	// first one wired is forgotten and its drop-in is never removed.
	script := systemdApplyScript(units, remoteTmp)
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("install systemd environment: %w", err)
	}
	fmt.Printf("[ok] systemd environment written with %d var(s) for %d unit(s)\n", len(names), len(units))
	return nil
}

// systemdApplyScript renders the whole systemd step: install the env
// file, remove the drop-ins of units the config no longer names,
// install the drop-ins of the units it does, and record what the kit
// wired.
//
// The stale drop-ins go BEFORE the install script, because the install
// script holds the run's only manager reload. A drop-in removed after
// that reload stays in the manager's memory: the unit keeps its old
// EnvironmentFile= and, on its next start, reads the env file this
// same apply just wrote with fresh secret values - which is exactly
// what dropping the unit was meant to stop.
//
// The prior state is read by the script itself, from the state file
// the kit keeps on the machine, so the read, the removal of stale
// drop-ins, the install, and the write of the new record are one
// sequence on the target. Two applies that overlap on the machine can
// no longer interleave a read with another apply's write.
func systemdApplyScript(units []systemdUnit, remoteTmp string) string {
	return systemdEnvInstallScript(remoteTmp) +
		systemdRemoveStaleDropinsScript(units) +
		systemdInstallScript(units) +
		systemdStateWriteScript(units)
}

// teardownSystemdEnvByName removes the drop-ins for the named units, the
// env file, and the kit's record of what it wired.
//
// It runs when there is nothing to wire: a machine that no longer names
// a unit, or that no longer opts a variable in, must not keep a drop-in
// pointing at an env file the kit no longer writes.
//
// The env file goes too, even when there is no unit to remove. The file
// holds secret values, and a file the kit no longer maintains is a file
// nothing ever removes.
//
// A name that is not a plain unit name is SKIPPED, not fatal. These
// names come from the state file on the machine, which a local user can
// edit, and the only thing that deletes the state file is this same
// teardown - so refusing to run would leave one bad name in a
// well-formed record failing every later apply, with no way out but
// hand-editing the machine.
//
// The units the kit wired BEFORE are added to the list, so a unit the
// config no longer names still has its drop-in removed. The teardown
// deletes the env file, and that drop-in points at it - the unit would
// fail on its next start.
func teardownSystemdEnvByName(mc *ctx, unitNames []string) error {
	prior := readSystemdState(mc)
	script := systemdTeardownAllScript(systemdUnitsToRemove(prior.Units, unitNames))
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("remove systemd environment: %w", err)
	}
	fmt.Printf("[ok] systemd environment removed from %s\n", mc.name)
	return nil
}

// systemdTeardownAllScript removes everything the systemd step wrote: the
// drop-ins for the given units, the env file that held the values, and
// the record of what the kit wired. A teardown with no units still
// removes the env file and the record - a file nothing maintains is a
// file nothing removes, and the env file holds secrets.
//
// The manager reload comes last, after the files are gone. A unit whose
// drop-in has just been deleted still carries the old EnvironmentFile=
// in the manager's memory, and would fail its next start when systemd
// goes looking for a file that is no longer there.
func systemdTeardownAllScript(unitNames []string) string {
	return systemdTeardownScript(unitNames) +
		"rm -f \"$HOME/" + kitLandingDir + "/" + kitSystemdEnvFile + "\"\n" +
		"rm -f \"$HOME/" + kitLandingDir + "/" + kitSystemdStateFile + "\"\n" +
		// The pending record goes too. It is the kit's own file, it
		// survives the teardown otherwise, and a teardown that leaves it
		// behind would make the next apply restart a unit the teardown
		// just unwired.
		"rm -f \"$HOME/" + kitLandingDir + "/" + kitSystemdRestartPending + "\"\n" +
		"if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then\n" +
		"  systemctl --user daemon-reload || true\n" +
		"fi\n"
}

// readSystemdState reads the kit's record of what it wired on the
// machine.
//
// A machine with no record has nothing installed. A record that cannot
// be read is treated as no record: the kit cannot know which units it
// wired, and guessing would remove drop-ins it did not write.
func readSystemdState(mc *ctx) systemdState {
	out, err := mc.capture("cat \"$HOME/" + kitLandingDir + "/" + kitSystemdStateFile + "\" 2>/dev/null || true")
	if err != nil {
		return systemdState{}
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return systemdState{}
	}
	var st systemdState
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		return systemdState{}
	}
	return st
}

// systemdStateWriteScript renders the script that records what the kit
// wired.
//
// The record holds no values - only the names of the units that carry a
// drop-in - so it is safe to write inline.
func systemdStateWriteScript(units []systemdUnit) string {
	names := make([]string, 0, len(units))
	for _, u := range units {
		names = append(names, u.name)
	}
	sort.Strings(names)
	st := systemdState{Units: names}
	data, err := json.Marshal(st)
	if err != nil {
		// The struct cannot fail to marshal. If it somehow did, the
		// state file is simply not written, and the next apply treats
		// the machine as having nothing installed.
		return ""
	}
	return "mkdir -p \"$HOME/" + kitLandingDir + "\"\n" +
		"cat > \"$HOME/" + kitLandingDir + "/" + kitSystemdStateFile + "\" <<'STRATUM_EOF'\n" +
		string(data) + "\nSTRATUM_EOF\n" +
		"chmod 600 \"$HOME/" + kitLandingDir + "/" + kitSystemdStateFile + "\"\n"
}

// systemdRemoveStaleDropinsScript renders the script that removes the
// drop-ins of units the config no longer names. The prior units are
// read from the state file ON THE TARGET, in the same script that
// installs the new drop-ins and writes the new record, so the whole
// read-decide-write sequence is one sequence on the machine.
//
// A concurrent apply that runs the same sequence at the same time can
// still interleave, but the window is one script, not a round trip:
// the state file is read and written by the same process.
func systemdRemoveStaleDropinsScript(units []systemdUnit) string {
	if len(units) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("state=\"$HOME/" + kitLandingDir + "/" + kitSystemdStateFile + "\"\n")
	// The prior unit names, one per line. The state file is the kit's
	// own record: a single JSON object with a "units" array of plain
	// names, which this script wrote itself.
	sb.WriteString("prior=\"$(sed -n 's/.*\"units\":\\[\\(.*\\)\\].*/\\1/p' \"$state\" 2>/dev/null | tr ',' '\\n' | sed 's/[\" ]//g')\"\n")
	// The units this apply wires, one per line, from the plan.
	sb.WriteString("current=\"$(cat <<'STRATUM_UNITS'\n")
	for _, u := range units {
		sb.WriteString(u.name + "\n")
	}
	sb.WriteString("STRATUM_UNITS\n)\"\n")
	// A prior unit that is not in the current set loses its drop-in.
	// The names come from the state file, which a local user can edit,
	// so each is checked before it is spliced into a command.
	//
	// The comparison is by whole name, line by line. A substring test
	// would keep the drop-in of a removed unit whose name is part of a
	// current one - "app.service" is part of "myapp.service" - and that
	// drop-in keeps injecting a fresh secret through EnvironmentFile.
	sb.WriteString("for name in $prior; do\n")
	sb.WriteString("  wired=\"\"\n")
	sb.WriteString("  for cur in $current; do\n")
	sb.WriteString("    if [ \"$cur\" = \"$name\" ]; then wired=\"1\"; break; fi\n")
	sb.WriteString("  done\n")
	sb.WriteString("  if [ -n \"$wired\" ]; then continue; fi\n")
	// The name is checked against the unit-name grammar before it is
	// used. The pattern is written for the shell's ERE, so the dot is
	// escaped ONCE: a doubled backslash would put a literal backslash
	// in the pattern, and the pattern would then match nothing.
	sb.WriteString("  if printf '%s' \"$name\" | grep -Eq '^[A-Za-z0-9_.-]*\\.service$'; then\n")
	sb.WriteString("    rm -f \"$HOME/.config/systemd/user/$name.d/stratum-env.conf\"\n")
	sb.WriteString("    rmdir \"$HOME/.config/systemd/user/$name.d\" 2>/dev/null || true\n")
	sb.WriteString("  fi\n")
	sb.WriteString("done\n")
	return sb.String()
}

// unitsNotIn returns the units in all that are not in keep.
func unitsNotIn(all []string, keep []systemdUnit) []string {
	kept := map[string]bool{}
	for _, u := range keep {
		kept[u.name] = true
	}
	var out []string
	for _, name := range all {
		if !kept[name] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// systemdUnitNames names the units a list of wired units carries.
func systemdUnitNames(units []systemdUnit) []string {
	names := make([]string, 0, len(units))
	for _, u := range units {
		names = append(names, u.name)
	}
	return names
}

// systemdUnitsToRemove names the units whose drop-ins a teardown must
// remove: the ones the kit wired before that the config no longer names,
// and the ones the config names now.
//
// Both lists matter. A unit that was wired before and dropped from the
// config keeps a drop-in, and the env file the teardown is about to
// delete is the file that drop-in points at - so the unit would fail on
// its next start. A unit the config names now is removed too, because
// the teardown deletes the env file as well.
func systemdUnitsToRemove(prior []string, current []string) []string {
	keep := map[string]bool{}
	for _, name := range current {
		keep[name] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, name := range prior {
		if keep[name] || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	for _, name := range current {
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// systemdEnvInstallScript renders the script that installs the env file.
//
// The file is installed with mode 0600, the same as `machine.env`: it
// holds the same secret values, so it must not be readable by anyone
// else on the host.
//
// The staged copy is chmodded too, because the scratch directory is
// shared with the secret staging and the file travels through it.
//
// The file is replaced only when its content differs from the one
// already on the machine. An apply that re-writes the same values must
// not count as a change: the units are running with these values, and
// restarting them would interrupt a session for nothing.
func systemdEnvInstallScript(remoteTmp string) string {
	return "set -e\n" +
		"dir=\"$HOME/" + kitLandingDir + "\"\n" +
		"mkdir -p \"$dir\"\n" +
		"chmod 600 '" + remoteTmp + "'\n" +
		"if [ -f \"$dir/" + kitSystemdEnvFile + "\" ] && cmp -s '" + remoteTmp + "' \"$dir/" + kitSystemdEnvFile + "\"; then\n" +
		"  changed=0\n" +
		// The content is the same, but the mode may not be. A file that
		// was copied or chmodded wider still holds the secret values,
		// so the mode is restored on every apply, changed or not.
		"  chmod 600 \"$dir/" + kitSystemdEnvFile + "\"\n" +
		"else\n" +
		"  install -m 600 '" + remoteTmp + "' \"$dir/" + kitSystemdEnvFile + "\"\n" +
		"  changed=1\n" +
		"fi\n"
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
