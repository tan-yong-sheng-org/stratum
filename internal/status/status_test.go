package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/usage"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
runtime = "podman"
components = ["pi", "magpie", "routing"]
clients = ["t3"]

[machines.box.secret_env]
GH_TOKEN = "github-token"

[secrets.github-token]
source = "auth.json://secrets.github-token"
`)
	write(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"

[agent]
cli = "pi"
config_dir = "~/.pi/agent"
capabilities = ["route", "packages", "mcp"]
package = "pi install {source}"
route = "pi route {group}"
dotfiles_dir = "~/.pi/agent"
`)
	write(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
after = ["tailscale"]
install_version = "latest"
install = "install.sh"

[secret_bindings.gateway-key]
env = "MAGPIE_GATEWAY_KEY"
file = "magpie/gateway_key"
`)
	write(t, filepath.Join(dir, "components", "routing", "component.toml"), `
name = "routing"
version = "1.0.0"
min_kit_version = 1
kind = "configure"
program = "magpie"
after = ["magpie"]
after_optional = ["pi"]
install = "install.sh"
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link"]
`)
	return dir
}

func load(t *testing.T, dir string) *config.Doc {
	t.Helper()
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestGraphOrdersComponentsAndShowsEdges(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Graph(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Graph) != 1 {
		t.Fatalf("graph rows = %d, want 1", len(r.Graph))
	}
	steps := r.Graph[0].Steps
	byName := map[string]GraphStep{}
	for _, s := range steps {
		byName[s.Name] = s
	}
	// The graph is the ordered apply sequence: components in topological
	// order (magpie, pi, routing here), then the machine's clients appended.
	// Assert the sequence itself, not just the edges, so a reorder or a
	// duplicated/misplaced client fails.
	wantNames := []string{"magpie", "pi", "routing", "t3"}
	if len(steps) != len(wantNames) {
		t.Fatalf("graph steps = %d, want %d: %v", len(steps), len(wantNames), steps)
	}
	for i, want := range wantNames {
		if steps[i].Name != want || steps[i].Index != i+1 {
			t.Errorf("step %d = {Name: %q, Index: %d}, want {Name: %q, Index: %d}",
				i, steps[i].Name, steps[i].Index, want, i+1)
		}
	}
	if got := byName["magpie"].Edges; len(got) != 1 || got[0] != "after=tailscale" {
		t.Errorf("magpie edges = %v, want after=tailscale", got)
	}
	if got := byName["routing"].Edges; len(got) != 2 || got[0] != "after=magpie" || got[1] != "after_optional=pi" {
		t.Errorf("routing edges = %v, want after=magpie, after_optional=pi", got)
	}
	if got := byName["t3"].Detail; got != "client" {
		t.Errorf("client detail = %q, want client", got)
	}
}

func TestStatusReportsSecretsWithoutValues(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Machines) != 1 {
		t.Fatalf("machines = %d, want 1", len(r.Machines))
	}
	m := r.Machines[0]
	if m.Runtime != "podman" {
		t.Errorf("runtime = %q, want podman", m.Runtime)
	}
	if m.Components != 3 {
		t.Errorf("components = %d, want 3", m.Components)
	}
	if len(m.SecretEnv) != 1 || m.SecretEnv[0] != "GH_TOKEN->github-token" {
		t.Errorf("secret_env = %v, want GH_TOKEN->github-token", m.SecretEnv)
	}
	want := []string{"gateway-key", "github-token"}
	if strings.Join(m.Missing, ",") != strings.Join(want, ",") {
		t.Errorf("missing secrets = %v, want %v", m.Missing, want)
	}
	if m.State != StateBlocked {
		t.Errorf("state = %q, want blocked", m.State)
	}
}

// TestStatusShowsAgentCapabilities covers the ADR-009 surface: status
// reports which capabilities the machine's agents declare and which agent
// provides each.
func TestStatusShowsAgentCapabilities(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	m := r.Machines[0]
	joined := strings.Join(m.Capabilities, " ")
	if !strings.Contains(joined, "mcp:pi") || !strings.Contains(joined, "route:pi") {
		t.Errorf("capabilities = %v, want mcp:pi and route:pi", m.Capabilities)
	}
}

// TestStatusOmitsCapabilitiesWithoutAgents covers the negative: a machine
// whose components include no agent gets no capabilities line.
func TestStatusOmitsCapabilitiesWithoutAgents(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[machines.plain]
origin = "local"
components = ["magpie"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install_version = "latest"
install = "install.sh"
`)
	d := load(t, dir)
	r, err := Status(d, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Machines[0].Capabilities; len(got) != 0 {
		t.Errorf("a machine with no agents must not report capabilities: %v", got)
	}
}

// TestStatusReportsOriginSnapshotCapability pins the origin's declared
// capabilities on the machine row: a fleet that mixes snapshot-capable and
// plain origins has to be visible in one report.
func TestStatusReportsOriginSnapshotCapability(t *testing.T) {
	dir := fixture(t)
	write(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
capabilities = ["snapshots", "locations"]
`)
	d := load(t, dir)
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Machines) != 1 {
		t.Fatalf("machines = %d, want 1", len(r.Machines))
	}
	got := r.Machines[0].OriginCapabilities
	if len(got) != 2 || got[0] != "snapshots" || got[1] != "locations" {
		t.Fatalf("origin capabilities = %v, want [snapshots locations]", got)
	}
}

// TestStatusOmitsOriginCapabilitiesWithoutOrigin covers the negative: a
// machine with no origin plugin loaded reports no origin capabilities.
func TestStatusOmitsOriginCapabilitiesWithoutOrigin(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Machines[0].OriginCapabilities; len(got) != 0 {
		t.Fatalf("an origin with no declared capabilities must report none: %v", got)
	}
}

func TestDoctorRejectsMissingConfig(t *testing.T) {
	r, err := Doctor(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Failed() {
		t.Fatal("expected validation problems for an empty config dir")
	}
	if len(r.Checks) == 0 || r.Checks[0].State != StateFailed {
		t.Fatalf("checks = %+v, want a failed config check", r.Checks)
	}
}

func writeT3List(t *testing.T, output string) {
	t.Helper()
	binDir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' '" + output + "'\n"
	path := filepath.Join(binDir, "t3")
	write(t, path, script)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// writeT3FailingList puts a t3 on PATH that fails, the way a missing,
// slow or broken client behaves: the recorded link cannot be checked.
func writeT3FailingList(t *testing.T) {
	t.Helper()
	binDir := t.TempDir()
	path := filepath.Join(binDir, "t3")
	write(t, path, "#!/bin/sh\necho 'list failed' >&2\nexit 1\n")
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// writeT3PreflightOKListFailing puts a t3 on PATH that satisfies the
// client's declared preflight checks - a version new enough, the link
// protocol present - but fails `environment list`, so a recorded link
// cannot be verified. Doctor's tools check passes and the client links
// check stays a detail.
func writeT3PreflightOKListFailing(t *testing.T) {
	t.Helper()
	binDir := t.TempDir()
	path := filepath.Join(binDir, "t3")
	write(t, path, `#!/bin/sh
case "$1" in
  --version) echo "t3 v0.1.16-nightly.20261209.5954"; exit 0 ;;
  environment)
    if [ "$2" = "link" ] && [ "$3" = "--help" ]; then
      echo "  --pairing-code string    A pairing code from the other environment"
      exit 0
    fi
    echo 'list failed' >&2
    exit 1
    ;;
  *) exit 1 ;;
esac
`)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	// The client also declares python3 as a local binary preflight
	// check; stub it so the test does not depend on the host having
	// python3 on PATH.
	py := filepath.Join(binDir, "python3")
	write(t, py, "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(py, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func writeT3LinkRecord(t *testing.T, dir, environmentID string) {
	t.Helper()
	write(t, filepath.Join(dir, "client-links", "t3", "box.json"), `{"environment_id":"`+environmentID+`"}`)
}

func firstClientLink(t *testing.T, r *Report) ClientLinkHealth {
	t.Helper()
	if len(r.Machines) != 1 || len(r.Machines[0].ClientLinks) != 1 {
		t.Fatalf("client link rows = %+v", r.Machines)
	}
	return r.Machines[0].ClientLinks[0]
}

// The status report is where a partner looks for the number the upkeep
// arrangement is priced on, so the tally has to be on it and not only on
// the inventory report.
func TestStatusCarriesTheOriginUsage(t *testing.T) {
	d := load(t, fixture(t))
	if err := usage.Count(d.Dir, "work", "push"); err != nil {
		t.Fatal(err)
	}
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.OriginUsage) != 1 {
		t.Fatalf("origin usage rows = %d, want 1", len(r.OriginUsage))
	}
	if r.OriginUsage[0].Instance != "work" {
		t.Errorf("origin usage instance = %q, want work", r.OriginUsage[0].Instance)
	}
	if got := r.OriginUsage[0].Verbs["push"]; got != 1 {
		t.Errorf("push count = %d, want 1", got)
	}
}

// A fleet that has never called an origin has nothing to report, and the
// section must stay out of the way.
func TestStatusOmitsTheOriginUsageWhenNothingWasTallied(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if r.OriginUsage != nil {
		t.Errorf("origin usage = %+v, want nil", r.OriginUsage)
	}
}
