package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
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
capabilities = ["route", "packages", "mcp"]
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
	text := strings.Join(r.Lines, "\n")
	for _, want := range []string{
		"machine box",
		"origin work (instabox, plugin instabox cli=instabox)",
		"component 01 magpie",
		"component 02 pi",
		"component 03 routing",
		"after=tailscale",
		"component 03 routing",
		"after=magpie",
		"after_optional=pi",
		"client    t3",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("graph missing %q:\n%s", want, text)
		}
	}
}

func TestStatusReportsSecretsWithoutValues(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(r.Lines, "\n")
	for _, want := range []string{
		"runtime  podman",
		"components 3 ordered: magpie, pi, routing",
		"secret_env GH_TOKEN->github-token",
		"secrets  gateway-key, github-token",
		"values not shown",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("status missing %q:\n%s", want, text)
		}
	}
	if len(r.Problems) == 0 || !strings.Contains(r.Problems[0], "missing required secret") {
		t.Fatalf("expected missing secret problem, got %v", r.Problems)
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
	text := strings.Join(r.Lines, "\n")
	for _, want := range []string{
		"capabilities mcp:pi packages:pi route:pi",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("status missing %q:\n%s", want, text)
		}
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
	for _, line := range r.Lines {
		if strings.Contains(line, "capabilities") {
			t.Errorf("a machine with no agents must not report capabilities: %q", line)
		}
	}
}

func TestDoctorRejectsMissingConfig(t *testing.T) {
	r, err := Doctor(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Problems) == 0 {
		t.Fatal("expected validation problems for an empty config dir")
	}
}
