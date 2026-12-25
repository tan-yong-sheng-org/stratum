package config

import (
	"strings"
	"testing"
)

func TestSyncDestinationResolvesAgainstAgentContract(t *testing.T) {
	d := &Doc{Components: map[string]*Component{
		"pi": {Name: "pi", Agent: &AgentContract{SkillsDir: "~/.pi/agent/skills"}},
	}}
	c := &Component{Name: "skills", Destination: "{target.skills_dir}/team"}

	path, missing, err := d.SyncDestination(c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if missing != "" {
		t.Fatalf("agent declares skills_dir, got missing %q", missing)
	}
	if path != "~/.pi/agent/skills/team" {
		t.Fatalf("got %q", path)
	}
}

func TestSyncDestinationReportsFieldTheAgentDoesNotDeclare(t *testing.T) {
	d := &Doc{Components: map[string]*Component{
		"codex": {Name: "codex", Agent: &AgentContract{ConfigDir: "~/.codex"}},
	}}
	c := &Component{Name: "skills", Destination: "{target.skills_dir}"}

	path, missing, err := d.SyncDestination(c, "codex")
	if err != nil {
		t.Fatalf("an agent without skills_dir is a fact, not an error: %v", err)
	}
	if path != "" {
		t.Fatalf("got path %q", path)
	}
	if missing != "skills_dir" {
		t.Fatalf("got missing %q, want skills_dir", missing)
	}
}

func TestSyncDestinationKeepsUnknownFieldLoud(t *testing.T) {
	d := &Doc{Components: map[string]*Component{
		"pi": {Name: "pi", Agent: &AgentContract{SkillsDir: "~/.pi/agent/skills"}},
	}}
	c := &Component{Name: "skills", Destination: "{target.bogus}"}

	_, _, err := d.SyncDestination(c, "pi")
	if err == nil || !strings.Contains(err.Error(), "unknown target field") {
		t.Fatalf("got %v, want an unknown target field error", err)
	}
}

func TestSyncDestinationRejectsAFileAsDestination(t *testing.T) {
	d := &Doc{Components: map[string]*Component{
		"pi": {Name: "pi", Agent: &AgentContract{ConfigPath: "~/.pi/config.toml"}},
	}}
	c := &Component{Name: "cfg", Destination: "{target.config_path}"}

	_, _, err := d.SyncDestination(c, "pi")
	if err == nil || !strings.Contains(err.Error(), "must be a directory") {
		t.Fatalf("got %v, want a directory error", err)
	}
}
