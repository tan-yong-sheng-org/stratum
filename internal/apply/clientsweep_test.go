package apply

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Tests for sweeping link records: a created machine is a new host and a
// deleted one is gone, so their records and sidecars go with them. A
// sweep that cannot finish must leave a pending marker behind.

// TestInvalidateClientLinksKeepsTheRecordsDropsTheSkip: a recreated
// host invalidates every recorded link, but the records are the
// recovery data for an unlink that failed on the old host, so they are
// kept while the hash sidecars go. A kept record must not read as
// current either: the marker blocks baseline adoption.
func TestInvalidateClientLinksKeepsTheRecordsDropsTheSkip(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	d.Clients = map[string]*config.ClientPlugin{
		"t3":        {Name: "t3"},
		"herdr-app": {Name: "herdr-app"},
	}
	for _, client := range []string{"t3", "herdr-app"} {
		rec := clientRecordPath(d, client, "dev-box")
		if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if !recordClientLink(d, client, "dev-box", "hash") {
			t.Fatalf("recordClientLink(%s) failed", client)
		}
	}

	if err := invalidateClientLinks(d, "dev-box"); err != nil {
		t.Fatalf("invalidateClientLinks: %v", err)
	}

	for _, client := range []string{"t3", "herdr-app"} {
		if !clientLinked(d, client, "dev-box") {
			t.Fatalf("%s record was deleted; it is the recovery data", client)
		}
		if _, err := os.Stat(clientHashPath(d, client, "dev-box")); !os.IsNotExist(err) {
			t.Fatalf("%s hash sidecar survived invalidation", client)
		}
		if clientLinkCurrent(d, client, "dev-box", "hash") {
			t.Fatalf("%s link read as current after invalidation", client)
		}
	}
}

func TestClearClientRecords(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	d.Clients = map[string]*config.ClientPlugin{
		"t3":        {Name: "t3"},
		"herdr-app": {Name: "herdr-app"},
	}
	for _, client := range []string{"t3", "herdr-app"} {
		rec := clientRecordPath(d, client, "dev-box")
		if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		recordClientLink(d, client, "dev-box", "hash")
	}

	if err := clearClientRecords(d, "dev-box"); err != nil {
		t.Fatalf("clearClientRecords: %v", err)
	}

	for _, client := range []string{"t3", "herdr-app"} {
		if clientLinked(d, client, "dev-box") {
			t.Fatalf("%s record survived clearClientRecords", client)
		}
		if _, err := os.Stat(clientHashPath(d, client, "dev-box")); err == nil {
			t.Fatalf("%s hash survived clearClientRecords", client)
		}
	}
	// Another machine's records are untouched.
	other := clientRecordPath(d, "t3", "build-runner")
	if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := clearClientRecords(d, "dev-box"); err != nil {
		t.Fatalf("clearClientRecords: %v", err)
	}
	if !clientLinked(d, "t3", "build-runner") {
		t.Fatal("another machine's record was cleared")
	}
}

// TestClearClientRecordsCoversRemovedClients: a client dropped from the
// config and later re-added must not find its old record still there.
// The sweep reads the client-links directory, not the config.
func TestClearClientRecordsCoversRemovedClients(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	// No clients in the config at all; the record directory exists from
	// an earlier fleet state.
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	hash := filepath.Join(dir, "client-links", "t3", "dev-box.hash")
	if err := os.WriteFile(hash, []byte("h\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := clearClientRecords(d, "dev-box"); err != nil {
		t.Fatalf("clearClientRecords: %v", err)
	}

	for _, p := range []string{rec, hash} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("%s survived clearClientRecords with no clients in config", p)
		}
	}
}

func TestSweepKeepsTheKeepListForALaterRetry(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !recordClientLink(d, "t3", "dev-box", "hash") {
		t.Fatal("could not write client hash")
	}
	// A sweep that keeps a client keeps its record and still clears the
	// sentinel: the retry the sentinel asked for just ran.
	if err := os.MkdirAll(filepath.Dir(sweepPendingPath(d, "dev-box")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sweepPendingPath(d, "dev-box"), []byte("t3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := pendingSweepKeep(d, "dev-box")
	if err != nil || len(loaded) != 1 || loaded[0] != "t3" {
		t.Fatalf("pending keep list = %v, %v", loaded, err)
	}
	if err := sweepClientRecords(d, "dev-box", loaded...); err != nil {
		t.Fatal(err)
	}
	if !clientLinked(d, "t3", "dev-box") {
		t.Fatal("the kept record was deleted by the retry")
	}
	if _, err := os.Stat(sweepPendingPath(d, "dev-box")); !os.IsNotExist(err) {
		t.Fatal("a successful sweep left its sentinel behind")
	}
	// An unreadable sentinel is an error, not an empty keep list. A
	// directory stands in for unreadable content: chmod 000 would not
	// stop root, which some test runners are. The successful sweep
	// above removed the sentinel, so recreate the parent first.
	if err := os.MkdirAll(filepath.Dir(sweepPendingPath(d, "dev-box")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sweepPendingPath(d, "dev-box"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := pendingSweepKeep(d, "dev-box"); err == nil {
		t.Fatal("an unreadable sentinel loaded as an empty keep list")
	}
}

// TestARecreatedMachineSweepsTheKeptRecords: a kept record describes
// the host that is gone. On a recreate it must be swept with the rest,
// or its hash sidecar makes the next apply skip the link on the new
// host.
func TestARecreatedMachineSweepsTheKeptRecords(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !recordClientLink(d, "t3", "dev-box", "oldhash") {
		t.Fatal("could not write client hash")
	}
	// The keep list names the client: the unlink failed on the old host.
	if err := os.MkdirAll(filepath.Dir(sweepPendingPath(d, "dev-box")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sweepPendingPath(d, "dev-box"), []byte("t3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	keep, err := pendingSweepKeep(d, "dev-box")
	if err != nil {
		t.Fatal(err)
	}
	// A recreate sweeps with no keep list: the host is new.
	if err := sweepClientRecords(d, "dev-box"); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("the old host's record survived the recreate sweep")
	}
	if _, err := os.Stat(clientHashPath(d, "t3", "dev-box")); !os.IsNotExist(err) {
		t.Fatal("the old host's hash survived the recreate sweep")
	}
	_ = keep
}

// TestAnEmptyPendingMarkerStillOwedASweep: a failed sweep with nothing
// to preserve writes an empty marker, and that still means a sweep is
// owed. The retry is driven by the marker's presence, not by the keep
// list it carries.
func TestAnEmptyPendingMarkerStillOwedASweep(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	if err := os.MkdirAll(filepath.Dir(sweepPendingPath(d, "dev-box")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sweepPendingPath(d, "dev-box"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	keep, err := pendingSweepKeep(d, "dev-box")
	if err != nil {
		t.Fatal(err)
	}
	if len(keep) != 0 {
		t.Fatalf("an empty marker carried a keep list: %v", keep)
	}
	// The marker exists, so a sweep runs. A stale record must not
	// survive it.
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := sweepClientRecords(d, "dev-box", keep...); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("the stale record survived the retry")
	}
}

// The sweep is what makes a recreated machine's stale records go away.
// When it fails, the sentinel it leaves is what makes the NEXT apply
// retry it, even though the machine already exists and created == false.
func TestSweepClientRecordsMarksPendingOnFailure(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}

	// An unsafe machine name fails before touching anything, and must
	// not leave a sentinel outside the record dir.
	if err := sweepClientRecords(d, "../escape"); err == nil {
		t.Fatal("sweepClientRecords accepted an unsafe machine name")
	}
	if _, err := os.Stat(filepath.Join(dir, "escape.sweep-pending")); !os.IsNotExist(err) {
		t.Fatal("an unsafe sweep wrote a sentinel outside client-links/")
	}

	// A removal that genuinely fails leaves the retry sentinel behind.
	// A non-empty directory at the record path is what os.Remove cannot
	// delete, so the failure reaches the sentinel write.
	obstruction := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(obstruction, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(obstruction, "keep"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := sweepClientRecords(d, "dev-box"); err == nil {
		t.Fatal("sweepClientRecords reported success while a removal failed")
	}
	if _, err := os.Stat(sweepPendingPath(d, "dev-box")); err != nil {
		t.Fatalf("a failed sweep left no retry sentinel: %v", err)
	}
	if keep, err := pendingSweepKeep(d, "dev-box"); err != nil || len(keep) != 0 {
		t.Fatalf("pending keep list = %v, %v; want empty", keep, err)
	}
	if err := os.RemoveAll(obstruction); err != nil {
		t.Fatal(err)
	}

	// A successful sweep clears records and leaves no sentinel.
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id": "abc"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := sweepClientRecords(d, "dev-box"); err != nil {
		t.Fatalf("sweepClientRecords: %v", err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("record survived the sweep")
	}
	if _, err := os.Stat(sweepPendingPath(d, "dev-box")); !os.IsNotExist(err) {
		t.Fatal("a successful sweep left its sentinel behind")
	}

	// A sentinel with a stale record: the sweep the sentinel asks for
	// clears both.
	if err := os.WriteFile(rec, []byte(`{"environment_id": "abc"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(sweepPendingPath(d, "dev-box")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sweepPendingPath(d, "dev-box"), []byte("retry\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := sweepClientRecords(d, "dev-box"); err != nil {
		t.Fatalf("sweepClientRecords: %v", err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("record survived the retried sweep")
	}
	if _, err := os.Stat(sweepPendingPath(d, "dev-box")); !os.IsNotExist(err) {
		t.Fatal("the retried sweep left its sentinel behind")
	}
}

// A symlinked record directory is skipped by the sweep, and the record
// lookup refuses to follow it: a stale record inside it must not count
// as a link, and the sweep must not delete files outside the state dir.
func TestClearClientRecordsSkipsASymlinkedDirectory(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	real := filepath.Join(dir, "elsewhere")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(real, "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	links := filepath.Join(dir, "client-links")
	if err := os.MkdirAll(links, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(links, "t3")); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("a record reached through a symlinked record directory counted as a link")
	}
	if err := clearClientRecords(d, "dev-box"); err != nil {
		t.Fatalf("clearClientRecords: %v", err)
	}
	if _, err := os.Stat(rec); err != nil {
		t.Fatal("the sweep deleted a file outside the state dir through a symlink")
	}
}
