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
	first := d.ComponentCodeHash(c)
	second := d.ComponentCodeHash(c)
	if first == "" {
		t.Fatal("code digest is empty")
	}
	if first != second {
		t.Fatalf("digest is not stable: %q then %q", first, second)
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
	before := d.ComponentCodeHash(d.Components["pi"])

	writeFile(t, filepath.Join(dir, "components", "pi", "install.sh"),
		"#!/usr/bin/env bash\necho installing v2\n")
	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHash(d2.Components["pi"])
	if before == after {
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
	before := d.ComponentCodeHash(d.Components["pi"])

	path := filepath.Join(dir, "components", "pi", "component.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), `version = "1.0.0"`, `version = "1.1.0"`))

	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHash(d2.Components["pi"])
	if before == after {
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
	before := d.ComponentCodeHash(d.Components["pi"])

	path := filepath.Join(dir, "config.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), "address = \"box@example.com\"",
		"address = \"box@example.com\"\nenv = { FOO = \"bar\" }"))

	d2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := d2.ComponentCodeHash(d2.Components["pi"])
	if before != after {
		t.Fatal("digest changed after a config change; it must cover code only")
	}
}

// TestTheCodeDigestIsEmptyWithoutAVersion: a component with no declared
// version has no code digest. Empty means "unknown", and the callers must
// not read two empty digests as "the same".
func TestTheCodeDigestIsEmptyWithoutAVersion(t *testing.T) {
	dir := codeFixture(t)
	path := filepath.Join(dir, "components", "pi", "component.toml")
	body, _ := os.ReadFile(path)
	writeFile(t, path, replaceOnce(string(body), `version = "1.0.0"`, `version = ""`))

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.ComponentCodeHash(d.Components["pi"]); got != "" {
		t.Fatalf("code digest = %q, want empty", got)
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
	if got := d.ComponentCodeHash(d.Components["pi"]); got == "" {
		t.Fatal("code digest is empty for a component with install_version = latest")
	}
}
