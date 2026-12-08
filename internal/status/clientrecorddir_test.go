package status

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// A source-qualified client ("user/t3", "fleet/t3") keeps its link
// records in a directory of its own, so one client's link does not
// overwrite another's.
//
// Status reads the record back, so it has to look in the same directory
// the client wrote to. These tests pin that: a record in the qualified
// directory is found, and a record in the bare directory is not.

// qualifiedClientDoc builds a doc with a bare "t3" client and a
// source-qualified "user/t3" client whose scripts can write to the
// directory stratum names.
func qualifiedClientDoc(t *testing.T, dir string) *config.Doc {
	t.Helper()
	userDir := filepath.Join(dir, "user-home", "clients", "t3")
	bareDir := filepath.Join(dir, "kit", "clients", "t3")
	for _, d := range []string{userDir, bareDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"link.sh", "unlink.sh"} {
			body := "#!/usr/bin/env bash\n# uses STRATUM_CLIENT_RECORD_DIR\n"
			if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return &config.Doc{
		Dir:      dir,
		UserHome: filepath.Join(dir, "user-home"),
		KitDir:   filepath.Join(dir, "kit"),
		PluginDirs: map[string]string{
			"clients/t3":      bareDir,
			"clients/user/t3": userDir,
		},
		Clients: map[string]*config.ClientPlugin{
			"t3":      {Name: "t3"},
			"user/t3": {Name: "t3"},
		},
	}
}

// TestReadClientLinkRecordReadsTheQualifiedDirectory: status finds the
// record of a source-qualified client in its own directory.
func TestReadClientLinkRecordReadsTheQualifiedDirectory(t *testing.T) {
	dir := t.TempDir()
	d := qualifiedClientDoc(t, dir)

	linksDir := filepath.Join(dir, "client-links", "user-t3")
	if err := os.MkdirAll(linksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linksDir, "box.json"), []byte(`{"environment_id":"env-1"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	record, ok, err := readClientLinkRecord(d, "user/t3", "box")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("the record in the qualified directory was not found")
	}
	if record.EnvironmentID != "env-1" {
		t.Fatalf("record = %+v, want environment id env-1", record)
	}
}

// TestReadClientLinkRecordIgnoresTheBareDirectoryOfAnotherClient: the
// bare directory holds a different client's record, so a qualified
// client must not read it.
func TestReadClientLinkRecordIgnoresTheBareDirectoryOfAnotherClient(t *testing.T) {
	dir := t.TempDir()
	d := qualifiedClientDoc(t, dir)

	bareDir := filepath.Join(dir, "client-links", "t3")
	if err := os.MkdirAll(bareDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bareDir, "box.json"), []byte(`{"environment_id":"env-other"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, ok, err := readClientLinkRecord(d, "user/t3", "box")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("a qualified client read another client's record from the bare directory")
	}
}
