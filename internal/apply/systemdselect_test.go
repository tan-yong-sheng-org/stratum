package apply

import (
	"os"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The selection rules: which names may reach a service, and which units
// the kit may touch.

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

// A teardown has to remove the drop-in of a unit the kit wired before
// but the config no longer names: the teardown deletes the env file
// too, and that drop-in points at it - so the unit would fail on its
// next start. The units the config names now go as well.
func TestSystemdUnitsToRemoveCoversStaleAndCurrentUnits(t *testing.T) {
	units := []systemdUnit{{name: "b.service"}, {name: "c.service"}}
	got := systemdUnitsToRemove([]string{"a.service", "b.service"}, systemdUnitNames(units))
	want := []string{"a.service", "b.service", "c.service"}
	if len(got) != len(want) {
		t.Fatalf("systemdUnitsToRemove = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("systemdUnitsToRemove = %v, want %v", got, want)
			break
		}
	}
}

// A unit in both lists is removed once, not twice.
func TestSystemdUnitsToRemoveNamesAUnitOnce(t *testing.T) {
	units := []systemdUnit{{name: "a.service"}}
	got := systemdUnitsToRemove([]string{"a.service"}, systemdUnitNames(units))
	if len(got) != 1 || got[0] != "a.service" {
		t.Errorf("systemdUnitsToRemove = %v, want [a.service]", got)
	}
}
