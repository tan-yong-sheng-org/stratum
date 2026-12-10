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
	state  string
	agents string
}

func newMCPFixture(t *testing.T) *mcpFixture {
	t.Helper()
	f := &mcpFixture{dir: t.TempDir(), script: mcpEndpointScript(t)}
	f.bin = filepath.Join(f.dir, "bin")
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.home, "servers.tsv")
	if err := os.MkdirAll(f.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}

	fake := `#!/usr/bin/env bash
set -uo pipefail
STATE="` + f.state + `"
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
    grep -v "^$name"$'\t' "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    ;;
  "mcp login") exit 0 ;;
  *) exit 2 ;;
esac
`
	for _, cli := range []string{"pi", "codex"} {
		path := filepath.Join(f.bin, cli)
		if err := os.WriteFile(path, []byte(fake), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	f.agents = `[
	  {"name":"pi","cli":"pi","add":"pi mcp add {name} --url {url}","remove":"pi mcp remove {name}","login":"pi mcp login {name}","list":"pi mcp list --json"},
	  {"name":"codex","cli":"codex","add":"codex mcp add {name} --url {url}","remove":"codex mcp remove {name}","login":"codex mcp login {name} --no-browser","list":"codex mcp list --json"}
	]`
	return f
}

// run executes endpoint.py with the fixture's environment. Extra settings
// are passed as STRATUM_CONFIG_* pairs.
func (f *mcpFixture) run(t *testing.T, command string, settings map[string]string) (string, string, error) {
	t.Helper()
	env := []string{
		"HOME=" + f.home,
		"PATH=" + f.bin + ":/usr/bin:/bin",
		"XDG_STATE_HOME=" + filepath.Join(f.dir, "state"),
		"STRATUM_COMPONENT_AGENT_MCP=" + f.agents,
		"STRATUM_CONFIG_ENDPOINT=https://env.example.ts.net",
		"STRATUM_CONFIG_LOGIN=false",
	}
	for k, v := range settings {
		env = append(env, "STRATUM_CONFIG_"+k+"="+v)
	}
	cmd := exec.Command("python3", f.script, command)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), "", err
}

// servers reads the fake agent's state as name -> url.
func (f *mcpFixture) servers(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(f.state)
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
	out, _, err := f.run(t, "install", nil)
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	got := f.servers(t)
	if got["t3"] != "https://env.example.ts.net/mcp" {
		t.Fatalf("servers = %v", got)
	}
}

func TestMCPEndpointIsIdempotent(t *testing.T) {
	f := newMCPFixture(t)
	if _, _, err := f.run(t, "install", nil); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(f.state)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := f.run(t, "install", nil)
	if err != nil {
		t.Fatalf("second install failed: %v\n%s", err, out)
	}
	after, err := os.Stat(f.state)
	if err != nil {
		t.Fatal(err)
	}
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("second install rewrote the agent config: %v -> %v", before.ModTime(), after.ModTime())
	}
}

func TestMCPUninstallRemovesOnlyItsOwnEntry(t *testing.T) {
	f := newMCPFixture(t)
	// A foreign entry under the same name in one agent, and an unrelated
	// entry in the other.
	if err := os.WriteFile(f.state, []byte("t3\thttps://user-owned.invalid/mcp\nother\thttps://other.invalid/mcp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "install", map[string]string{"OVERWRITE": "true"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.run(t, "uninstall", nil); err != nil {
		t.Fatal(err)
	}
	got := f.servers(t)
	if _, ok := got["t3"]; ok {
		t.Fatalf("t3 survived uninstall: %v", got)
	}
	if got["other"] != "https://other.invalid/mcp" {
		t.Fatalf("unrelated entry was removed: %v", got)
	}
}
