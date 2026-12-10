package plugin

import (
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

	// A fake t3 CLI that reports no linked environment. The tests that
	// need an address set the endpoint explicitly, so the environment list
	// only has to answer, not describe anything.
	envs := filepath.Join(f.dir, "envs.json")
	if err := os.WriteFile(envs, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	t3 := `#!/usr/bin/env bash
if [ "$1" = "environment" ] && [ "$2" = "list" ]; then
  cat "` + envs + `"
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
	// pi's list command fails; codex's works.
	broken := `#!/usr/bin/env bash
echo "cannot list" >&2
exit 3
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
}
