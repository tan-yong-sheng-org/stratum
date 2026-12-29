// The instabox origin's usage endpoint.

package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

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
