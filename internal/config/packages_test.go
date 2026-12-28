package config

import (
	"strings"
	"testing"
)

// listingFixture builds a Doc with two agents (pi, codex), one plain
// install and two package components: one owned by pi alone and one that
// every agent installs.
func listingFixture() *Doc {
	return &Doc{
		Components: map[string]*Component{
			"pi":      {Name: "pi", Kind: KindAgent},
			"codex":   {Name: "codex", Kind: KindAgent},
			"magpie":  {Name: "magpie", Kind: KindInstall},
			"pi-pkg":  {Name: "pi-pkg", Kind: KindPackage, Targets: "pi"},
			"all-pkg": {Name: "all-pkg", Kind: KindPackage, Targets: TargetAllAgents},
		},
	}
}

func TestListingComponentDependencies(t *testing.T) {
	tests := []struct {
		name string
		c    Component
		want string
	}{
		{
			name: "after is a dependency",
			c:    Component{After: []string{"pi"}},
			want: "pi",
		},
		{
			name: "requires is a dependency",
			c:    Component{Requires: []string{"magpie"}},
			want: "magpie",
		},
		{
			name: "after and requires are one list",
			c:    Component{After: []string{"pi"}, Requires: []string{"magpie"}},
			want: "magpie,pi",
		},
		{
			name: "a repeated dependency is listed once",
			c:    Component{After: []string{"pi"}, Requires: []string{"pi"}},
			want: "pi",
		},
		{
			name: "an optional edge is not a dependency",
			c:    Component{AfterOptional: []string{"codex"}},
			want: "",
		},
		{
			name: "invalidates is a consequence, not a need",
			c:    Component{Invalidates: []string{"t3"}},
			want: "",
		},
		{
			name: "no edges means no dependencies",
			c:    Component{Kind: KindInstall},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(tt.c.Dependencies(), ",")
			if got != tt.want {
				t.Fatalf("Dependencies() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestListingComponentOptionalDependencies(t *testing.T) {
	c := Component{AfterOptional: []string{"pi", "codex", "pi"}}
	got := strings.Join(c.OptionalDependencies(), ",")
	if got != "codex,pi" {
		t.Fatalf("OptionalDependencies() = %q, want %q", got, "codex,pi")
	}
}

func TestListingComponentInvalidatedComponents(t *testing.T) {
	c := Component{Invalidates: []string{"t3", "magpie", "t3"}}
	got := strings.Join(c.InvalidatedComponents(), ",")
	if got != "magpie,t3" {
		t.Fatalf("InvalidatedComponents() = %q, want %q", got, "magpie,t3")
	}
}

func TestListingPackageOwners(t *testing.T) {
	d := listingFixture()
	m := Machine{Components: []string{"pi", "codex", "magpie", "pi-pkg", "all-pkg"}}

	tests := []struct {
		name string
		comp string
		want string
	}{
		{name: "a package owned by one agent", comp: "pi-pkg", want: "pi"},
		{name: "a package every agent installs", comp: "all-pkg", want: "pi,codex"},
		{name: "a component that is not a package", comp: "magpie", want: ""},
		{name: "an unknown component", comp: "ghost", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(d.PackageOwners(m, d.Components[tt.comp]), ",")
			if got != tt.want {
				t.Fatalf("PackageOwners(%s) = %q, want %q", tt.comp, got, tt.want)
			}
		})
	}
}

func TestListingPackageOwnersSkipsAnAgentThatIsNotInstalled(t *testing.T) {
	d := listingFixture()
	m := Machine{Components: []string{"codex", "pi-pkg"}}
	got := strings.Join(d.PackageOwners(m, d.Components["pi-pkg"]), ",")
	if got != "" {
		t.Fatalf("PackageOwners = %q, want no owner", got)
	}
}

func TestListingPackagesOfAgent(t *testing.T) {
	d := listingFixture()
	m := Machine{Components: []string{"pi", "codex", "magpie", "pi-pkg", "all-pkg"}}

	tests := []struct {
		name  string
		agent string
		want  string
	}{
		{name: "pi owns its own package and the shared one", agent: "pi", want: "all-pkg,pi-pkg"},
		{name: "codex owns only the shared one", agent: "codex", want: "all-pkg"},
		{name: "an install owns nothing", agent: "magpie", want: ""},
		{name: "an agent that is not here owns nothing", agent: "ghost", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(d.PackagesOfAgent(m, tt.agent), ",")
			if got != tt.want {
				t.Fatalf("PackagesOfAgent(%s) = %q, want %q", tt.agent, got, tt.want)
			}
		})
	}
}
