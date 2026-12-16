// Wiring the machine's environment into systemd-managed services.
//
// A systemd user unit is not started by a login shell, so the `.profile`
// line that sources `machine.env` never reaches it. The kit therefore
// writes a second copy of the environment in systemd's own file format
// and points a drop-in at it.
//
// Three rules shape the code.
//
// The format is systemd's, not the shell's. `machine.env` holds lines
// like `export FOO=bar`, because it is sourced by a shell. systemd's
// `EnvironmentFile=` does not understand `export`: it reads the whole
// left of the `=` as the variable name, so `export FOO=bar` defines a
// variable literally named "export FOO" and FOO is never set. The
// systemd copy is therefore written without `export`, and a value is
// quoted the way systemd expects.
//
// Nothing reaches a service by accident. A variable the machine
// declares in `secret_env` reaches a service only when the operator
// names it in `systemd_env`.
//
// Secrets stay out of argv and out of the unit file. The drop-in names
// the file and the file holds the values, so the values never appear in
// a unit file, in argv, or in anything the kit prints.

package apply

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// kitSystemdEnvFile is the name of the systemd-format copy of the
// machine's environment, under the kit's landing directory.
const kitSystemdEnvFile = "systemd.env"

// kitSystemdDropin is the drop-in file name the kit writes into a unit's
// drop-in directory. It is the same name for every unit, so the kit's
// files are recognisable and a teardown can find them.
const kitSystemdDropin = "stratum-env.conf"

// kitSystemdStateFile is the name of the file the kit writes on the
// machine to remember which units it installed a drop-in for.
//
// Without it, a unit that is removed from the config keeps its drop-in
// forever: the kit no longer knows the unit exists, so nothing removes
// the file, and the drop-in points at an env file the kit no longer
// writes - which fails the unit on its next start.
const kitSystemdStateFile = "systemd-state.json"

// kitSystemdRestartPending is the name of the file the kit writes when a
// restart failed.
//
// The restart only runs when a file changed, so a failed restart would
// never be retried: the next apply sees the same files, decides nothing
// changed, and skips the restart - leaving the service running with its
// old environment and the apply reporting success. This file is the
// record that the restart still has to happen.
const kitSystemdRestartPending = "systemd-restart-pending"

// systemdState is what the kit remembers about the systemd wiring it
// installed on a machine.
//
// It holds no values - only which units were wired, and what the env
// file looked like, so the kit can tell a change from a no-op.
type systemdState struct {
	// Units are the units the kit wrote a drop-in for.
	Units []string `json:"units"`
}

// systemdEnvSelection picks the variables that may reach a systemd
// service.
//
// It returns the selected names and their values.
//
// The machine's `systemd_env` is the opt-in: only a name listed there is
// eligible. A name that is not listed is never handed to a service,
// even when the machine has the value.
//
// The machine's `env_policy` applies on top, so a denied name is
// stripped even when it was opted in. Deny wins over allow, the same way
// it wins inside the policy itself.
//
// A name that is opted in but has no value is an error, not a silent
// skip: the operator asked for the variable, and a service that quietly
// runs without it is worse than a failed apply.
//
// A name that the policy strips is reported too, but differently. A
// policy that strips every opted-in name means the two declarations
// contradict each other, and treating it as "nothing to hand over"
// would quietly tear the drop-in down and leave the service without the
// variable the operator asked for. The apply fails instead, naming the
// conflict.
func systemdEnvSelection(d *config.Doc, m config.Machine) ([]string, map[string]string, error) {
	var names []string
	values := map[string]string{}
	var stripped []string
	for _, name := range m.SystemdEnv {
		if !envAllowedByPolicy(name, m.EnvPolicy) {
			stripped = append(stripped, name)
			continue
		}
		if _, ok := m.SecretEnv[name]; !ok {
			return nil, nil, fmt.Errorf("systemd_env names %s but the machine has no value for it; declare it in secret_env", name)
		}
		value, err := systemdEnvValue(d, m, name)
		if err != nil {
			return nil, nil, err
		}
		names = append(names, name)
		values[name] = value
	}
	if len(names) == 0 && len(stripped) > 0 {
		return nil, nil, fmt.Errorf("env_policy strips every variable in systemd_env (%s); the opt-in and the policy contradict each other",
			strings.Join(stripped, ", "))
	}
	sort.Strings(names)
	return names, values, nil
}

// envAllowedByPolicy reports whether a variable name survives the
// machine's env policy.
//
// Deny wins over allow. With no allow list every name that is not denied
// is eligible. With a non-empty allow list only a matching name is.
func envAllowedByPolicy(name string, policy *config.EnvPolicy) bool {
	if policy == nil {
		return true
	}
	for _, pattern := range policy.Deny {
		if globMatch(pattern, name) {
			return false
		}
	}
	if len(policy.Allow) == 0 {
		return true
	}
	for _, pattern := range policy.Allow {
		if globMatch(pattern, name) {
			return true
		}
	}
	return false
}

// globMatch matches a name against a glob pattern.
//
// The patterns are the same syntax the kit already uses for
// `[kit].redact_env`: `*` matches any run of characters, `?` matches one.
// A pattern with no wildcard matches exactly.
func globMatch(pattern, name string) bool {
	if pattern == "" {
		return false
	}
	if !strings.ContainsAny(pattern, "*?") {
		return pattern == name
	}
	return globMatchHere(pattern, name)
}

// globMatchHere matches a name against a glob pattern with wildcards.
//
// It is a small recursive matcher rather than path.Match, because the
// kit's patterns are matched against a bare variable name and path.Match
// treats a "/" as a separator, which a variable name never has but a
// pattern may still contain.
func globMatchHere(pattern, name string) bool {
	if pattern == "" {
		return name == ""
	}
	switch pattern[0] {
	case '*':
		// A '*' matches any run of characters, including none.
		for i := 0; i <= len(name); i++ {
			if globMatchHere(pattern[1:], name[i:]) {
				return true
			}
		}
		return false
	case '?':
		if name == "" {
			return false
		}
		return globMatchHere(pattern[1:], name[1:])
	default:
		if name == "" || name[0] != pattern[0] {
			return false
		}
		return globMatchHere(pattern[1:], name[1:])
	}
}

// systemdEnvFile renders the environment as systemd reads it.
//
// Each line is `NAME=value`, with the value quoted the way systemd's
// `EnvironmentFile=` expects: a double-quoted value may span lines, and
// a backslash inside it escapes the next character. The kit quotes every
// value, so a value with a space, a quote or a dollar sign survives
// intact - and a value that begins with a quote character is not
// mistaken for the quoting itself.
func systemdEnvFile(values map[string]string, names []string) string {
	var sb strings.Builder
	for _, name := range names {
		sb.WriteString(name)
		sb.WriteString("=")
		sb.WriteString(systemdQuote(values[name]))
		sb.WriteString("\n")
	}
	return sb.String()
}

// systemdQuote renders a value as a systemd env-file value.
//
// The value is wrapped in double quotes, and the characters systemd
// treats specially inside them are escaped: a backslash, a double quote
// and a dollar sign.
//
// A newline is written LITERALLY, inside the quotes. Two other forms
// would lose it, and both were tried against real systemd 255:
//
//   - A backslash before the newline ("a\<newline>b") is a LINE
//     CONTINUATION: systemd discards the newline and joins the halves,
//     so the value arrives run together.
//   - A single-quoted value may span lines too, but systemd recognizes
//     no escape sequence inside single quotes, so an embedded single
//     quote cannot be written at all.
//
// A literal newline inside the double quotes survives: systemd reads
// "a<newline>b" as a two-line value.
func systemdQuote(value string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range value {
		switch r {
		case '\\':
			sb.WriteString(`\\`)
		case '"':
			sb.WriteString(`\"`)
		case '$':
			sb.WriteString(`\$`)
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

// systemdDropin renders the drop-in that points a unit at the env file.
//
// It is a drop-in rather than an edit of the unit file, so the component
// that owns the unit stays the owner of the unit file: the kit writes
// one file in a directory systemd merges into the unit, and the
// component's install script keeps owning `foo.service` itself.
//
// The path is `%h/.config/stratum/systemd.env`: systemd expands `%h` to
// the user's home, so the drop-in does not hard-code a path that would
// be wrong on another host.
func systemdDropin() string {
	return "[Service]\n" +
		"EnvironmentFile=%h/.config/stratum/" + kitSystemdEnvFile + "\n"
}

// systemdDropinPath is the path of the drop-in the kit writes for a unit,
// relative to the user's home.
func systemdDropinPath(unit string) string {
	return ".config/systemd/user/" + unit + ".d/" + kitSystemdDropin
}

// systemdInstallScript renders the script that installs the drop-ins.
//
// It writes the drop-in for each unit, reloads the manager, and restarts
// the units the kit owns - but only when something changed.
//
// The restart is what makes the values reach a running service. Without
// it the drop-in is written and the unit keeps the environment it was
// started with.
//
// A restart happens only when the env file or a drop-in actually
// changed. An apply that re-writes the same values must not interrupt a
// running session or start a unit the operator stopped: the drop-in is
// already in place and the unit already has these values.
//
// A unit the kit does not own is NOT restarted. Restarting a service
// stratum did not start is a heavier action than dropping an environment
// file into it, and the operator can restart it when they choose.
//
// The manager may be unavailable - a host with no user D-Bus, which the
// kit already treats as a normal condition elsewhere. Then there is no
// unit to reload and no unit to restart, so the script says so and
// succeeds: the drop-in is still on disk and takes effect the next time
// the unit is started.
func systemdInstallScript(units []systemdUnit) string {
	var sb strings.Builder
	sb.WriteString("set -e\n")
	// Keep a change the env-file step already saw: this runs right after
	// it, and a reset here would hide a rotated secret and skip the
	// restart the new value needs.
	sb.WriteString("changed=\"${changed:-0}\"\n")
	sb.WriteString("dir=\"$HOME/.config/systemd/user\"\n")
	sb.WriteString("have_manager=0\n")
	sb.WriteString("if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then\n")
	sb.WriteString("  have_manager=1\n")
	sb.WriteString("else\n")
	sb.WriteString("  echo '[warn] no usable systemd user session; the environment drop-in is in place and applies at the next start' >&2\n")
	sb.WriteString("fi\n")
	for _, u := range units {
		sb.WriteString("dropin=\"$HOME/" + systemdDropinPath(u.name) + "\"\n")
		sb.WriteString("mkdir -p \"$(dirname \"$dropin\")\"\n")
		// The drop-in is written only when its content differs, so an
		// unchanged apply leaves the file - and its mtime - alone.
		sb.WriteString("new=\"$(mktemp)\"\n")
		sb.WriteString("cat > \"$new\" <<'STRATUM_EOF'\n")
		sb.WriteString(systemdDropin())
		sb.WriteString("STRATUM_EOF\n")
		sb.WriteString("chmod 600 \"$new\"\n")
		sb.WriteString("if [ ! -f \"$dropin\" ] || ! cmp -s \"$new\" \"$dropin\"; then\n")
		sb.WriteString("  mv \"$new\" \"$dropin\"\n")
		sb.WriteString("  changed=1\n")
		sb.WriteString("else\n")
		sb.WriteString("  rm -f \"$new\"\n")
		sb.WriteString("fi\n")
		sb.WriteString("echo \"[ok] environment drop-in for " + u.name + "\"\n")
	}
	if len(units) > 0 {
		sb.WriteString("if [ \"$have_manager\" = 1 ]; then\n")
		sb.WriteString("  systemctl --user daemon-reload\n")
		// A restart that failed is recorded, so the next apply tries
		// again. Without it the restart only ever ran on a change, and
		// a failure would be swallowed for good: the service would keep
		// its old environment while the apply reported success.
		sb.WriteString("  if [ \"$changed\" = 1 ] || [ -f \"$HOME/" + kitLandingDir + "/" + kitSystemdRestartPending + "\" ]; then\n")
		// The pending file is cleared only if EVERY restart succeeded.
		// Clearing it per unit would lose a failure: with two owned
		// units, the first failing and the second succeeding would clear
		// the record, and the next apply would skip the restart of the
		// unit that never got its new environment.
		sb.WriteString("    failed=0\n")
		for _, u := range units {
			if !u.restart {
				continue
			}
			// A unit the component owns may not be restartable on this
			// host. A component can offer an optional service and the
			// operator can turn it off per machine, so the unit may
			// never have been installed. It may also be masked by the
			// operator, or have a broken unit file.
			//
			// Restarting any of those fails, and treating that as a
			// failed restart would leave the pending record set forever
			// and warn on every apply about a unit that can never
			// restart.
			//
			// So the unit's load state decides. Only a state that
			// means the unit exists as a real, startable unit is
			// restarted at all: "loaded" and "merged". Every other
			// state - not-found, masked, masked-runtime, bad-setting,
			// error - describes a unit that cannot be activated, so
			// there is nothing to restart and that is not a failure.
			//
			// The check is a positive list rather than a list of the
			// bad states, so a state nobody has thought of yet is
			// treated as "nothing to restart" instead of leaving a
			// pending record that can never clear.
			//
			// A state that cannot be read at all - systemctl
			// failing or answering empty - is NOT "nothing to
			// restart": it is a failed check, so it sets failed=1
			// and keeps the pending record for the next apply.
			//
			// A unit that CAN be restarted but fails to restart is
			// still a failure, because the service keeps its old
			// environment and the next apply has to retry it.
			sb.WriteString("    state=\"\"\n")
			sb.WriteString("    rc=0\n")
			sb.WriteString("    state=$(systemctl --user show --property=LoadState --value " + u.name + " 2>/dev/null) || rc=$?\n")
			sb.WriteString("    if [ \"$rc\" -ne 0 ] || [ -z \"$state\" ]; then\n")
			sb.WriteString("      failed=1\n")
			sb.WriteString("      echo \"[warn] cannot read the load state of " + u.name + "; the next apply retries it\" >&2\n")
			sb.WriteString("    else\n")
			sb.WriteString("      case \"$state\" in\n")
			sb.WriteString("        loaded|merged)\n")
			sb.WriteString("    if systemctl --user restart " + u.name + " >/dev/null 2>&1; then\n")
			sb.WriteString("      echo \"[ok] restarted " + u.name + "\"\n")
			sb.WriteString("    else\n")
			sb.WriteString("      failed=1\n")
			sb.WriteString("      echo \"[warn] restart of " + u.name + " failed; the next apply retries it\" >&2\n")
			sb.WriteString("    fi\n")
			sb.WriteString("          ;;\n")
			sb.WriteString("        *)\n")
			sb.WriteString("          echo \"[ok] " + u.name + " cannot be restarted; nothing to restart\"\n")
			sb.WriteString("          ;;\n")
			sb.WriteString("      esac\n")
			sb.WriteString("    fi\n")
		}
		sb.WriteString("    if [ \"$failed\" = 1 ]; then\n")
		sb.WriteString("      touch \"$HOME/" + kitLandingDir + "/" + kitSystemdRestartPending + "\"\n")
		sb.WriteString("    else\n")
		sb.WriteString("      rm -f \"$HOME/" + kitLandingDir + "/" + kitSystemdRestartPending + "\"\n")
		sb.WriteString("    fi\n")
		sb.WriteString("  fi\n")
		sb.WriteString("fi\n")
	}
	return sb.String()
}

// systemdUnit is one unit the kit wires the environment into.
type systemdUnit struct {
	// name is the unit name, for example "t3-transport.service".
	name string
	// restart says whether the kit restarts the unit. It is true for a
	// unit a component owns and false for a unit the machine only names.
	restart bool
}

// systemdTeardownScript renders the script that removes the kit's
// drop-ins.
//
// It removes the drop-in files the kit wrote and reloads the manager.
// It does not restart anything: a removed drop-in does not take effect
// until the unit is next started, and restarting a unit on the way out
// would be a change the teardown was not asked for.
//
// The unit names are validated before this script is rendered (see
// ValidSystemdUnitName), so they hold only letters, digits, and the
// separators systemd allows - no character that could end the quoting
// or start a substitution. The paths are still written inside double
// quotes, so a path with a space would still be one word.
func systemdTeardownScript(unitNames []string) string {
	var sb strings.Builder
	sb.WriteString("set -e\n")
	for _, name := range unitNames {
		// The names come from the state file on the machine, which a
		// local user can edit. A name that is not a plain unit name
		// would be spliced into the shell command, so it is dropped
		// rather than run: the kit only wrote drop-ins for plain names.
		if !config.ValidSystemdUnitName(name) {
			continue
		}
		sb.WriteString("rm -f \"$HOME/" + systemdDropinPath(name) + "\"\n")
		sb.WriteString("rmdir \"$HOME/.config/systemd/user/" + name + ".d\" 2>/dev/null || true\n")
	}
	return sb.String()
}

// systemdRemoveDropinsScript renders the script that removes the
// drop-ins of units the config no longer names.
//
// The units are removed one by one, without a manager reload: the
// install script that runs alongside this one reloads the manager
// afterwards.
func systemdRemoveDropinsScript(unitNames []string) string {
	if len(unitNames) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, name := range unitNames {
		// The names come from the state file on the machine, which a
		// local user can edit. A name that is not a plain unit name
		// would be spliced into the shell command, so it is dropped
		// rather than run: the kit only wrote drop-ins for plain names.
		if !config.ValidSystemdUnitName(name) {
			continue
		}
		sb.WriteString("rm -f \"$HOME/" + systemdDropinPath(name) + "\"\n")
		sb.WriteString("rmdir \"$HOME/.config/systemd/user/" + name + ".d\" 2>/dev/null || true\n")
	}
	return sb.String()
}

// systemdUnitsForMachine collects the units the kit wires the environment
// into, from the components the machine runs and the units the machine
// names.
//
// A component that owns a unit contributes it, and the kit restarts it:
// the component installed the service, so the component's own state is
// what the restart picks up.
//
// A unit the machine names contributes a drop-in and no restart.
//
// The same unit named twice - once by a component and once by the
// machine - is one unit, and it is restarted, because a component owns
// it.
func systemdUnitsForMachine(comps []*config.Component, m config.Machine) []systemdUnit {
	seen := map[string]bool{}
	var units []systemdUnit
	add := func(unit string, restart bool) {
		if unit == "" || seen[unit] {
			return
		}
		seen[unit] = true
		units = append(units, systemdUnit{name: unit, restart: restart})
	}
	for _, c := range comps {
		if c == nil {
			continue
		}
		add(c.ServiceUnit, true)
	}
	for _, unit := range m.ServiceUnits {
		add(unit, false)
	}
	sort.Slice(units, func(i, j int) bool { return units[i].name < units[j].name })
	return units
}

// systemdEnvValue resolves the value of one environment variable for the
// systemd file.
//
// The value comes from the machine's `secret_env`, resolved through the
// secret registry, so the value never appears in the kit's own output.
func systemdEnvValue(d *config.Doc, m config.Machine, name string) (string, error) {
	secretName, ok := m.SecretEnv[name]
	if !ok {
		return "", fmt.Errorf("no secret for %s", name)
	}
	return resolveSecret(d, secretName)
}
