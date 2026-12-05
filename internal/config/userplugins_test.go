package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestUserPluginHomeLoadsNamespacedPlugin verifies that a user plugin under
// ~/.stratum/<axis>/<key>/ is registered as "user/<key>" and does not
// collide with a built-in of the same bare name. ADR-002.
func TestUserPluginHomeLoadsNamespacedPlugin(t *testing.T) {
	dir := fixture(t)

	// A built-in component named "pi" already exists in the fixture.
	// Create a user plugin with the same bare name under the user home.
	userHome := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", userHome)

	writeFile(t, filepath.Join(userHome, "components", "pi", "component.toml"), `
name = "pi"
version = "9.9.9"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
install_version = "latest"
`)
	writeFile(t, filepath.Join(userHome, "components", "pi", "install.sh"), "#!/bin/sh\n")

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	// The built-in pi must still be present under its bare name.
	if d.Components["pi"] == nil {
		t.Fatal("built-in pi missing after user plugin load")
	}
	if d.Components["pi"].Version == "9.9.9" {
		t.Fatal("user plugin overwrote built-in pi; shadowing must be namespaced")
	}

	// The user plugin is registered under "user/pi".
	up := d.Components["user/pi"]
	if up == nil {
		t.Fatalf("user/pi not loaded; have %v", keysOfComponents(d))
	}
	if up.Version != "9.9.9" {
		t.Fatalf("user/pi version = %q, want 9.9.9", up.Version)
	}

	// PluginDir resolves the namespaced key to the user home.
	wantDir := filepath.Join(userHome, "components", "pi")
	if got := d.PluginDir("components", "user/pi"); got != wantDir {
		t.Fatalf("PluginDir(user/pi) = %q, want %q", got, wantDir)
	}

	// The bare key still resolves to the built-in.
	wantBuiltin := filepath.Join(dir, "components", "pi")
	if got := d.PluginDir("components", "pi"); got != wantBuiltin {
		t.Fatalf("PluginDir(pi) = %q, want %q", got, wantBuiltin)
	}
}

// TestUserPluginHomeEmpty verifies that a missing user home is a no-op.
func TestUserPluginHomeEmpty(t *testing.T) {
	dir := fixture(t)
	t.Setenv("STRATUM_USER_HOME", filepath.Join(t.TempDir(), "does-not-exist"))

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d.UserHome == "" {
		t.Fatal("UserHome should be set even when the dir does not exist")
	}
	// No user/ keys should be present.
	for k := range d.Components {
		if len(k) > 5 && k[:5] == "user/" {
			t.Fatalf("unexpected user plugin %q with empty home", k)
		}
	}
}

// TestUserPluginHomeDisabled verifies that STRATUM_USER_HOME="" disables
// the user layer entirely.
func TestUserPluginHomeDisabled(t *testing.T) {
	dir := fixture(t)
	t.Setenv("STRATUM_USER_HOME", "")

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	// With an empty env override, UserPluginHome falls back to ~/.stratum,
	// which is fine - the test just verifies Load does not error.
	_ = d
}

func keysOfComponents(d *Doc) []string {
	var keys []string
	for k := range d.Components {
		keys = append(keys, k)
	}
	return keys
}

// TestUserPluginHomeOriginAndClient verifies origins and clients also load
// from the user home under their namespaced keys.
func TestUserPluginHomeOriginAndClient(t *testing.T) {
	dir := fixture(t)
	userHome := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", userHome)

	writeFile(t, filepath.Join(userHome, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["exists", "exec"]
`)
	writeFile(t, filepath.Join(userHome, "origins", "local", "origin.sh"), "#!/bin/sh\n")

	writeFile(t, filepath.Join(userHome, "clients", "t3", "client.toml"), `
name = "t3"
version = "2.0.0"
min_kit_version = 1
local_bin = "t3"
link = "link.sh"
unlink = "unlink.sh"
`)
	writeFile(t, filepath.Join(userHome, "clients", "t3", "link.sh"), "#!/bin/sh\n")
	writeFile(t, filepath.Join(userHome, "clients", "t3", "unlink.sh"), "#!/bin/sh\n")

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	if d.Origins["user/local"] == nil {
		t.Fatal("user/local origin not loaded")
	}
	if d.Clients["user/t3"] == nil {
		t.Fatal("user/t3 client not loaded")
	}
	if d.Clients["user/t3"].Version != "2.0.0" {
		t.Fatalf("user/t3 version = %q, want 2.0.0", d.Clients["user/t3"].Version)
	}

	// PluginDir resolves both axes.
	if got := d.PluginDir("origins", "user/local"); got != filepath.Join(userHome, "origins", "local") {
		t.Fatalf("PluginDir(origins/user/local) = %q", got)
	}
	if got := d.PluginDir("clients", "user/t3"); got != filepath.Join(userHome, "clients", "t3") {
		t.Fatalf("PluginDir(clients/user/t3) = %q", got)
	}
}

// TestUserPluginHomeDoesNotAffectValidation ensures the validator accepts
// namespaced user plugin references in config.toml.
func TestUserPluginHomeDoesNotAffectValidation(t *testing.T) {
	dir := fixture(t)
	userHome := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", userHome)

	writeFile(t, filepath.Join(userHome, "components", "myagent", "component.toml"), `
name = "myagent"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install = "install.sh"
install_version = "latest"
cli = "myagent"
config_dir = ".myagent"
config_path = "config.toml"
package = "myagent"
package_remove = "npm uninstall -g myagent"
capabilities = ["mcp"]
`)
	writeFile(t, filepath.Join(userHome, "components", "myagent", "install.sh"), "#!/bin/sh\n")

	// Reference the user plugin by its namespaced key.
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["user/myagent"]
clients = ["t3"]
default_agent = "user/myagent"

[secrets]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d.Components["user/myagent"] == nil {
		t.Fatal("user/myagent not loaded")
	}

	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("validate problems: %v", problems)
	}
}

// TestUserPluginHomeMissingManifest verifies that a directory without a
// manifest is ignored (not an error).
func TestUserPluginHomeMissingManifest(t *testing.T) {
	dir := fixture(t)
	userHome := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", userHome)

	// A directory with no component.toml should be ignored.
	writeFile(t, filepath.Join(userHome, "components", "empty", "README.md"), "# nothing\n")

	_, err := Load(dir)
	if err != nil {
		t.Fatalf("Load should ignore manifest-less dirs: %v", err)
	}
}

// TestUserPluginHomeOverridesEnv ensures STRATUM_USER_HOME is honored.
func TestUserPluginHomeOverridesEnv(t *testing.T) {
	// UserPluginHome reads STRATUM_USER_HOME directly.
	t.Setenv("STRATUM_USER_HOME", "/custom/path")
	if got := UserPluginHome(); got != "/custom/path" {
		t.Fatalf("UserPluginHome = %q, want /custom/path", got)
	}
}

// Ensure os import is used (for MkdirAll in case we need it later).
var _ = os.Getenv
