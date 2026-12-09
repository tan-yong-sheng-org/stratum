package apply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// testDocWithSecret builds a doc whose secret registry holds one secret
// with a literal value, so a test can resolve it.
func testDocWithSecret(t *testing.T, name, value string) *config.Doc {
	t.Helper()
	d := testDoc(t)
	auth := `{"secrets":{"` + name + `":"` + value + `"}}`
	if err := os.WriteFile(d.Dir+"/auth.json", []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	d.Config.Secrets = map[string]config.Secret{name: {Source: "auth.json://secrets." + name}}
	return d
}

func TestSystemdEnvFileHasNoExport(t *testing.T) {
	// systemd's EnvironmentFile= does not understand `export`. It reads
	// the whole left of the "=" as the variable name, so "export FOO=bar"
	// defines a variable named "export FOO" and FOO is never set.
	content := systemdEnvFile(map[string]string{"FOO": "bar"}, []string{"FOO"})
	if strings.Contains(content, "export") {
		t.Errorf("systemd env file uses export, which systemd does not parse:\n%s", content)
	}
	if content != "FOO=\"bar\"\n" {
		t.Errorf("systemd env file = %q, want %q", content, "FOO=\"bar\"\n")
	}
}

func TestSystemdEnvFileQuotesSpecialValues(t *testing.T) {
	values := map[string]string{
		"PLAIN":  "value",
		"SPACED": "has space",
		"QUOTED": `has"quote`,
		"DOLLAR": "has$dollar",
		"BACK":   `has\backslash`,
		"EMPTY":  "",
		"SEMI":   "a;b",
		"HASH":   "a#b",
	}
	names := []string{"PLAIN", "SPACED", "QUOTED", "DOLLAR", "BACK", "EMPTY", "SEMI", "HASH"}
	content := systemdEnvFile(values, names)
	for _, name := range names {
		if !strings.Contains(content, name+"=") {
			t.Errorf("systemd env file is missing %s:\n%s", name, content)
		}
	}
	// Every value is single-quoted, so a value with a space or a quote is
	// one value and not two.
	for _, want := range []string{`SPACED="has space"`, `QUOTED="has\"quote"`, `DOLLAR="has\$dollar"`} {
		if !strings.Contains(content, want) {
			t.Errorf("systemd env file missing %q:\n%s", want, content)
		}
	}
}

// A single quote inside a value is written verbatim inside the double
// quotes: systemd recognizes no escape sequence inside single quotes,
// so a single-quoted value could not carry an embedded quote at all.
func TestSystemdEnvFileKeepsASingleQuoteVerbatim(t *testing.T) {
	content := systemdEnvFile(map[string]string{"Q": "it's"}, []string{"Q"})
	want := "Q=\"it's\"\n"
	if content != want {
		t.Errorf("systemd env file = %q, want %q", content, want)
	}
}

// A newline in a value cannot be written in a double-quoted systemd
// value: systemd 255 treats a backslash before a newline as a LINE
// CONTINUATION and discards the newline, so the two halves arrive
// joined. A single-quoted value may span lines and keeps the newline.
//
// Verified against real systemd in TestSystemdEnvFileWithANewlineIsRead
// ByRealSystemd.
func TestSystemdEnvFileKeepsANewlineInTheValue(t *testing.T) {
	content := systemdEnvFile(map[string]string{"N": "a\nb"}, []string{"N"})
	if !strings.Contains(content, "\"a\nb\"") {
		t.Errorf("systemd env file does not keep the newline inside the quotes:\n%q", content)
	}
	// The value must NOT be written with a backslash before the newline:
	// systemd treats that as a line continuation and joins the halves.
	if strings.Contains(content, `\`+"\n") {
		t.Errorf("systemd env file escapes the newline as a continuation, which systemd joins:\n%q", content)
	}
}

func TestSystemdEnvFileIsSortedByName(t *testing.T) {
	values := map[string]string{"B": "2", "A": "1", "C": "3"}
	content := systemdEnvFile(values, []string{"A", "B", "C"})
	want := "A=\"1\"\nB=\"2\"\nC=\"3\"\n"
	if content != want {
		t.Errorf("systemd env file = %q, want %q", content, want)
	}
}

// TestSystemdEnvFileIsReadByRealSystemd proves the file format against a
// real systemd, not against the kit's own idea of it.
//
// The test is skipped when there is no usable systemd user session,
// because a host without one cannot run a user unit.
func TestSystemdEnvFileIsReadByRealSystemd(t *testing.T) {
	if !hasSystemdUserManager(t) {
		t.Skip("no usable systemd user session")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "systemd.env")
	values := map[string]string{
		"STRATUM_TEST_PLAIN":  "plain",
		"STRATUM_TEST_SPACED": "has space",
		"STRATUM_TEST_QUOTE":  `has"quote`,
	}
	names := []string{"STRATUM_TEST_PLAIN", "STRATUM_TEST_SPACED", "STRATUM_TEST_QUOTE"}
	if err := os.WriteFile(envFile, []byte(systemdEnvFile(values, names)), 0600); err != nil {
		t.Fatal(err)
	}
	out := runSystemdEnvProbe(t, envFile)
	for name, want := range values {
		if out[name] != want {
			t.Errorf("systemd read %s as %q, want %q", name, out[name], want)
		}
	}
}

// TestSystemdEnvFileWithExportIsNotReadByRealSystemd pins the reason the
// kit writes its own copy in systemd's format: the shell format that
// machine.env uses is silently dropped by systemd.
//
// If a future systemd starts accepting "export", this test fails and
// says so - which is the moment the two files could be merged.
func TestSystemdEnvFileWithExportIsNotReadByRealSystemd(t *testing.T) {
	if !hasSystemdUserManager(t) {
		t.Skip("no usable systemd user session")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "machine.env")
	// This is the format machine.env uses: a shell file, sourced by .profile.
	if err := os.WriteFile(envFile, []byte("export STRATUM_TEST_EXPORTED=shellvalue\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out := runSystemdEnvProbe(t, envFile)
	if out["STRATUM_TEST_EXPORTED"] != "" {
		t.Errorf("systemd set STRATUM_TEST_EXPORTED to %q; the kit's assumption that systemd drops an export line no longer holds", out["STRATUM_TEST_EXPORTED"])
	}
}

// TestSystemdEnvFileWithANewlineIsReadByRealSystemd proves a value with
// a newline survives the trip to a real systemd.
//
// This is the case a double-quoted value cannot carry: systemd 255
// treats a backslash before a newline as a line continuation and
// discards the newline, so the two halves arrive joined. The kit writes
// single-quoted values, which may span lines.
func TestSystemdEnvFileWithANewlineIsReadByRealSystemd(t *testing.T) {
	if !hasSystemdUserManager(t) {
		t.Skip("no usable systemd user session")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "systemd.env")
	values := map[string]string{
		"STRATUM_TEST_NEWLINE": "line one\nline two",
		"STRATUM_TEST_SQUOTE":  "it's",
	}
	names := []string{"STRATUM_TEST_NEWLINE", "STRATUM_TEST_SQUOTE"}
	if err := os.WriteFile(envFile, []byte(systemdEnvFile(values, names)), 0600); err != nil {
		t.Fatal(err)
	}
	out := runSystemdEnvProbe(t, envFile)
	for name, want := range values {
		if out[name] != want {
			t.Errorf("systemd read %s as %q, want %q", name, out[name], want)
		}
	}
}

// hasSystemdUserManager reports whether the host has a usable systemd
// user session.
func hasSystemdUserManager(t *testing.T) bool {
	t.Helper()
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false
	}
	cmd := exec.Command("systemctl", "--user", "show-environment")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// runSystemdEnvProbe runs a transient user unit that reads an env file
// and reports the variables it saw.
//
// The unit prints "NAME=value" for every variable it was given, so the
// test can compare what systemd actually passed.
func runSystemdEnvProbe(t *testing.T, envFile string) map[string]string {
	t.Helper()
	// The probe prints the environment NUL-separated. A value with a
	// newline in it would otherwise be split into two lines by a
	// line-based probe and read as two variables.
	probe := filepath.Join(t.TempDir(), "probe.sh")
	script := "env -0\n"
	if err := os.WriteFile(probe, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("systemd-run", "--user", "--wait", "--pipe", "--quiet",
		"-p", "EnvironmentFile="+envFile,
		"/bin/sh", probe)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("systemd-run failed: %v: %s", err, out)
	}
	got := map[string]string{}
	for _, entry := range strings.Split(string(out), "\x00") {
		if !strings.HasPrefix(entry, "STRATUM_TEST_") {
			continue
		}
		name, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		got[name] = value
	}
	return got
}

func TestSystemdDropinPointsAtTheEnvFile(t *testing.T) {
	dropin := systemdDropin()
	if !strings.Contains(dropin, "EnvironmentFile=%h/.config/stratum/"+kitSystemdEnvFile) {
		t.Errorf("drop-in does not point at the systemd env file:\n%s", dropin)
	}
	if !strings.HasPrefix(dropin, "[Service]") {
		t.Errorf("drop-in is not a service drop-in:\n%s", dropin)
	}
}

func TestSystemdUnitsForMachine(t *testing.T) {
	comps := []*config.Component{
		{Name: "t3-transport", ServiceUnit: "t3-transport.service"},
		{Name: "t3", ServiceUnit: "t3code.service"},
		{Name: "plain"},
	}
	m := config.Machine{ServiceUnits: []string{"magpie.service", "t3-transport.service"}}

	units := systemdUnitsForMachine(comps, m)
	byName := map[string]systemdUnit{}
	for _, u := range units {
		byName[u.name] = u
	}
	if len(byName) != 3 {
		t.Fatalf("units = %v, want 3 distinct units", units)
	}
	// A unit a component owns is restarted: the component installed the
	// service, so the component's own state is what the restart picks up.
	if !byName["t3-transport.service"].restart {
		t.Error("a unit owned by a component was not restarted")
	}
	// A unit the machine only names is not: restarting a service the kit
	// does not own is a heavier action than dropping a file into it.
	if byName["magpie.service"].restart {
		t.Error("a unit the machine only names was restarted")
	}
}

func TestSystemdEnvSelectionOnlyTakesOptedInNames(t *testing.T) {
	d := testDocWithSecret(t, "TOKEN", "s3cret")
	// The machine also has OTHER, but did not opt it in. The selection
	// must not pick it up, and the test must fail on the SELECTION, not
	// on a lookup error - so the other secret resolves cleanly.
	d.Config.Secrets["OTHER"] = config.Secret{Source: "auth.json://secrets.OTHER"}
	if err := os.WriteFile(d.Dir+"/auth.json", []byte(`{"secrets":{"TOKEN":"s3cret","OTHER":"other"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := config.Machine{
		SecretEnv:  map[string]string{"TOKEN": "TOKEN", "OTHER": "OTHER"},
		SystemdEnv: []string{"TOKEN"},
	}
	names, values, err := systemdEnvSelection(d, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "TOKEN" {
		t.Errorf("selected %v, want [TOKEN]: a variable the machine did not opt in must not reach a service", names)
	}
	if values["TOKEN"] != "s3cret" {
		t.Errorf("value = %q, want %q", values["TOKEN"], "s3cret")
	}
	if _, ok := values["OTHER"]; ok {
		t.Error("a variable the machine did not opt in was selected")
	}
}

func TestSystemdEnvSelectionRejectsANameWithNoValue(t *testing.T) {
	d := testDocWithSecret(t, "TOKEN", "s3cret")
	m := config.Machine{
		SecretEnv:  map[string]string{"TOKEN": "TOKEN"},
		SystemdEnv: []string{"TOKEN", "MISSING"},
	}
	_, _, err := systemdEnvSelection(d, m)
	if err == nil {
		t.Fatal("a name with no value was accepted")
	}
	if !strings.Contains(err.Error(), "MISSING") {
		t.Errorf("error %q does not name the offending variable", err)
	}
}

func TestSystemdEnvSelectionHonoursTheEnvPolicy(t *testing.T) {
	d := testDocWithSecret(t, "TOKEN", "s3cret")
	d.Config.Secrets["OTHER"] = config.Secret{Source: "auth.json://secrets.OTHER"}
	if err := os.WriteFile(d.Dir+"/auth.json", []byte(`{"secrets":{"TOKEN":"s3cret","OTHER":"other"}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// A denied name is stripped even when it was opted in. With another
	// name surviving, the stripped one is simply left out.
	m := config.Machine{
		SecretEnv:  map[string]string{"TOKEN": "TOKEN", "OTHER": "OTHER"},
		SystemdEnv: []string{"TOKEN", "OTHER"},
		EnvPolicy:  &config.EnvPolicy{Deny: []string{"TOKEN"}},
	}
	names, _, err := systemdEnvSelection(d, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "OTHER" {
		t.Errorf("selected %v, want [OTHER]: deny wins over the opt-in", names)
	}

	// A non-empty allow list means only the matching names are eligible.
	m2 := config.Machine{
		SecretEnv:  map[string]string{"TOKEN": "TOKEN", "OTHER": "OTHER"},
		SystemdEnv: []string{"TOKEN", "OTHER"},
		EnvPolicy:  &config.EnvPolicy{Allow: []string{"TOKEN"}},
	}
	names2, _, err := systemdEnvSelection(d, m2)
	if err != nil {
		t.Fatal(err)
	}
	if len(names2) != 1 || names2[0] != "TOKEN" {
		t.Errorf("selected %v, want [TOKEN]", names2)
	}
}

// A policy that strips EVERY opted-in name means the two declarations
// contradict each other. Treating that as "nothing to hand over" would
// quietly tear the drop-in down and leave the service without the
// variable the operator asked for - so the apply fails and says why.
func TestSystemdEnvSelectionRejectsAPolicyThatStripsEverything(t *testing.T) {
	d := testDocWithSecret(t, "TOKEN", "s3cret")
	m := config.Machine{
		SecretEnv:  map[string]string{"TOKEN": "TOKEN"},
		SystemdEnv: []string{"TOKEN"},
		EnvPolicy:  &config.EnvPolicy{Deny: []string{"TOKEN"}},
	}
	_, _, err := systemdEnvSelection(d, m)
	if err == nil {
		t.Fatal("a policy that strips every opted-in name was accepted")
	}
	if !strings.Contains(err.Error(), "TOKEN") || !strings.Contains(err.Error(), "env_policy") {
		t.Errorf("error %q does not name the variable and the policy", err)
	}
}

func TestEnvAllowedByPolicy(t *testing.T) {
	cases := []struct {
		name   string
		policy *config.EnvPolicy
		want   bool
	}{
		{"NO_POLICY", nil, true},
		{"NO_POLICY_EMPTY", &config.EnvPolicy{}, true},
		{"ALLOW_MATCHES", &config.EnvPolicy{Allow: []string{"FOO_*"}}, true},
		{"ALLOW_DOES_NOT_MATCH", &config.EnvPolicy{Allow: []string{"BAR_*"}}, false},
		{"DENY_MATCHES", &config.EnvPolicy{Deny: []string{"*_TOKEN"}}, false},
		{"DENY_WINS_OVER_ALLOW", &config.EnvPolicy{Allow: []string{"FOO_*"}, Deny: []string{"FOO_*"}}, false},
		{"QUESTION_MARK", &config.EnvPolicy{Allow: []string{"FOO_TOKE?"}}, true},
		{"EXACT", &config.EnvPolicy{Allow: []string{"FOO_TOKEN"}}, true},
		{"EXACT_MISS", &config.EnvPolicy{Allow: []string{"FOO_TOKE"}}, false},
	}
	for _, c := range cases {
		if got := envAllowedByPolicy("FOO_TOKEN", c.policy); got != c.want {
			t.Errorf("%s: envAllowedByPolicy = %v, want %v", c.name, got, c.want)
		}
	}
}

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
// than used as a path, so the teardown refuses a name that is not a
// plain unit name - exactly as the install path does.
func TestTeardownRefusesAnUnsafeUnitName(t *testing.T) {
	mc := &ctx{name: "box"}
	err := teardownSystemdEnvByName(mc, []string{"a.service; rm -rf /"})
	if err == nil {
		t.Fatal("an unsafe unit name was accepted by the teardown")
	}
	if !strings.Contains(err.Error(), "not a plain systemd unit name") {
		t.Errorf("error %q does not explain the refusal", err)
	}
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
	guard := strings.Index(script, `if [ "$changed" = 1 ]; then`)
	if restart < 0 || guard < 0 || guard > restart {
		t.Errorf("the restart is not guarded by the change check:\n%s", script)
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
func TestSystemdApplyScriptRemovesStaleUnits(t *testing.T) {
	script := systemdApplyScript(
		systemdState{Units: []string{"kept.service", "gone.service"}},
		[]systemdUnit{{name: "kept.service", restart: true}},
		"/tmp/stratum-x/secrets/systemd.env")
	if !strings.Contains(script, systemdDropinPath("gone.service")) {
		t.Errorf("the script does not remove the stale drop-in:\n%s", script)
	}
	// The unit that is still wired keeps its drop-in.
	if !strings.Contains(script, systemdDropinPath("kept.service")) {
		t.Errorf("the script does not install the drop-in for the wired unit:\n%s", script)
	}
	// The state records the units that are now wired.
	if !strings.Contains(script, `"units":["kept.service"]`) {
		t.Errorf("the script does not record the wired units:\n%s", script)
	}
	assertShellSyntax(t, script)
}

// unitsNotIn returns the units that are no longer wired.
func TestUnitsNotIn(t *testing.T) {
	keep := []systemdUnit{{name: "b.service"}, {name: "c.service"}}
	got := unitsNotIn([]string{"a.service", "b.service"}, keep)
	if len(got) != 1 || got[0] != "a.service" {
		t.Errorf("unitsNotIn = %v, want [a.service]", got)
	}
	if extra := unitsNotIn([]string{"b.service", "c.service"}, keep); len(extra) != 0 {
		t.Errorf("unitsNotIn = %v, want nothing when every unit is still wired", extra)
	}
}

// prepareSystemdMachine writes the state a settled machine has: the env
// file and the drop-in on disk, both identical to what the kit writes
// now, so an apply of the same values is a no-op.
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
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + logPath + "'\nexit 0\n"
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
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + logPath + "'\nexit 0\n"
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
	// the unit keeps running.
	if strings.Contains(script, "restart") {
		t.Errorf("the teardown restarts a unit:\n%s", script)
	}
	assertShellSyntax(t, script)
}
