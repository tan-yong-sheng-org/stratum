package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// settings-converge.py is split across sibling modules so every shipped
// file stays inside the repository's file budget. The siblings travel
// with it: the kit pushes every file in the component directory to the
// host, and the script imports its siblings by name.
//
// That makes the set of siblings part of the contract. If a module is
// added to the component directory and the entrypoint's import list is
// not updated, the converge fails on the HOST with an ImportError - not
// in the tests, because the tests stage the modules themselves.
//
// So this test reads the imports out of the entrypoint and checks that
// every one of them names a file that is actually there. A missing
// sibling fails here, in the repository, instead of on a user's machine.
func TestT3SettingsConvergeImportsOnlyFilesThatShip(t *testing.T) {
	dir := filepath.Join("..", "..", "config", "components", "t3")
	entry := filepath.Join(dir, "settings-converge.py")

	data, err := os.ReadFile(entry)
	if err != nil {
		t.Skipf("the t3 settings converge is not present: %v", err)
	}

	source := string(data)
	mods := settingsModuleImports(t, source)
	if len(mods) == 0 {
		t.Fatal("no sibling module imports were found in settings-converge.py, so the import check proves nothing")
	}
	for _, name := range mods {
		path := filepath.Join(dir, name+".py")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("settings-converge.py imports %s, which is not in the component directory: %v", name, err)
		}
	}
}

// stdlibModules are the module names a `from X import` line may name
// without naming a file in this component.
var stdlibModules = map[string]bool{
	"json": true, "os": true, "sys": true, "tempfile": true,
	"hashlib": true, "collections": true, "itertools": true,
	"functools": true, "subprocess": true, "shutil": true,
	"pathlib": true, "typing": true, "re": true,
}

// settingsModuleImports returns the sibling modules the entrypoint
// imports: every `from <name> import ...` that names a module of this
// component rather than a standard-library one.
//
// The name is read from the `from` line itself, so a parenthesized
// import (`from settings_flow import (\n  a,\n)`) is found too. Reading
// only the imported NAMES would miss it, and a check that misses the
// imports it is meant to check proves nothing.
func settingsModuleImports(t *testing.T, source string) []string {
	t.Helper()

	var out []string
	for _, line := range strings.Split(source, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "from ") {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(line, "from "))
		space := strings.IndexAny(rest, " \t")
		if space < 0 {
			continue
		}
		name := rest[:space]
		if !strings.Contains(name, ".") && !stdlibModules[name] {
			out = append(out, name)
		}
	}
	return out
}

// The siblings are not decoration: the converge cannot run without
// them. This drives the entrypoint the way the host runs it - from the
// component directory, with the declaration in the environment - and
// checks that it converges rather than failing on an import.
func TestT3SettingsConvergeRunsWithItsSiblings(t *testing.T) {
	dir := filepath.Join("..", "..", "config", "components", "t3")
	entry := filepath.Join(dir, "settings-converge.py")
	if _, err := os.Stat(entry); err != nil {
		t.Skipf("the t3 settings converge is not present: %v", err)
	}

	work := t.TempDir()
	settings := filepath.Join(work, "settings.json")
	if err := os.WriteFile(settings, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	abs, err := filepath.Abs(entry)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", abs, settings)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the converge failed with its siblings in place: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "converged") {
		t.Fatalf("the converge did not report success:\n%s", out)
	}
}
