package config

import (
	"path/filepath"
	"testing"
)

func TestPathSourceLoadsSourcedComponent(t *testing.T) {
	dir := fixture(t)

	src := t.TempDir()
	writeFile(t, filepath.Join(src, "extra", "component.toml"), `
name = "extra"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
install_version = "latest"
`)
	writeFile(t, filepath.Join(src, "extra", "install.sh"), "#!/bin/sh\n")

	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
coding_agent = "pi"
component_sources = ["fleet=path:`+src+`"]

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["pi", "fleet/extra"]
clients = ["t3"]

[secrets]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components["fleet/extra"]
	if c == nil {
		t.Fatalf("sourced component not loaded; have %v", d.Components)
	}
	if c.Name != "extra" {
		t.Fatalf("manifest name = %q", c.Name)
	}
	wantDir := filepath.Join(src, "extra")
	if got := d.PluginDir("components", "fleet/extra"); got != wantDir {
		t.Fatalf("PluginDir = %q, want %q", got, wantDir)
	}

	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("validate problems: %v", problems)
	}
}
