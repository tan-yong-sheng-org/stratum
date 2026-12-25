package status

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// listingFixture builds a config dir with two agents (pi, codex), one plain
// install that needs pi, and one package that pi installs.
func listingFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir+"/config.toml", `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
runtime = "bare"
components = ["pi", "codex", "pi-packages", "tool"]
clients = ["t3"]
`)
	write(t, dir+"/origins/instabox/origin.toml", `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	write(t, dir+"/components/pi/component.toml", `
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
capabilities = ["route", "packages"]
package = "pi install {source}"
`)
	write(t, dir+"/components/codex/component.toml", `
name = "codex"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"

[agent]
cli = "codex"
config_dir = "~/.codex"
capabilities = ["packages"]
package = "codex install {source}"
`)
	write(t, dir+"/components/pi-packages/component.toml", `
name = "pi-packages"
version = "1.0.0"
min_kit_version = 1
kind = "package"
runtime = "bare"
after = ["pi"]
targets = "pi"
source = "git:https://example.invalid/pi-extensions"
install = "install.sh"
`)
	write(t, dir+"/components/tool/component.toml", `
name = "tool"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
after = ["pi"]
after_optional = ["codex"]
invalidates = ["t3"]
install_version = "latest"
install = "install.sh"
`)
	return dir
}

func graphSteps(t *testing.T) map[string]GraphStep {
	t.Helper()
	d, err := config.Load(config.Dir(listingFixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Graph(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Graph) != 1 {
		t.Fatalf("Graph returned %d rows, want 1", len(r.Graph))
	}
	steps := map[string]GraphStep{}
	for _, s := range r.Graph[0].Steps {
		steps[s.Name] = s
	}
	return steps
}

func TestListingShowsDependenciesAppsAndPackages(t *testing.T) {
	steps := graphSteps(t)

	tests := []struct {
		name       string
		comp       string
		kind       string
		app        bool
		depends    string
		optional   string
		invalid    string
		targets    string
		packages   string
		owner      string
		detailHint string
	}{
		{
			name: "an agent is an app",
			comp: "pi", kind: config.KindAgent, app: true,
			packages: "pi-packages",
		},
		{
			name: "the other agent is an app too",
			comp: "codex", kind: config.KindAgent, app: true,
		},
		{
			name: "a plain install is not an app",
			comp: "tool", kind: config.KindInstall,
			depends: "pi", optional: "codex", invalid: "t3",
		},
		{
			name: "a package belongs to the agent that installs it",
			comp: "pi-packages", kind: config.KindPackage,
			depends: "pi", targets: "pi", owner: "pi",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok := steps[tt.comp]
			if !ok {
				t.Fatalf("no step for %q; steps: %v", tt.comp, steps)
			}
			if s.Kind != tt.kind {
				t.Fatalf("Kind = %q, want %q", s.Kind, tt.kind)
			}
			if s.App != tt.app {
				t.Fatalf("App = %v, want %v", s.App, tt.app)
			}
			if got := strings.Join(s.Depends, ","); got != tt.depends {
				t.Fatalf("Depends = %q, want %q", got, tt.depends)
			}
			if got := strings.Join(s.Optional, ","); got != tt.optional {
				t.Fatalf("Optional = %q, want %q", got, tt.optional)
			}
			if got := strings.Join(s.Invalidates, ","); got != tt.invalid {
				t.Fatalf("Invalidates = %q, want %q", got, tt.invalid)
			}
			if s.Targets != tt.targets {
				t.Fatalf("Targets = %q, want %q", s.Targets, tt.targets)
			}
			if got := strings.Join(s.Packages, ","); got != tt.packages {
				t.Fatalf("Packages = %q, want %q", got, tt.packages)
			}
			if s.Owner != tt.owner {
				t.Fatalf("Owner = %q, want %q", s.Owner, tt.owner)
			}
		})
	}
}

// The old fields must stay: a listing that changed shape under a tool that
// reads it would break every consumer that only knows the old JSON.
func TestListingJSONKeepsTheOldFieldsAndGainsTheNew(t *testing.T) {
	steps := graphSteps(t)
	s := steps["tool"]
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"index", "name", "detail", "edges", "kind", "app", "depends", "optional", "invalidates"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("JSON has no %q key: %s", key, b)
		}
	}
	if _, ok := got["packages"]; ok {
		t.Fatalf("a component that is not an app should not carry packages: %s", b)
	}
	if _, ok := got["owner"]; ok {
		t.Fatalf("a component that is not a package should not carry an owner: %s", b)
	}
}

// A package that every agent installs belongs to each of them.
func TestListingPackageTargetingEveryAgentBelongsToEachApp(t *testing.T) {
	dir := listingFixture(t)
	write(t, dir+"/components/pi-packages/component.toml", `
name = "pi-packages"
version = "1.0.0"
min_kit_version = 1
kind = "package"
runtime = "bare"
after = ["pi"]
targets = "*"
source = "git:https://example.invalid/pi-extensions"
install = "install.sh"
`)
	d, err := config.Load(config.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Graph(d, "")
	if err != nil {
		t.Fatal(err)
	}
	steps := map[string]GraphStep{}
	for _, s := range r.Graph[0].Steps {
		steps[s.Name] = s
	}
	if got := strings.Join(steps["pi"].Packages, ","); got != "pi-packages" {
		t.Fatalf("pi packages = %q, want %q", got, "pi-packages")
	}
	if got := strings.Join(steps["codex"].Packages, ","); got != "pi-packages" {
		t.Fatalf("codex packages = %q, want %q", got, "pi-packages")
	}
	if got := steps["pi-packages"].Owner; got != "pi,codex" {
		t.Fatalf("owner = %q, want %q", got, "pi,codex")
	}
	if got := steps["pi-packages"].Targets; got != "pi,codex" {
		t.Fatalf("targets = %q, want %q", got, "pi,codex")
	}
}

// A package whose agent is not on this machine has no owner: it is still
// listed, just not under an app.
func TestListingPackageWithNoAgentOnTheMachineHasNoOwner(t *testing.T) {
	dir := listingFixture(t)
	write(t, dir+"/config.toml", `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
runtime = "bare"
components = ["pi-packages"]
`)
	d, err := config.Load(config.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Graph(d, "")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, s := range r.Graph[0].Steps {
		if s.Name != "pi-packages" {
			continue
		}
		found = true
		if s.Owner != "" {
			t.Fatalf("Owner = %q, want none", s.Owner)
		}
		if s.Kind != config.KindPackage {
			t.Fatalf("Kind = %q, want %q", s.Kind, config.KindPackage)
		}
	}
	if !found {
		t.Fatal("pi-packages is missing from the listing")
	}
}
