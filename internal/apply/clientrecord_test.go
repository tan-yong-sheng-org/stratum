package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Tests for the record of a link: the record file, the hash sidecar
// beside it, and the rule for telling whether the recorded link still
// matches the client config as merged now.

func TestClientLinked(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}

	// No record: not linked.
	if clientLinked(d, "t3", "build-runner") {
		t.Fatal("no record on disk, but clientLinked reported linked")
	}

	// A record for a DIFFERENT machine does not count.
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "build-runner") {
		t.Fatal("another machine's record counted for build-runner")
	}
	if !clientLinked(d, "t3", "dev-box") {
		t.Fatal("dev-box's own record did not count")
	}

	// A record under a DIFFERENT client does not count.
	if clientLinked(d, "herdr-app", "dev-box") {
		t.Fatal("t3's record counted for herdr-app")
	}
}

func TestClientLinkedIgnoresNonRegularFiles(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// A DIRECTORY named like the record is not a record.
	if err := os.MkdirAll(rec, 0o755); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("a directory counted as a link record")
	}
	if err := os.Remove(rec); err != nil {
		t.Fatal(err)
	}
	// A SYMLINK to a real record elsewhere is not a record either.
	target := filepath.Join(dir, "elsewhere.json")
	if err := os.WriteFile(target, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, rec); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("a symlink counted as a link record")
	}
}

func TestClientLinkCurrentFollowsTheConfigHash(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// No hash sidecar yet: the link predates hash tracking, so the
	// current config is adopted as the baseline rather than forcing a
	// re-link of every client in the fleet.
	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a link with no hash sidecar did not count as current")
	}
	if _, err := os.Stat(clientHashPath(d, "t3", "dev-box")); err != nil {
		t.Fatalf("the baseline hash was not written: %v", err)
	}
	// The adopted baseline must be the config that was current, not
	// whatever the next recordClientLink call writes.
	if got, err := os.ReadFile(clientHashPath(d, "t3", "dev-box")); err != nil || strings.TrimSpace(string(got)) != "hash-a" {
		t.Fatalf("adopted baseline hash: %q %v", got, err)
	}

	recordClientLink(d, "t3", "dev-box", "hash-a")
	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a link with a matching hash did not count as current")
	}
	// A changed client config must re-link, not skip.
	if clientLinkCurrent(d, "t3", "dev-box", "hash-b") {
		t.Fatal("a link with a stale hash counted as current")
	}
}

// TestClientLinkCurrentAdoptsOnlyOnce pins the baseline-adoption rule: a
// record that predates hash tracking adopts the current config once, and
// a sidecar that goes missing afterwards means the link cannot be shown
// to match the config, so it re-links.
func TestClientLinkCurrentAdoptsOnlyOnce(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("the first apply did not adopt the baseline")
	}
	// The sidecar goes missing - as it would if the write after a
	// successful link had failed.
	if err := os.Remove(clientHashPath(d, "t3", "dev-box")); err != nil {
		t.Fatal(err)
	}
	if clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a link whose hash vanished was treated as current")
	}
}

// TestClientLinkCurrentMatrix pins the whole skip decision as a table:
// the record and its sidecars together decide whether apply skips the
// link. Each row is a file state and the expected answer.
func TestClientLinkCurrentMatrix(t *testing.T) {
	const configHash = "hash-a"
	tests := []struct {
		name    string
		record  bool   // the .json link record exists
		hash    string // contents of the .hash sidecar; "" = absent
		prehash bool   // the .prehash marker exists
		want    bool   // clientLinkCurrent
	}{
		{name: "no record re-links", record: false, want: false},
		{name: "record with matching hash skips", record: true, hash: configHash, want: true},
		{name: "record with stale hash re-links", record: true, hash: "hash-b", want: false},
		{name: "record without hash adopts once", record: true, want: true},
		{name: "adopted record whose hash vanished re-links", record: true, prehash: true, want: false},
		{name: "hash wins over the marker", record: true, hash: configHash, prehash: true, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			d := &config.Doc{Dir: dir}
			rec := clientRecordPath(d, "t3", "dev-box")
			if tc.record {
				if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.hash != "" {
				if err := os.MkdirAll(filepath.Dir(clientHashPath(d, "t3", "dev-box")), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(clientHashPath(d, "t3", "dev-box"), []byte(tc.hash+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.prehash {
				marker := filepath.Join(d.ClientRecordDir("t3"), "dev-box.prehash")
				if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(marker, []byte("adopted\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := clientLinkCurrent(d, "t3", "dev-box", configHash); got != tc.want {
				t.Fatalf("clientLinkCurrent = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestClientRecordDirUsesThePluginName pins the record layout: a client
// registered under a namespaced key still keeps its records in the
// directory its own script writes, not under the namespaced key.
func TestClientRecordDirUsesThePluginName(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{
		Dir:        dir,
		UserHome:   filepath.Join(dir, "user-home"),
		KitDir:     filepath.Join(dir, "kit"),
		PluginDirs: map[string]string{"clients/t3": filepath.Join(dir, "plugins", "t3-custom")},
	}
	// A kit plugin installed in a directory whose basename differs from
	// the key: the record directory must follow the plugin directory,
	// not the key.
	want := filepath.Join(dir, "client-links", "t3-custom")
	if got := d.ClientRecordDir("t3"); got != want {
		t.Fatalf("client record dir (t3) = %q, want %q", got, want)
	}
	// A user plugin is registered as "user/t3" and lives in
	// <user home>/clients/t3.
	wantUser := filepath.Join(dir, "client-links", "t3")
	if got := d.ClientRecordDir("user/t3"); got != wantUser {
		t.Fatalf("client record dir (user/t3) = %q, want %q", got, wantUser)
	}
}

func TestRecordClientLinkHashSidecarIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	if err := os.MkdirAll(d.ClientRecordDir("t3"), 0o755); err != nil {
		t.Fatal(err)
	}
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	path := clientHashPath(d, "t3", "dev-box")
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("deadbeef\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}
	if !recordClientLink(d, "t3", "dev-box", "newhash") {
		// A failed sidecar write means false; the safety property is
		// that it does not modify the symlink target or trust it.
	}
	if got, err := os.ReadFile(outside); err != nil || strings.TrimSpace(string(got)) != "deadbeef" {
		t.Fatalf("the symlink target was written through: %q %v", got, err)
	}
	if clientLinkCurrent(d, "t3", "dev-box", "newhash") {
		t.Fatal("a symlink hash sidecar was trusted")
	}
	// The comparison itself still works once the sidecar is a real
	// file. The refused write above removed the record (a sidecar that
	// cannot be persisted is not proof of a link), so write it again.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !recordClientLink(d, "t3", "dev-box", "newhash") {
		t.Fatal("recordClientLink failed on a regular sidecar path")
	}
	if !clientLinkCurrent(d, "t3", "dev-box", "newhash") {
		t.Fatal("a regular hash sidecar was not trusted")
	}
}

// TestTheAdoptionMarkerIsNotFollowed: a symlink at the marker path must
// not redirect the write outside the state dir.
func TestTheAdoptionMarkerIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("untouched\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(filepath.Dir(rec), "dev-box.prehash")
	if err := os.Symlink(outside, marker); err != nil {
		t.Fatal(err)
	}
	// The record has no hash sidecar, so the adoption path runs.
	clientLinkCurrent(d, "t3", "dev-box", "hash")
	if got, err := os.ReadFile(outside); err != nil || string(got) != "untouched\n" {
		t.Fatalf("the marker symlink was written through: %q %v", got, err)
	}
	if info, err := os.Lstat(marker); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the marker path is no longer the symlink: %v", err)
	}
}

// TestABrokenSymlinkHashIsNotMistakenForNoHash: a broken symlink at the
// hash path must fail closed. Read as "no hash" it would enter the
// adoption path, which removes the record it cannot verify, so every
// apply would delete the link record and re-link.
func TestABrokenSymlinkHashIsNotMistakenForNoHash(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	recDir := filepath.Join(dir, "client-links", "t3")
	if err := os.MkdirAll(recDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(recDir, "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// A broken symlink: Lstat sees it, ReadFile does not.
	if err := os.Symlink(filepath.Join(dir, "does-not-exist"), filepath.Join(recDir, "dev-box.hash")); err != nil {
		t.Fatal(err)
	}
	if clientLinkCurrent(d, "t3", "dev-box", "hash") {
		t.Fatal("a broken symlink hash was adopted as a baseline")
	}
	// The record must survive: the link is still there.
	if !clientLinked(d, "t3", "dev-box") {
		t.Fatal("the link record was deleted by a broken symlink hash")
	}
}

// TestRecordClientLinkFailureRemovesTheRecord: a record without its
// hash cannot prove the link matches the config, so a failed hash write
// must not leave one behind - the next apply would adopt it as a
// baseline it cannot verify.
func TestRecordClientLinkFailureRemovesTheRecord(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	d.Clients = map[string]*config.ClientPlugin{"t3": {Name: "t3"}}

	// Make the hash path unwritable by putting a directory where the
	// file must go.
	hashDir := filepath.Dir(clientHashPath(d, "t3", "dev-box"))
	if err := os.MkdirAll(hashDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(clientHashPath(d, "t3", "dev-box"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The record exists (the link succeeded); only the hash cannot be
	// written.
	rec := clientRecordPath(d, "t3", "dev-box")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	recordClientLink(d, "t3", "dev-box", "hash")

	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("a record without its hash survived a failed hash write")
	}
}

// A record that is not parseable JSON - a partial write from a link
// that died mid-record - is not proof of a link. Treating it as one
// would skip the re-link that would have finished the job.
func TestClientLinkedRejectsUnparseableRecords(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id": "abc"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if clientLinked(d, "t3", "dev-box") {
		t.Fatal("an unparseable record counted as a link")
	}
}

// When the hash write fails and the record cannot be removed either,
// the record stays without a hash and without an adoption marker. The
// failure path must leave the marker so the next apply re-links instead
// of adopting a baseline the link never recorded.
func TestRecordClientLinkFailureMarksAnUnremovableRecord(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	recDir := filepath.Join(dir, "client-links", "t3")
	if err := os.MkdirAll(filepath.Join(recDir, "dev-box.json", "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(recDir, "dev-box.json", "inner", "x"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The hash path is a directory, so the hash write fails.
	if err := os.MkdirAll(filepath.Join(recDir, "dev-box.hash"), 0o755); err != nil {
		t.Fatal(err)
	}
	recordClientLink(d, "t3", "dev-box", "newhash")
	marker := filepath.Join(recDir, "dev-box.prehash")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the adoption marker must survive a failed hash write whose record cannot be removed: %v", err)
	}
}

// A machine or client name with a path separator is not a plain file
// name: the record path would escape client-links/<client>/. The
// helpers refuse it, so a crafted config key cannot read, write or
// remove files outside the record directory.
func TestClientLinkHelpersRejectUnsafeNames(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id": "abc"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// A record reachable through a traversal name: client-links/t3/../
	// dev-box.json resolves to client-links/dev-box.json, so Lstat
	// would find it if the guard were missing.
	traversal := filepath.Join(dir, "client-links", "dev-box.json")
	if err := os.WriteFile(traversal, []byte(`{"environment_id":"abc"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"../escape", "a/b", `a\b`, "..", "."} {
		if recordSafeName(bad) {
			t.Fatalf("recordSafeName accepted %q", bad)
		}
		if clientLinked(d, "t3", bad) {
			t.Fatalf("clientLinked accepted unsafe machine name %q", bad)
		}
		if clientLinked(d, bad, "dev-box") {
			t.Fatalf("clientLinked accepted unsafe client name %q", bad)
		}
	}
	if err := clearClientRecords(d, "../escape"); err == nil {
		t.Fatal("clearClientRecords accepted an unsafe machine name")
	}
}

// The hash sidecar is a skip signal, so it must be a regular file: a
// symlink there could make a stale record look current.
func TestClientLinkCurrentRejectsASymlinkedHash(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	recDir := filepath.Join(dir, "client-links", "t3")
	if err := os.MkdirAll(recDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(recDir, "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "hash.txt")
	if err := os.WriteFile(target, []byte("hash-a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(recDir, "dev-box.hash")); err != nil {
		t.Fatal(err)
	}
	if clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a symlinked hash sidecar made a stale record look current")
	}
}

// TestClientLinkCurrentRelinksAnExpiredLink pins the expiry rule: a
// record whose expires_at has passed is not current, so apply re-links
// it instead of skipping it forever. T3 links expire after 30 days of
// inactivity, and nothing else in the skip notices.
func TestClientLinkCurrentRelinksAnExpiredLink(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	future := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)

	write := func(expiry string) {
		t.Helper()
		body := `{"environment_id":"env-1","url":"https://box.example","expires_at":"` + expiry + `"}`
		if err := os.WriteFile(rec, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// A link that expired must re-link even though the hash matches.
	write(past)
	recordClientLink(d, "t3", "dev-box", "hash-a")
	if clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("an expired link counted as current")
	}

	// A link that is still live is skipped.
	write(future)
	recordClientLink(d, "t3", "dev-box", "hash-a")
	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a live link did not count as current")
	}

	// A record with no expiry predates the field: it must not re-link
	// the whole fleet on upgrade.
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	recordClientLink(d, "t3", "dev-box", "hash-a")
	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a record with no expiry counted as expired")
	}

	// An unparseable expiry cannot be judged, so it is not treated as
	// expired.
	write("not-a-timestamp")
	recordClientLink(d, "t3", "dev-box", "hash-a")
	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("an unparseable expiry counted as expired")
	}
}
