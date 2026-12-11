package apply

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Tests for the deadline a link record carries: whether it makes the
// link current, and how it is read. They are separate from
// clientrecord_test.go because they cover one rule (the expiry) and that
// file is at its size limit.

// writeLinkRecordWithExpiry writes a link record carrying the given
// expiry field, the way link.sh records the deadline the CLI reported.
func writeLinkRecordWithExpiry(t *testing.T, dir, machine, expiresAt string) {
	t.Helper()
	rec := filepath.Join(dir, "client-links", "t3", machine+".json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"environment_id":"env-1"`
	if expiresAt != "" {
		body += `,"expires_at":"` + expiresAt + `"`
	}
	body += `}`
	if err := os.WriteFile(rec, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestClientLinkExpiredFollowsTheRecordedDeadline pins that the skip
// reads the deadline the record carries, and only that: a link past it is
// not current, a link before it is, and a link with no deadline is not
// called expired.
func TestClientLinkExpiredFollowsTheRecordedDeadline(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// A deadline in the past: expired.
	writeLinkRecordWithExpiry(t, dir, "past", "2025-01-01T00:00:00Z")
	if !clientLinkExpired(d, "t3", "past", now) {
		t.Fatal("a link past its recorded deadline was not expired")
	}

	// A deadline in the future: not expired.
	writeLinkRecordWithExpiry(t, dir, "future", "2027-01-01T00:00:00Z")
	if clientLinkExpired(d, "t3", "future", now) {
		t.Fatal("a link before its recorded deadline was expired")
	}

	// No deadline recorded: not expired. The CLI did not say the link had
	// one, so stratum has no ground to declare it dead.
	writeLinkRecordWithExpiry(t, dir, "undated", "")
	if clientLinkExpired(d, "t3", "undated", now) {
		t.Fatal("a link with no recorded deadline was expired")
	}

	// A deadline that cannot be parsed is not an expiry either.
	writeLinkRecordWithExpiry(t, dir, "garbage", "not-a-date")
	if clientLinkExpired(d, "t3", "garbage", now) {
		t.Fatal("a link with an unparseable deadline was expired")
	}
}

// TestClientLinkCurrentReLinksAnExpiredLink pins the fix for issue #61:
// the config hash still matches, but the link is past its deadline, so
// apply must not skip it. Skipping is what let an expired fleet keep
// reporting "already linked" and never re-mint.
func TestClientLinkCurrentReLinksAnExpiredLink(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	// The link was made from this config, and its deadline has passed.
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1","expires_at":"2000-01-01T00:00:00Z"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	recordClientLink(d, "t3", "dev-box", "hash-a")

	if clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("an expired link with a matching hash counted as current")
	}
}

// TestClientLinkCurrentKeepsAnUndatedLink pins that a record written
// before the expiry field existed still skips. Treating a missing
// deadline as an expiry would re-link every client in the fleet on the
// first apply after this change.
func TestClientLinkCurrentKeepsAnUndatedLink(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir}
	rec := filepath.Join(dir, "client-links", "t3", "dev-box.json")
	if err := os.MkdirAll(filepath.Dir(rec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	recordClientLink(d, "t3", "dev-box", "hash-a")

	if !clientLinkCurrent(d, "t3", "dev-box", "hash-a") {
		t.Fatal("a link with no recorded deadline did not count as current")
	}
}
