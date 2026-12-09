package status

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The client link tests live in their own file: they cover one feature
// (reading a recorded link back) and they are the part of the status
// suite that grew the fastest.

func TestStatusReportsT3MachineThatIsNotLinked(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkNotLinked || link.Client != "t3" {
		t.Fatalf("link = %+v, want t3 not_linked", link)
	}
	if r.Failed() {
		t.Fatalf("an unlinked client should be reported without failing status: %+v", r.Problems)
	}
}

func TestStatusReportsRecordedT3EnvironmentPresence(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent {
		t.Fatalf("link = %+v, want present", link)
	}
	encoded, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "env-123") {
		t.Fatalf("status JSON exposed the recorded environment id: %s", encoded)
	}
	if description := DescribeClientLink(link); strings.Contains(description, "env-123") {
		t.Fatalf("status detail exposed the recorded environment id: %s", description)
	}
	if link.EnvironmentStatus != "" || link.LastError != "" {
		t.Fatalf("plain status exposed live fields: %+v", link)
	}
}

// TestStatusKeepsAnUnreadableLinkRecordAsADetail pins the rule that an
// unverifiable link is not a wrong link: a record file that cannot be
// read stays a detail, so status does not exit nonzero over it.
func TestStatusKeepsAnUnreadableLinkRecordAsADetail(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	// A directory where the record file should be: unreadable as a file.
	record := filepath.Join(dir, "client-links", "t3", "box.json")
	if err := os.MkdirAll(record, 0o755); err != nil {
		t.Fatal(err)
	}

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkUnknown {
		t.Fatalf("link = %+v, want unknown", link)
	}
	if r.Failed() {
		t.Fatalf("an unreadable link record must not fail status: %+v", r.Problems)
	}
}

// TestStatusKeepsAMissingLinkAsDrift pins that a missing environment
// stays drift through every settle pass: the row must not settle back to
// ok just because the lockfile had nothing to compare. The fixture has no
// missing secrets, so nothing else claims the row.
func TestStatusKeepsAMissingLinkAsDrift(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Machines[0].State; got != StateDrift {
		t.Fatalf("row state = %q, want %q", got, StateDrift)
	}
}

// TestSettleKeepsLinkDrift pins the mechanism directly: a row that knows
// a client link is missing settles to drift, not ok, whatever the
// lockfile had to say.
func TestSettleKeepsLinkDrift(t *testing.T) {
	row := MachineRow{Name: "box", linkDrift: true}
	row.settle()
	if row.State != StateDrift {
		t.Fatalf("row state = %q, want %q", row.State, StateDrift)
	}
	// Higher-priority findings established before settling still stand
	// over link drift.
	for _, state := range []State{StateFailed, StateBlocked, StateMissing} {
		row = MachineRow{
			Name:        "box",
			State:       state,
			ClientLinks: []ClientLinkHealth{{Client: "t3", State: ClientLinkMissing}},
		}
		row.settleLinks(false)
		row.settle()
		if row.State != state {
			t.Errorf("row state = %q after missing link, want existing higher-priority state %q", row.State, state)
		}
	}
}

// TestRedactT3ErrorHidesAPairingCodeInAPath pins that a pairing code
// travelling in a URL path is redacted: the documented "credential-shaped
// text redacted" guarantee has to hold for the shape pairing links use.
func TestRedactT3ErrorHidesAPairingCodeInAPath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"visit https://host/pair/ABCD1234 to link", "visit https://host/pair/[redacted] to link"},
		{"https://host/pairing/xYzQ9876543210AbCd", "https://host/pairing/[redacted]"},
		{"https://host/code/1234", "https://host/code/[redacted]"},
		{"https://host/pairing-code/ABCD1234", "https://host/pairing-code/[redacted]"},
		{"https://host/pairing_code/xYzQ9876543210AbCd", "https://host/pairing_code/[redacted]"},
	}
	for _, c := range cases {
		if got := redactT3Error(c.in); got != c.want {
			t.Errorf("redactT3Error(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestRedactT3ErrorKeepsOrdinaryURLParts pins the other half: a path that
// holds ids and names is not redacted, or the operator loses the context.
func TestRedactT3ErrorKeepsOrdinaryURLParts(t *testing.T) {
	in := "https://host/api/v1/env/abc123"
	if got := redactT3Error(in); got != in {
		t.Errorf("redactT3Error(%q) = %q, want it unchanged", in, got)
	}
}

func TestStatusReportsT3EnvironmentMissingFromList(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	machine := d.Config.Machines["box"]
	machine.Components = nil
	machine.SecretEnv = nil
	d.Config.Machines["box"] = machine
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkMissing || !r.Failed() {
		t.Fatalf("link=%+v problems=%v; want a missing link reported as a problem", link, r.Problems)
	}
	if got := r.Machines[0].State; got != StateDrift {
		t.Fatalf("machine state = %q, want %q", got, StateDrift)
	}
}

func TestLiveReportsT3StatusAndRedactsCredentialLikeErrors(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	machine := d.Config.Machines["box"]
	machine.Origin = nil
	d.Config.Machines["box"] = machine
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"unreachable","lastError":"Authorization: Bearer bearer-secret https://example.test/?token=pair-secret"}]`)

	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.EnvironmentStatus != "unreachable" || link.LastError == "" || !r.Failed() {
		t.Fatalf("link=%+v problems=%v; want live failure details", link, r.Problems)
	}
	for _, secret := range []string{"bearer-secret", "pair-secret"} {
		if strings.Contains(link.LastError, secret) {
			t.Fatalf("lastError leaked %q: %q", secret, link.LastError)
		}
	}
}

// TestStatusKeepsUnverifiableClientLinkAsDetail: a client that cannot be
// asked (CLI missing, slow or broken) leaves the link unverified, not
// missing. status reports it but does not fail, because nothing is known
// to be wrong.
func TestStatusKeepsUnverifiableClientLinkAsDetail(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3FailingList(t)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkUnknown {
		t.Fatalf("link = %+v, want unknown", link)
	}
	if link.Detail == "" {
		t.Error("unknown link has no detail explaining why")
	}
	if r.Failed() {
		t.Fatalf("an unverifiable link should not fail status: %+v", r.Problems)
	}
}

func TestDoctorWarnsWhenRecordedT3EnvironmentIsMissing(t *testing.T) {
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRATUM_KIT_DIR", filepath.Join(kitDir, "config"))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[]`)

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, check := range r.Checks {
		if check.Subject == "client links" {
			found = true
			if check.State != StateFailed {
				t.Fatalf("client links check = %+v, want failed", check)
			}
		}
	}
	if !found || !r.Failed() {
		t.Fatalf("doctor checks = %v, problems = %v; want failed client links check", r.Checks, r.Problems)
	}
}

// TestDoctorKeepsUnverifiableClientLinkAsDetail: doctor fails only on a link
// that is known to be gone. A transient CLI failure is a detail, so a healthy
// fleet does not exit nonzero because the client could not be asked.
func TestDoctorKeepsUnverifiableClientLinkAsDetail(t *testing.T) {
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRATUM_KIT_DIR", filepath.Join(kitDir, "config"))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	writeT3LinkRecord(t, dir, "env-123")
	writeT3FailingList(t)

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, check := range r.Checks {
		if check.Subject != "client links" {
			continue
		}
		found = true
		if check.State == StateFailed {
			t.Fatalf("client links check = %+v, want a detail rather than a failure", check)
		}
		if len(check.Details) == 0 {
			t.Error("client links check lost the reason the link is unverified")
		}
	}
	if !found {
		t.Fatalf("doctor checks = %v, want a client links check", r.Checks)
	}
	if r.Failed() {
		t.Fatalf("an unverifiable client link must not fail doctor: %+v", r.Problems)
	}
}

// TestLiveTreatsAnEmptyT3StatusAsUnverifiable pins that a CLI which lists
// the environment but does not say whether it is reachable leaves the link
// unverified, not failed: an empty status is "the CLI did not say", and
// failing the report on it would fail a healthy fleet.
func TestLiveTreatsAnEmptyT3StatusAsUnverifiable(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	machine := d.Config.Machines["box"]
	machine.Origin = nil
	d.Config.Machines["box"] = machine
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"","lastError":null}]`)

	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent {
		t.Fatalf("link = %+v, want present", link)
	}
	if link.EnvironmentStatus != "" {
		t.Fatalf("empty status became %q", link.EnvironmentStatus)
	}
	if r.Failed() {
		t.Fatalf("an empty status must not fail status: %+v", r.Problems)
	}
	if got := r.Machines[0].State; got == StateFailed {
		t.Fatalf("machine state = %q, want not failed", got)
	}
}

// TestSanitizeT3StatusRedactsCredentialShapedText pins that the status the
// CLI reports is untrusted text: it reaches the JSON report and the detail
// line, so a value carrying credential-shaped content is replaced rather
// than echoed.
func TestSanitizeT3StatusRedactsCredentialShapedText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"reachable", "reachable"},
		{"unreachable", "unreachable"},
		{"", ""},
		{"Bearer abc.def.ghi", "[redacted]"},
		{"token=abc123", "[redacted]"},
		{"a status with spaces", "[redacted]"},
	}
	for _, c := range cases {
		if got := sanitizeT3Status(c.in); got != c.want {
			t.Errorf("sanitizeT3Status(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestSanitizeT3StatusRedactsAnOverlongStatus pins that an overlong
// status is replaced rather than truncated. A prefix of a credential is
// still a leak, and the first characters of a token are exactly the part
// worth stealing.
func TestSanitizeT3StatusRedactsAnOverlongStatus(t *testing.T) {
	long := strings.Repeat("abcdef0123456789", 8)
	if got := sanitizeT3Status(long); got != "[redacted]" {
		t.Fatalf("sanitizeT3Status(overlong) = %q, want %q", got, "[redacted]")
	}
	// A status of exactly the limit is still a status.
	atLimit := strings.Repeat("a", 64)
	if got := sanitizeT3Status(atLimit); got != atLimit {
		t.Fatalf("sanitizeT3Status(64 chars) = %q, want it unchanged", got)
	}
}

// TestStatusReportsAnExpiredT3Link pins that a link the CLI still lists
// but whose deadline has passed is reported as expired, not as merely
// present. The deadline is the CLI's own: it renews the expiry when the
// link is used, so stratum reads it rather than computing an age.
func TestStatusReportsAnExpiredT3Link(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","expiresAt":"2000-01-01T00:00:00Z","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent || !link.Expired {
		t.Fatalf("link = %+v, want present and expired", link)
	}
	if link.ExpiresAt != "2000-01-01" {
		t.Fatalf("link.ExpiresAt = %q, want the reported date", link.ExpiresAt)
	}
	// An expired link is drift, the same as a missing one: the config
	// still declares it and it no longer works.
	if !r.Failed() {
		t.Fatalf("an expired link should fail status: %+v", r.Problems)
	}
	// The deadline is not a secret, but it must not be mistaken for the
	// environment id.
	if description := DescribeClientLink(link); !strings.Contains(description, "expired") {
		t.Fatalf("description = %q, want it to say the link expired", description)
	}
}

// TestStatusShowsAFutureT3LinkExpiry pins that a deadline still ahead is
// reported as a date, so an operator can see when the link next needs
// attention before it becomes a problem.
func TestStatusShowsAFutureT3LinkExpiry(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","expiresAt":"2999-01-01T00:00:00Z","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent || link.Expired {
		t.Fatalf("link = %+v, want present and not expired", link)
	}
	if link.ExpiresAt != "2999-01-01" {
		t.Fatalf("link.ExpiresAt = %q, want the reported date", link.ExpiresAt)
	}
	if description := DescribeClientLink(link); !strings.Contains(description, "expires 2999-01-01") {
		t.Fatalf("description = %q, want it to show the expiry date", description)
	}
}

// TestStatusTreatsAT3LinkWithoutADeadlineAsPresent pins that a list entry
// carrying no expiry is not called expired. The CLI did not say the link
// had a deadline, so stratum has no ground to declare it dead.
func TestStatusTreatsAT3LinkWithoutADeadlineAsPresent(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent || link.Expired || link.ExpiresAt != "" {
		t.Fatalf("link = %+v, want present with no expiry", link)
	}
}

// TestStatusIgnoresAnUnparseableT3LinkExpiry pins that a deadline that
// cannot be read is unknown, not expired: an unreadable date is not
// evidence the link is dead.
func TestStatusIgnoresAnUnparseableT3LinkExpiry(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","expiresAt":"not-a-date","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent || link.Expired || link.ExpiresAt != "" {
		t.Fatalf("link = %+v, want present with the expiry ignored", link)
	}
}

// TestStatusReadsTheAlternateExpiryField pins that the snake_case field
// link.sh writes is read, since the record and the list use different
// spellings of the same value.
func TestStatusReadsTheAlternateExpiryField(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","expires_at":"2000-01-01T00:00:00Z","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent || !link.Expired {
		t.Fatalf("link = %+v, want present and expired", link)
	}
}

// TestDoctorFailsOnAnExpiredT3Link pins that doctor fails an expired
// link, the same as a missing one: the link is still there and still does
// not work, so an operator who is not told finds out when an agent cannot
// reach the machine.
func TestDoctorFailsOnAnExpiredT3Link(t *testing.T) {
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRATUM_KIT_DIR", filepath.Join(kitDir, "config"))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","expiresAt":"2000-01-01T00:00:00Z","lastError":null}]`)

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, check := range r.Checks {
		if check.Subject == "client links" {
			found = true
			if check.State != StateFailed {
				t.Fatalf("client links check = %+v, want failed", check)
			}
		}
	}
	if !found || !r.Failed() {
		t.Fatalf("doctor checks = %v, problems = %v; want failed client links check", r.Checks, r.Problems)
	}
}
