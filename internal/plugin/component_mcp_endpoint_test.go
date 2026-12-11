package plugin

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// t3-mcp-endpoint's endpoint.py converges each targeted agent's MCP config
// to the endpoints the machine's `t3 environment list` reports. These tests
// run the real script against fake agent CLIs, so the contract - register,
// stay idempotent, never clobber a foreign entry, remove only what it wrote
// - is enforced by the script itself.

// mcpEndpointScript returns the component's endpoint.py.
func mcpEndpointScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/t3-mcp-endpoint/endpoint.py")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3-mcp-endpoint script is not present: %v", err)
	}
	return script
}

// mcpFixture is a fake agent CLI plus the environment endpoint.py needs.
// The fake keeps its servers as `name<TAB>url` lines and answers
// `mcp list --json` in pi's shape, which endpoint.py reads for every agent.
type mcpFixture struct {
	dir    string
	script string
	bin    string
	home   string
	agents string
	// state is the fake agent's own server file, one per CLI: a shared file
	// would let a registration that only reached one agent look like it
	// reached both.
	state map[string]string
	// envs is the fake t3 CLI's environment list.
	envs string
}

func newMCPFixture(t *testing.T) *mcpFixture {
	t.Helper()
	f := &mcpFixture{dir: t.TempDir(), script: mcpEndpointScript(t), state: map[string]string{}}
	f.bin = filepath.Join(f.dir, "bin")
	f.home = filepath.Join(f.dir, "home")
	if err := os.MkdirAll(f.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, cli := range []string{"pi", "codex"} {
		f.state[cli] = filepath.Join(f.home, cli+"-servers.tsv")
	}
	fake := `#!/usr/bin/env bash
set -uo pipefail
CLI="$(basename "$0")"
STATE="__STATE__"
[ -f "$STATE" ] || : > "$STATE"
cmd="$1 $2"
case "$cmd" in
  "mcp list")
    printf '{"servers":[%s]}\n' "$(awk -F'\t' '{printf "%s{\"name\":\"%s\",\"transport\":\"%s\"}", (NR>1?",":""), $1, $2}' "$STATE")"
    ;;
  "mcp add")
    name="$3"; url=""
    while [ $# -gt 0 ]; do [ "$1" = "--url" ] && { url="$2"; break; }; shift; done
    grep -v "^$name"$'\t' "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    printf '%s\t%s\n' "$name" "$url" >> "$STATE"
    ;;
  "mcp remove")
    name="$3"
    if [ "$CLI" = "${FAIL_REMOVE_CLI:-}" ]; then exit 1; fi
    grep -v "^$name"$'\t' "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    ;;
  "mcp login") exit 0 ;;
  *) exit 2 ;;
esac
`
	for _, cli := range []string{"pi", "codex"} {
		path := filepath.Join(f.bin, cli)
		body := strings.Replace(fake, "__STATE__", f.state[cli], 1)
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	f.agents = `[
	  {"name":"pi","cli":"pi","add":"pi mcp add {name} --url {url}","remove":"pi mcp remove {name}","login":"pi mcp login {name}","list":"pi mcp list --json"},
	  {"name":"codex","cli":"codex","add":"codex mcp add {name} --url {url}","remove":"codex mcp remove {name}","login":"codex mcp login {name} --no-browser","list":"codex mcp list --json"}
	]`

	// A fake t3 CLI. It answers with the environment list in f.envs, which
	// starts empty: the tests that need an address set the endpoint
	// explicitly, so the list only has to answer, not describe anything.
	f.envs = filepath.Join(f.dir, "envs.json")
	if err := os.WriteFile(f.envs, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	t3 := `#!/usr/bin/env bash
if [ "$1" = "environment" ] && [ "$2" = "list" ]; then
  cat "` + f.envs + `"
  exit 0
fi
exit 2
`
	if err := os.WriteFile(filepath.Join(f.bin, "t3"), []byte(t3), 0o755); err != nil {
		t.Fatal(err)
	}
	return f
}

// run executes endpoint.py with the fixture's environment. Extra settings
// are passed as STRATUM_COMPONENT_* pairs, the prefix the kit uses.
func (f *mcpFixture) run(t *testing.T, command string, settings map[string]string) (string, string, error) {
	t.Helper()
	env := []string{
		"HOME=" + f.home,
		"PATH=" + f.bin + ":/usr/bin:/bin",
		"XDG_STATE_HOME=" + filepath.Join(f.dir, "state"),
		"STRATUM_COMPONENT_AGENT_MCP=" + f.agents,
		"STRATUM_COMPONENT_LOGIN=false",
	}
	// FAIL_REMOVE_CLI makes that agent's remove command fail, so a test
	// can see what the component does when a removal does not happen.
	if v, ok := settings["FAIL_REMOVE_CLI"]; ok {
		env = append(env, "FAIL_REMOVE_CLI="+v)
	}
	for k, v := range settings {
		env = append(env, "STRATUM_COMPONENT_"+k+"="+v)
	}
	cmd := exec.Command("python3", f.script, command)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), "", err
}

// servers reads one fake agent's state as name -> url.
func (f *mcpFixture) servers(t *testing.T, cli string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(f.state[cli])
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}
		}
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			out[parts[0]] = parts[1]
		}
	}
	return out
}

func TestMCPFixtureIsPresent(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	out, _, err := f.run(t, "install", map[string]string{"ENDPOINT": "https://env.example.ts.net"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if got["t3"] != "https://env.example.ts.net/mcp" {
			t.Fatalf("%s servers = %v", cli, got)
		}
	}
}

func TestMCPEndpointIsIdempotent(t *testing.T) {
	f := newMCPFixture(t)
	if _, _, err := f.run(t, "install", map[string]string{"ENDPOINT": "https://env.example.ts.net"}); err != nil {
		t.Fatal(err)
	}
	for _, cli := range []string{"pi", "codex"} {
		before, err := os.Stat(f.state[cli])
		if err != nil {
			t.Fatal(err)
		}
		out, _, err := f.run(t, "install", map[string]string{"ENDPOINT": "https://env.example.ts.net"})
		if err != nil {
			t.Fatalf("second install failed: %v\n%s", err, out)
		}
		after, err := os.Stat(f.state[cli])
		if err != nil {
			t.Fatal(err)
		}
		if !before.ModTime().Equal(after.ModTime()) {
			t.Fatalf("second install rewrote %s's config: %v -> %v", cli, before.ModTime(), after.ModTime())
		}
	}
}

func TestMCPUninstallRemovesOnlyItsOwnEntry(t *testing.T) {
	f := newMCPFixture(t)
	// A foreign entry under the same name in one agent, and an unrelated
	// entry in the other.
	for _, cli := range []string{"pi", "codex"} {
		body := "t3\thttps://user-owned.invalid/mcp\nother\thttps://other.invalid/mcp\n"
		if err := os.WriteFile(f.state[cli], []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := f.run(t, "install", map[string]string{"ENDPOINT": "https://env.example.ts.net", "OVERWRITE": "true"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "uninstall", nil); err != nil {
		t.Fatal(err)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if _, ok := got["t3"]; ok {
			t.Fatalf("%s: t3 survived uninstall: %v", cli, got)
		}
		if got["other"] != "https://other.invalid/mcp" {
			t.Fatalf("%s: unrelated entry was removed: %v", cli, got)
		}
	}
}

// The kit passes the merged component config as STRATUM_COMPONENT_*, the
// prefix every other component script reads. A script that reads a
// different prefix silently gets the defaults, and every setting in the
// manifest looks ignored - so the prefix is pinned here.
func TestMCPEndpointReadsTheKitEnvPrefix(t *testing.T) {
	f := newMCPFixture(t)
	// No endpoint setting at all: without a resolved environment the
	// script has nothing to register and says so.
	out, _, err := f.run(t, "install", map[string]string{})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		if got := f.servers(t, cli); len(got) != 0 {
			t.Fatalf("no endpoint was configured, but %s servers = %v", cli, got)
		}
	}

	// With the setting under the kit's prefix, it is honoured.
	out, _, err = f.run(t, "install", map[string]string{
		"ENDPOINT":    "https://env.example.ts.net",
		"SERVER_NAME": "myt3",
	})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if got["myt3"] != "https://env.example.ts.net/mcp" {
			t.Fatalf("%s servers = %v, want myt3 at the configured endpoint", cli, got)
		}
	}
}

// An agent whose MCP server list cannot be read cannot say which entries
// are its own. Registering anyway would let `mcp add` replace a
// hand-configured server even with overwrite off, so the agent is left
// alone.
func TestMCPEndpointSkipsAnAgentWithAnUnreadableList(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	// pi's list command fails, but its add works and writes the state file,
	// so a registration would really show up.
	broken := `#!/usr/bin/env bash
set -uo pipefail
STATE="` + f.state["pi"] + `"
case "$1 $2" in
  "mcp list")
    echo "cannot list" >&2
    exit 3
    ;;
  "mcp add")
    name="$3"; url=""
    while [ $# -gt 0 ]; do [ "$1" = "--url" ] && { url="$2"; break; }; shift; done
    printf '%s\t%s\n' "$name" "$url" >> "$STATE"
    ;;
  "mcp remove") exit 0 ;;
  "mcp login") exit 0 ;;
esac
exit 2
`
	if err := os.WriteFile(filepath.Join(f.bin, "pi"), []byte(broken), 0o755); err != nil {
		t.Fatal(err)
	}
	out, _, err := f.run(t, "install", map[string]string{"ENDPOINT": "https://env.example.ts.net"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if got := f.servers(t, "pi"); len(got) != 0 {
		t.Fatalf("pi was registered even though its list was unreadable: %v", got)
	}
	// The skip is what the assertion above relies on: say so in the log.
	if !strings.Contains(out, "could not read its current MCP servers; leaving them alone") {
		t.Fatalf("the skip was not reported: %s", out)
	}
	if strings.Contains(out, "registering without checking") {
		t.Fatalf("pi was registered without checking its list: %s", out)
	}
	if got := f.servers(t, "codex"); got["t3"] != "https://env.example.ts.net/mcp" {
		t.Fatalf("codex servers = %v", got)
	}
}

// When a removal fails, the ownership marker row has to stay: it is the
// only record that the entry is this component's, and dropping it would
// leave the entry in the agent config with nobody to remove it later.
func TestMCPEndpointKeepsOwnershipWhenRemovalFails(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	if _, _, err := f.run(t, "install", map[string]string{
		"ENDPOINT":        "https://env.example.ts.net",
		"FAIL_REMOVE_CLI": "codex",
	}); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(f.dir, "state", "stratum", "t3-mcp-endpoint", "entries.tsv")
	before, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(before), "codex\tt3\t") {
		t.Fatalf("marker does not record the codex entry: %q", before)
	}

	// Point the component at a different server, so the old entry is no
	// longer wanted and the component tries to remove it.
	if _, _, err := f.run(t, "install", map[string]string{
		"ENDPOINT":        "https://other.example.ts.net",
		"SERVER_NAME":     "other",
		"FAIL_REMOVE_CLI": "codex",
	}); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(after), "codex\tt3\t") {
		t.Fatalf("a failed removal dropped the ownership row: %q", after)
	}

	// The converse: when the removal works, the row has to go. A marker
	// that keeps it would grow stale and re-attempt a removal that already
	// succeeded on every later run.
	if _, _, err := f.run(t, "install", map[string]string{
		"ENDPOINT":        "https://other.example.ts.net",
		"SERVER_NAME":     "other",
		"FAIL_REMOVE_CLI": "",
	}); err != nil {
		t.Fatal(err)
	}
	after, err = os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(after), "codex\tt3\t") {
		t.Fatalf("a successful removal kept the ownership row: %q", after)
	}
}

// A live environment list has to be usable on its own: the component
// resolves the address from `t3 environment list` and only registers it
// once the address confirms the environment it claims to be. An address
// that answers with a different environment is not the one asked for, and
// an environment with no id cannot be confirmed at all.
func TestMCPEndpointResolvesTheLiveEnvironmentList(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}

	// A local server that answers the environment descriptor with the id
	// it was given, so the probe has something real to confirm.
	id := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/t3/environment" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"environmentId":"env-aaa"}`))
	}))
	defer id.Close()

	// The same server answers for the second environment, so it confirms
	// the wrong environment and must not be registered.
	wrong := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"environmentId":"env-zzz"}`))
	}))
	defer wrong.Close()

	list := `[{"environmentId":"env-aaa","label":"Box A","urls":["` + id.URL + `"]},` +
		`{"environmentId":"env-bbb","label":"Box B","urls":["` + wrong.URL + `"]},` +
		`{"environmentId":"","label":"No Id","urls":["` + id.URL + `"]}]`
	if err := os.WriteFile(f.envs, []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}

	out, _, err := f.run(t, "install", map[string]string{"SERVER_NAME": "t3"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if len(got) != 1 {
			t.Fatalf("%s servers = %v, want exactly one confirmed entry", cli, got)
		}
		for name, url := range got {
			if url != id.URL+"/mcp" {
				t.Fatalf("%s registered %s at %s, want the confirmed address", cli, name, url)
			}
			if name != "t3-box-a" {
				t.Fatalf("%s registered %q, want the name built from the label", cli, name)
			}
		}
	}
}

// A sign-in prints an authorization URL the operator has to open, but the
// same stream can carry a device code or a token. The apply log is
// retained and sometimes pasted into a bug report, so only the URL may
// reach it.
func TestMCPEndpointSignInLogsTheURLAndNothingElse(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	// pi's sign-in prints the URL and a secret.
	login := `#!/usr/bin/env bash
case "$1 $2" in
  "mcp list") printf '{"servers":[]}\n'; exit 0 ;;
  "mcp add") exit 0 ;;
  "mcp remove") exit 0 ;;
  "mcp login")
    echo "open https://auth.example.test/device to sign in"
    echo "device-code=super-secret-token"
    exit 0
    ;;
esac
exit 2
`
	if err := os.WriteFile(filepath.Join(f.bin, "pi"), []byte(login), 0o755); err != nil {
		t.Fatal(err)
	}
	out, _, err := f.run(t, "install", map[string]string{
		"ENDPOINT": "https://env.example.ts.net",
		"LOGIN":    "true",
	})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "https://auth.example.test/device") {
		t.Fatalf("the authorization URL did not reach the log: %s", out)
	}
	if strings.Contains(out, "super-secret-token") {
		t.Fatalf("the sign-in stream leaked into the log: %s", out)
	}
	if !strings.Contains(out, "signed in to t3") {
		t.Fatalf("the success log line is missing: %s", out)
	}
}

// An agent whose MCP server list already has an entry under the target
// name that this component did not write must keep it when OVERWRITE is
// unset. The marker is what proves ownership; without one, the entry is
// foreign and the component leaves it alone.
func TestMCPNeverClobbersAForeignEntry(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	// Seed a hand-configured "t3" entry in both agents.
	for _, cli := range []string{"pi", "codex"} {
		body := "t3\thttps://user-owned.invalid/mcp\n"
		if err := os.WriteFile(f.state[cli], []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, _, err := f.run(t, "install", map[string]string{
		"ENDPOINT": "https://env.example.ts.net",
	})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if got["t3"] != "https://user-owned.invalid/mcp" {
			t.Fatalf("%s clobbered the foreign entry: %v", cli, got)
		}
	}
	if !strings.Contains(out, "which this component did not write; leaving it") {
		t.Fatalf("the never-clobber warning was not reported: %s", out)
	}
}
