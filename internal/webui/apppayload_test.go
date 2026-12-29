package webui

// The checks for the Apps screen: the kit split into its three views, and
// what one component needs and how it runs.

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// --- The Apps screen and the machine page ---
//
// The brief's words: "Apps is ONE screen with views Apps, Setup, Code",
// "Packages appear under their target agent, not in the Apps list",
// "Per machine: plan, status, doctor", and "unreachable, missing,
// not_probed, probe failed look distinct, with a next step".

// appsFixture builds a kit with one agent, one install, one setting, one
// code source and one package that extends the agent.
func appsFixture() *config.Doc {
	return &config.Doc{
		Config: &config.Config{
			Origins: map[string]config.Origin{"here": {Type: "local"}},
			Machines: map[string]config.Machine{
				"laptop": {Origin: strPtr("here"), Components: []string{"pi", "vim", "shell-setup"}},
			},
		},
		Components: map[string]*config.Component{
			"pi":          {Name: "pi", Kind: config.KindAgent},
			"vim":         {Name: "vim", Kind: config.KindInstall},
			"shell-setup": {Name: "shell-setup", Kind: config.KindConfigure},
			"my-code":     {Name: "my-code", Kind: config.KindSync},
			"pi-packages": {Name: "pi-packages", Kind: config.KindPackage, Targets: "pi"},
		},
	}
}

// TestAppsPayloadSplitsIntoThreeViews checks that the Apps screen sorts
// the kit into its three views, and that a package hangs under the agent
// it extends instead of standing on its own.
func TestAppsPayloadSplitsIntoThreeViews(t *testing.T) {
	p := appsPayload(appsFixture())

	views := map[string]string{}
	for _, a := range p.Apps {
		views[a.Name] = a.View
	}
	want := map[string]string{
		"pi":          "apps",
		"vim":         "apps",
		"shell-setup": "setup",
		"my-code":     "code",
	}
	for name, w := range want {
		if views[name] != w {
			t.Errorf("view of %s: got %q, want %q", name, views[name], w)
		}
	}
	if v, ok := views["pi-packages"]; ok {
		t.Errorf("a package must not stand on its own in the Apps list, got view %q", v)
	}

	var pi *AppItem
	for i := range p.Apps {
		if p.Apps[i].Name == "pi" {
			pi = &p.Apps[i]
		}
	}
	if pi == nil {
		t.Fatal("the agent is missing from the Apps list")
	}
	if len(pi.Packages) != 1 {
		t.Fatalf("packages under the agent: got %d, want 1", len(pi.Packages))
	}
	if pi.Packages[0].Name != "pi-packages" {
		t.Errorf("package under the agent: got %q, want %q", pi.Packages[0].Name, "pi-packages")
	}
	if pi.Packages[0].View != "apps" {
		t.Errorf("view of the package: got %q, want %q", pi.Packages[0].View, "apps")
	}
	if pi.Packages[0].Target != "pi" {
		t.Errorf("the package must name the agent it extends: got %q, want %q", pi.Packages[0].Target, "pi")
	}
}

// TestAppItemShowsWhatItNeedsAndHowItRuns checks the two facts an App
// carries: what it needs, and whether it runs as a daemon.
func TestAppItemShowsWhatItNeedsAndHowItRuns(t *testing.T) {
	item := appItem(&config.Component{
		Name:     "magpie",
		Kind:     config.KindInstall,
		Requires: []string{"tailscale", "zebra"},
	}, nil)
	if len(item.Requires) != 2 || item.Requires[0] != "tailscale" || item.Requires[1] != "zebra" {
		t.Errorf("requires: got %v, want them sorted", item.Requires)
	}
	if item.Execution != "foreground" {
		t.Errorf("execution of a normal component: got %q, want %q", item.Execution, "foreground")
	}
	d := appItem(&config.Component{Name: "herdr-core", Kind: config.KindInstall, Daemon: true}, nil)
	if d.Execution != "daemon" {
		t.Errorf("execution of a daemon component: got %q, want %q", d.Execution, "daemon")
	}
}
