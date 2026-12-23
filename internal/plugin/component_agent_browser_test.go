package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// agent-browser is a stdio MCP server: `agent-browser mcp` speaks MCP over
// stdin and stdout, so an agent has to be told to start the command rather
// than given a URL to fetch. These tests run the component's registration
// script against fake agent CLIs, so the contract - register the command,
// stay idempotent, never clobber a foreign entry, remove only what it
// wrote - is enforced by the script itself.

// agentBrowserScript returns the component's mcp_register.py.
func agentBrowserScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/agent-browser/mcp_register.py")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the agent-browser registration script is not present: %v", err)
	}
	return script
}

// agentBrowserFixture is a fake agent CLI plus the environment the
// registration script needs. The fake keeps its servers as `name<TAB>
// command` lines and answers `mcp list --json` in pi's shape.
type agentBrowserFixture struct {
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

func newAgentBrowserFixture(t *testing.T) *agentBrowserFixture {
	t.Helper()
	f := &agentBrowserFixture{dir: t.TempDir(), script: agentBrowserScript(t), state: map[string]string{}}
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
	// The fake answers both add forms: --url for a URL server and -- for a
	// stdio command, so a mix-up between the two would show up.
	fake := `#!/usr/bin/env bash
set -uo pipefail
STATE="__STATE__"
[ -f "$STATE" ] || : > "$STATE"
case "$1 $2" in
  "mcp list")
    printf '{"servers":[%s]}\n' "$(awk -F'\t' '{printf "%s{\"name\":\"%s\",\"transport\":\"%s\"}", (NR>1?",":""), $1, $2}' "$STATE")"
    ;;
  "mcp add")
    name="$3"; value=""
    if [ "${4:-}" = "--url" ]; then
      value="$5"
    else
      while [ $# -gt 0 ]; do
        if [ "$1" = "--" ]; then shift; break; fi
        shift
      done
      value="$*"
    fi
    grep -v "^$name"$'\t' "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    printf '%s\t%s\n' "$name" "$value" >> "$STATE"
    ;;
  "mcp remove")
    name="$3"
    grep -v "^$name"$'\t' "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    ;;
esac
exit 0
`
	for _, cli := range []string{"pi", "codex"} {
		path := filepath.Join(f.bin, cli)
		body := strings.Replace(fake, "__STATE__", f.state[cli], 1)
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	f.agents = `[
	  {"name":"pi","cli":"pi","add":"pi mcp add {name} --url {url}","command_add":"pi mcp add {name} -- {command}","remove":"pi mcp remove {name}","list":"pi mcp list --json"},
	  {"name":"codex","cli":"codex","add":"codex mcp add {name} --url {url}","command_add":"codex mcp add {name} -- {command}","remove":"codex mcp remove {name}","list":"codex mcp list --json"}
	]`
	return f
}

// run executes the registration script with the fixture's environment.
func (f *agentBrowserFixture) run(t *testing.T, command string, settings map[string]string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	env := []string{
		"HOME=" + f.home,
		"PATH=" + f.bin + ":/usr/bin:/bin",
		"STRATUM_COMPONENT_AGENT_MCP=" + f.agents,
	}
	for k, v := range settings {
		env = append(env, "STRATUM_COMPONENT_"+k+"="+v)
	}
	cmd := exec.Command("python3", f.script, command)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// servers reads one fake agent's state as name -> command.
func (f *agentBrowserFixture) servers(t *testing.T, cli string) map[string]string {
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

func TestAgentBrowserRegistersTheStdioCommandWithEveryAgent(t *testing.T) {
	f := newAgentBrowserFixture(t)
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if got["agent-browser"] != "agent-browser mcp" {
			t.Fatalf("%s servers = %v, want agent-browser at the stdio command", cli, got)
		}
	}
}

func TestAgentBrowserRegistrationIsIdempotent(t *testing.T) {
	f := newAgentBrowserFixture(t)
	if out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"}); err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	before := map[string]map[string]string{}
	for _, cli := range []string{"pi", "codex"} {
		before[cli] = f.servers(t, cli)
	}
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("second install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if len(got) != len(before[cli]) {
			t.Fatalf("%s servers changed on the second install: %v -> %v", cli, before[cli], got)
		}
	}
	if !strings.Contains(out, "already points at") {
		t.Fatalf("the idempotent path was not reported: %s", out)
	}
}

// An entry under the same name that this component did not write is the
// user's, not the component's: registering would replace it, and removing
// would take it away.
func TestAgentBrowserNeverClobbersAForeignEntry(t *testing.T) {
	f := newAgentBrowserFixture(t)
	for _, cli := range []string{"pi", "codex"} {
		body := "agent-browser\t/usr/bin/some-other-browser\n"
		if err := os.WriteFile(f.state[cli], []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		if got := f.servers(t, cli)["agent-browser"]; got != "/usr/bin/some-other-browser" {
			t.Fatalf("%s clobbered the foreign entry: %v", cli, got)
		}
	}
	if !strings.Contains(out, "which this component did not write; leaving it") {
		t.Fatalf("the never-clobber warning was not reported: %s", out)
	}
	out, err = f.run(t, "uninstall", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		if got := f.servers(t, cli)["agent-browser"]; got != "/usr/bin/some-other-browser" {
			t.Fatalf("%s removed the foreign entry on uninstall: %v", cli, got)
		}
	}
}

func TestAgentBrowserUninstallRemovesOnlyItsOwnEntry(t *testing.T) {
	f := newAgentBrowserFixture(t)
	if out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"}); err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	// An unrelated entry in both agents.
	for _, cli := range []string{"pi", "codex"} {
		fh, err := os.OpenFile(f.state[cli], os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fh.WriteString("other\tsome-other-command\n"); err != nil {
			t.Fatal(err)
		}
		fh.Close()
	}
	out, err := f.run(t, "uninstall", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if _, ok := got["agent-browser"]; ok {
			t.Fatalf("%s: the agent-browser entry survived uninstall: %v", cli, got)
		}
		if got["other"] != "some-other-command" {
			t.Fatalf("%s: an unrelated entry was removed: %v", cli, got)
		}
	}
}

// An agent that cannot list its servers cannot say which entries are its
// own, so registering anyway could replace a hand-configured server.
func TestAgentBrowserSkipsAnAgentWithAnUnreadableList(t *testing.T) {
	f := newAgentBrowserFixture(t)
	broken := `#!/usr/bin/env bash
set -uo pipefail
STATE="` + f.state["pi"] + `"
case "$1 $2" in
  "mcp list") echo "cannot list" >&2; exit 3 ;;
  "mcp add")
    name="$3"
    while [ $# -gt 0 ]; do
      if [ "$1" = "--" ]; then shift; break; fi
      shift
    done
    printf '%s\t%s\n' "$name" "$*" >> "$STATE"
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(f.bin, "pi"), []byte(broken), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if got := f.servers(t, "pi"); len(got) != 0 {
		t.Fatalf("pi was registered even though its list was unreadable: %v", got)
	}
	if !strings.Contains(out, "could not read the agent's MCP servers") {
		t.Fatalf("the skip was not reported: %s", out)
	}
	if got := f.servers(t, "codex")["agent-browser"]; got != "agent-browser mcp" {
		t.Fatalf("codex was not registered: %v", got)
	}
}

// An agent that can only take a server over a URL has no stdio form, so
// the component has nothing to offer it.
func TestAgentBrowserSkipsAnAgentWithoutACommandTemplate(t *testing.T) {
	f := newAgentBrowserFixture(t)
	f.agents = `[
	  {"name":"pi","cli":"pi","add":"pi mcp add {name} --url {url}","remove":"pi mcp remove {name}","list":"pi mcp list --json"}
	]`
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if got := f.servers(t, "pi"); len(got) != 0 {
		t.Fatalf("an agent with no command template was registered: %v", got)
	}
	if !strings.Contains(out, "no agent on this machine declares a stdio mcp_add_command template") {
		t.Fatalf("the skip was not reported: %s", out)
	}
}

// An entry whose transport the script cannot parse is still an existing
// entry: the name is taken, so install must leave it alone and uninstall
// must not remove it.
func TestAgentBrowserLeavesAnEntryWithAnUnknownTransportAlone(t *testing.T) {
	f := newAgentBrowserFixture(t)
	unknown := `#!/usr/bin/env bash
case "$1 $2" in
  "mcp list")
    printf '{"servers":[{"name":"agent-browser","transport":{"type":"sse","url":"http://127.0.0.1:1234"}}]}\n'
    ;;
  "mcp add"|"mcp remove")
    echo "must not touch a foreign entry" >&2
    exit 9
    ;;
esac
exit 0
`
	for _, cli := range []string{"pi", "codex"} {
		if err := os.WriteFile(filepath.Join(f.bin, cli), []byte(unknown), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, command := range []string{"install", "uninstall"} {
		out, err := f.run(t, command, map[string]string{"MCP_COMMAND": "agent-browser mcp"})
		if err != nil {
			t.Fatalf("%s failed: %v\n%s", command, err, out)
		}
		if !strings.Contains(out, "transport this component does not recognise") {
			t.Fatalf("%s: the unknown-transport skip was not reported: %s", command, out)
		}
	}
}

// A failed registration is an install failure, not a warning that apply
// could mistake for success.
func TestAgentBrowserFailsTheRunWhenRegistrationFails(t *testing.T) {
	f := newAgentBrowserFixture(t)
	failingPi := `#!/usr/bin/env bash
case "$1 $2" in
  "mcp list")
    printf '{"servers":[]}\n'
    ;;
  "mcp add")
    echo "boom" >&2
    exit 1
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(f.bin, "pi"), []byte(failingPi), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err == nil {
		t.Fatalf("install succeeded even though pi's registration failed: %s", out)
	}
	if !strings.Contains(out, "could not register agent-browser with pi") {
		t.Fatalf("the registration failure was not reported: %s", out)
	}
	if got := f.servers(t, "codex")["agent-browser"]; got != "agent-browser mcp" {
		t.Fatalf("codex was not registered: %v", got)
	}
}

// pi exits 1 when a configured server fails its health check, while still
// printing a complete list with an empty errors array. That list is
// trusted; a nonzero exit with a populated errors array is a failed read
// and leaves the agent's servers alone.
func TestAgentBrowserOnlyTrustsANonzeroListWithEmptyErrors(t *testing.T) {
	f := newAgentBrowserFixture(t)
	corruptPi := `#!/usr/bin/env bash
case "$1 $2" in
  "mcp list")
    printf '{"servers":[],"errors":["invalid config"]}\n'
    exit 1
    ;;
  "mcp add"|"mcp remove")
    echo "must not write from a failed list" >&2
    exit 9
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(f.bin, "pi"), []byte(corruptPi), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "could not read the agent's MCP servers") {
		t.Fatalf("the failed list read was not reported: %s", out)
	}
	if got := f.servers(t, "pi"); len(got) != 0 {
		t.Fatalf("pi was written after a failed list read: %v", got)
	}

	healthyPi := `#!/usr/bin/env bash
case "$1 $2" in
  "mcp list")
    printf '{"servers":[{"name":"agent-browser","transport":{"type":"stdio","command":"agent-browser mcp"}}],"errors":[]}\n'
    exit 1
    ;;
  "mcp add"|"mcp remove")
    echo "must not rewrite an entry that already matches" >&2
    exit 9
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(f.bin, "pi"), []byte(healthyPi), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err = f.run(t, "install", map[string]string{"MCP_COMMAND": "agent-browser mcp"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "already points at") {
		t.Fatalf("the existing pi entry was not recognised: %s", out)
	}
}
