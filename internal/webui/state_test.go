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
	"encoding/json"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/status"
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
	p := sessionsPayload(docWith(), nil, nil)
	if len(p.Kinds) != 4 {
		t.Fatalf("kinds: got %d, want 4", len(p.Kinds))
	}
	for _, k := range p.Kinds {
		if k.Describe == "" {
			t.Errorf("kind %s: no describe", k.Kind)
		}
		switch k.Kind {
		case string(session.KindBrowser), string(session.KindDevice):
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

// browserDoc builds a fleet whose one machine carries the agent-device
// component, which is what a browser session runs.
func browserDoc() *config.Doc {
	origin := "here"
	return &config.Doc{
		Config: &config.Config{
			Origins: map[string]config.Origin{
				"here": {Type: "local"},
			},
			Machines: map[string]config.Machine{
				"laptop": {Origin: &origin, Components: []string{"pi", "agent-device"}},
			},
		},
	}
}

// kindOf finds one kind in the payload.
func kindOf(p SessionsPayload, kind string) KindInfo {
	for _, k := range p.Kinds {
		if k.Kind == kind {
			return k
		}
	}
	return KindInfo{}
}

// TestBrowserKindIsOfferedWhenAMachineCarriesTheComponent checks that the
// browser kind is offered as soon as one machine in the fleet carries the
// agent-device component.
func TestBrowserKindIsOfferedWhenAMachineCarriesTheComponent(t *testing.T) {
	k := kindOf(sessionsPayload(browserDoc(), nil, nil), string(session.KindBrowser))
	if !k.Available {
		t.Fatalf("browser kind: not available, want available (note %q)", k.Note)
	}
	if k.Note != "" {
		t.Errorf("browser kind: note %q, want empty", k.Note)
	}
}

// TestBrowserKindIsNotOfferedWhenTheOnlyMachineIsGone checks that a machine
// that is gone is not something to open, even when it declares the
// component: the session would fail for that reason too.
func TestBrowserKindIsNotOfferedWhenTheOnlyMachineIsGone(t *testing.T) {
	inv := &status.Report{Machines: []status.MachineRow{
		{Name: "laptop", State: status.StateMissing},
	}}
	k := kindOf(sessionsPayload(browserDoc(), inv, nil), string(session.KindBrowser))
	if k.Available {
		t.Fatal("browser kind: available, want not available")
	}
}

// TestBrowserNoteNamesTheNextStep checks that the note says what a browser
// session needs and what to do about it, instead of claiming that no browser
// can be driven. A machine can carry the binary without the fleet config
// declaring it, so "no browser can be driven" is not a fact the surface can
// state.
func TestBrowserNoteNamesTheNextStep(t *testing.T) {
	k := kindOf(sessionsPayload(docWith(), nil, nil), string(session.KindBrowser))
	if k.Available {
		t.Fatal("browser kind: available, want not available")
	}
	if !strings.Contains(k.Note, "agent-device") {
		t.Errorf("browser note %q: does not name the component the session needs", k.Note)
	}
	if !strings.Contains(k.Note, "fleet config") {
		t.Errorf("browser note %q: does not name where to change it", k.Note)
	}
	if strings.Contains(k.Note, "no browser can be driven") {
		t.Errorf("browser note %q: claims no browser can be driven", k.Note)
	}
}

// TestSessionsPayloadPrefersTheMachineOnThisComputer checks that a session
// starts on the local machine, not on a remote one that may not answer.
func TestSessionsPayloadPrefersTheMachineOnThisComputer(t *testing.T) {
	p := sessionsPayload(docWith(), nil, nil)
	if p.Preferred != "laptop" {
		t.Errorf("preferred: got %q, want %q", p.Preferred, "laptop")
	}
	if len(p.Machines) != 2 {
		t.Fatalf("machines: got %d, want 2", len(p.Machines))
	}
	for _, m := range p.Machines {
		if m.Name == "" {
			t.Errorf("machine with no name: %+v", m)
		}
	}
}

// TestSessionsPayloadWithoutMachines checks that a fleet with no machine
// still answers, with nothing to start a session on.
func TestSessionsPayloadWithoutMachines(t *testing.T) {
	doc := &config.Doc{Config: &config.Config{
		Origins:  map[string]config.Origin{},
		Machines: map[string]config.Machine{},
	}}
	p := sessionsPayload(doc, nil, nil)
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

// TestEmptyPayloadsAnswerWithEmptyLists checks that a fleet with nothing in
// it answers with empty lists, not with null. The page reads those lists by
// their length, so a null list breaks the screen that reads it. This is the
// empty fleet the operator sees on a first run.
func TestEmptyPayloadsAnswerWithEmptyLists(t *testing.T) {
	doc := &config.Doc{Config: &config.Config{
		Origins:  map[string]config.Origin{},
		Machines: map[string]config.Machine{},
	}}
	payloads := map[string]interface{}{
		"sessions": sessionsPayload(doc, nil, nil),
		"home":     homePayload(doc, nil, nil),
	}
	for name, payload := range payloads {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("%s payload: marshal: %v", name, err)
		}
		if strings.Contains(string(b), "null") {
			t.Errorf("%s payload %s: want no null in it, a null list breaks the page that reads it", name, b)
		}
	}
}

// strPtr is a pointer to a string, for the config structs that take one.
func strPtr(s string) *string { return &s }

// TestMachineReachFindsTheMachine checks that the session picker can say
// how well a machine answers, so the operator finds out before starting.
func TestMachineReachFindsTheMachine(t *testing.T) {
	inv := &status.Report{Machines: []status.MachineRow{
		{Name: "laptop", Remote: "local"},
		{Name: "build-runner", State: status.StateMissing, Remote: "missing"},
	}}
	if got := machineReach(inv, "laptop"); got != "local" {
		t.Errorf("reach of laptop: got %q, want %q", got, "local")
	}
	if got := machineReach(inv, "build-runner"); got != "gone" {
		t.Errorf("reach of build-runner: got %q, want %q", got, "gone")
	}
	if got := machineReach(nil, "laptop"); got != "unknown" {
		t.Errorf("reach without an inventory: got %q, want %q", got, "unknown")
	}
}
