package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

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
func TestUnlinkPrefersSavedRecordMatchOverEarlierNameMatch(t *testing.T) {
	f := newUnlinkFixture(t)
	recordPath := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	record := `{"environment_id":"old-env","url":"https://dev-box.example","label":"dev-box"}` + "\n"
	if err := os.WriteFile(recordPath, []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}

	list := `[{"environmentId":"lookalike","label":"dev-box-staging","urls":[]},` +
		`{"environmentId":"saved-link","label":"custom-label","urls":["https://dev-box.example"]}]`
	stdout, stderr, exit := f.run(t, list, false)
	if exit != 0 {
		t.Fatalf("unlink exited %d; stdout %q; stderr %q", exit, stdout, stderr)
	}
	if !strings.Contains(stdout, "unlinked saved-link") {
		t.Fatalf("unlink did not choose the saved record match: stdout %q; stderr %q", stdout, stderr)
	}
	if strings.Contains(stdout, "unlinked lookalike") {
		t.Fatalf("unlink chose the earlier name lookalike: %q", stdout)
	}
}

func TestUnlinkRecognizesAnIdlessEnvironmentAndKeepsItsRecord(t *testing.T) {
	f := newUnlinkFixture(t)
	recordPath := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	record := `{"environment_id":"","url":"https://dev-box.example","label":"dev-box"}` + "\n"
	if err := os.WriteFile(recordPath, []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}

	list := `[{"label":"dev-box","urls":["https://dev-box.example"]}]`
	stdout, stderr, exit := f.run(t, list, false)
	if exit != 7 {
		t.Fatalf("unlink exited %d, want 7; stdout %q; stderr %q", exit, stdout, stderr)
	}
	if !strings.Contains(stderr, "matching environment has no ID") {
		t.Fatalf("unlink did not report the known ID-less match: %q", stderr)
	}
	if !f.recordLeft(t) {
		t.Fatal("the record for a known ID-less environment was removed")
	}
}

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
