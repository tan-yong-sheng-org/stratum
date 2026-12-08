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

// The t3 client's unlink.sh decides whether a link record survives. A
// response it cannot read must be an error, never an empty list: an
// empty list once deleted a live link's record. These tests run the real
// script against a fake t3 CLI so the parsing contract is enforced by
// the script itself.

// t3UnlinkScript returns the path of the t3 client's unlink script in
// the kit under test.
func t3UnlinkScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/t3/unlink.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 client unlink script is not present: %v", err)
	}
	return script
}

// unlinkFixture is a fake t3 CLI plus a state dir with a link record and
// its sidecars, ready for unlink.sh to run against.
type unlinkFixture struct {
	dir    string
	state  string
	home   string
	script string
}

func newUnlinkFixture(t *testing.T) *unlinkFixture {
	t.Helper()
	f := &unlinkFixture{
		dir:    t.TempDir(),
		script: t3UnlinkScript(t),
	}
	f.state = filepath.Join(f.dir, "state")
	f.home = filepath.Join(f.dir, "home")
	links := filepath.Join(f.state, "client-links", "t3")
	if err := os.MkdirAll(links, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}
	// The fake t3 CLI: `environment list --json` prints FAKE_LIST (and
	// fails when FAKE_LIST_FAIL=1); `environment unlink` always succeeds.
	shim := filepath.Join(f.dir, "t3")
	body := `#!/usr/bin/env bash
case "$1 $2" in
  "environment list")
    if [ "${FAKE_LIST_FAIL:-0}" = 1 ]; then echo 'ServerOwnsDatabaseError' >&2; exit 1; fi
    printf '%s\n' "${FAKE_LIST:-[]}"
    exit 0
    ;;
  "environment unlink") echo "unlinked $3"; exit 0 ;;
esac
exit 2
`
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	// A link record naming env-123, plus the hash sidecars stratum
	// writes next to it.
	record := `{"environment_id":"env-123","url":"https://dev-box.example","label":"dev-box","linked_at":"2026-12-07"}` + "\n"
	for name, content := range map[string]string{
		"dev-box.json":    record,
		"dev-box.hash":    "deadbeef\n",
		"dev-box.prehash": "pre\n",
	} {
		if err := os.WriteFile(filepath.Join(links, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// run executes unlink.sh for dev-box with the given fake list output and
// returns stdout, stderr and the exit code.
func (f *unlinkFixture) run(t *testing.T, list string, listFail bool) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", f.script, "dev-box")
	cmd.Env = append(os.Environ(),
		"PATH="+f.dir+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
		"FAKE_LIST="+list,
		"FAKE_LIST_FAIL="+map[bool]string{true: "1", false: "0"}[listFail],
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running unlink.sh: %v", err)
	}
	return stdout.String(), stderr.String(), exit
}

// recordLeft reports whether any dev-box record or sidecar survives.
func (f *unlinkFixture) recordLeft(t *testing.T) bool {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(f.state, "client-links", "t3", "dev-box.*"))
	if err != nil {
		t.Fatal(err)
	}
	return len(matches) > 0
}

const linkedEnv = `[{"environmentId":"env-123","label":"dev-box","urls":["https://dev-box.example"]}]`

func TestUnlinkRemovesRecordAndSidecarsWhenLinked(t *testing.T) {
	f := newUnlinkFixture(t)
	stdout, _, exit := f.run(t, linkedEnv, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
	if f.recordLeft(t) {
		t.Fatal("the record or a sidecar survived a successful unlink")
	}
}

func TestUnlinkKeepsTheRecordWhenTheListFails(t *testing.T) {
	f := newUnlinkFixture(t)
	_, _, exit := f.run(t, "", true)
	if exit != 7 {
		t.Fatalf("unlink exited %d, want 7", exit)
	}
	if !f.recordLeft(t) {
		t.Fatal("the record was removed although the link state was unknown")
	}
}

// TestUnlinkRejectsAnUnrelatedArray pins the schema check: a notice
// carrying an array that is not an environment list must not be accepted
// as the fleet, or the unlink would report NOT_LINKED and delete the
// record of a live link.
func TestUnlinkRejectsAnUnrelatedArray(t *testing.T) {
	f := newUnlinkFixture(t)
	_, _, exit := f.run(t, `["a","b"]`, false)
	if exit != 7 {
		t.Fatalf("unlink exited %d, want 7", exit)
	}
	if !f.recordLeft(t) {
		t.Fatal("the record was removed on an unreadable list")
	}
}

// TestUnlinkFindsTheListAfterANotice covers the other side: a notice
// before the real array must not hide it.
func TestUnlinkFindsTheListAfterANotice(t *testing.T) {
	f := newUnlinkFixture(t)
	stdout, _, exit := f.run(t, `t3 upgrade available
[{"environmentId":"env-123","label":"dev-box","urls":["https://dev-box.example"]}]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
}

// TestUnlinkFindsTheListAfterAnUnrelatedArray covers a notice whose own
// array precedes the real one: the first VALID array wins, not the
// first array.
func TestUnlinkFindsTheListAfterAnUnrelatedArray(t *testing.T) {
	f := newUnlinkFixture(t)
	stdout, _, exit := f.run(t, `["a","b"] [{"environmentId":"env-123","label":"dev-box","urls":["https://dev-box.example"]}]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
}

// TestUnlinkSkipsAnEmptyArrayInANotice pins the empty-candidate rule: a
// stray [] inside a notice validates under the schema but must not be
// accepted as the fleet - that would read as NOT_LINKED and delete the
// record of a live link.
func TestUnlinkSkipsAnEmptyArrayInANotice(t *testing.T) {
	f := newUnlinkFixture(t)
	stdout, _, exit := f.run(t, `[] [{"environmentId":"env-123","label":"dev-box","urls":["https://dev-box.example"]}]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
}

// TestUnlinkAcceptsAnEmptyFleetAsTheWholeOutput: a bare [] IS the CLI
// saying the fleet is empty, so NOT_LINKED and the record goes.
func TestUnlinkAcceptsAnEmptyFleetAsTheWholeOutput(t *testing.T) {
	f := newUnlinkFixture(t)
	stdout, _, exit := f.run(t, `[]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "NOT_LINKED") {
		t.Fatalf("unlink did not report NOT_LINKED: %q", stdout)
	}
	if f.recordLeft(t) {
		t.Fatal("the record survived an empty fleet")
	}
}

// TestUnlinkKeepsAnUnparseableRecord: a record that is not readable
// JSON cannot name the link that was just unlinked, but the data must
// not be lost either. The record is moved aside so it stops reading as
// a live link (apply must link again) and the bytes survive.
func TestUnlinkKeepsAnUnparseableRecord(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, _, exit := f.run(t, `[{"environmentId":"env-999","label":"dev-box","urls":["https://dev-box.example"]}]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
	if _, err := os.Stat(rec); !os.IsNotExist(err) {
		t.Fatal("an unparseable record stayed as a live-link signal")
	}
	if got, err := os.ReadFile(rec + ".corrupt"); err != nil || string(got) != "{not json" {
		t.Fatalf("the unparseable record was not preserved: %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(f.state, "client-links", "t3", "dev-box.hash")); !os.IsNotExist(err) {
		t.Fatal("the hash sidecar of an unparseable record survived")
	}
}

// TestUnlinkKeepsEveryCorruptRecord: a second unreadable record must not
// overwrite the backup an earlier unlink preserved. Each corrupt record
// gets its own .corrupt.N destination, so both stay available for
// recovery.
func TestUnlinkKeepsEveryCorruptRecord(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	older := rec + ".corrupt"
	if err := os.WriteFile(older, []byte("older bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, _, exit := f.run(t, `[{"environmentId":"env-999","label":"dev-box","urls":["https://dev-box.example"]}]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if got, err := os.ReadFile(older); err != nil || string(got) != "older bytes" {
		t.Fatalf("the earlier corrupt backup was overwritten: %q %v", got, err)
	}
	if got, err := os.ReadFile(older + ".1"); err != nil || string(got) != "{not json" {
		t.Fatalf("the new corrupt record was not preserved beside the old one: %q %v", got, err)
	}
}

// TestUnlinkKeepsANonObjectRecord: valid JSON that is not an object
// (null, a list, a string) is not a link record either - the first
// parser already treats it as PARSE_ERROR, so the NOT_LINKED path must
// not delete it on the weaker json.load check.
func TestUnlinkKeepsANonObjectRecord(t *testing.T) {
	for _, body := range []string{`null`, `[]`, `"x"`} {
		f := newUnlinkFixture(t)
		rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
		if err := os.WriteFile(rec, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		stdout, _, exit := f.run(t, `[]`, false)
		if exit != 0 {
			t.Fatalf("unlink exited %d for record %s; stdout %q", exit, body, stdout)
		}
		if _, err := os.Stat(rec); err != nil {
			t.Fatalf("a non-object record %s was deleted; unknown state must survive", body)
		}
	}
}

// TestUnlinkAcceptsAListWithAnIdlessEntry: an environment without an id
// is real - link.sh handles it - so one such entry must not make the
// whole list unreadable and fail every unlink.
func TestUnlinkAcceptsAListWithAnIdlessEntry(t *testing.T) {
	f := newUnlinkFixture(t)
	stdout, _, exit := f.run(t, `[{"label":"dev-box","urls":["https://dev-box.example"]},{"environmentId":"env-123","label":"dev-box"}]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
}

// TestUnlinkKeepsARecordWithANonStringID: a record whose id is a number
// or null names no environment. It is unknown state and survives.
func TestUnlinkKeepsARecordWithANonStringID(t *testing.T) {
	for _, body := range []string{`{"environment_id": 123}`, `{"environment_id": null}`} {
		f := newUnlinkFixture(t)
		rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
		if err := os.WriteFile(rec, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		stdout, _, exit := f.run(t, `[]`, false)
		if exit != 0 {
			t.Fatalf("unlink exited %d for %s; stdout %q", exit, body, stdout)
		}
		if _, err := os.Stat(rec); err != nil {
			t.Fatalf("a record with a non-string id (%s) was deleted", body)
		}
	}
}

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

// TestUnlinkKeepsScanningPastAnIdlessMatch: an id-less entry cannot be
// unlinked by id. The lookup must keep going, or a later entry with the
// id is never found and the unlink reports NOT_LINKED.
func TestUnlinkKeepsScanningPastAnIdlessMatch(t *testing.T) {
	f := newUnlinkFixture(t)
	// The record names no environment, so the lookup falls back to
	// matching. The list has an id-less match first and the real
	// environment second.
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"label":"dev-box"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	list := `[{"label":"dev-box","urls":["https://dev-box.example"]},` +
		`{"environmentId":"env-123","label":"dev-box","urls":[]}]`
	stdout, stderr, exit := f.run(t, list, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q stderr %q", exit, stdout, stderr)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
}

// TestUnlinkFindsALinkByTheSavedURL: a record written without an
// environment_id keeps the link's URL and label. When the machine name
// is not in the entry (a custom label), the name match alone cannot
// find it, so the saved URL must be used.
func TestUnlinkFindsALinkByTheSavedURL(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"","url":"https://saved.example","label":"custom label"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// No entry mentions "dev-box"; the saved URL is the only way to
	// find the link.
	list := `[{"environmentId":"env-77","label":"custom label","urls":["https://saved.example"]}]`
	stdout, stderr, exit := f.run(t, list, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q stderr %q", exit, stdout, stderr)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not find the link by its saved URL: %q", stdout)
	}
	if f.recordLeft(t) {
		t.Fatal("the record survived a successful unlink")
	}
}

// TestUnlinkFindsALinkByTheSavedLabel: the same, when the URL does not
// match but the saved label does.
func TestUnlinkFindsALinkByTheSavedLabel(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"","url":"https://other.example","label":"custom label"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	list := `[{"environmentId":"env-77","label":"custom label","urls":["https://other.example"]}]`
	stdout, stderr, exit := f.run(t, list, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q stderr %q", exit, stdout, stderr)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not find the link by its saved label: %q", stdout)
	}
}

// TestUnlinkDropsTheRecordWhenNameAndRecordBothMatch: the record's
// saved URL or label identifies the entry exactly even when the machine
// name also matches. The record describes exactly that link, so it goes
// with it; keeping it would make the next apply skip a re-link.
func TestUnlinkDropsTheRecordWhenNameAndRecordBothMatch(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte(`{"environment_id":"","url":"https://dev-box.example","label":"dev-box"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// The entry's label contains the machine name AND the saved URL
	// matches: both the name match and the record match hold.
	list := `[{"environmentId":"env-77","label":"dev-box","urls":["https://dev-box.example"]}]`
	stdout, stderr, exit := f.run(t, list, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q stderr %q", exit, stdout, stderr)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
	if f.recordLeft(t) {
		t.Fatal("the record survived although it named exactly the unlinked entry")
	}
}

// TestUnlinkRejectsAnUnsafeMachineName: the name is interpolated into
// record paths, so slashes and dot-dot must be refused.
func TestUnlinkRejectsAnUnsafeMachineName(t *testing.T) {
	f := newUnlinkFixture(t)
	for _, name := range []string{"../etc", "a/b", `a\b`} {
		cmd := exec.Command("bash", f.script, name)
		cmd.Env = append(os.Environ(),
			"PATH="+f.dir+":"+os.Getenv("PATH"),
			"HOME="+f.home,
			"STRATUM_STATE_DIR="+f.state,
			"FAKE_LIST="+linkedEnv,
		)
		err := cmd.Run()
		if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 6 {
			t.Fatalf("unlink %q: err = %v, want exit 6", name, err)
		}
	}
}

// TestUnlinkKeepsARecordWithoutAnEnvironmentID: link.sh can write a
// record with a null environment_id next to the label and URL of a live
// link. A name match that misses a custom label must not delete the
// only recovery data for that link.
func TestUnlinkKeepsARecordWithoutAnEnvironmentID(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	body := `{"environment_id": null, "url": "https://custom.example", "label": "custom-name"}`
	if err := os.WriteFile(rec, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, _, exit := f.run(t, `[]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if _, err := os.Stat(rec); err != nil {
		t.Fatal("a record without an environment id was deleted; it may be the only recovery data for a live link")
	}
}

// TestUnlinkNotLinkedKeepsAnUnparseableRecord: NOT_LINKED means the
// name match found nothing, which cannot prove a live link is gone when
// the record is unreadable - it may name an environment under another
// label. The record survives, like on the success path.
func TestUnlinkNotLinkedKeepsAnUnparseableRecord(t *testing.T) {
	f := newUnlinkFixture(t)
	rec := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(rec, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, _, exit := f.run(t, `[]`, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "NOT_LINKED") {
		t.Fatalf("unlink did not report NOT_LINKED: %q", stdout)
	}
	if _, err := os.Stat(rec); err != nil {
		t.Fatal("an unparseable record was deleted on the NOT_LINKED path; unknown state must survive")
	}
}

// TestUnlinkSweepsOrphanedSidecars: a successful unlink with no record
// file leaves hash sidecars that describe the link just removed; they
// must go with it.
func TestUnlinkSweepsOrphanedSidecars(t *testing.T) {
	f := newUnlinkFixture(t)
	if err := os.Remove(filepath.Join(f.state, "client-links", "t3", "dev-box.json")); err != nil {
		t.Fatal(err)
	}
	stdout, _, exit := f.run(t, linkedEnv, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q", exit, stdout)
	}
	if !strings.Contains(stdout, "UNLINKED") {
		t.Fatalf("unlink did not report success: %q", stdout)
	}
	if f.recordLeft(t) {
		t.Fatal("orphaned sidecars survived a successful unlink")
	}
}

// TestUnlinkAllowsDotsWithinAName: '..' is only dangerous as a whole
// name or path component; a name like a..b is a plain filename and must
// not be refused.
func TestUnlinkAllowsDotsWithinAName(t *testing.T) {
	f := newUnlinkFixture(t)
	cmd := exec.Command("bash", f.script, "a..b")
	cmd.Env = append(os.Environ(),
		"PATH="+f.dir+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
		"FAKE_LIST=[]",
		"FAKE_LIST_FAIL=0",
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running unlink.sh: %v", err)
	}
	if exit == 6 {
		t.Fatalf("a..b was rejected as unsafe: %s", stderr.String())
	}
	if !strings.Contains(stdout.String(), "NOT_LINKED") {
		t.Fatalf("expected NOT_LINKED for a..b, got %q", stdout.String())
	}
}
