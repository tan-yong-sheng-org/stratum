package apply

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// A source-qualified client ("user/t3", "fleet/t3") keeps its link
// records in a directory of its own, because the client scripts write
// there and only stratum knows which client is which.
//
// These tests pin the two halves: the record helpers resolve the
// qualified directory, and the segment the sweep keeps is that qualified
// directory's name.

// writeCapableScripts writes a link.sh and unlink.sh that understand
// STRATUM_CLIENT_RECORD_DIR, like the kit's clients do. A client whose
// scripts cannot write to the directory stratum names keeps the bare
// one, so the record stays findable.
func writeCapableScripts(t *testing.T, dir string) {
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

// qualifiedDoc builds a doc with a bare "t3" client and a qualified
// "user/t3" client whose scripts can write to the directory stratum
// names.
func qualifiedDoc(t *testing.T, dir string) *config.Doc {
	t.Helper()
	userDir := filepath.Join(dir, "user-home", "clients", "t3")
	bareDir := filepath.Join(dir, "plugins", "t3")
	writeCapableScripts(t, userDir)
	writeCapableScripts(t, bareDir)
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

// TestClientRecordHelpersUseTheQualifiedDirectory: the record and the
// hash sidecar of a qualified client live in its own directory, not in
// the bare one a same-named client from another source uses.
func TestClientRecordHelpersUseTheQualifiedDirectory(t *testing.T) {
	dir := t.TempDir()
	d := qualifiedDoc(t, dir)

	userDir := d.ClientRecordDir("user/t3")
	bareDir := d.ClientRecordDir("t3")
	if userDir == bareDir {
		t.Fatalf("user/t3 and t3 share the record directory %q", userDir)
	}

	rec := clientRecordPath(d, "user/t3", "dev-box")
	if filepath.Dir(rec) != userDir {
		t.Errorf("record path = %q, want it under %q", rec, userDir)
	}
	hash := clientHashPath(d, "user/t3", "dev-box")
	if filepath.Dir(hash) != userDir {
		t.Errorf("hash path = %q, want it under %q", hash, userDir)
	}
}

// TestSweepKeepsTheQualifiedDirectory: a client whose unlink failed
// keeps its records, and the sweep must keep the qualified directory's
// records. The keep list names a directory, so the qualified name has to
// be what reaches it.
func TestSweepKeepsTheQualifiedDirectory(t *testing.T) {
	dir := t.TempDir()
	d := qualifiedDoc(t, dir)

	userDir := d.ClientRecordDir("user/t3")
	bareDir := d.ClientRecordDir("t3")
	for _, dir := range []string{userDir, bareDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	keepRec := filepath.Join(userDir, "dev-box.json")
	dropRec := filepath.Join(bareDir, "dev-box.json")
	for _, p := range []string{keepRec, dropRec} {
		if err := os.WriteFile(p, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// The keep list names the qualified directory, so the bare
	// directory's records are swept and the qualified ones survive.
	segment := d.ClientRecordSegment("user/t3")
	if err := clearClientRecords(d, "dev-box", segment); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(keepRec); err != nil {
		t.Errorf("the kept record was swept: %v", err)
	}
	if _, err := os.Stat(dropRec); !os.IsNotExist(err) {
		t.Errorf("the swept record is still there: %v", err)
	}
}

// The record segment is the directory name under client-links/. For a
// qualified client it is not the basename of the plugin directory, and
// the helpers that used filepath.Base of the record directory must use
// the qualified segment instead.
func TestClientRecordSegmentMatchesTheDirectoryName(t *testing.T) {
	dir := t.TempDir()
	d := qualifiedDoc(t, dir)
	for _, key := range []string{"t3", "user/t3"} {
		segment := d.ClientRecordSegment(key)
		if got := filepath.Base(d.ClientRecordDir(key)); got != segment {
			t.Errorf("record dir basename for %q = %q, want the segment %q", key, got, segment)
		}
	}
}
