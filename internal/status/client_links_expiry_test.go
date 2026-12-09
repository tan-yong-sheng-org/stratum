package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for the deadline a T3 environment link carries: how status and
// doctor report it, and how it interacts with the live-unreachable
// verdict. They are separate from client_links_test.go because they
// cover one rule (the expiry) and that file is at its size limit.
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

// TestExpiredUnreachableT3LinkFailsNotDrifts pins that an expired link
// whose peer also cannot be reached reports failed, not drift. Drift says
// "out of date, apply will fix it"; an unreachable peer is broken now,
// and the worse verdict must not hide behind the milder one.
func TestExpiredUnreachableT3LinkFailsNotDrifts(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	// An ssh machine is not probed, so the only signal is the link
	// itself: without this the live probe's own failure would mask
	// whether the link verdict is fail or drift.
	machine := d.Config.Machines["box"]
	machine.Origin = nil
	d.Config.Machines["box"] = machine
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"unreachable","expiresAt":"2000-01-01T00:00:00Z","lastError":null}]`)

	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	// The row must be failed, not drift: an unreachable peer is broken
	// now, and drift ("apply will fix it") would hide that.
	if r.Machines[0].State != StateFailed {
		t.Fatalf("row state = %q, want fail for an expired unreachable link", r.Machines[0].State)
	}
}
