package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// doctorClientFixture is doctorFixture plus a client the machine links
// into, so the tools check has a client to examine.
func doctorClientFixture(t *testing.T, clientToml string) string {
	t.Helper()
	dir := doctorFixture(t)

	// The machine links into the client.
	cfg := filepath.Join(dir, "config.toml")
	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	write(t, cfg, strings.Replace(string(data), `components = ["pi"]`, `components = ["pi"]
clients = ["fake"]`, 1))

	write(t, filepath.Join(dir, "clients", "fake", "client.toml"), clientToml)
	write(t, filepath.Join(dir, "clients", "fake", "link.sh"), "#!/bin/sh\n")
	write(t, filepath.Join(dir, "clients", "fake", "unlink.sh"), "#!/bin/sh\n")
	return dir
}

const fakeClientManifest = `
name = "fake"
version = "1.0.0"
min_kit_version = 1
local_bin = "fakebin-doctor"
verbs = ["link", "unlink"]

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`

// doctorToolsCheck returns the tools check from a Doctor run.
func doctorToolsCheck(t *testing.T, dir string) Check {
	t.Helper()
	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.Subject == "tools" {
			return c
		}
	}
	t.Fatalf("no tools check in %+v", r.Checks)
	return Check{}
}

func TestDoctorReportsAClientPreflightFailure(t *testing.T) {
	dir := doctorClientFixture(t, fakeClientManifest+`
[[preflight]]
id = "cli"
kind = "binary"
bin = "definitely-not-a-real-binary-xyz"
`)
	c := doctorToolsCheck(t, dir)
	if c.State != StateFailed {
		t.Fatalf("tools check = %+v, want failed", c)
	}
	joined := strings.Join(c.Details, "\n")
	if !strings.Contains(joined, "preflight cli") || !strings.Contains(joined, "not on PATH") {
		t.Errorf("details = %q, want the failing preflight check", joined)
	}
}

func TestDoctorReportsAPassingPreflightAsDetail(t *testing.T) {
	// A binary that exists: the check passes and is reported, but does
	// not fail the tools check.
	binDir := t.TempDir()
	write(t, filepath.Join(binDir, "fakebin-doctor"), "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(filepath.Join(binDir, "fakebin-doctor"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	os.Setenv("PATH", binDir+string(os.PathListSeparator)+old)
	t.Cleanup(func() { os.Setenv("PATH", old) })

	dir := doctorClientFixture(t, fakeClientManifest+`
[[preflight]]
id = "cli"
kind = "binary"
bin = "fakebin-doctor"
`)
	c := doctorToolsCheck(t, dir)
	if c.State == StateFailed {
		t.Fatalf("tools check failed on a passing preflight: %+v", c)
	}
	joined := strings.Join(c.Details, "\n")
	if !strings.Contains(joined, "preflight cli") {
		t.Errorf("details = %q, want the passing check reported", joined)
	}
}

func TestDoctorTreatsAPreflightWarningAsADetailNotAFailure(t *testing.T) {
	dir := doctorClientFixture(t, fakeClientManifest+`
[[preflight]]
id = "cli"
kind = "binary"
bin = "definitely-not-a-real-binary-xyz"
severity = "warning"
`)
	c := doctorToolsCheck(t, dir)
	joined := strings.Join(c.Details, "\n")
	if !strings.Contains(joined, "warning") {
		t.Errorf("details = %q, want the warning reported", joined)
	}
	// The local_bin is also missing here, so the check fails for that
	// reason; what matters is that the warning itself is not a second
	// failure. Count the failures by the missing-binary line only.
	failures := 0
	for _, d := range c.Details {
		if strings.Contains(d, "not on PATH") && !strings.Contains(d, "warning") {
			failures++
		}
	}
	if failures != 1 {
		t.Errorf("expected exactly one hard failure (local_bin), got details %q", joined)
	}
}

// A client may declare only preflight checks, with no local binary. The
// existing local_bin branch skips the rest of the loop body, so the
// checks have to be run outside it: otherwise doctor passes a client
// that apply refuses.
func TestDoctorRunsPreflightForAClientWithNoLocalBin(t *testing.T) {
	dir := doctorClientFixture(t, `
name = "fake"
version = "1.0.0"
min_kit_version = 1
verbs = ["link", "unlink"]

[scripts]
link = "link.sh"
unlink = "unlink.sh"

[[preflight]]
id = "cli"
kind = "binary"
bin = "definitely-not-a-real-binary-xyz"
`)
	c := doctorToolsCheck(t, dir)
	if c.State != StateFailed {
		t.Fatalf("tools check = %+v, want failed", c)
	}
	joined := strings.Join(c.Details, "\n")
	if !strings.Contains(joined, "preflight cli") {
		t.Errorf("details = %q, want the failing preflight check reported for a client with no local_bin", joined)
	}
}
