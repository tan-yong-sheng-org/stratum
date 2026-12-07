package apply

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

func updateDoc() *config.Doc {
	return &config.Doc{
		Config: &config.Config{},
		Components: map[string]*config.Component{
			"magpie": {
				Name: "magpie", Kind: config.KindInstall,
				Install: "install.sh", Update: "update.sh",
			},
			"pi": {
				Name: "pi", Kind: config.KindAgent,
				Install: "install.sh", Update: "update.sh",
			},
			"pi-packages": {
				Name: "pi-packages", Kind: config.KindPackage,
				Install: "install.sh", Update: "update.sh",
			},
			"routing": {
				Name: "routing", Kind: config.KindConfigure,
				Program: "magpie", Install: "install.sh",
			},
			"dotfiles": {
				Name: "dotfiles", Kind: config.KindSync,
				Install: "install.sh",
			},
		},
	}
}

func updateSteps() []plan.Step {
	return []plan.Step{
		{Machine: "box", Kind: plan.KindComponent, Target: "magpie"},
		{Machine: "box", Kind: plan.KindComponent, Target: "pi"},
		{Machine: "box", Kind: plan.KindComponent, Target: "pi-packages"},
		{Machine: "box", Kind: plan.KindComponent, Target: "routing"},
		{Machine: "box", Kind: plan.KindComponent, Target: "dotfiles"},
	}
}

func TestUpdateCandidatesFiltersToUpdateCapable(t *testing.T) {
	d := updateDoc()
	comps, err := updateCandidates(d, updateSteps(), "")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range comps {
		names = append(names, c.Name)
	}
	// configure and sync have no update path, so they are skipped.
	want := []string{"magpie", "pi", "pi-packages"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Errorf("candidates = %v, want %v", names, want)
	}
}

func TestUpdateCandidatesHonorsComponentFilter(t *testing.T) {
	d := updateDoc()
	comps, err := updateCandidates(d, updateSteps(), "pi")
	if err != nil {
		t.Fatal(err)
	}
	if len(comps) != 1 || comps[0].Name != "pi" {
		t.Errorf("candidates = %v, want only pi", comps)
	}
}

func TestUpdateCandidatesSkipsConfigureAndSync(t *testing.T) {
	d := updateDoc()
	// Even if a configure/sync component declared update (which validation
	// forbids), the candidate filter would still include it - but the
	// updateComponent guard rejects it. Here we only check the filter does
	// not crash on them.
	comps, err := updateCandidates(d, []plan.Step{
		{Machine: "box", Kind: plan.KindComponent, Target: "routing"},
		{Machine: "box", Kind: plan.KindComponent, Target: "dotfiles"},
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(comps) != 0 {
		t.Errorf("candidates = %v, want none (no update field)", comps)
	}
}

func TestBuildUpdateScriptRunsUpdateNotInstall(t *testing.T) {
	c := &config.Component{
		Name: "magpie", Kind: config.KindInstall,
		Update: "update.sh", InstallVersion: "latest",
	}
	script := buildUpdateScript("/tmp/run/components/magpie", c, "/tmp/run/secrets")
	// The script cd's into compDir, then runs the relative update.sh with $1.
	if !strings.Contains(script, "cd '/tmp/run/components/magpie'") {
		t.Errorf("script does not cd into compDir:\n%s", script)
	}
	if !strings.Contains(script, "bash 'update.sh' 'latest'") {
		t.Errorf("script does not run update.sh with version:\n%s", script)
	}
	if strings.Contains(script, "install.sh") {
		t.Errorf("script mentions install.sh, want only update.sh:\n%s", script)
	}
	if !strings.Contains(script, "set -e") {
		t.Errorf("script missing set -e:\n%s", script)
	}
}

func TestBuildUpdateScriptOmitsVersionWhenEmpty(t *testing.T) {
	c := &config.Component{
		Name: "pi-packages", Kind: config.KindPackage,
		Update: "update.sh", // no install_version
	}
	script := buildUpdateScript("/tmp/run/components/pi-packages", c, "/tmp/run/secrets")
	if !strings.Contains(script, "bash 'update.sh'") {
		t.Errorf("script does not run update.sh:\n%s", script)
	}
	// No trailing version argument.
	if strings.Contains(script, "update.sh' '") {
		t.Errorf("script passes a version when none is set:\n%s", script)
	}
}
