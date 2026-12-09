package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// codeFixture writes a config directory with one component that has an
// install script, so the code digest has something to hash.
func codeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, body string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("config.toml", `
[kit]
version = 1
default_runtime = "bare"

[machines.box]
address = "box@example.com"
components = ["pi"]
`)
	write("components/pi/component.toml", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"
`)
	write("components/pi/install.sh", "#!/usr/bin/env bash\necho installing\n")
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "placeholder"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// replaceOnce replaces the first occurrence of old in body with new.
func replaceOnce(body, old, new string) string {
	return strings.Replace(body, old, new, 1)
}

// TestTheCodeDigestIsStable: hashing the same component twice gives the
// same digest. A digest that moved on its own would make every host look
// out of date on every run.
func TestTheCodeDigestIsStable(t *testing.T) {
	dir := codeFixture(t)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["pi"]
	first := d.ComponentCodeHashes(c)
	second := d.ComponentCodeHashes(c)
	if first.Install == "" {
		t.Fatal("code digest is empty")
	}
	if first != second {
		t.Fatalf("digest is not stable: %+v then %+v", first, second)
	}
}

// TestTheCodeDigestChangesWithTheInstallScript: a kit change to the
// install script changes the digest. This is the whole point: the config
// hash says nothing about the script.
func TestTheCodeDigestChangesWithTheInstallScript(t *testing.T) {
	dir := codeFixture(t)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])

	writeFile(t, filepath.Join(dir, "components", "pi", "install.sh"),
		"#!/usr/bin/env bash\necho installing v2\n")
	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before.Install == after.Install {
		t.Fatal("digest did not change after the install script changed")
	}
}

// TestTheCodeDigestChangesWithTheDeclaredVersion: a bumped component
// version changes the digest, even when the script is untouched.
func TestTheCodeDigestChangesWithTheDeclaredVersion(t *testing.T) {
	dir := codeFixture(t)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])

	path := filepath.Join(dir, "components", "pi", "component.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), `version = "1.0.0"`, `version = "1.1.0"`))

	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before.Install == after.Install {
		t.Fatal("digest did not change after the version was bumped")
	}
}

// TestTheCodeDigestIgnoresTheConfig: the config hash covers the merged
// configuration, so the code digest must not depend on it. If it did, a
// config change would look like a code change.
func TestTheCodeDigestIgnoresTheConfig(t *testing.T) {
	dir := codeFixture(t)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])

	path := filepath.Join(dir, "config.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), "address = \"box@example.com\"",
		"address = \"box@example.com\"\nenv = { FOO = \"bar\" }"))

	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before != after {
		t.Fatal("digest changed after a config change; it must cover code only")
	}
}

// TestTheCodeDigestDoesNotNeedAVersion: a component with no declared
// version still has scripts, and those scripts decide what the host runs.
// Refusing a digest there would leave the component permanently "unknown",
// and the skip rule reads unknown as "never unchanged" - so a user plugin
// that omits version would re-run its install script on every apply.
func TestTheCodeDigestDoesNotNeedAVersion(t *testing.T) {
	dir := codeFixture(t)
	path := filepath.Join(dir, "components", "pi", "component.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), `version = "1.0.0"`, `version = ""`))

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.ComponentCodeHashes(d.Components["pi"]); got.Install == "" {
		t.Fatal("code digest is empty for a component with no version; apply could never skip it")
	}
}

// TestTheCodeDigestCoversTheInstallVersion: a component whose install
// version is "latest" still has a digest, because the declared version
// and the script are what the kit ships.
func TestTheCodeDigestCoversTheInstallVersion(t *testing.T) {
	dir := codeFixture(t)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.ComponentCodeHashes(d.Components["pi"]); got.Install == "" {
		t.Fatal("code digest is empty for a component with install_version = latest")
	}
}

// TestTheCodeDigestCoversTheDeclaredScriptPath: the kit runs the script
// the manifest names, so the digest has to hash that script. A component
// whose manifest says `install = "setup.sh"` must be hashed on setup.sh,
// not on a fixed file name.
//
// The script lives in a subdirectory on purpose. A digest that hashed
// every file in the component directory would cover it by accident; only
// the declared path covers it deliberately, and a subdirectory is where
// the declared path and the directory listing stop agreeing.
func TestTheCodeDigestCoversTheDeclaredScriptPath(t *testing.T) {
	dir := codeFixture(t)
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "setup.sh"),
		"#!/usr/bin/env bash\necho setting up\n")
	path := filepath.Join(dir, "components", "pi", "component.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), `install = "install.sh"`, `install = "scripts/setup.sh"`))

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])
	if before.Install == "" {
		t.Fatal("code digest is empty for a component with a custom install path")
	}

	// Changing the script the kit actually runs must change the digest.
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "setup.sh"),
		"#!/usr/bin/env bash\necho setting up v2\n")
	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before.Install == after.Install {
		t.Fatal("digest did not change after the declared install script changed")
	}
}

// TestTheUpdateDigestIsSeparateFromTheInstallDigest: the two commands run
// different code, so a change to the update script must not change the
// install digest. Otherwise apply re-runs the install for a fix that lives
// in update.sh, and the fix is carried nowhere.
func TestTheUpdateDigestIsSeparateFromTheInstallDigest(t *testing.T) {
	dir := codeFixture(t)
	path := filepath.Join(dir, "components", "pi", "component.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), `install = "install.sh"`,
		"install = \"install.sh\"\nupdate = \"update.sh\""))
	writeFile(t, filepath.Join(dir, "components", "pi", "update.sh"),
		"#!/usr/bin/env bash\necho updating\n")

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])
	if before.Update == "" {
		t.Fatal("update digest is empty for a component with an update script")
	}

	// Change only the update script.
	writeFile(t, filepath.Join(dir, "components", "pi", "update.sh"),
		"#!/usr/bin/env bash\necho updating v2\n")
	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before.Update == after.Update {
		t.Fatal("update digest did not change after the update script changed")
	}
	if before.Install != after.Install {
		t.Fatal("install digest changed after the update script changed; it must not")
	}
}

// TestAComponentWithNoUpdateScriptHasNoUpdateDigest: there is nothing for
// `stratum update` to run, so there is nothing for it to be behind on.
func TestAComponentWithNoUpdateScriptHasNoUpdateDigest(t *testing.T) {
	dir := codeFixture(t)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.ComponentCodeHashes(d.Components["pi"]); got.Update != "" {
		t.Fatalf("update digest = %q, want empty for a component with no update script", got.Update)
	}
}

// TestTheCodeDigestIsEmptyWhenAScriptCannotBeRead: a script that exists
// but cannot be read is not the same as an absent script. Hashing it as
// absent would claim "unchanged" about code nobody could look at.
func TestTheCodeDigestIsEmptyWhenAScriptCannotBeRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file, so an unreadable file cannot be made")
	}
	dir := codeFixture(t)
	path := filepath.Join(dir, "components", "pi", "install.sh")
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0o644) })

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.ComponentCodeHashes(d.Components["pi"]); got.Install != "" {
		t.Fatalf("install digest = %q, want empty when the script cannot be read", got.Install)
	}
}

// A helper in the DECLARED SCRIPT'S DIRECTORY is code the script runs. A
// manifest that names `scripts/setup.sh` has its helpers in `scripts/`, and
// a changed helper there has to change the digest. Scanning only the top
// of the component directory would leave it invisible.
func TestTheCodeDigestCoversHelpersBesideAScriptInASubdirectory(t *testing.T) {
	dir := codeFixture(t)
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "scripts/setup.sh"
`)
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "setup.sh"),
		"#!/usr/bin/env bash\nsource lib.sh\n")
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "lib.sh"),
		"#!/usr/bin/env bash\necho helper v1\n")

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])
	if before.Install == "" {
		t.Fatal("install digest is empty for a component with a script in a subdirectory")
	}

	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "lib.sh"),
		"#!/usr/bin/env bash\necho helper v2\n")
	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before.Install == after.Install {
		t.Fatal("install digest did not change after a helper beside the script changed")
	}
}

// The container recipe is what apply runs. The image is only part of it:
// the command, the volumes, the ports and the environment all change what
// the container does, and none of them are in the merged config. Changing
// one of them while keeping the image fixed has to change the digest, or
// apply skips the component and the new recipe never reaches the host.
func TestTheInstallDigestCoversTheWholeContainerRecipe(t *testing.T) {
	dir := codeFixture(t)
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"

[container]
image = "example/pi:1"
command = ["serve", "--port", "8080"]
volumes = ["~/data:/data"]
ports = ["8080:8080"]

[container.environment]
LOG_LEVEL = "info"
`)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])
	if before.Install == "" {
		t.Fatal("install digest is empty for a container component")
	}

	cases := []struct {
		name string
		toml string
	}{
		{"command", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"

[container]
image = "example/pi:1"
command = ["serve", "--port", "9090"]
volumes = ["~/data:/data"]
ports = ["8080:8080"]

[container.environment]
LOG_LEVEL = "info"
`},
		{"volume", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"

[container]
image = "example/pi:1"
command = ["serve", "--port", "8080"]
volumes = ["~/other:/data"]
ports = ["8080:8080"]

[container.environment]
LOG_LEVEL = "info"
`},
		{"port", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"

[container]
image = "example/pi:1"
command = ["serve", "--port", "8080"]
volumes = ["~/data:/data"]
ports = ["9090:8080"]

[container.environment]
LOG_LEVEL = "info"
`},
		{"environment", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"

[container]
image = "example/pi:1"
command = ["serve", "--port", "8080"]
volumes = ["~/data:/data"]
ports = ["8080:8080"]

[container.environment]
LOG_LEVEL = "debug"
`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), tc.toml)
			d2, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			after := d2.ComponentCodeHashes(d2.Components["pi"])
			if before.Install == after.Install {
				t.Fatalf("install digest did not change after the container %s changed", tc.name)
			}
		})
	}
}

// The declared version says which component is installed. Both commands act
// on that same component, so it belongs in BOTH digests. Leaving it out of
// the update digest makes a version bump invisible to `stratum update`.
func TestTheUpdateDigestCoversTheDeclaredVersion(t *testing.T) {
	dir := codeFixture(t)
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"
update = "update.sh"
`)
	writeFile(t, filepath.Join(dir, "components", "pi", "update.sh"),
		"#!/usr/bin/env bash\necho updating\n")

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := d.ComponentCodeHashes(d.Components["pi"])
	if before.Update == "" {
		t.Fatal("update digest is empty for a component with an update script")
	}

	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "2.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"
update = "update.sh"
`)
	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHashes(d2.Components["pi"])
	if before.Update == after.Update {
		t.Fatal("update digest did not change after the declared version changed")
	}
}
