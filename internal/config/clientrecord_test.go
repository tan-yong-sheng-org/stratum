package config

import (
	"os"
	"path/filepath"
	"testing"
)

// A client record directory is named after the client, so two clients
// whose plugin directories share a basename share one directory. A
// source-qualified key ("user/t3", "fleet/t3") must get a directory of
// its own, or linking one overwrites the other's record.
//
// These tests pin the naming: an unqualified key keeps the bare name (so
// an existing fleet keeps its records where they are), and a qualified key
// encodes the qualifier - but only when the client's scripts can write
// there.

// writeClientScripts writes a link.sh and unlink.sh that understand
// STRATUM_CLIENT_RECORD_DIR, like the kit's clients do.
func writeClientScripts(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"link.sh", "unlink.sh"} {
		body := "#!/usr/bin/env bash\n# uses STRATUM_CLIENT_RECORD_DIR\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// writeOldClientScripts writes scripts that hardcode the record
// directory, like a client bundle ejected before the variable existed.
func writeOldClientScripts(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"link.sh", "unlink.sh"} {
		body := "#!/usr/bin/env bash\n# client-links/t3 is hardcoded here\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// TestClientRecordSegmentIsQualifiedForSourceQualifiedKeys pins the
// record directory name of a qualified client.
func TestClientRecordSegmentIsQualifiedForSourceQualifiedKeys(t *testing.T) {
	dir := t.TempDir()
	userDir := filepath.Join(dir, "user-home", "clients", "t3")
	fleetDir := filepath.Join(dir, "fleet", "t3")
	writeClientScripts(t, userDir)
	writeClientScripts(t, fleetDir)

	d := &Doc{
		Dir:      dir,
		UserHome: filepath.Join(dir, "user-home"),
		KitDir:   filepath.Join(dir, "kit"),
		PluginDirs: map[string]string{
			"clients/t3":       filepath.Join(dir, "plugins", "t3"),
			"clients/user/t3":  userDir,
			"clients/fleet/t3": fleetDir,
		},
		Clients: map[string]*ClientPlugin{
			"t3":       {Name: "t3"},
			"user/t3":  {Name: "t3"},
			"fleet/t3": {Name: "t3"},
		},
	}

	// An unqualified key keeps the bare plugin name: the client scripts
	// of an installed fleet write there, and moving the records would
	// strand every existing link.
	want := filepath.Join(dir, "client-links", "t3")
	if got := d.ClientRecordDir("t3"); got != want {
		t.Fatalf("client record dir (t3) = %q, want %q", got, want)
	}

	// A user plugin is registered as "user/t3" and lives in
	// <user home>/clients/t3: the same basename as the built-in, so it
	// needs its own directory.
	wantUser := filepath.Join(dir, "client-links", "user-t3")
	if got := d.ClientRecordDir("user/t3"); got != wantUser {
		t.Fatalf("client record dir (user/t3) = %q, want %q", got, wantUser)
	}

	// A client from a named source ("fleet=path:/dir" registers
	// "fleet/t3") collides with the built-in the same way.
	wantFleet := filepath.Join(dir, "client-links", "fleet-t3")
	if got := d.ClientRecordDir("fleet/t3"); got != wantFleet {
		t.Fatalf("client record dir (fleet/t3) = %q, want %q", got, wantFleet)
	}
}

// TestClientRecordSegmentIsPlainForQualifiedKeys: the qualified name is
// a plain file name, so it can be used as a directory name without
// escaping the record root.
func TestClientRecordSegmentIsPlainForQualifiedKeys(t *testing.T) {
	dir := t.TempDir()
	userDir := filepath.Join(dir, "user-home", "clients", "t3")
	writeClientScripts(t, userDir)
	d := &Doc{
		Dir:        dir,
		UserHome:   filepath.Join(dir, "user-home"),
		KitDir:     filepath.Join(dir, "kit"),
		PluginDirs: map[string]string{"clients/t3": filepath.Join(dir, "plugins", "t3"), "clients/user/t3": userDir},
		Clients:    map[string]*ClientPlugin{"t3": {Name: "t3"}, "user/t3": {Name: "t3"}},
	}
	for _, key := range []string{"t3", "user/t3"} {
		segment := d.ClientRecordSegment(key)
		if !plainKeyName(segment) {
			t.Errorf("record segment for %q = %q, want a plain file name", key, segment)
		}
	}
}

// Two source-qualified clients with the same plugin name must not share
// a record directory, or linking one overwrites the other's record.
func TestSourceQualifiedClientsDoNotShareARecordDirectory(t *testing.T) {
	dir := t.TempDir()
	userDir := filepath.Join(dir, "user-home", "clients", "t3")
	fleetDir := filepath.Join(dir, "fleet", "t3")
	writeClientScripts(t, userDir)
	writeClientScripts(t, fleetDir)
	d := &Doc{
		Dir:      dir,
		UserHome: filepath.Join(dir, "user-home"),
		KitDir:   filepath.Join(dir, "kit"),
		PluginDirs: map[string]string{
			"clients/user/t3":  userDir,
			"clients/fleet/t3": fleetDir,
		},
		Clients: map[string]*ClientPlugin{
			"user/t3":  {Name: "t3"},
			"fleet/t3": {Name: "t3"},
		},
	}
	user := d.ClientRecordDir("user/t3")
	fleet := d.ClientRecordDir("fleet/t3")
	if user == fleet {
		t.Fatalf("user/t3 and fleet/t3 share the record directory %q", user)
	}
}

// A client bundle ejected before the record directory variable existed
// hardcodes the bare directory. Its record is written there, so stratum
// has to look there too: a qualified directory would make the record
// unfindable and the link would be repeated on every apply.
func TestOldClientBundleKeepsTheBareRecordDirectory(t *testing.T) {
	dir := t.TempDir()
	userDir := filepath.Join(dir, "user-home", "clients", "t3")
	writeOldClientScripts(t, userDir)
	d := &Doc{
		Dir:        dir,
		UserHome:   filepath.Join(dir, "user-home"),
		KitDir:     filepath.Join(dir, "kit"),
		PluginDirs: map[string]string{"clients/user/t3": userDir},
		Clients:    map[string]*ClientPlugin{"user/t3": {Name: "t3"}},
	}
	want := filepath.Join(dir, "client-links", "t3")
	if got := d.ClientRecordDir("user/t3"); got != want {
		t.Fatalf("client record dir (user/t3) = %q, want %q for a bundle with old scripts", got, want)
	}
}
