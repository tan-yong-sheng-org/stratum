package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Two clients from different sources can carry the same plugin name.
// Their link records live in directories of their own, so linking one
// does not overwrite the other's record.
//
// These tests drive a real config directory: a client from a named
// source and one from the user plugin home, both named "t3".

// writeSourcedClient writes a client plugin bundle under a source
// directory, with scripts that understand STRATUM_CLIENT_RECORD_DIR.
func writeSourcedClient(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, name)
	writeClientBundle(t, dir, name)
}

// writeClientBundle writes a client plugin bundle into dir.
func writeClientBundle(t *testing.T, dir, name string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "client.toml"), `
name = "`+name+`"
version = "1.0.0"
min_kit_version = 1
local_bin = "`+name+`"

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`)
	writeFile(t, filepath.Join(dir, "link.sh"), "#!/usr/bin/env bash\n# STRATUM_CLIENT_RECORD_DIR\n")
	writeFile(t, filepath.Join(dir, "unlink.sh"), "#!/usr/bin/env bash\n# STRATUM_CLIENT_RECORD_DIR\n")
}

// TestSourcedClientKeepsItsOwnRecordDirectory: a client from a named
// source ("fleet/t3") keeps its records apart from a same-named client
// from another source.
func TestSourcedClientKeepsItsOwnRecordDirectory(t *testing.T) {
	dir := fixture(t)
	src := t.TempDir()
	writeSourcedClient(t, src, "t3")

	// A second client of the same name, from the user plugin home.
	userHome := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", userHome)
	writeClientBundle(t, filepath.Join(userHome, "clients", "t3"), "t3")

	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
client_sources = ["fleet=path:`+src+`"]

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["pi"]
clients = ["user/t3", "fleet/t3"]

[secrets]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d.Clients["fleet/t3"] == nil {
		t.Fatalf("fleet/t3 not loaded; have %v", d.Clients)
	}
	if d.Clients["user/t3"] == nil {
		t.Fatalf("user/t3 not loaded; have %v", d.Clients)
	}

	userDir := d.ClientRecordDir("user/t3")
	fleetDir := d.ClientRecordDir("fleet/t3")
	if userDir == fleetDir {
		t.Fatalf("user/t3 and fleet/t3 share the record directory %q", userDir)
	}
	if filepath.Base(userDir) != "user-t3" {
		t.Errorf("user/t3 record dir = %q, want it under client-links/user-t3", userDir)
	}
	if filepath.Base(fleetDir) != "fleet-t3" {
		t.Errorf("fleet/t3 record dir = %q, want it under client-links/fleet-t3", fleetDir)
	}

	// The config is valid: the two clients no longer collide.
	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("validate problems: %v", problems)
	}
}

// A client bundle ejected before the record directory variable existed
// hardcodes the bare directory. Two such clients would share one
// directory, so the config must say so rather than let one link
// overwrite the other's record.
func TestValidateReportsClientsThatCannotKeepSeparateRecords(t *testing.T) {
	dir := fixture(t)
	src := t.TempDir()
	// A bundle with old scripts: the record directory is hardcoded.
	oldDir := filepath.Join(src, "t3")
	writeFile(t, filepath.Join(oldDir, "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`)
	writeFile(t, filepath.Join(oldDir, "link.sh"), "#!/usr/bin/env bash\n# client-links/t3 is hardcoded\n")
	writeFile(t, filepath.Join(oldDir, "unlink.sh"), "#!/usr/bin/env bash\n# client-links/t3 is hardcoded\n")

	userHome := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", userHome)
	writeFile(t, filepath.Join(userHome, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`)
	writeFile(t, filepath.Join(userHome, "clients", "t3", "link.sh"), "#!/usr/bin/env bash\n# client-links/t3 is hardcoded\n")
	writeFile(t, filepath.Join(userHome, "clients", "t3", "unlink.sh"), "#!/usr/bin/env bash\n# client-links/t3 is hardcoded\n")

	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
client_sources = ["fleet=path:`+src+`"]

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["pi"]
clients = ["user/t3", "fleet/t3"]

[secrets]
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "would collide") {
			found = true
			if !strings.Contains(p.Msg, "STRATUM_CLIENT_RECORD_DIR") {
				t.Errorf("the problem should say how to fix it, got %q", p.Msg)
			}
		}
	}
	if !found {
		t.Fatalf("two clients with old scripts must be a config error, got %v", problems)
	}
}

// The kit's own clients read the record directory from the environment,
// so a client from a source gets its own directory.
func TestKitClientsUnderstandTheRecordDirectory(t *testing.T) {
	for _, name := range []string{"t3", "herdr-app"} {
		link := filepath.Join("..", "..", "config", "clients", name, "link.sh")
		data, err := os.ReadFile(link)
		if err != nil {
			t.Fatalf("reading %s: %v", link, err)
		}
		if !strings.Contains(string(data), "STRATUM_CLIENT_RECORD_DIR") {
			t.Errorf("%s link.sh does not read STRATUM_CLIENT_RECORD_DIR", name)
		}
		unlink := filepath.Join("..", "..", "config", "clients", name, "unlink.sh")
		data, err = os.ReadFile(unlink)
		if err != nil {
			t.Fatalf("reading %s: %v", unlink, err)
		}
		if !strings.Contains(string(data), "STRATUM_CLIENT_RECORD_DIR") {
			t.Errorf("%s unlink.sh does not read STRATUM_CLIENT_RECORD_DIR", name)
		}
	}
}
