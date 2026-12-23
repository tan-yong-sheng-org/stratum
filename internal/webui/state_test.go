package webui

// The Sessions screen tells a first-time operator what each kind of
// session gives them, and starts a session on a machine that answers.
// These checks pin both.
//
// Module under test: internal/webui (sessionsPayload in state.go).
// Existing test files for it: internal/webui/webui_test.go (HTTP and
// WebSocket refusals and the session lifecycle), internal/webui/agent_test.go
// (the agent turn). Neither covers the Sessions payload, so this file is
// new.
//
// The brief's words: "four screens Home, Apps, Machines, Sessions following
// prototype v2; a first-time user sees one clear next action, with real
// empty, loading and error states" and "always show who has control
// (agent or operator), the machine, and time left for ephemeral sessions".

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// docWith builds a fleet document with one local machine and one remote
// machine, so the preferred machine can be told apart from the first name
// in the list.
func docWith() *config.Doc {
	local := "here"
	remote := "there"
	return &config.Doc{
		Config: &config.Config{
			Origins: map[string]config.Origin{
				"here":  {Type: "local"},
				"there": {Type: "ssh"},
			},
			Machines: map[string]config.Machine{
				"a-remote": {Origin: &remote},
				"laptop":   {Origin: &local},
			},
		},
	}
}

// TestSessionsPayloadDescribesEveryKind checks that every kind gets a line
// saying what the operator gets, so no kind is a bare label.
func TestSessionsPayloadDescribesEveryKind(t *testing.T) {
	p := sessionsPayload(docWith(), nil)
	if len(p.Kinds) != 4 {
		t.Fatalf("kinds: got %d, want 4", len(p.Kinds))
	}
	for _, k := range p.Kinds {
		if k.Describe == "" {
			t.Errorf("kind %s: no describe", k.Kind)
		}
		switch k.Kind {
		case KindBrowser, KindDevice:
			if k.Available {
				t.Errorf("kind %s: available, want not available", k.Kind)
			}
			if k.Note == "" {
				t.Errorf("kind %s: no note", k.Kind)
			}
		default:
			if !k.Available {
				t.Errorf("kind %s: not available, want available", k.Kind)
			}
		}
	}
}

// TestSessionsPayloadPrefersTheMachineOnThisComputer checks that a session
// starts on the local machine, not on a remote one that may not answer.
func TestSessionsPayloadPrefersTheMachineOnThisComputer(t *testing.T) {
	p := sessionsPayload(docWith(), nil)
	if p.Preferred != "laptop" {
		t.Errorf("preferred: got %q, want %q", p.Preferred, "laptop")
	}
	if len(p.Machines) != 2 {
		t.Fatalf("machines: got %d, want 2", len(p.Machines))
	}
}

// TestSessionsPayloadWithoutMachines checks that a fleet with no machine
// still answers, with nothing to start a session on.
func TestSessionsPayloadWithoutMachines(t *testing.T) {
	doc := &config.Doc{Config: &config.Config{
		Origins:  map[string]config.Origin{},
		Machines: map[string]config.Machine{},
	}}
	p := sessionsPayload(doc, nil)
	if p.Preferred != "" {
		t.Errorf("preferred: got %q, want empty", p.Preferred)
	}
	if len(p.Machines) != 0 {
		t.Errorf("machines: got %d, want 0", len(p.Machines))
	}
	if len(p.Kinds) != 4 {
		t.Errorf("kinds: got %d, want 4", len(p.Kinds))
	}
}
