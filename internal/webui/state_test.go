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
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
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

// TestReachKeepsGoneApartFromNoAnswer checks the distinction issue #130
// asks for: a machine the provider no longer lists is not the same as a
// provider that did not answer. The two must never merge into one word.
func TestReachKeepsGoneApartFromNoAnswer(t *testing.T) {
	gone := status.MachineRow{
		Name:   "build-runner",
		Origin: "instabox",
		State:  status.StateMissing,
		Remote: "missing",
	}
	quiet := status.MachineRow{
		Name:   "dev-box",
		Origin: "instabox",
		State:  status.StateOK,
		Remote: "unknown",
		Notes:  []string{"origin instabox could not be listed"},
	}

	if got := reachOf(gone); got != "gone" {
		t.Errorf("reach of a missing machine: got %q, want %q", got, "gone")
	}
	if got := reachOf(quiet); got != "no_answer" {
		t.Errorf("reach of an unlisted origin: got %q, want %q", got, "no_answer")
	}

	// The surface must carry the same split: a machine that is gone is
	// flagged, a provider that stayed quiet is not.
	if item := machineItem(gone, 0); !item.Gone {
		t.Errorf("gone machine: Gone is false, want true")
	}
	if item := machineItem(quiet, 0); item.Gone {
		t.Errorf("unlisted origin: Gone is true, want false")
	}
}

// TestNextActionTellsGoneApartFromQuietOrigin checks that the one thing to
// do next differs for a machine that is gone and for an origin that did not
// answer. A quiet provider is not a missing machine, so the operator is
// not told to remove or restore the machine.
func TestNextActionTellsGoneApartFromQuietOrigin(t *testing.T) {
	doc := &config.Doc{Config: &config.Config{
		Origins:  map[string]config.Origin{"instabox": {Type: "ssh"}},
		Machines: map[string]config.Machine{"build-runner": {Origin: strPtr("instabox")}},
	}}

	gone := &status.Report{Machines: []status.MachineRow{{
		Name:   "build-runner",
		Origin: "instabox",
		State:  status.StateMissing,
		Remote: "missing",
	}}}
	quiet := &status.Report{Machines: []status.MachineRow{{
		Name:   "build-runner",
		Origin: "instabox",
		State:  status.StateOK,
		Remote: "unknown",
		Notes:  []string{"origin instabox could not be listed"},
	}}}

	if got := nextAction(doc, gone, nil).Title; got != "build-runner is gone" {
		t.Errorf("next action for a missing machine: got %q, want %q", got, "build-runner is gone")
	}
	// The origin only answered badly, so the machine is not gone and the
	// next action is not about restoring or removing it.
	got := nextAction(doc, quiet, nil).Title
	if got == "build-runner is gone" {
		t.Errorf("next action for a quiet origin: got %q, want anything else", got)
	}
}

// strPtr is a pointer to a string, for the config structs that take one.
func strPtr(s string) *string { return &s }

// TestSecretPlacesNamesOnePlaceOnce checks that secrets which share a
// place are named together under it. The operator should not read the same
// file name once per secret.
func TestSecretPlacesNamesOnePlaceOnce(t *testing.T) {
	doc := &config.Doc{
		Dir:    "/tmp/fleet",
		Config: &config.Config{Secrets: map[string]config.Secret{}},
	}
	got := secretPlaces(doc, []string{"one", "two", "three"})
	if strings.Count(got, "/tmp/fleet") != 1 {
		t.Errorf("place should be named once: got %q", got)
	}
	for _, want := range []string{"secrets.one", "secrets.two", "secrets.three"} {
		if !strings.Contains(got, want) {
			t.Errorf("place should name %s: got %q", want, got)
		}
	}
}

// TestPlainProblemNamesTheProvider checks that a provider that did not
// answer reads as a sentence. Instance names are often plain English
// words, and an unquoted name reads as a broken sentence.
func TestPlainProblemNamesTheProvider(t *testing.T) {
	got := plainProblem("origin work: list output: list exited 2")
	want := "The hosting provider 'work' did not answer"
	if got.Title != want {
		t.Errorf("title: got %q, want %q", got.Title, want)
	}
}

// TestPlainProblemExplainsTheExitCode checks that the body of a failed
// listing reads as a sentence. A raw "list exited 2" tells a first-time
// operator nothing about what stopped.
func TestPlainProblemExplainsTheExitCode(t *testing.T) {
	got := plainProblem("origin work: list exited 2")
	want := "Its list command stopped with exit code 2."
	if got.Body != want {
		t.Errorf("body: got %q, want %q", got.Body, want)
	}
}
