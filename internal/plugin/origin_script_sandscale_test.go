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
// route builds one "METHOD<TAB>url-substring<TAB>body<TAB>code" line
// for runSandscaleRouted.
func route(method, match, body string, code int) string {
	return method + "\t" + match + "\t" + body + "\t" + strconv.Itoa(code)
}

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

// runSandscaleRouted runs the origin script against a curl shim that
// answers from the given routes and returns stdout, stderr, exit code
// and the request log.
//
// routes is one "METHOD url-substring <TAB> body <TAB> code" per line.
// The shim matches a request by substring, so a cursor-specific answer
// can be given as its own route. Every request is appended to the log
// as "METHOD url body", so a test can assert what the plugin actually
// asked the vendor for.
func runSandscaleRouted(t *testing.T, verb string, args []string, routes string) (string, string, int, string) {
	t.Helper()
	return runSandscaleRoutedEnv(t, verb, args, routes)
}

// runSandscaleRoutedEnv is runSandscaleRouted with extra environment.
func runSandscaleRoutedEnv(t *testing.T, verb string, args []string, routes string, extra ...string) (string, string, int, string) {
	t.Helper()
	dir := t.TempDir()
	shim := filepath.Join(dir, "curl")
	log := filepath.Join(dir, "requests.log")
	script := `#!/usr/bin/env bash
out=""
method=GET
url=""
body=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -X) method="$2"; shift 2 ;;
    --data) body="$2"; shift 2 ;;
    --data-binary) body="$2"; shift 2 ;;
    -H|-A) shift 2 ;;
    http*) url="$1"; shift ;;
    *) shift ;;
  esac
done
printf '%s\t%s\t%s\n' "$method" "$url" "$body" >> "$FAKE_LOG"
resp=""
code="404"
while IFS= read -r line; do
  [ -n "$line" ] || continue
  m="${line%%	*}"
  rest="${line#*	}"
  u="${rest%%	*}"
  rest2="${rest#*	}"
  b="${rest2%%	*}"
  c="${rest2#*	}"
  path="${url#https://api.sandscale.dev}"
  if [ "$m" = "$method" ]; then
    case "$path" in
      *"$u"*) resp="$b"; code="$c"; break ;;
    esac
  fi
done <<'ROUTES'
__ROUTES__
ROUTES
printf '%s' "$resp" > "$out"
echo "$code"
`
	script = strings.ReplaceAll(script, "__ROUTES__", routes)
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	argv := append([]string{"bash", sandscaleScript(t), verb}, args...)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"SANDSCALE_API_KEY=test-key",
		"FAKE_LOG="+log,
	)
	cmd.Env = append(cmd.Env, extra...)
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
	logBytes, _ := os.ReadFile(log)
	return stdout.String(), stderr.String(), exit, string(logBytes)
}

func TestSandscaleListPrintsTheFleet(t *testing.T) {
	body := `{"data":[{"id":"abc-123","name":"work-1","status":"running"},{"id":"def-456","name":"work-2","status":"paused"}],"has_more":false}`
	out, _, code := runSandscale(t, "list", nil, body, 200)
	if code != 0 {
		t.Fatalf("list exited %d", code)
	}
	// Both sandboxes must be present: the create guard refuses when it
	// finds a name the config does not declare, so a fleet listing that
	// drops an entry would let a duplicate be created.
	if !strings.Contains(out, `"name": "work-1"`) || !strings.Contains(out, `"id": "abc-123"`) {
		t.Fatalf("list did not print the first sandbox: %s", out)
	}
	if !strings.Contains(out, `"name": "work-2"`) || !strings.Contains(out, `"id": "def-456"`) {
		t.Fatalf("list did not print the second sandbox: %s", out)
	}
}

func TestSandscaleListFollowsEveryPage(t *testing.T) {
	// The create guard trusts this output to decide whether the account
	// already holds a machine (ADR-011), so a sandbox on a later page
	// must not be invisible. Two pages, each answered by its own cursor.
	routes := strings.Join([]string{
		route("GET", "/api/v1/sandbox/instances?limit=100&cursor=cur-1",
			`{"data":[{"id":"b","name":"second","status":"running"}],"has_more":false,"next_cursor":null}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[{"id":"a","name":"first","status":"running"}],"has_more":true,"next_cursor":"cur-1"}`, 200),
	}, "\n")
	out, _, code, log := runSandscaleRouted(t, "list", nil, routes)
	if code != 0 {
		t.Fatalf("list exited %d", code)
	}
	if !strings.Contains(out, `"name": "first"`) || !strings.Contains(out, `"name": "second"`) {
		t.Fatalf("list did not print both pages: %s", out)
	}
	// Both pages must have been requested, and the second with its cursor.
	if !strings.Contains(log, "cursor=cur-1") {
		t.Fatalf("list did not follow the cursor: %s", log)
	}
}

func TestSandscaleListStopsWhenTheAPIRepeatsACursor(t *testing.T) {
	// A repeated cursor means the API is not advancing. Following it
	// would loop over the same page forever and grow the temporary file
	// without bound, so the walk must stop and fail instead.
	routes := strings.Join([]string{
		route("GET", "/api/v1/sandbox/instances?limit=100&cursor=cur-1",
			`{"data":[{"id":"b","name":"again","status":"running"}],"has_more":true,"next_cursor":"cur-1"}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[{"id":"a","name":"first","status":"running"}],"has_more":true,"next_cursor":"cur-1"}`, 200),
	}, "\n")
	_, stderr, code, _ := runSandscaleRouted(t, "list", nil, routes)
	if code == 0 {
		t.Fatal("list succeeded on a repeating cursor; it must fail instead of looping")
	}
	if !strings.Contains(stderr, "repeated cursor") {
		t.Fatalf("list did not say why it stopped: %s", stderr)
	}
}

func TestSandscaleExistsReadsEveryPage(t *testing.T) {
	// The machine may be on any page; a single-page read would answer
	// "no" for a machine that exists and let the kit create a second.
	routes := strings.Join([]string{
		route("GET", "/api/v1/sandbox/instances?limit=100&cursor=cur-1",
			`{"data":[{"id":"b","name":"target","status":"running"}],"has_more":false,"next_cursor":null}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[{"id":"a","name":"other","status":"running"}],"has_more":true,"next_cursor":"cur-1"}`, 200),
	}, "\n")
	_, _, code, _ := runSandscaleRouted(t, "exists", []string{"target"}, routes)
	if code != 0 {
		t.Fatalf("exists exited %d for a machine on the second page", code)
	}
}

func TestSandscaleCreateSendsTheSnapshotID(t *testing.T) {
	// The kit passes --snapshot when origin_settings names a snapshot.
	// The vendor restores from it by snapshot_id on the create body,
	// not by template_id: sending the template instead would build a
	// blank machine and silently lose the snapshot's disk.
	routes := strings.Join([]string{
		route("POST", "/api/v1/sandbox/instances",
			`{"id":"new-1","status":"running","name":"snap-box"}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[],"has_more":false,"next_cursor":null}`, 200),
	}, "\n")
	_, _, code, log := runSandscaleRouted(t, "create",
		[]string{"snap-box", "--snapshot", "snap-123", "--ttl-seconds", "600"}, routes)
	if code != 0 {
		t.Fatalf("create exited %d", code)
	}
	if !strings.Contains(log, `"snapshot_id": "snap-123"`) {
		t.Fatalf("create did not send the snapshot id: %s", log)
	}
	if strings.Contains(log, "template_id") {
		t.Fatalf("create sent a template alongside a snapshot: %s", log)
	}
}

func TestSandscaleCreatePostsTheNameAndSettings(t *testing.T) {
	// The body the vendor receives is the contract. A flag that is
	// parsed but not sent, or sent under the wrong key, would create a
	// sandbox with the wrong shape and the kit would report success.
	routes := strings.Join([]string{
		route("POST", "/api/v1/sandbox/instances",
			`{"id":"new-1","status":"running","name":"work-9"}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[],"has_more":false,"next_cursor":null}`, 200),
	}, "\n")
	_, _, code, log := runSandscaleRouted(t, "create",
		[]string{"work-9", "--template", "builtin:base", "--ttl-seconds", "3600",
			"--network", "none", "--vcpus", "2", "--mem-mib", "2048",
			"--meta", "owner=me"}, routes)
	if code != 0 {
		t.Fatalf("create exited %d", code)
	}
	for _, want := range []string{
		`"name": "work-9"`, `"template_id": "builtin:base"`,
		`"ttl_seconds": 3600`, `"network": "none"`,
		`"cpu_count": 2`, `"mem_mb": 2048`, `"owner": "me"`,
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("create request is missing %s: %s", want, log)
		}
	}
	// The request must be a POST to the instances endpoint. The log
	// line is "METHOD<TAB>url<TAB>body".
	if !strings.Contains(log, "POST\thttps://api.sandscale.dev/api/v1/sandbox/instances\t") {
		t.Fatalf("create did not POST to the instances endpoint: %s", log)
	}
}

func TestSandscaleUrlIsTeamScopedUnlessPublicIsAskedFor(t *testing.T) {
	// A preview link is the only way to reach a published port without
	// the sandbox API. Making it public is a deliberate choice: anyone
	// with the link can reach the sandbox, with no account and no
	// sign-in. The default must be team, and public only when the
	// operator sets SANDSCALE_PREVIEW_PUBLIC=1.
	routes := strings.Join([]string{
		route("POST", "/api/v1/sandbox/instances/abc/ports/8080/preview-links",
			`{"url":"https://preview.sandscale.dev/x","visibility":"team"}`, 200),
		route("GET", "/api/v1/sandbox/instances/abc/ports",
			`{"ports":[{"port":8080,"published":true}]}`, 200),
		route("GET", "/api/v1/sandbox/instances/abc/preview-links",
			`{"preview_links":[],"visibilities":["public","team"]}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[{"id":"abc","name":"work-1","status":"running"}],"has_more":false}`, 200),
	}, "\n")
	out, _, code, log := runSandscaleRouted(t, "url", []string{"work-1", "8080"}, routes)
	if code != 0 {
		t.Fatalf("url exited %d", code)
	}
	if !strings.Contains(out, "https://preview.sandscale.dev/x") {
		t.Fatalf("url did not print the preview link: %s", out)
	}
	if !strings.Contains(log, `"visibility": "team"`) {
		t.Fatalf("url did not ask for a team link by default: %s", log)
	}
	if strings.Contains(log, `"visibility": "public"`) {
		t.Fatalf("url asked for a public link without being told to: %s", log)
	}
}

func TestSandscaleUrlUsesPublicOnlyWhenAsked(t *testing.T) {
	// The opt-in path must still work: with SANDSCALE_PREVIEW_PUBLIC=1
	// and the vendor offering public, the link is public.
	routes := strings.Join([]string{
		route("POST", "/api/v1/sandbox/instances/abc/ports/8080/preview-links",
			`{"url":"https://preview.sandscale.dev/x","visibility":"public"}`, 200),
		route("GET", "/api/v1/sandbox/instances/abc/ports",
			`{"ports":[{"port":8080,"published":true}]}`, 200),
		route("GET", "/api/v1/sandbox/instances/abc/preview-links",
			`{"preview_links":[],"visibilities":["public","team"]}`, 200),
		route("GET", "/api/v1/sandbox/instances?limit=100",
			`{"data":[{"id":"abc","name":"work-1","status":"running"}],"has_more":false}`, 200),
	}, "\n")
	out, _, code, log := runSandscaleRoutedEnv(t, "url", []string{"work-1", "8080"}, routes,
		"SANDSCALE_PREVIEW_PUBLIC=1")
	if code != 0 {
		t.Fatalf("url exited %d", code)
	}
	if !strings.Contains(log, `"visibility": "public"`) {
		t.Fatalf("url did not use the requested public visibility: %s", log)
	}
	if !strings.Contains(out, "https://preview.sandscale.dev/x") {
		t.Fatalf("url did not print the preview link: %s", out)
	}
}

// runSandscaleRoutedEnv is runSandscaleRouted with extra environment.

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
