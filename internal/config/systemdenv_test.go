package config

import (
	"path/filepath"
	"strings"
	"testing"
)

// systemdFixture builds a config dir whose machine declares a secret and
// names the variables that may reach a systemd service.
func systemdFixture(t *testing.T, machineExtra string, componentExtra string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[secrets]
token = { source = "env://TOKEN" }

[machines.box]
origin = "work"
components = ["pi"]
`+machineExtra+`
`)
	writeFile(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "create"]
`)
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
per_machine = []
daemon = false
install = "install.sh"
install_version = "0.1.0"
`+componentExtra+`
`)
	copySchemas(t, dir)
	return dir
}

func TestValidateAcceptsSystemdEnvWithAValue(t *testing.T) {
	dir := systemdFixture(t, `
secret_env = { TOKEN = "token" }
systemd_env = ["TOKEN"]
`, "")
	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("expected no problems, got %d: %v", len(problems), problems)
	}
}

func TestValidateRejectsSystemdEnvWithoutAValue(t *testing.T) {
	// The operator named a variable the machine does not have. A service
	// that quietly runs without it is worse than a failed apply.
	dir := systemdFixture(t, `
secret_env = { TOKEN = "token" }
systemd_env = ["TOKEN", "MISSING"]
`, "")
	problems := Validate(dir)
	if !hasProblem(problems, "systemd_env names \"MISSING\"") {
		t.Fatalf("expected a problem naming MISSING, got %v", problems)
	}
}

func TestValidateRejectsASystemdEnvNameThatIsNotAnEnvName(t *testing.T) {
	dir := systemdFixture(t, `
secret_env = { TOKEN = "token" }
systemd_env = ["not a name"]
`, "")
	problems := Validate(dir)
	if !hasProblem(problems, "not a valid environment variable name") {
		t.Fatalf("expected a problem about the env name, got %v", problems)
	}
}

func TestValidateRejectsAnUnsafeServiceUnitName(t *testing.T) {
	// A name with a slash could write the drop-in outside the unit's
	// drop-in directory.
	dir := systemdFixture(t, `
service_units = ["../../etc/passwd"]
`, "")
	problems := Validate(dir)
	if !hasProblem(problems, "not a plain systemd unit name") {
		t.Fatalf("expected a problem about the unit name, got %v", problems)
	}
}

func TestValidateAcceptsAPlainServiceUnitName(t *testing.T) {
	dir := systemdFixture(t, `
service_units = ["magpie.service", "herdr-core.service"]
`, "")
	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("expected no problems, got %d: %v", len(problems), problems)
	}
}

func TestValidateRejectsAnUnsafeComponentServiceUnit(t *testing.T) {
	dir := systemdFixture(t, "", `
service_unit = "../escape.service"
`)
	problems := Validate(dir)
	if !hasProblem(problems, "not a plain systemd unit name") {
		t.Fatalf("expected a problem about the unit name, got %v", problems)
	}
}

func TestValidateAcceptsAComponentServiceUnit(t *testing.T) {
	dir := systemdFixture(t, "", `
service_unit = "pi.service"
`)
	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("expected no problems, got %d: %v", len(problems), problems)
	}
}

func TestValidSystemdUnitName(t *testing.T) {
	valid := []string{"t3-transport.service", "t3code.service", "magpie.service", "a_b-c.service"}
	for _, u := range valid {
		if !ValidSystemdUnitName(u) {
			t.Errorf("ValidSystemdUnitName(%q) = false, want true", u)
		}
	}
	invalid := []string{"", "a/b", "a b", "a;rm -rf /", "../escape", "a\x00b", strings.Repeat("a", 201)}
	for _, u := range invalid {
		if ValidSystemdUnitName(u) {
			t.Errorf("ValidSystemdUnitName(%q) = true, want false", u)
		}
	}
}

// hasProblem reports whether any problem mentions the given text.
func hasProblem(problems []Problem, want string) bool {
	for _, p := range problems {
		if strings.Contains(p.Msg, want) {
			return true
		}
	}
	return false
}
