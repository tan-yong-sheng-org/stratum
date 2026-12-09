package plugin

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// linkFixture runs the real link.sh against a fake t3 CLI.
type linkFixture struct {
	dir   string
	home  string
	state string
	bin   string
}

func newLinkFixture(t *testing.T, listOutput string) *linkFixture {
	t.Helper()
	f := &linkFixture{dir: t.TempDir()}
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.dir, "state")
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(f.state, "client-links", "t3"), 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(bin, "t3")
	body := "#!/usr/bin/env bash\ncase \"$1 $2\" in\n  \"environment link\") echo \"linked\"; exit 0 ;;\n  \"environment list\") printf '%s\\n' '" + listOutput + "'; exit 0 ;;\nesac\nexit 2\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.bin = bin
	return f
}

// run executes link.sh with a pairing line on stdin.
func (f *linkFixture) run(t *testing.T, machine string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/t3/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", "dev-box", "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader("https://pair.example\tTOKEN123\t2026-12-09\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), code
}

func (f *linkFixture) record(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, "client-links", "t3", "dev-box.json"))
	if err != nil {
		return ""
	}
	return string(data)
}

// TestLinkKeepsTheRecordWhenTheListCannotBeRead: an unreadable list is
// not an id-less match. Deleting the record there would force every
// later apply to re-link.
func TestLinkKeepsTheRecordWhenTheListCannotBeRead(t *testing.T) {
	f := newLinkFixture(t, "not json at all")
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	if got := f.record(t); !strings.Contains(got, "env-old") {
		t.Fatalf("the record was deleted on an unreadable list: %q", got)
	}
}

// TestLinkRecordsTheIdFromTheMatchingEntry: the normal path writes the
// environment id.
func TestLinkRecordsTheIdFromTheMatchingEntry(t *testing.T) {
	f := newLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"]}]`)
	_, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	if got := f.record(t); !strings.Contains(got, "env-9") {
		t.Fatalf("the record does not name the environment: %q", got)
	}
}

// TestLinkSkipsAnIdlessEntryAndKeepsScanning: an id-less entry that
// matches loosely must not stop the scan before an entry that carries
// the id.
func TestLinkSkipsAnIdlessEntryAndKeepsScanning(t *testing.T) {
	f := newLinkFixture(t, `[{"label":"dev-box-old","urls":[]},{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"]}]`)
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	if got := f.record(t); !strings.Contains(got, "env-9") {
		t.Fatalf("the scan stopped at the id-less entry: %q", got)
	}
}

// TestLinkKeepsTheRecordWhenNoEntryCarriesAnId: the list was read and
// the matching entry has no id. The link IS live, so the record is
// written without an environment_id but with the URL and label that
// identify it - that is what unlink.sh falls back to.
func TestLinkKeepsTheRecordWhenNoEntryCarriesAnId(t *testing.T) {
	f := newLinkFixture(t, `[{"label":"dev-box","urls":["https://pair.example"]}]`)
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	got := f.record(t)
	if !strings.Contains(got, "https://pair.example") {
		t.Fatalf("the record lost the link's URL: %q", got)
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(got), &rec); err != nil {
		t.Fatalf("the record is not JSON: %q", got)
	}
	if id, _ := rec["environment_id"].(string); id != "" {
		t.Fatalf("the record names an environment id it does not have: %q", got)
	}
}

// TestLinkReplacesTheRecordWhenNoEntryCarriesAnId: a record from a
// previous link names a replaced environment, so it must not survive
// next to the new one.
func TestLinkReplacesTheRecordWhenNoEntryCarriesAnId(t *testing.T) {
	f := newLinkFixture(t, `[{"label":"dev-box","urls":["https://pair.example"]}]`)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	got := f.record(t)
	if strings.Contains(got, "env-old") {
		t.Fatalf("the record still names the replaced environment: %q", got)
	}
	if !strings.Contains(got, "https://pair.example") {
		t.Fatalf("the new record was not written: %q", got)
	}
}

// TestLinkRejectsAListThatIsNotTheFleet: a diagnostic payload of plain
// objects is not an environment list. The link must not write a record
// from it, and - with a record already present - must not delete it:
// the list was not read, so the existing record is unknown state. A
// guard that only rejects the payload but lets the match run would
// report __NO_MATCH__ and delete the record of a live link.
func TestLinkRejectsAListThatIsNotTheFleet(t *testing.T) {
	f := newLinkFixture(t, `[{"message":"a diagnostic"},{"hint":"try again"}]`)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"env-old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	if got := f.record(t); !strings.Contains(got, "env-old") {
		t.Fatalf("the record was deleted on a list that is not the fleet: %q", got)
	}
}

// TestLinkRejectsAnUnsafeMachineName: a machine name with a separator
// must not write outside the links dir.
func TestLinkRejectsAnUnsafeMachineName(t *testing.T) {
	f := newLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"]}]`)
	if _, _, code := f.run(t, "../escape"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	if _, err := os.Stat(filepath.Join(f.state, "client-links", "t3", "..", "escape.json")); err == nil {
		t.Fatal("the record escaped the links dir")
	}
	if _, err := os.Stat(filepath.Join(f.state, "client-links", "t3", "escape.json")); err == nil {
		t.Fatal("a record was written for an unsafe machine name")
	}
}

// TestLinkRecordsTheDeadlineTheCLIReported pins that link.sh keeps the
// expiry the environment list carries. It is the only deadline stratum
// has: the CLI renews it when the link is used, so an age computed from
// linked_at would call a live link dead. Without the field recorded,
// apply cannot tell an expired link from a live one and skips both.
func TestLinkRecordsTheDeadlineTheCLIReported(t *testing.T) {
	f := newLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"],"linkedAt":"2026-01-01T00:00:00Z","expiresAt":"2026-02-01T00:00:00Z"}]`)
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	got := f.record(t)
	var rec map[string]any
	if err := json.Unmarshal([]byte(got), &rec); err != nil {
		t.Fatalf("the record is not JSON: %q", got)
	}
	if rec["expires_at"] != "2026-02-01T00:00:00Z" {
		t.Fatalf("the record does not carry the deadline: %q", got)
	}
}

// TestLinkRecordsNoDeadlineWhenTheCLIReportsNone pins that a list entry
// without an expiry writes no deadline, rather than an empty or invented
// one. A record with no deadline is not expired, which is the safe
// reading: the CLI did not say the link had a deadline.
func TestLinkRecordsNoDeadlineWhenTheCLIReportsNone(t *testing.T) {
	f := newLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"]}]`)
	if _, _, code := f.run(t, "dev-box"); code != 0 {
		t.Fatalf("link.sh exited %d", code)
	}
	got := f.record(t)
	var rec map[string]any
	if err := json.Unmarshal([]byte(got), &rec); err != nil {
		t.Fatalf("the record is not JSON: %q", got)
	}
	if v, ok := rec["expires_at"]; ok && v != nil && v != "" {
		t.Fatalf("the record invented a deadline: %q", got)
	}
}
