package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The instabox origin script's `list` verb is what the create guard
// (ADR-011) trusts to decide whether an account already holds a machine.
// A response the script cannot read must be an error, never an empty
// fleet: an empty list would let the guard create a second machine.
//
// These tests run the real script with a `curl` shim on PATH, so the
// envelope contract is enforced by the script itself and not only by
// the fake plugins the Go tests use.

// instaboxScript returns the path of the instabox origin script in the
// kit under test.
func instaboxScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/origins/instabox/origin.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the instabox origin script is not present: %v", err)
	}
	return script
}

// curlVersionProbe is how a curl shim answers the version check the
// instabox adapter makes before it sends the API key on stdin: the
// header-from-stdin form of -H needs curl 7.55.0 (2017).
const curlVersionProbe = `if [ "${1:-}" = "--version" ]; then
  echo "curl 8.5.0 (x86_64-pc-linux-gnu) libcurl/8.5.0 OpenSSL/3.0.13"
  exit 0
fi
`

// listWithBody runs the instabox script's list verb against a fake curl
// that answers with body and HTTP code. It returns stdout, stderr and
// the exit code.
//
// The shim honors the two curl options the script relies on: -o FILE
// (where the body goes) and -w (where the status code goes to stdout).
func listWithBody(t *testing.T, body string, code int) (string, string, int, string) {
	t.Helper()
	return listWith(t, body, code, "")
}

// listWith is listWithBody with a second response for a paginated call:
// when the script asks for a cursor, the shim answers with page2.
// listWith returns stdout, stderr and the exit code, plus the log of
// request URLs the shim saw (one per line).
func listWith(t *testing.T, body string, code int, page2 string) (string, string, int, string) {
	t.Helper()
	dir := t.TempDir()
	shim := filepath.Join(dir, "curl")
	script := `#!/usr/bin/env bash
` + curlVersionProbe + `out=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
done
url=""
for a in "$@"; do
  case "$a" in http*) url="$a" ;; esac
done
if [ -n "$FAKE_URL_LOG" ]; then printf '%s\n' "$url" >> "$FAKE_URL_LOG"; fi
if [ -n "$FAKE_PAGE2" ] && case "$url" in *cursor*) true ;; *) false ;; esac; then
  printf '%s' "$FAKE_PAGE2" > "$out"
  echo "$FAKE_CODE"
  exit 0
fi
printf '%s' "$FAKE_BODY" > "$out"
echo "$FAKE_CODE"
`
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", instaboxScript(t), "list")
	urlLog := filepath.Join(dir, "urls.log")
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY=test-key",
		"FAKE_BODY="+body,
		"FAKE_PAGE2="+page2,
		"FAKE_CODE="+itoa(code),
		"FAKE_URL_LOG="+urlLog,
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running the origin script: %v", err)
	}
	urls, _ := os.ReadFile(urlLog)
	return stdout.String(), stderr.String(), exit, string(urls)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

func TestInstaboxListRejectsUnreadableResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
	}{
		{name: "not json", body: "<html>proxy error</html>", code: 200},
		{name: "empty body", body: "", code: 200},
		{name: "json object without a machines array", body: `{"items":[]}`, code: 200},
		{name: "machines is not a list", body: `{"machines":{"a":1}}`, code: 200},
		{name: "a json list at the top level", body: `[{"name":"x"}]`, code: 200},
		{name: "an http error", body: `{"error":"nope"}`, code: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _, exit, _ := listWithBody(t, tc.body, tc.code)
			if exit == 0 {
				t.Fatalf("list exited 0 for %s; stdout was %q", tc.name, stdout)
			}
			if strings.TrimSpace(stdout) != "" {
				t.Fatalf("list printed %q on failure; it must print nothing", stdout)
			}
		})
	}
}

func TestInstaboxListPrintsTheFleet(t *testing.T) {
	stdout, stderr, exit, _ := listWithBody(t, `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":null}`, 200)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	if !strings.Contains(stdout, "build-runner") {
		t.Fatalf("list did not print the machine: %q", stdout)
	}
}

// TestInstaboxListRejectsMalformedCursors pins the cursor contract:
// only null and the empty string end the fleet. A falsy non-string
// (0, false, [], {}) must be an error, not a silent end-of-fleet - that
// would truncate the inventory and hide an unlisted machine.
func TestInstaboxListRejectsMalformedCursors(t *testing.T) {
	for _, cursor := range []string{`0`, `false`, `[]`, `{}`, `{"a":1}`, `12`} {
		t.Run(cursor, func(t *testing.T) {
			body := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":` + cursor + `}`
			stdout, _, exit, _ := listWithBody(t, body, 200)
			if exit == 0 {
				t.Fatalf("list exited 0 for nextCursor=%s; it must refuse", cursor)
			}
			if strings.TrimSpace(stdout) != "" {
				t.Fatalf("list printed %q on failure; it must print nothing", stdout)
			}
		})
	}
}

// TestInstaboxListTreatsNullCursorAsTheEnd: the verified contract's end
// of fleet.
func TestInstaboxListTreatsNullCursorAsTheEnd(t *testing.T) {
	stdout, stderr, exit, _ := listWithBody(t, `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":null}`, 200)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	if !strings.Contains(stdout, "build-runner") {
		t.Fatalf("list did not print the machine: %q", stdout)
	}
}

// TestInstaboxListRejectsAMissingCursorField: every page carries
// nextCursor per the verified contract, so a page with machines but no
// pagination field is malformed. Treating it as the end of the fleet
// would truncate the inventory and hide an unlisted machine.
func TestInstaboxListRejectsAMissingCursorField(t *testing.T) {
	stdout, _, exit, _ := listWithBody(t, `{"machines":[{"id":"m1","name":"build-runner"}]}`, 200)
	if exit == 0 {
		t.Fatalf("list exited 0 without a nextCursor field; stdout was %q", stdout)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("list printed %q on failure; it must print nothing", stdout)
	}
}

// TestInstaboxListEmptyCursorIsAuthoritative: an explicit empty
// nextCursor means end of fleet even when the legacy next_cursor
// spelling carries a value - the primary field wins.
func TestInstaboxListEmptyCursorIsAuthoritative(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":"","next_cursor":"cur-2"}`
	page2 := `{"machines":[{"id":"m2","name":"dev-box"}],"nextCursor":null}`
	stdout, stderr, exit, _ := listWith(t, page1, 200, page2)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	if !strings.Contains(stdout, "build-runner") {
		t.Fatalf("list did not print the first page's machine: %q", stdout)
	}
	if strings.Contains(stdout, "dev-box") {
		t.Fatalf("list paged past an authoritative empty nextCursor: %q", stdout)
	}
}

// TestInstaboxListFallsBackToSnakeCaseCursor: the legacy next_cursor
// spelling is still honored when nextCursor is absent entirely.
func TestInstaboxListFallsBackToSnakeCaseCursor(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"next_cursor":"cur-2"}`
	page2 := `{"machines":[{"id":"m2","name":"dev-box"}],"nextCursor":null}`
	stdout, stderr, exit, _ := listWith(t, page1, 200, page2)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	for _, want := range []string{"build-runner", "dev-box"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("list did not print %s: %q", want, stdout)
		}
	}
}

// TestInstaboxListFollowsTheCursor pins the pagination: a machine on the
// second page must still be listed, because the create guard treats the
// list as the whole fleet.
func TestInstaboxListFollowsTheCursor(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":"cur-2"}`
	page2 := `{"machines":[{"id":"m2","name":"dev-box"}],"nextCursor":null}`
	stdout, stderr, exit, _ := listWith(t, page1, 200, page2)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	for _, want := range []string{"build-runner", "dev-box"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("list did not print %s: %q", want, stdout)
		}
	}
}

// TestInstaboxListPreservesANewlineCursor: a cursor may contain
// newlines. Command substitution would strip a trailing one and end
// pagination early; the raw read must send the exact bytes
// URL-encoded.
func TestInstaboxListPreservesANewlineCursor(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":"abc\n"}`
	page2 := `{"machines":[{"id":"m2","name":"dev-box"}],"nextCursor":null}`
	stdout, stderr, exit, urls := listWith(t, page1, 200, page2)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	if !strings.Contains(stdout, "dev-box") {
		t.Fatalf("the second page was never fetched: %q", stdout)
	}
	if !strings.Contains(urls, "cursor=abc%0A") {
		t.Fatalf("the cursor's newline did not survive URL-encoding: %q", urls)
	}
}

// TestInstaboxListRejectsARepeatedCursor: a server that ignores the
// cursor parameter echoes the same one forever. The page cap alone
// would burn 500 round-trips; the seen-set fails on the first repeat.
func TestInstaboxListRejectsARepeatedCursor(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":"cur-2"}`
	// The shim answers every cursor request with page2; page2 carries
	// the same cursor again, so the second request repeats it.
	page2 := `{"machines":[{"id":"m2","name":"dev-box"}],"nextCursor":"cur-2"}`
	_, stderr, exit, _ := listWith(t, page1, 200, page2)
	if exit != 2 {
		t.Fatalf("a repeated cursor exited %d, want 2; stderr %q", exit, stderr)
	}
	if !strings.Contains(stderr, "repeated") {
		t.Fatalf("the failure does not name the repeated cursor: %q", stderr)
	}
}

// TestInstaboxListRejectsADashCursor: a cursor beginning with '-' (the
// base64url alphabet includes it) must not be parsed as grep options;
// the seen-set check terminates options with --.
func TestInstaboxListRejectsADashCursor(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":"-abc"}`
	page2 := `{"machines":[{"id":"m2","name":"dev-box"}],"nextCursor":"-abc"}`
	_, stderr, exit, _ := listWith(t, page1, 200, page2)
	if exit != 2 {
		t.Fatalf("a repeated dash-cursor exited %d, want 2; stderr %q", exit, stderr)
	}
	if !strings.Contains(stderr, "repeated") {
		t.Fatalf("the failure does not name the repeated cursor: %q", stderr)
	}
}

// TestInstaboxListRejectsANulCursor: a NUL byte cannot round-trip
// through `read -d ”` (it is the delimiter), so it would read back as
// an empty cursor and end pagination early. The script must refuse it
// while the value is still exact.
func TestInstaboxListRejectsANulCursor(t *testing.T) {
	page1 := `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":"\u0000abc"}`
	_, stderr, exit, _ := listWith(t, page1, 200, `{"machines":[],"nextCursor":null}`)
	if exit != 2 {
		t.Fatalf("a NUL-bearing cursor exited %d, want 2; stderr %q", exit, stderr)
	}
}

// TestInstaboxListRejectsDuplicateKeys: json.load keeps the last value
// for a repeated key, so a page could hide machines behind an ambiguous
// envelope. The parser must refuse it.
func TestInstaboxListRejectsDuplicateKeys(t *testing.T) {
	body := `{"machines":[{"id":"m1","name":"build-runner"}],"machines":[],"nextCursor":null}`
	_, stderr, exit, _ := listWithBody(t, body, 200)
	if exit != 2 {
		t.Fatalf("a duplicate-key page exited %d, want 2; stderr %q", exit, stderr)
	}
}

// usageWith runs the instabox script's usage verb against a fake curl
// that answers /usage with body and code, and /me with a plan. It
// returns stdout, stderr and the exit code.
//
// The usage verb is what the create preflight trusts. A body it cannot
// read is an unknown answer, so it must exit 2 - the origin contract's
// "error/unknown" - and never 1, which means "no" and is reserved for
// the exists verb.
func usageWith(t *testing.T, usageBody string, usageCode int) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	shim := filepath.Join(dir, "curl")
	script := `#!/usr/bin/env bash
` + curlVersionProbe + `out=""
prev=""
url=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  case "$a" in http*) url="$a" ;; esac
  prev="$a"
done
case "$url" in
  */me) printf '%s' '{"plans":[{"maxRunning":2}]}' > "$out"; echo 200 ;;
  *) printf '%s' "$FAKE_BODY" > "$out"; echo "$FAKE_CODE" ;;
esac
`
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", instaboxScript(t), "usage")
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY=test-key",
		"FAKE_BODY="+usageBody,
		"FAKE_CODE="+itoa(usageCode),
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running the origin script: %v", err)
	}
	return stdout.String(), stderr.String(), exit
}

// A usage body the verb cannot read is an unknown answer: exit 2, never
// 1, and nothing on stdout.
func TestInstaboxUsageRejectsUnreadableResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
	}{
		{name: "not json", body: "{not json", code: 200},
		{name: "an http error", body: `{"error":"nope"}`, code: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, exit := usageWith(t, tc.body, tc.code)
			if exit != 2 {
				t.Fatalf("usage exited %d for %s, want 2 (unknown, not \"no\"); stderr was %q", exit, tc.name, stderr)
			}
			if strings.TrimSpace(stdout) != "" {
				t.Fatalf("usage printed %q on failure; it must print nothing", stdout)
			}
		})
	}
}

// A readable usage body is normalized and printed.
//
// Every field gets a DISTINCT value. The kit's create preflight reads only
// limits.maxMachines, so if usage.sh ever swapped the machine and quota
// mappings, or pulled maxMachines from the top-level machines key, the
// quota gate would compare the wrong number. Equal or unasserted values
// would let that swap pass unnoticed, so each field is asserted on its own.
func TestInstaboxUsagePrintsNormalizedReport(t *testing.T) {
	stdout, stderr, exit := usageWith(t, `{"machines":7,"snapshots":1,"limits":{"maxMachines":3,"maxSnapshots":5}}`, 200)
	if exit != 0 {
		t.Fatalf("usage exited %d: %s", exit, stderr)
	}
	for _, want := range []string{
		`"machines": 7`,
		`"snapshots": 1`,
		`"maxMachines": 3`,
		`"maxSnapshots": 5`,
		`"maxRunning": 2`,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("usage output %q does not carry %s", stdout, want)
		}
	}
	// Each field must appear with ITS OWN value: a mapping swap moves the
	// number, so the value alone is what proves the key it came from.
	for _, wrong := range []string{
		`"machines": 3`,
		`"machines": 1`,
		`"maxMachines": 7`,
		`"maxMachines": 1`,
		`"snapshots": 5`,
		`"maxSnapshots": 1`,
	} {
		if strings.Contains(stdout, wrong) {
			t.Errorf("usage output %q carries %s, which belongs to another field", stdout, wrong)
		}
	}
}

// A non-200 from /me must not fail the usage verb. /me only fills
// limits.maxRunning for the status display; failing there would make
// checkQuota treat the usage answer as unusable and disable the create
// preflight for every create in the environment.
func TestInstaboxUsageSurvivesAFailingMe(t *testing.T) {
	dir := t.TempDir()
	shim := filepath.Join(dir, "curl")
	script := `#!/usr/bin/env bash
` + curlVersionProbe + `out=""
prev=""
url=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  case "$a" in http*) url="$a" ;; esac
  prev="$a"
done
case "$url" in
  */me) printf '%s' '{"error":"nope"}' > "$out"; echo 500 ;;
  *) printf '%s' '{"machines":3,"limits":{"maxMachines":3}}' > "$out"; echo 200 ;;
esac
`
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", instaboxScript(t), "usage")
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY=test-key",
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("usage failed because /me failed: %v\n%s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"maxMachines": 3`) {
		t.Errorf("usage output %q does not carry the usage limits", stdout.String())
	}
	if !strings.Contains(stdout.String(), `"maxRunning": 0`) {
		t.Errorf("usage output %q should report maxRunning 0 when /me does not answer", stdout.String())
	}
}

// The create verb is where every machine starts, and it is the only
// path that carries a snapshot into the provider: the kit asks for a
// machine from a snapshot by passing --snapshot to create, and the
// adapter turns that into the provider's snapshotId.
//
// These tests run the real script with a curl shim on PATH, so the
// contract is enforced by the script itself and not only by the fake
// plugins the Go tests use.

// instaboxCreateShim answers the three calls a create makes: it posts
// the machine, polls the operation it was handed, then reads the
// machine back. It logs every request as "METHOD URL DATA".
const instaboxCreateShim = `#!/usr/bin/env bash
` + curlVersionProbe + `out=""
method="GET"
data=""
url=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -w) shift 2 ;;
    -X) method="$2"; shift 2 ;;
    --data) data="$2"; shift 2 ;;
    -H) shift 2 ;;
    http*) url="$1"; shift ;;
    *) shift ;;
  esac
done
printf '%s %s %s\n' "$method" "$url" "$data" >> "$SHIM_LOG"
body=""
code="404"
case "$url" in
  */machines)
    body='{"id":"op-1"}'; code="202" ;;
  */operations/*)
    body='{"state":"succeeded"}'; code="200" ;;
  */machines/*)
    body='{"id":"m-1","name":"box"}'; code="200" ;;
esac
if [ -n "$out" ]; then printf '%s' "$body" > "$out"; fi
printf '%s' "$code"
`

// instaboxCreate runs the instabox create verb against the curl shim.
// It returns stdout, stderr, the exit code and the log of requests the
// shim saw.
func instaboxCreate(t *testing.T, args ...string) (string, string, int, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "curl"), []byte(instaboxCreateShim), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "requests.log")
	t.Setenv("SHIM_LOG", log)
	t.Setenv("INSTABOX_API_KEY", "test-key")

	cmd := exec.Command("bash", append([]string{instaboxScript(t), "create"}, args...)...)
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	raw, rerr := os.ReadFile(log)
	if rerr != nil && !os.IsNotExist(rerr) {
		t.Fatal(rerr)
	}
	return stdout.String(), stderr.String(), code, string(raw)
}

func TestInstaboxCreateSendsTheSnapshotToTheProvider(t *testing.T) {
	stdout, stderr, code, log := instaboxCreate(t, "box", "--snapshot", "snap-123")
	if code != 0 {
		t.Fatalf("create exit = %d, stderr: %s", code, stderr)
	}
	flat := strings.ReplaceAll(log, " ", "")
	if !strings.Contains(flat, `"snapshotId":"snap-123"`) {
		t.Errorf("the create body did not carry the snapshot: %s", log)
	}
	if !strings.Contains(flat, `"name":"box"`) {
		t.Errorf("the create body did not carry the name: %s", log)
	}
	if !strings.Contains(log, "/operations/op-1") {
		t.Errorf("the create did not wait for its operation: %s", log)
	}
	if !strings.Contains(stdout, `"id":"m-1"`) {
		t.Errorf("the create did not print the machine: %s", stdout)
	}
}

func TestInstaboxCreateSendsNoSnapshotWhenNoneIsAskedFor(t *testing.T) {
	_, stderr, code, log := instaboxCreate(t, "box")
	if code != 0 {
		t.Fatalf("create exit = %d, stderr: %s", code, stderr)
	}
	if strings.Contains(strings.ReplaceAll(log, " ", ""), "snapshotId") {
		t.Errorf("the create body carried a snapshot nobody asked for: %s", log)
	}
}
