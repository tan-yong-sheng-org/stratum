package status

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// TestAgentConfigDriftEmpty verifies that an agent with no portable paths
// produces no findings.
func TestAgentConfigDriftEmpty(t *testing.T) {
	d := &config.Doc{
		Config: &config.Config{
			Machines: map[string]config.Machine{},
		},
		Components: map[string]*config.Component{},
	}
	r, err := CheckAgentConfigDrift(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Has() {
		t.Errorf("expected no findings, got %d", len(r.Findings))
	}
}

// TestAgentConfigDriftLines verifies the report renders correctly.
func TestAgentConfigDriftLines(t *testing.T) {
	r := &AgentConfigReport{
		Findings: []AgentConfigDrift{
			{Machine: "box", Agent: "pi", Path: "config.json", Hash: "abc", Reference: "abc", Match: true},
			{Machine: "box2", Agent: "pi", Path: "config.json", Hash: "def", Reference: "abc", Match: false},
		},
	}
	lines := r.Lines()
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0] == "" || lines[1] == "" {
		t.Error("empty line in output")
	}
}
