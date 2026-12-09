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
	// Every value is quoted, so a value with a space or a quote is one
	// value and not two.
	for _, want := range []string{`SPACED="has space"`, `QUOTED="has\"quote"`, `DOLLAR="has\$dollar"`} {
		if !strings.Contains(content, want) {
			t.Errorf("systemd env file missing %q:\n%s", want, content)
		}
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
	probe := filepath.Join(t.TempDir(), "probe.sh")
	script := "env | grep '^STRATUM_TEST_' | sort\n"
	if err := os.WriteFile(probe, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("systemd-run", "--user", "--wait", "--pipe", "--quiet",
		"-p", "EnvironmentFile="+envFile,
		"/bin/sh", "-c", "env | grep '^STRATUM_TEST_' | sort")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("systemd-run failed: %v: %s", err, out)
	}
	got := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "STRATUM_TEST_") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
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

	// A denied name is stripped even when it was opted in.
	m := config.Machine{
		SecretEnv:  map[string]string{"TOKEN": "TOKEN"},
		SystemdEnv: []string{"TOKEN"},
		EnvPolicy:  &config.EnvPolicy{Deny: []string{"TOKEN"}},
	}
	names, _, err := systemdEnvSelection(d, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Errorf("selected %v, want nothing: deny wins over the opt-in", names)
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
	units := []systemdUnit{{name: "a.service", restart: true}, {name: "b.service"}}
	script := systemdTeardownScript(units)
	for _, u := range units {
		if !strings.Contains(script, "rm -f \"$HOME/"+systemdDropinPath(u.name)+"\"") {
			t.Errorf("the script does not remove the drop-in for %s:\n%s", u.name, script)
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
