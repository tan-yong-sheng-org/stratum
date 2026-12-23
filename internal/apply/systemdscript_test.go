package apply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The scripts the kit runs on the machine: the install step, the
// teardown, and the apply that combines them, including the state the
// kit keeps between runs.

func TestSystemdInstallScriptRestartsOnlyOwnedUnits(t *testing.T) {
	units := []systemdUnit{
		{name: "owned.service", restart: true},
		{name: "foreign.service", restart: false},
	}
	script := systemdInstallScript(units)
	if !strings.Contains(script, "systemctl --user restart owned.service") {
		t.Errorf("the script does not restart the owned unit:\n%s", script)
	}
	if strings.Contains(script, "restart foreign.service") {
		t.Errorf("the script restarts a unit the kit does not own:\n%s", script)
	}
	if !strings.Contains(script, "systemctl --user daemon-reload") {
		t.Errorf("the script does not reload the manager:\n%s", script)
	}
	// The drop-in is written for every unit.
	for _, u := range units {
		if !strings.Contains(script, systemdDropinPath(u.name)) {
			t.Errorf("the script writes no drop-in for %s:\n%s", u.name, script)
		}
	}
	assertShellSyntax(t, script)
}

func TestSystemdInstallScriptSurvivesNoSystemd(t *testing.T) {
	// A host with no user D-Bus has no manager to reload and no unit to
	// restart. The script says so and succeeds: the drop-in is still on
	// disk and takes effect at the next start.
	script := systemdInstallScript([]systemdUnit{{name: "a.service", restart: true}})
	if !strings.Contains(script, "show-environment") {
		t.Errorf("the script does not check for a usable manager:\n%s", script)
	}
	if !strings.Contains(script, "no usable systemd user session") {
		t.Errorf("the script does not report a missing manager:\n%s", script)
	}
	assertShellSyntax(t, script)
}

func TestSystemdTeardownScriptRemovesTheDropins(t *testing.T) {
	units := []string{"a.service", "b.service"}
	script := systemdTeardownScript(units)
	for _, u := range units {
		if !strings.Contains(script, "rm -f \"$HOME/"+systemdDropinPath(u)+"\"") {
			t.Errorf("the script does not remove the drop-in for %s:\n%s", u, script)
		}
	}
	// A teardown does not restart anything: that would be a change the
	// teardown was not asked for.
	if strings.Contains(script, "restart") {
		t.Errorf("the teardown script restarts a unit:\n%s", script)
	}
	assertShellSyntax(t, script)
}

func TestSystemdEnvInstallScriptSetsAMode(t *testing.T) {
	script := systemdEnvInstallScript("/tmp/stratum-x/secrets/systemd.env")
	if !strings.Contains(script, "install -m 600") {
		t.Errorf("the env file is not installed with mode 0600:\n%s", script)
	}
	if !strings.Contains(script, kitSystemdEnvFile) {
		t.Errorf("the script does not install the systemd env file:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A unit the kit wired before but the config no longer names keeps a
// drop-in pointing at an env file the kit no longer writes. That
// drop-in fails the unit on its next start, so the kit removes the
// drop-ins of units it no longer wires.
func TestSystemdRemoveDropinsScriptRemovesStaleUnits(t *testing.T) {
	script := systemdRemoveDropinsScript([]string{"old.service"})
	if !strings.Contains(script, systemdDropinPath("old.service")) {
		t.Errorf("the script does not remove the stale drop-in:\n%s", script)
	}
	assertShellSyntax(t, script)
}

func TestSystemdRemoveDropinsScriptIsEmptyForNoStaleUnits(t *testing.T) {
	if script := systemdRemoveDropinsScript(nil); script != "" {
		t.Errorf("script = %q, want empty when every unit is still wired", script)
	}
}

// The units the kit wired are remembered on the machine, so a later
// apply knows which drop-ins it owns even after the config stops naming
// those units.
func TestSystemdStateWriteScriptRecordsTheUnits(t *testing.T) {
	script := systemdStateWriteScript([]systemdUnit{{name: "b.service"}, {name: "a.service"}})
	if !strings.Contains(script, kitSystemdStateFile) {
		t.Errorf("the script does not write the state file:\n%s", script)
	}
	if !strings.Contains(script, `"units":["a.service","b.service"]`) {
		t.Errorf("the script does not record the units:\n%s", script)
	}
	// The record holds no values - only names.
	if strings.Contains(script, "s3cret") {
		t.Errorf("the state file holds a value:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A unit name reaches a shell command in the teardown script. A name
// carrying a quote or a backtick would otherwise be executed rather
// than used as a path, so the teardown drops it - exactly as the
// removal path does.
//
// It drops it rather than refusing to run: the names come from the
// state file on the machine, which a local user can edit, and the only
// thing that deletes the state file is this same teardown. Refusing
// would leave one bad name in a well-formed record failing every later
// apply, with no way out but hand-editing the machine.
func TestTeardownDropsAnUnsafeUnitName(t *testing.T) {
	script := systemdTeardownAllScript([]string{"ok.service", "a.service; touch /tmp/pwned2"})
	if strings.Contains(script, "touch /tmp/pwned2") {
		t.Errorf("an unsafe unit name reached the shell:\n%s", script)
	}
	if !strings.Contains(script, systemdDropinPath("ok.service")) {
		t.Errorf("the safe unit's drop-in was not removed:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// An unchanged apply must not restart a unit: the drop-in and the env
// file are the same, so the running service already has these values.
// A restart would interrupt a live session for nothing.
func TestSystemdInstallScriptRestartsOnlyWhenTheDropinChanged(t *testing.T) {
	script := systemdInstallScript([]systemdUnit{{name: "a.service", restart: true}})
	// The change is detected by comparing the new drop-in with the one
	// on disk.
	if !strings.Contains(script, "cmp -s") {
		t.Errorf("the script does not compare the drop-in with the one on disk:\n%s", script)
	}
	if !strings.Contains(script, "changed=1") {
		t.Errorf("the script does not record that something changed:\n%s", script)
	}
	// The restart is inside the change guard.
	restart := strings.Index(script, "systemctl --user restart")
	guard := strings.Index(script, `if [ "$changed" = 1 ]`)
	if restart < 0 || guard < 0 || guard > restart {
		t.Errorf("the restart is not guarded by the change check:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A drop-in that changed on disk is a change, and the unit restarts.
//
// The text-inspection test above proves the script HAS the comparison;
// this one runs it. The env file is unchanged (the env-file step is not
// part of this script), but the drop-in on disk differs from what the
// script writes, so `changed` must become 1 and the owned unit must
// restart. A regression that stops treating a drop-in-only change as
// changed would pass the text test and fail here.
func TestSystemdInstallScriptRestartsOnAChangedDropin(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	// The env file is already the NEW one, so only the drop-in on disk
	// differs from what the script writes.
	prepareSystemdMachine(t, home, "TOKEN=\"same\"\n", units)
	// A differing drop-in: the comparison must see a change.
	dropin := filepath.Join(home, systemdDropinPath("a.service"))
	if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := systemdInstallScript(units)

	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	// The stand-in has to answer the load-state question, because the
	// script only restarts a unit whose load state says it is a real,
	// startable unit.
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + logPath + "'\n" +
		"case \"$*\" in\n" +
		"  *\"show --property=LoadState --value\"*) echo loaded ;;\n" +
		"esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script failed: %v:\n%s", err, out)
	}
	b, _ := os.ReadFile(logPath)
	if !strings.Contains(string(b), "restart a.service") {
		t.Errorf("a changed drop-in did not restart the unit; systemctl log:\n%s", b)
	}
}

// A restart that failed has to be tried again by the next apply. The
// restart only runs when a file changed, so a failure swallowed here
// would never be retried: the service would keep its old environment
// while every later apply reported success.
func TestFailedRestartIsRecordedForTheNextApply(t *testing.T) {
	script := systemdInstallScript([]systemdUnit{{name: "a.service", restart: true}})
	if !strings.Contains(script, kitSystemdRestartPending) {
		t.Errorf("the script does not record a failed restart:\n%s", script)
	}
	// The failure is detected, not swallowed.
	if !strings.Contains(script, "systemctl --user restart a.service >/dev/null 2>&1; then") {
		t.Errorf("the restart failure is not tested:\n%s", script)
	}
	// The next apply retries: the restart also runs when the pending
	// file is there, even though nothing changed.
	if !strings.Contains(script, `-f "$HOME/`+kitLandingDir+`/`+kitSystemdRestartPending+`" ]`) {
		t.Errorf("a pending restart does not force the restart:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A pending record is cleared only if EVERY restart succeeded. Clearing
// it per unit would lose a failure: with two owned units, the first
// failing and the second succeeding would clear the record, and the
// next apply would skip the restart of the unit that never got its new
// environment.
func TestPendingRestartSurvivesAFailedUnitAndASuccessfulOne(t *testing.T) {
	script := systemdInstallScript([]systemdUnit{
		{name: "a.service", restart: true},
		{name: "b.service", restart: true},
	})
	// The pending file is cleared ONCE, after every restart, and only
	// when one of them failed. A clear inside the per-unit loop would
	// lose the failure: the first unit failing and the second
	// succeeding would clear the record, and the next apply would skip
	// the restart of the unit that never got its new environment.
	clear := "rm -f \"$HOME/" + kitLandingDir + "/" + kitSystemdRestartPending + "\""
	if n := strings.Count(script, clear); n != 1 {
		t.Errorf("the pending record is cleared %d times, want exactly 1:\n%s", n, script)
	}
	// The record is written when a restart failed.
	if !strings.Contains(script, `if [ "$failed" = 1 ]; then`) {
		t.Errorf("a failed restart is not recorded:\n%s", script)
	}
	// The clear sits AFTER the last restart, so it cannot clear a
	// failure recorded by an earlier unit.
	clearAt := strings.Index(script, clear)
	lastRestart := strings.LastIndex(script, "systemctl --user restart")
	if clearAt < lastRestart {
		t.Errorf("the pending record is cleared before the restarts finish:\n%s", script)
	}
	// A failing unit sets the flag.
	if !strings.Contains(script, "failed=1") {
		t.Errorf("a failed restart does not set the flag:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// The teardown removes the pending record too. It is the kit's own
// file, it survives the teardown otherwise, and a teardown that leaves
// it behind would make the next apply restart a unit the teardown just
// unwired.
func TestTeardownRemovesThePendingRestartRecord(t *testing.T) {
	script := systemdTeardownAllScript([]string{"a.service"})
	if !strings.Contains(script, "rm -f \"$HOME/"+kitLandingDir+"/"+kitSystemdRestartPending+"\"") {
		t.Errorf("the teardown leaves the pending record behind:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// The env file holds secret values. Its mode has to be 0600 on every
// apply, not only when the content changed: a file that was copied or
// chmodded wider would otherwise stay world-readable.
func TestSystemdEnvInstallScriptRestoresTheModeWhenUnchanged(t *testing.T) {
	script := systemdEnvInstallScript("/tmp/stratum-x/secrets/systemd.env")
	// The chmod has to sit in the unchanged branch, next to changed=0.
	unchanged := strings.Index(script, "changed=0")
	chmod := strings.Index(script, `chmod 600 "$dir/`)
	install := strings.Index(script, "install -m 600")
	if unchanged < 0 || chmod < 0 || install < 0 {
		t.Fatalf("the script does not have the expected shape:\n%s", script)
	}
	if chmod < unchanged || chmod > install {
		t.Errorf("the mode is not restored in the unchanged branch:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// The env file is only replaced when its content differs. An apply that
// re-writes the same values must not count as a change.
func TestSystemdEnvInstallScriptOnlyReplacesAChangedFile(t *testing.T) {
	script := systemdEnvInstallScript("/tmp/stratum-x/secrets/systemd.env")
	if !strings.Contains(script, "cmp -s") {
		t.Errorf("the script does not compare the env file with the one on disk:\n%s", script)
	}
	if !strings.Contains(script, "changed=1") {
		t.Errorf("the script does not record that the env file changed:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// The env file holds secret values. When the kit stops wiring systemd,
// the file must go with it - a file nothing maintains is a file nothing
// removes. This holds even when no units remain at all.
func TestTeardownRemovesTheEnvFileEvenWithNoUnits(t *testing.T) {
	script := systemdTeardownAllScript(nil)
	if !strings.Contains(script, kitSystemdEnvFile) {
		t.Errorf("the teardown does not remove the env file:\n%s", script)
	}
	if !strings.Contains(script, kitSystemdStateFile) {
		t.Errorf("the teardown does not remove the state file:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A teardown with units removes their drop-ins as well as the files.
func TestTeardownRemovesDropinsAndFiles(t *testing.T) {
	script := systemdTeardownAllScript([]string{"a.service"})
	for _, want := range []string{systemdDropinPath("a.service"), kitSystemdEnvFile, kitSystemdStateFile} {
		if !strings.Contains(script, want) {
			t.Errorf("the teardown script does not remove %q:\n%s", want, script)
		}
	}
	assertShellSyntax(t, script)
}

// A unit the kit wired before but the config no longer names keeps a
// drop-in pointing at an env file the kit no longer writes. That
// drop-in fails the unit on its next start, so the apply removes it.
//
// The prior record is read ON THE TARGET, inside the same script that
// installs the new drop-ins and writes the new record: two applies
// that overlap can no longer interleave a read with another apply's
// write.
func TestSystemdApplyScriptRemovesStaleUnits(t *testing.T) {
	script := systemdApplyScript(
		[]systemdUnit{{name: "kept.service", restart: true}},
		"/tmp/stratum-x/secrets/systemd.env")
	// The script reads the prior record from the state file on the
	// target, not from a value the plan captured earlier.
	if !strings.Contains(script, kitSystemdStateFile) {
		t.Errorf("the script does not read the state file:\n%s", script)
	}
	// The unit that is still wired keeps its drop-in.
	if !strings.Contains(script, systemdDropinPath("kept.service")) {
		t.Errorf("the script does not install the drop-in for the wired unit:\n%s", script)
	}
	// The state records the units that are now wired.
	if !strings.Contains(script, `"units":["kept.service"]`) {
		t.Errorf("the script does not record the wired units:\n%s", script)
	}
	// The stale drop-in has to go BEFORE the manager reload, which
	// lives in the install script. A drop-in removed after the reload
	// stays in the manager's memory: the unit keeps its old
	// EnvironmentFile= and, on its next start, reads the env file this
	// same apply just wrote with fresh secret values.
	removal := strings.Index(script, "rm -f \"$HOME/.config/systemd/user/$name.d/stratum-env.conf\"")
	reload := strings.Index(script, "daemon-reload")
	if removal < 0 || reload < 0 || removal > reload {
		t.Errorf("the stale drop-in is not removed before the manager reload:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// unitsNotIn returns the units that are no longer wired.
func prepareSystemdMachine(t *testing.T, home, envContent string, units []systemdUnit) {
	t.Helper()
	envPath := filepath.Join(home, kitLandingDir, kitSystemdEnvFile)
	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(envPath, []byte(envContent), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, u := range units {
		p := filepath.Join(home, systemdDropinPath(u.name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(systemdDropin()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// A rotated secret that changes only the env file must still restart the
// unit: the service reads the file at start, so it keeps the old value
// until it restarts. The step that writes the drop-in runs after the
// step that writes the env file, and must not reset its change flag.
func TestEnvFileOnlyChangeStillRestarts(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	// The machine already has the NEW drop-in, so only the env file
	// differs.
	prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

	tmp := filepath.Join(t.TempDir(), "systemd.env")
	if err := os.WriteFile(tmp, []byte(systemdEnvFile(map[string]string{"TOKEN": "new"}, []string{"TOKEN"})), 0o600); err != nil {
		t.Fatal(err)
	}
	script := systemdEnvInstallScript(tmp) + systemdInstallScript(units)

	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	// The stand-in has to answer the load-state question, because the
	// script only restarts a unit whose load state says it is a real,
	// startable unit.
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + logPath + "'\n" +
		"case \"$*\" in\n" +
		"  *\"show --property=LoadState --value\"*) echo loaded ;;\n" +
		"esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script failed: %v:\n%s", err, out)
	}
	b, _ := os.ReadFile(logPath)
	if !strings.Contains(string(b), "restart a.service") {
		t.Errorf("a rotated value did not restart the unit; systemctl log:\n%s", b)
	}
}

// An apply of the same values changes no file, so the unit is not
// restarted: a restart interrupts a live session for nothing.
func TestUnchangedApplyDoesNotRestart(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	values := map[string]string{"TOKEN": "same"}
	prepareSystemdMachine(t, home, systemdEnvFile(values, []string{"TOKEN"}), units)

	tmp := filepath.Join(t.TempDir(), "systemd.env")
	if err := os.WriteFile(tmp, []byte(systemdEnvFile(values, []string{"TOKEN"})), 0o600); err != nil {
		t.Fatal(err)
	}
	script := systemdEnvInstallScript(tmp) + systemdInstallScript(units)

	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	// The stand-in has to answer the load-state question, because the
	// script only restarts a unit whose load state says it is a real,
	// startable unit.
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + logPath + "'\n" +
		"case \"$*\" in\n" +
		"  *\"show --property=LoadState --value\"*) echo loaded ;;\n" +
		"esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script failed: %v:\n%s", err, out)
	}
	b, _ := os.ReadFile(logPath)
	if strings.Contains(string(b), "restart") {
		t.Errorf("an unchanged apply restarted a unit; systemctl log:\n%s", b)
	}
	if !strings.Contains(string(b), "daemon-reload") {
		t.Errorf("an unchanged apply skipped daemon-reload; systemctl log:\n%s", b)
	}
}

// A stale unit name is read from the state file on the machine, which a
// local user can edit. A name carrying shell syntax would be spliced
// into the removal command, so a name that is not a plain unit name is
// dropped.
func TestRemoveDropinsScriptDropsAnUnsafeName(t *testing.T) {
	script := systemdRemoveDropinsScript([]string{
		"ok.service",
		"bad; touch /tmp/pwned",
		"also$(whoami)",
	})
	if strings.Contains(script, "touch /tmp/pwned") || strings.Contains(script, "whoami") {
		t.Errorf("an unsafe unit name reached the shell:\n%s", script)
	}
	if !strings.Contains(script, systemdDropinPath("ok.service")) {
		t.Errorf("the safe unit's drop-in was not removed:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A teardown deletes the env file, but the manager still remembers the
// EnvironmentFile= from the drop-in it loaded. Without a reload the unit
// fails its next start on a file that is gone, so the reload comes after
// the files are removed.
func TestTeardownReloadsTheManagerAfterRemovingFiles(t *testing.T) {
	script := systemdTeardownAllScript([]string{"a.service"})
	reload := strings.Index(script, "daemon-reload")
	envGone := strings.Index(script, kitSystemdEnvFile)
	if reload < 0 {
		t.Fatalf("the teardown does not reload the manager:\n%s", script)
	}
	if envGone < 0 || envGone > reload {
		t.Errorf("the reload runs before the env file is removed:\n%s", script)
	}
	// A teardown must not restart the unit: the caller decides whether
	// the unit keeps running. The check is for the command, not for the
	// word: the teardown removes the pending-restart record, whose name
	// carries the word.
	if strings.Contains(script, "systemctl --user restart") {
		t.Errorf("the teardown restarts a unit:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// A teardown deletes the env file, and a drop-in that points at it
// fails the unit on its next start. So the teardown must remove the
// drop-in of a unit the kit wired before and the config no longer
// names - not only the units the config names now.
//
// The teardown reads the kit's record of what it wired, so the test
// drives the real teardown against a fake origin that answers the state
// read with a record naming a unit the config does not.
func TestTeardownRemovesTheDropinOfAUnitTheConfigNoLongerNames(t *testing.T) {
	d, m, calls := systemdStateOrigin(t, `{"units":["old.service"]}`)
	mc, err := newCtx(d, "box", m)
	if err != nil {
		t.Fatal(err)
	}
	if err := teardownSystemdEnvByName(mc, []string{"new.service"}); err != nil {
		t.Fatal(err)
	}
	got := callsFile(t, calls)
	if !strings.Contains(got, systemdDropinPath("old.service")) {
		t.Errorf("the drop-in of the unit the config no longer names was not removed:\n%s", got)
	}
}

// systemdStateOrigin wires a Doc to a fake origin that answers the kit's
// state read with the given record, and records every command it is
// asked to run.
func systemdStateOrigin(t *testing.T, record string) (*config.Doc, config.Machine, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	calls := filepath.Join(dir, "calls")
	script := `#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  exec)
    echo "$*" >> "$CALLS"
    # The kit reads its record of what it wired with a cat; that read is
    # answered with the record the test wants.
    case "$*" in
      *systemd-state.json*) printf '%s\n' "$STATE" ;;
    esac
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CALLS", calls)
	t.Setenv("STATE", record)

	instance := "work1"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "exec", "push"}},
		},
		Components: map[string]*config.Component{},
	}
	m := config.Machine{Origin: &instance}
	return d, m, calls
}

// The stale-unit removal is a script that runs on the target, so the
// test runs it there too: it reads the prior record from the state
// file and removes the drop-ins of the units the config no longer names.
//
// A removed unit whose name is part of a wired one must still lose its
// drop-in. A substring test would keep it, and the drop-in keeps
// injecting a fresh secret through EnvironmentFile.
func TestSystemdRemoveStaleDropinsScriptRemovesOnlyTheUnwiredUnits(t *testing.T) {
	home := t.TempDir()
	// The prior record names three units: one that stays wired, one
	// that is removed, and one whose name is PART OF the wired unit's
	// name.
	prior := []systemdUnit{
		{name: "myapp.service"},
		{name: "gone.service"},
		{name: "app.service"},
	}
	prepareSystemdMachine(t, home, "TOKEN=\"v\"\n", prior)
	stateDir := filepath.Join(home, kitLandingDir)
	if err := os.WriteFile(filepath.Join(stateDir, kitSystemdStateFile),
		[]byte(`{"units":["myapp.service","gone.service","app.service"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// The apply wires only myapp.service.
	script := systemdRemoveStaleDropinsScript([]systemdUnit{{name: "myapp.service"}})
	if script == "" {
		t.Fatal("the removal script is empty")
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the removal script failed: %v:\n%s", err, out)
	}

	// The wired unit keeps its drop-in.
	if _, err := os.Stat(filepath.Join(home, systemdDropinPath("myapp.service"))); err != nil {
		t.Errorf("the wired unit lost its drop-in: %v", err)
	}
	// The removed unit loses its drop-in.
	if _, err := os.Stat(filepath.Join(home, systemdDropinPath("gone.service"))); !os.IsNotExist(err) {
		t.Errorf("the stale unit kept its drop-in: %v", err)
	}
	// The unit whose name is part of the wired unit's name also loses
	// its drop-in: the comparison is by whole name, so "app.service"
	// is not the same unit as "myapp.service".
	if _, err := os.Stat(filepath.Join(home, systemdDropinPath("app.service"))); !os.IsNotExist(err) {
		t.Errorf("the stale unit kept its drop-in: %v", err)
	}
}

// The unit-name check that guards the removal has to accept every name
// the grammar allows and refuse every name it does not.
//
// An underscore is allowed, so a unit named "my_app.service" is a unit
// and its stale drop-in must go. A traversal is not allowed: the name
// is spliced into a path, so "../../etc/evil.service" must not be
// turned into a removal outside the systemd user directory.
//
// The two are checked against the same pattern, so they are checked
// together: a pattern that refused underscores would keep a stale
// drop-in, and a pattern that allowed a slash would remove something
// outside the directory.
func TestSystemdRemoveStaleDropinsScriptChecksTheUnitNameGrammar(t *testing.T) {
	home := t.TempDir()
	// An underscore is in the grammar. A traversal is not.
	underscore := "my_app.service"
	traversal := "../../../evil.service"
	prior := []systemdUnit{{name: underscore}, {name: traversal}}
	prepareSystemdMachine(t, home, "TOKEN=\"v\"\n", prior)
	stateDir := filepath.Join(home, kitLandingDir)
	state := `{"units":["` + underscore + `","` + traversal + `"]}`
	if err := os.WriteFile(filepath.Join(stateDir, kitSystemdStateFile),
		[]byte(state), 0o600); err != nil {
		t.Fatal(err)
	}

	// The apply wires one unrelated unit, so both prior units are
	// stale.
	script := systemdRemoveStaleDropinsScript([]systemdUnit{{name: "kept.service"}})
	if script == "" {
		t.Fatal("the removal script is empty")
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the removal script failed: %v:\n%s", err, out)
	}

	// The underscore is a legal unit name, so its drop-in goes.
	if _, err := os.Stat(filepath.Join(home, systemdDropinPath(underscore))); !os.IsNotExist(err) {
		t.Errorf("the stale unit with an underscore kept its drop-in: %v", err)
	}
	// The traversal names a path outside the systemd user directory, so
	// nothing outside it may be touched. The drop-in the fixture wrote
	// for the traversal name is under the unit directory and is left
	// alone, and so is anything outside it.
	outside := filepath.Join(home, "..", "..", "..", "evil.service.d", "stratum-env.conf")
	if _, err := os.Stat(outside); err == nil {
		t.Errorf("the removal script wrote outside the systemd user directory: %v", outside)
	}
	// The drop-in the fixture wrote for the traversal name stays: the
	// name is not a unit name, so it is not a unit and nothing is
	// removed for it.
	if _, err := os.Stat(filepath.Join(home, systemdDropinPath(traversal))); err != nil {
		t.Errorf("the script removed a drop-in for a name that is not a unit: %v", err)
	}
}

// A component can own a unit that is not installed on the host: the
// component offers an optional service and the operator turned it off
// for this machine. Restarting a unit that was never installed fails,
// and treating that as a failed restart left the pending-restart record
// set forever, so every later apply warned about a unit nobody wanted.
//
// So a unit that is not installed must not be a failure, and must not
// leave the pending record behind.
func TestRestartOfAUnitThatIsNotInstalledIsNotAFailure(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

	// A systemctl that knows about the manager but has no such unit.
	bin := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	script := `#!/usr/bin/env bash
echo "$*" >> "` + logPath + `"
case "$*" in
  *show-environment*) exit 0 ;;
  *daemon-reload*) exit 0 ;;
  *"show --property=LoadState --value a.service"*) echo not-found; exit 0 ;;
  *restart*) exit 5 ;;
  *) exit 0 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	// The drop-in on disk differs from what the script writes, so the
	// script sees a change and the restart path runs.
	dropin := filepath.Join(home, systemdDropinPath("a.service"))
	if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	generated := systemdInstallScript(units)
	cmd := exec.Command("bash", "-c", generated)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the script failed: %v:\n%s", err, out)
	}
	// The unit was not installed, so no restart was attempted.
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(log), "restart a.service") {
		t.Errorf("the script restarted a unit that is not installed:\n%s", log)
	}
	// And no pending record is left behind.
	pending := filepath.Join(home, kitLandingDir, kitSystemdRestartPending)
	if _, err := os.Stat(pending); err == nil {
		t.Errorf("a unit that is not installed left the pending-restart record behind")
	}
}

// A unit that IS installed but fails to restart is still a failure: the
// service keeps its old environment, so the next apply has to retry.
func TestRestartOfAnInstalledUnitThatFailsIsStillAFailure(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

	bin := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	script := `#!/usr/bin/env bash
echo "$*" >> "` + logPath + `"
case "$*" in
  *show-environment*) exit 0 ;;
  *daemon-reload*) exit 0 ;;
  *"show --property=LoadState --value a.service"*) echo loaded; exit 0 ;;
  *restart*) exit 1 ;;
  *) exit 0 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	// The drop-in on disk differs from what the script writes, so the
	// script sees a change and the restart path runs.
	dropin := filepath.Join(home, systemdDropinPath("a.service"))
	if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	generated := systemdInstallScript(units)
	cmd := exec.Command("bash", "-c", generated)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the script failed: %v:\n%s", err, out)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(log), "restart a.service") {
		t.Errorf("the script did not restart the installed unit:\n%s", log)
	}
	pending := filepath.Join(home, kitLandingDir, kitSystemdRestartPending)
	if _, err := os.Stat(pending); err != nil {
		t.Errorf("a failed restart did not leave the pending-restart record behind")
	}
}

// A unit whose LoadState is "merged" - a unit that exists only as a
// merge of other unit files - is still a real, startable unit, so it
// must be restarted like "loaded". Dropping it from the list would
// leave the service on its old environment forever.
func TestAMergedUnitIsRestarted(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

	bin := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	script := `#!/usr/bin/env bash
echo "$*" >> "` + logPath + `"
case "$*" in
  *show-environment*) exit 0 ;;
  *daemon-reload*) exit 0 ;;
  *"show --property=LoadState --value a.service"*) echo merged; exit 0 ;;
  *restart*) exit 0 ;;
  *) exit 0 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	dropin := filepath.Join(home, systemdDropinPath("a.service"))
	if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	generated := systemdInstallScript(units)
	cmd := exec.Command("bash", "-c", generated)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the script failed: %v:\n%s", err, out)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(log), "restart a.service") {
		t.Errorf("the script did not restart a merged unit:\n%s", log)
	}
	pending := filepath.Join(home, kitLandingDir, kitSystemdRestartPending)
	if _, err := os.Stat(pending); err == nil {
		t.Errorf("a restarted merged unit left the pending-restart record behind")
	}
}

// A LoadState that cannot be read - systemctl failing, or answering
// with nothing - is not "nothing to restart". It is a failed check:
// the script must keep the pending record so the next apply retries,
// and must not restart a unit whose state it does not know.
func TestAnUnreadableLoadStateIsAFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		answer string
		rc     int
	}{
		{name: "systemctl fails", answer: "", rc: 1},
		{name: "systemctl answers empty", answer: "", rc: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			units := []systemdUnit{{name: "a.service", restart: true}}
			home := t.TempDir()
			prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

			bin := t.TempDir()
			logPath := filepath.Join(t.TempDir(), "systemctl.log")
			script := `#!/usr/bin/env bash
echo "$*" >> "` + logPath + `"
case "$*" in
  *show-environment*) exit 0 ;;
  *daemon-reload*) exit 0 ;;
  *"show --property=LoadState --value a.service"*) printf '%s' "` + tc.answer + `"; exit ` + strconv.Itoa(tc.rc) + ` ;;
  *restart*) exit 0 ;;
  *) exit 0 ;;
esac
`
			if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}

			dropin := filepath.Join(home, systemdDropinPath("a.service"))
			if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
				t.Fatal(err)
			}

			generated := systemdInstallScript(units)
			cmd := exec.Command("bash", "-c", generated)
			cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("the script failed: %v:\n%s", err, out)
			}
			log, err := os.ReadFile(logPath)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(log), "restart a.service") {
				t.Errorf("the script restarted a unit whose load state it could not read:\n%s", log)
			}
			pending := filepath.Join(home, kitLandingDir, kitSystemdRestartPending)
			if _, err := os.Stat(pending); err != nil {
				t.Errorf("an unreadable load state did not leave the pending-restart record behind")
			}
		})
	}
}

// The check reads the unit's load state from systemd. The stand-in
// tests above prove the control flow; this one proves the question the
// script asks is one systemd actually answers the way the script
// expects. Only the absent-unit answer is probed here: a "present"
// probe would have to write a unit file into the operator's own user
// manager and reload it, which a test must not do. The present case
// is covered by the stand-in tests.
//
// It is skipped on a host with no user systemd session, because there
// is nothing to ask.
func TestLoadStateDistinguishesAnAbsentUnitFromAPresentOne(t *testing.T) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		t.Skip("systemctl is not available")
	}
	if out, err := exec.Command("systemctl", "--user", "show-environment").CombinedOutput(); err != nil {
		t.Skipf("no user systemd session on this host: %v: %s", err, out)
	}

	absent := "stratum-definitely-absent-" + t.Name() + ".service"
	state, err := exec.Command("systemctl", "--user", "show",
		"--property=LoadState", "--value", absent).Output()
	if err != nil {
		t.Fatalf("could not ask systemd about a unit that does not exist: %v", err)
	}
	if got := strings.TrimSpace(string(state)); got != "not-found" {
		t.Errorf("systemd reports %q for a unit that does not exist, want %q", got, "not-found")
	}
}

// A unit that can never be restarted - masked by the operator, or
// broken by a bad unit file - would fail every restart. Treating that
// as a failed restart left the pending record set forever, so the apply
// warned about a unit that could never restart.
func TestRestartOfAUnitThatCannotBeRestartedIsNotAFailure(t *testing.T) {
	for _, state := range []string{"masked", "masked-runtime", "bad-setting", "error"} {
		t.Run(state, func(t *testing.T) {
			units := []systemdUnit{{name: "a.service", restart: true}}
			home := t.TempDir()
			prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

			bin := t.TempDir()
			logPath := filepath.Join(t.TempDir(), "systemctl.log")
			script := `#!/usr/bin/env bash
echo "$*" >> "` + logPath + `"
case "$*" in
  *show-environment*) exit 0 ;;
  *daemon-reload*) exit 0 ;;
  *"show --property=LoadState --value a.service"*) echo ` + state + `; exit 0 ;;
  *restart*) exit 5 ;;
  *) exit 0 ;;
esac
`
			if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}

			// The drop-in on disk differs from what the script writes, so
			// the script sees a change and the restart path runs.
			dropin := filepath.Join(home, systemdDropinPath("a.service"))
			if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
				t.Fatal(err)
			}

			generated := systemdInstallScript(units)
			cmd := exec.Command("bash", "-c", generated)
			cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("the script failed: %v:\n%s", err, out)
			}
			log, err := os.ReadFile(logPath)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(log), "restart a.service") {
				t.Errorf("the script restarted a unit in state %s:\n%s", state, log)
			}
			pending := filepath.Join(home, kitLandingDir, kitSystemdRestartPending)
			if _, err := os.Stat(pending); err == nil {
				t.Errorf("a unit in state %s left the pending-restart record behind", state)
			}
		})
	}
}

// A load state nobody has thought of yet must not leave a pending
// record that can never clear. The check is a positive list of the
// states that mean "this unit is a real, startable unit", so an
// unknown state falls into "nothing to restart".
func TestAnUnknownLoadStateIsTreatedAsNothingToRestart(t *testing.T) {
	units := []systemdUnit{{name: "a.service", restart: true}}
	home := t.TempDir()
	prepareSystemdMachine(t, home, "TOKEN=\"old\"\n", units)

	bin := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "systemctl.log")
	script := `#!/usr/bin/env bash
echo "$*" >> "` + logPath + `"
case "$*" in
  *show-environment*) exit 0 ;;
  *daemon-reload*) exit 0 ;;
  *"show --property=LoadState --value a.service"*) echo some-future-state; exit 0 ;;
  *restart*) exit 5 ;;
  *) exit 0 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	dropin := filepath.Join(home, systemdDropinPath("a.service"))
	if err := os.WriteFile(dropin, []byte("[Service]\nEnvironmentFile=/old/path\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	generated := systemdInstallScript(units)
	cmd := exec.Command("bash", "-c", generated)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the script failed: %v:\n%s", err, out)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(log), "restart a.service") {
		t.Errorf("the script restarted a unit in an unknown load state:\n%s", log)
	}
	pending := filepath.Join(home, kitLandingDir, kitSystemdRestartPending)
	if _, err := os.Stat(pending); err == nil {
		t.Errorf("an unknown load state left the pending-restart record behind")
	}
}
