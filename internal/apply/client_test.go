package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// fakeOrigin writes an origin.sh stub that answers the `url` verb with
// urlOut (exit code urlRC) and fails every other verb.
func fakeOrigin(t *testing.T, urlOut string, urlRC int) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\nif [ \"$1\" = url ]; then\n"
	if urlRC == 0 {
		body += "  printf '%s\\n' '" + urlOut + "'\n  exit 0\n"
	} else {
		body += "  echo 'stub: url verb failed' >&2\n  exit " + itoa(urlRC) + "\n"
	}
	body += "fi\nexit 2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestClientPortURL(t *testing.T) {
	mc := func(script string) *ctx { return &ctx{script: script, env: map[string]string{}} }

	// No port configured: never calls the origin.
	if got := clientPortURL(mc(fakeOrigin(t, "https://x", 0)), ""); got != "" {
		t.Fatalf("empty port: got %q", got)
	}

	// Origin answers: first line of stdout wins, whitespace trimmed.
	script := fakeOrigin(t, "https://3774-abc.instabox.tech", 0)
	if got := clientPortURL(mc(script), "3774"); got != "https://3774-abc.instabox.tech" {
		t.Fatalf("url verb: got %q", got)
	}

	// Origin without the verb (exit 2): no URL, tailscale fallback stays.
	script = fakeOrigin(t, "", 2)
	if got := clientPortURL(mc(script), "3774"); got != "" {
		t.Fatalf("unsupported verb: got %q", got)
	}

	// Origin errors: no URL.
	script = fakeOrigin(t, "", 1)
	if got := clientPortURL(mc(script), "3774"); got != "" {
		t.Fatalf("failing verb: got %q", got)
	}
}

func TestSSHConfigBlockDropsCLINoise(t *testing.T) {
	// An origin wraps a vendor CLI, and that CLI prints its own notices
	// on stdout. ssh refuses a config file containing them, so they must
	// not reach the file.
	out := `# instabox sandbox build-runner
# Certificate expires 2026-12-05T21:16:47+08:00.
Host instabox-build-runner
  HostName ssh.instabox.sh
  Port 2222
  User m_example
  IdentityFile /home/u/.config/instabox/ssh/id_ed25519
  CertificateFile /home/u/.config/instabox/ssh/m_example-cert.pub
  IdentitiesOnly yes
  UserKnownHostsFile /home/u/.config/instabox/ssh/known_hosts
  StrictHostKeyChecking yes
  UpdateHostKeys no
instabox 0.8.474+a532e673d is outdated (latest 0.8.532): run instabox update
`
	got := sshConfigBlock(out)
	if strings.Contains(got, "is outdated") {
		t.Fatalf("the CLI notice survived:\n%s", got)
	}
	for _, want := range []string{
		"Host instabox-build-runner",
		"HostName ssh.instabox.sh",
		"Port 2222",
		"User m_example",
		"IdentityFile /home/u/.config/instabox/ssh/id_ed25519",
		"StrictHostKeyChecking yes",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("block missing %q:\n%s", want, got)
		}
	}
}

func TestSSHConfigBlockKeepsOnlyTheFirstHost(t *testing.T) {
	out := `Host one
  HostName one.example
Host two
  HostName two.example
`
	got := sshConfigBlock(out)
	if strings.Contains(got, "two.example") {
		t.Fatalf("a second Host block leaked in:\n%s", got)
	}
	if !strings.Contains(got, "one.example") {
		t.Fatalf("the first Host block was dropped:\n%s", got)
	}
}

func TestSSHConfigBlockDropsTextBeforeTheHost(t *testing.T) {
	// A banner printed before the block is not part of the config.
	out := `some CLI banner
Host one
  HostName one.example
`
	got := sshConfigBlock(out)
	if strings.Contains(got, "banner") {
		t.Fatalf("the banner survived:\n%s", got)
	}
}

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
				marker := filepath.Join(clientRecordDir(d, "t3"), "dev-box.prehash")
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
	if got := clientRecordDir(d, "t3"); got != want {
		t.Fatalf("clientRecordDir(t3) = %q, want %q", got, want)
	}
	// A user plugin is registered as "user/t3" and lives in
	// <user home>/clients/t3.
	wantUser := filepath.Join(dir, "client-links", "t3")
	if got := clientRecordDir(d, "user/t3"); got != wantUser {
		t.Fatalf("clientRecordDir(user/t3) = %q, want %q", got, wantUser)
	}
}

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

func TestRecordClientLinkHashSidecarIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{"t3": {Name: "t3"}}}
	if err := os.MkdirAll(clientRecordDir(d, "t3"), 0o755); err != nil {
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

// TestClientScriptHashUsesDefaultScriptNames: applyClient runs link.sh
// and remote-link.sh when [scripts] is unset, so an edit to either must
// change the hash. Hashing only declared names made the edit invisible
// and apply skipped the re-link.
func TestClientScriptHashUsesDefaultScriptNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"link.sh", "remote-link.sh"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("echo original\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c := &config.ClientPlugin{Name: "default-scripts"}
	prev := clientScriptHash(dir, c)
	if prev == "none" {
		t.Fatal("the hash is 'none' although applyClient runs the default scripts")
	}
	for _, name := range []string{"link.sh", "remote-link.sh"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("echo edited\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		got := clientScriptHash(dir, c)
		if got == prev {
			t.Fatalf("editing the default %s did not change the hash", name)
		}
		prev = got
	}
}

// TestClientSSHConfigHonoursTheDeclaredVerbs: the kit refuses a verb an
// origin does not declare rather than calling a script that fails, and
// an origin without ssh-config links without a block. A declared verb
// that fails is unknown state, so it still errors.
func TestClientSSHConfigHonoursTheDeclaredVerbs(t *testing.T) {
	dir := t.TempDir()
	called := filepath.Join(dir, "called")
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\ntouch '" + called + "'\nexit 2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	d := testDoc(t)
	mc := &ctx{
		d: d, name: "build-runner", m: d.Config.Machines["build-runner"],
		script: script, env: map[string]string{},
	}

	// The origin plugin in the fixture declares no verbs.
	if got, err := clientSSHConfig(mc); err != nil || got != "" {
		t.Fatalf("origin without ssh-config: got %q, err %v", got, err)
	}
	if _, err := os.Stat(called); err == nil {
		t.Fatal("the ssh-config verb was called although the origin does not declare it")
	}

	// Declared: the verb runs, and its failure is not swallowed.
	d.Origins["instabox"].Verbs = []string{"ssh-config"}
	if _, err := clientSSHConfig(mc); err == nil {
		t.Fatal("a declared ssh-config verb that fails must error")
	}
	if _, err := os.Stat(called); err != nil {
		t.Fatal("the ssh-config verb was not called although the origin declares it")
	}
}
