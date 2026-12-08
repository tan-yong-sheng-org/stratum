package status

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// agentHomeDoc builds a machine where T3 enables pi and a configure
// component acts on it. The fixture can vary whether pi has an isolated
// home.
func agentHomeDoc(isolated bool) *config.Doc {
	var clientHome string
	if isolated {
		clientHome = "/home/user/.t3/userdata/providers/pi/default"
	}
	return &config.Doc{
		Components: map[string]*config.Component{
			"pi": {
				Name: "pi", Kind: config.KindAgent,
				Agent: &config.AgentContract{
					CLI: "pi", ConfigDir: "~/.pi/agent", ClientHome: clientHome,
				},
			},
			"magpie-agent-routing": {
				Name: "magpie-agent-routing", Kind: config.KindConfigure,
				Config: map[string]any{"agents": []any{"*"}},
			},
			"t3": {Name: "t3", Kind: config.KindInstall,
				Config: map[string]any{"enable_providers": []any{"pi"}}},
		},
		Config: &config.Config{
			Machines: map[string]config.Machine{
				"box": {Components: []string{"pi", "magpie-agent-routing", "t3"}},
			},
		},
	}
}

func TestDoctorAgentHomesCheckReportsGap(t *testing.T) {
	d := agentHomeDoc(true)
	check, found := doctorAgentHomesCheck(d, []string{"box"})
	if !found {
		t.Fatal("doctorAgentHomesCheck found no check, want one for an isolated agent")
	}
	if check.State != StateDrift {
		t.Fatalf("check.State = %q, want drift", check.State)
	}
	if len(check.Details) != 1 || !strings.Contains(check.Details[0], "box") ||
		!strings.Contains(check.Details[0], "~/.pi/agent") ||
		!strings.Contains(check.Details[0], "/home/user/.t3/userdata/providers/pi/default") {
		t.Fatalf("check.Details = %v, want machine and both homes", check.Details)
	}
}

func TestDoctorAgentHomesCheckAbsentWhenHomeIsShared(t *testing.T) {
	d := agentHomeDoc(false)
	if _, found := doctorAgentHomesCheck(d, []string{"box"}); found {
		t.Fatal("doctorAgentHomesCheck reported a check for a shared T3 home")
	}
}
