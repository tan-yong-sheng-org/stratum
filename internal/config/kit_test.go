package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestKitDirPrefersSelfContainedConfigDir verifies that a config directory
// carrying plugin directories is used as its own kit home, so the repo
// checkout and unmigrated fleet configs keep working (ADR-002).
func TestKitDirPrefersSelfContainedConfigDir(t *testing.T) {
	t.Setenv("STRATUM_KIT_DIR", "")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), "name = \"pi\"\n")

	if got := KitDir(dir); got != dir {
		t.Fatalf("KitDir = %q, want the config dir itself %q", got, dir)
	}
}

// TestKitDirFallsBackToStratumKit verifies that a clean config directory
// (no plugin directories) resolves to ~/.stratum/kit when it exists.
func TestKitDirFallsBackToStratumKit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_KIT_DIR", "")

	kit := filepath.Join(home, ".stratum", "kit")
	writeFile(t, filepath.Join(kit, "components", "pi", "component.toml"), "name = \"pi\"\n")

	clean := t.TempDir()
	if got := KitDir(clean); got != kit {
		t.Fatalf("KitDir = %q, want %q", got, kit)
	}
}

// TestKitDirExplicitOverride verifies $STRATUM_KIT_DIR wins over everything.
func TestKitDirExplicitOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	override := filepath.Join(t.TempDir(), "kit")
	t.Setenv("STRATUM_KIT_DIR", override)

	// Even a self-contained config dir yields to the explicit override.
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), "name = \"pi\"\n")

	if got := KitDir(dir); got != override {
		t.Fatalf("KitDir = %q, want override %q", got, override)
	}
}

// TestKitDirLastResort verifies that with no kit home and no plugins, the
// config dir is returned so Load has somewhere to look.
func TestKitDirLastResort(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_KIT_DIR", "")

	clean := t.TempDir()
	if got := KitDir(clean); got != clean {
		t.Fatalf("KitDir = %q, want the config dir %q", got, clean)
	}
}

// TestSchemaDirPrefersKit verifies schemas resolve from the kit home.
func TestSchemaDirPrefersKit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_KIT_DIR", "")

	kit := filepath.Join(home, ".stratum", "kit")
	writeFile(t, filepath.Join(kit, "schema", "config.schema.json"), "{}")

	clean := t.TempDir()
	want := filepath.Join(kit, "schema")
	if got := SchemaDir(clean); got != want {
		t.Fatalf("SchemaDir = %q, want %q", got, want)
	}
}

// TestSchemaDirFallsBackToConfig verifies an unmigrated config dir keeps its
// schemas.
func TestSchemaDirFallsBackToConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_KIT_DIR", "")

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "schema", "config.schema.json"), "{}")

	want := filepath.Join(dir, "schema")
	if got := SchemaDir(dir); got != want {
		t.Fatalf("SchemaDir = %q, want %q", got, want)
	}
}

// TestLoadUsesKitDir verifies Load reads built-ins from the kit home when the
// config dir is clean, and records the kit dir on the Doc.
func TestLoadUsesKitDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_KIT_DIR", "")

	kit := filepath.Join(home, ".stratum", "kit")
	writeFile(t, filepath.Join(kit, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	writeFile(t, filepath.Join(kit, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
install_version = "latest"
`)
	writeFile(t, filepath.Join(kit, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
`)

	fleet := t.TempDir()
	writeFile(t, filepath.Join(fleet, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["pi"]
clients = ["t3"]

[secrets]
`)

	d, err := Load(fleet)
	if err != nil {
		t.Fatal(err)
	}
	if d.KitDir != kit {
		t.Fatalf("Doc.KitDir = %q, want %q", d.KitDir, kit)
	}
	if d.Components["pi"] == nil {
		t.Fatal("built-in pi not loaded from the kit home")
	}
	if d.Origins["instabox"] == nil {
		t.Fatal("built-in origin not loaded from the kit home")
	}
	wantDir := filepath.Join(kit, "components", "pi")
	if got := d.PluginDir("components", "pi"); got != wantDir {
		t.Fatalf("PluginDir(components/pi) = %q, want %q", got, wantDir)
	}
}

// TestLoadSelfContainedConfigDir verifies a config dir with its own plugins
// ignores the kit home.
func TestLoadSelfContainedConfigDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_KIT_DIR", "")

	kit := filepath.Join(home, ".stratum", "kit")
	writeFile(t, filepath.Join(kit, "components", "pi", "component.toml"), `
name = "pi"
version = "9.9.9"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
install_version = "latest"
`)

	dir := fixture(t) // self-contained: carries its own plugins

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d.KitDir != dir {
		t.Fatalf("Doc.KitDir = %q, want the config dir %q", d.KitDir, dir)
	}
	// The fixture's pi (version 1.0.0) must win over the kit home's 9.9.9.
	if d.Components["pi"].Version == "9.9.9" {
		t.Fatal("kit home overrode the self-contained config dir")
	}
}

// TestUserPluginHomeDefault verifies the default user plugin home.
func TestUserPluginHomeDefault(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("STRATUM_USER_HOME", "")

	want := filepath.Join(home, ".stratum", "plugins")
	if got := UserPluginHome(); got != want {
		t.Fatalf("UserPluginHome = %q, want %q", got, want)
	}
}

// Ensure os is referenced even if a helper changes.
var _ = os.Getenv
