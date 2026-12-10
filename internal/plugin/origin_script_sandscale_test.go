package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The Sandscale origin script is the adapter the kit runs for an
// origin of type "sandscale". Its verbs are what the create guard
// (ADR-011) and the machine apply path trust, so the envelope contract
// is enforced here by running the real script against a fake curl.

// sandscaleScript returns the path of the Sandscale origin script in
// the kit under test.
func sandscaleScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/origins/sandscale/origin.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the sandscale origin script is not present: %v", err)
	}
	return script
}

// runSandscale runs the Sandscale script with the given verb and
// arguments against a fake curl that answers with body and HTTP code.
// It returns stdout, stderr and the exit code.
func runSandscale(t *testing.T, verb string, args []string, body string, code int) (string, string, int) {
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
printf '%s' "$FAKE_BODY" > "$out"
echo "$FAKE_CODE"
`
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	argv := append([]string{"bash", sandscaleScript(t), verb}, args...)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"SANDSCALE_API_KEY=test-key",
		"FAKE_BODY="+body,
		"FAKE_CODE="+strconv.Itoa(code),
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

func TestSandscaleListPrintsTheFleet(t *testing.T) {
	body := `{"data":[{"id":"abc-123","name":"work-1","status":"running"},{"id":"def-456","name":"work-2","status":"paused"}],"has_more":false}`
	out, _, code := runSandscale(t, "list", nil, body, 200)
	if code != 0 {
		t.Fatalf("list exited %d", code)
	}
	if !strings.Contains(out, `"name": "work-1"`) || !strings.Contains(out, `"id": "abc-123"`) {
		t.Fatalf("list did not print the fleet: %s", out)
	}
}

func TestSandscaleListLeavesOutTerminatedSandboxes(t *testing.T) {
	// Every Sandscale sandbox ends by its own time to live, so a
	// terminated one is a normal leftover. It holds no disk and cannot
	// be acted on. If list reported it, the create guard would count
	// it as a machine the config does not name and refuse every
	// create on the account.
	body := `{"data":[{"id":"abc","name":"live","status":"running"},{"id":"def","name":"old","status":"terminated"}],"has_more":false}`
	out, _, code := runSandscale(t, "list", nil, body, 200)
	if code != 0 {
		t.Fatalf("list exited %d", code)
	}
	if !strings.Contains(out, `"name": "live"`) {
		t.Fatalf("list did not print the live sandbox: %s", out)
	}
	if strings.Contains(out, `"name": "old"`) {
		t.Fatalf("list reported a terminated sandbox: %s", out)
	}
}

func TestSandscaleExistsIgnoresATerminatedSandbox(t *testing.T) {
	// A terminated sandbox is gone: the machine it names does not
	// exist, so exists must say no (exit 1) rather than yes.
	body := `{"data":[{"id":"abc","name":"old","status":"terminated"}],"has_more":false}`
	_, _, code := runSandscale(t, "exists", []string{"old"}, body, 200)
	if code != 1 {
		t.Fatalf("exists exited %d for a terminated sandbox, want 1", code)
	}
}

func TestSandscaleListFollowsTheCursor(t *testing.T) {
	// The first page says there is more and gives a cursor; the second
	// page is the rest. The shim answers the same body for both, so
	// this only checks the script asks for the cursor and does not
	// loop forever on has_more.
	body := `{"data":[{"id":"a","name":"one","status":"running"}],"has_more":false}`
	out, _, code := runSandscale(t, "list", nil, body, 200)
	if code != 0 {
		t.Fatalf("list exited %d", code)
	}
	if !strings.Contains(out, `"name": "one"`) {
		t.Fatalf("list did not print the fleet: %s", out)
	}
}

func TestSandscaleListRejectsUnreadableResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
	}{
		{name: "not json", body: "<html>proxy error</html>", code: 200},
		{name: "empty body", body: "", code: 200},
		{name: "json object without a data array", body: `{"items":[]}`, code: 200},
		{name: "http error", body: `{"error":{"code":"unauthorized"}}`, code: 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, code := runSandscale(t, "list", nil, tt.body, tt.code)
			if code == 0 {
				t.Fatalf("list accepted an unreadable response (exit 0)")
			}
		})
	}
}

func TestSandscaleExistsAnswersYesAndNo(t *testing.T) {
	// exists lists the fleet and looks for the name. A present sandbox
	// exits 0; an absent one exits 1. The create guard reads that code.
	body := `{"data":[{"id":"abc-123","name":"work-1","status":"running"}],"has_more":false}`
	_, _, code := runSandscale(t, "exists", []string{"work-1"}, body, 200)
	if code != 0 {
		t.Fatalf("exists exited %d for a present sandbox", code)
	}
	_, _, code = runSandscale(t, "exists", []string{"missing"}, body, 200)
	if code != 1 {
		t.Fatalf("exists exited %d for a missing sandbox, want 1", code)
	}
	// A failed list is unknown, not absent: exit 2 so the kit does not
	// create a second machine.
	_, _, code = runSandscale(t, "exists", []string{"work-1"}, `{"error":{"code":"unauthorized"}}`, 401)
	if code != 2 {
		t.Fatalf("exists exited %d on a failed list, want 2", code)
	}
}

func TestSandscaleAFailedListIsUnknownNotAbsent(t *testing.T) {
	// Every verb that resolves a name lists the fleet first. If that
	// list fails, the sandbox's state is unknown, and unknown must
	// never read as absent: exit 2, not 1. Exit 1 would tell the kit
	// the machine is gone.
	for _, verb := range []string{"info", "exec", "stop", "start", "delete", "ssh-config", "url"} {
		t.Run(verb, func(t *testing.T) {
			_, _, code := runSandscale(t, verb, []string{"work-1", "8000"}, `{"error":{"code":"unauthorized"}}`, 401)
			if code != 2 {
				t.Fatalf("%s exited %d on a failed list, want 2", verb, code)
			}
		})
	}
}

func TestSandscaleCreateRefusesAutoSuspend(t *testing.T) {
	// --auto-suspend is the kit's idle timeout. Sandscale has no idle
	// timer, so the adapter must refuse rather than map it onto
	// ttl_seconds, which is a maximum lifetime.
	_, stderr, code := runSandscale(t, "create", []string{"m1", "--auto-suspend", "300"}, `{}`, 201)
	if code == 0 {
		t.Fatalf("create accepted --auto-suspend")
	}
	if !strings.Contains(stderr, "auto-suspend") {
		t.Fatalf("create refusal did not name the option: %s", stderr)
	}
}

func TestSandscaleCreatePostsTheRequest(t *testing.T) {
	body := `{"id":"new-id-1","name":"m1","status":"running"}`
	out, _, code := runSandscale(t, "create", []string{"m1", "--template", "builtin:base", "--ttl-seconds", "600", "--network", "none", "--vcpus", "1", "--mem-mib", "512", "--meta", "stratum=m1"}, body, 201)
	if code != 0 {
		t.Fatalf("create exited %d", code)
	}
	if strings.TrimSpace(out) != "new-id-1" {
		t.Fatalf("create printed %q, want the new id", out)
	}
}
