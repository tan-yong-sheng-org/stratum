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

// listWithBody runs the instabox script's list verb against a fake curl
// that answers with body and HTTP code. It returns stdout, stderr and
// the exit code.
//
// The shim honors the two curl options the script relies on: -o FILE
// (where the body goes) and -w (where the status code goes to stdout).
func listWithBody(t *testing.T, body string, code int) (string, string, int) {
	t.Helper()
	return listWith(t, body, code, "")
}

// listWith is listWithBody with a second response for a paginated call:
// when the script asks for a cursor, the shim answers with page2.
func listWith(t *testing.T, body string, code int, page2 string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	shim := filepath.Join(dir, "curl")
	script := `#!/usr/bin/env bash
out=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
done
url=""
for a in "$@"; do
  case "$a" in http*) url="$a" ;; esac
done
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
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY=test-key",
		"FAKE_BODY="+body,
		"FAKE_PAGE2="+page2,
		"FAKE_CODE="+itoa(code),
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
			stdout, _, exit := listWithBody(t, tc.body, tc.code)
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
	stdout, stderr, exit := listWithBody(t, `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":null}`, 200)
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
			stdout, _, exit := listWithBody(t, body, 200)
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
	stdout, stderr, exit := listWithBody(t, `{"machines":[{"id":"m1","name":"build-runner"}],"nextCursor":null}`, 200)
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
	stdout, _, exit := listWithBody(t, `{"machines":[{"id":"m1","name":"build-runner"}]}`, 200)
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
	stdout, stderr, exit := listWith(t, page1, 200, page2)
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
	stdout, stderr, exit := listWith(t, page1, 200, page2)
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
	stdout, stderr, exit := listWith(t, page1, 200, page2)
	if exit != 0 {
		t.Fatalf("list exited %d: %s", exit, stderr)
	}
	for _, want := range []string{"build-runner", "dev-box"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("list did not print %s: %q", want, stdout)
		}
	}
}
