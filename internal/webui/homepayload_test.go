package webui

// The checks for the Home screen: one clear next action, and nothing said
// twice.

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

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

// TestHomeSaysTheNextActionOnlyOnce checks that the first screen does not
// say the same thing twice: the next action and the list of things that
// need attention must not carry the same title.
func TestHomeSaysTheNextActionOnlyOnce(t *testing.T) {
	doc := &config.Doc{Config: &config.Config{
		Origins:  map[string]config.Origin{"instabox": {Type: "ssh"}},
		Machines: map[string]config.Machine{"build-runner": {Origin: strPtr("instabox")}},
	}}
	inv := &status.Report{
		Machines: []status.MachineRow{{
			Name:   "build-runner",
			Origin: "instabox",
			State:  status.StateMissing,
			Remote: "missing",
		}},
		Problems: []string{"machine build-runner is missing on origin instabox"},
	}

	home := homePayload(doc, inv, nil)
	for _, issue := range home.Issues {
		if issue.Title == home.Next.Title {
			t.Errorf("issue %q repeats the next action", issue.Title)
		}
	}
}
