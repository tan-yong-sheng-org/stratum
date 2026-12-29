package webui

// The checks for the fleet endpoints: they answer with a proposal, and
// asking for one changes nothing on disk.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// TestFleetEndpointsProposeAndWriteNothing pins that the two guided edits
// answer with a proposal and leave the file on disk exactly as it was.
func TestFleetEndpointsProposeAndWriteNothing(t *testing.T) {
	ts, token, dir := newConfigTest(t)
	before := fleetText(t, dir)

	status, body := postConfig(t, ts, token, "/api/fleet/machine", map[string]string{
		"name":   "new-box",
		"origin": "here",
		"agent":  "pi",
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/machine: got %d, want 200 (%v)", status, body)
	}
	assertProposal(t, body, []string{"stratum plan", "stratum apply new-box"})

	// dev-box is not the operator's own laptop, so the app needs the
	// confirm before the surface composes it. The confirm only opens the
	// proposal; nothing is written either way.
	status, body = postConfig(t, ts, token, "/api/fleet/app", map[string]any{
		"machine":   "dev-box",
		"component": "orca",
		"confirm":   true,
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/app: got %d, want 200 (%v)", status, body)
	}
	assertProposal(t, body, []string{"stratum plan", "stratum apply dev-box"})

	after := fleetText(t, dir)
	if after != before {
		t.Fatal("the file on disk changed while the operator was only reading it")
	}
}

// assertProposal checks the shape of a proposal: the fields it carries, and
// the commands it says to run.
func assertProposal(t *testing.T, body map[string]any, commands []string) {
	t.Helper()

	for _, field := range []string{"ok", "note", "text", "hash", "diff", "problems", "commands", "warning"} {
		if _, ok := body[field]; !ok {
			t.Fatalf("the answer has no %s field: %v", field, body)
		}
	}
	if ok, _ := body["ok"].(bool); !ok {
		t.Fatalf("the proposal does not pass the checks: %v", body["problems"])
	}
	if text, _ := body["text"].(string); !strings.Contains(text, "[machines.") {
		t.Fatalf("the proposal carries no composed text: %v", body["text"])
	}

	got, ok := body["commands"].([]any)
	if !ok {
		t.Fatalf("the proposal carries no commands: %v", body["commands"])
	}
	if len(got) != len(commands) {
		t.Fatalf("the proposal carries %d commands, want %d: %v", len(got), len(commands), got)
	}
	for i, want := range commands {
		if command, _ := got[i].(string); command != want {
			t.Fatalf("command %d is %q, want %q", i, command, want)
		}
	}
}

// TestFleetProposalFieldsAreNamed pins the names the page reads, so a
// rename cannot pass unnoticed.
func TestFleetProposalFieldsAreNamed(t *testing.T) {
	raw, err := json.Marshal(FleetProposal{})
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]any{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"ok", "note", "text", "hash", "diff", "problems", "commands", "warning"} {
		if _, ok := fields[field]; !ok {
			t.Fatalf("the proposal has no %s field: %s", field, raw)
		}
	}
}

// TestFleetMachineWarnsBeforeAMachineThatIsNotTheLaptop pins the guard on
// a machine that does not live on the operator's own laptop.
//
// A gateway or a secret must never land on a cloud VM. The surface cannot
// know whether the operator means it, so it warns and waits for a confirm.
// Nothing is composed, and nothing is written, until the confirm comes.
func TestFleetMachineWarnsBeforeAMachineThatIsNotTheLaptop(t *testing.T) {
	ts, token, dir := newConfigTest(t)
	before := fleetText(t, dir)

	status, body := postConfig(t, ts, token, "/api/fleet/machine", map[string]any{
		"name":   "new-box",
		"origin": "work",
		"agent":  "pi",
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/machine: got %d, want 200 (%v)", status, body)
	}
	if ok, _ := body["ok"].(bool); ok {
		t.Fatal("the machine was composed without a confirm")
	}
	warning, _ := body["warning"].(string)
	if warning == "" {
		t.Fatalf("the answer carries no warning: %v", body)
	}
	if text, _ := body["text"].(string); text != "" {
		t.Fatalf("the answer carries composed text before the confirm: %q", text)
	}
	if commands, _ := body["commands"].([]any); len(commands) != 0 {
		t.Fatalf("the answer carries commands before the confirm: %v", commands)
	}

	// The confirm composes the change.
	status, body = postConfig(t, ts, token, "/api/fleet/machine", map[string]any{
		"name":    "new-box",
		"origin":  "work",
		"agent":   "pi",
		"confirm": true,
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/machine with a confirm: got %d, want 200 (%v)", status, body)
	}
	assertProposal(t, body, []string{"stratum plan", "stratum apply new-box"})
	if warning, _ := body["warning"].(string); warning != "" {
		t.Fatalf("the confirmed answer still carries a warning: %q", warning)
	}

	after := fleetText(t, dir)
	if after != before {
		t.Fatal("the file on disk changed while the operator was only reading it")
	}
}

// TestFleetMachineOnTheLaptopNeedsNoConfirm pins that the operator's own
// machine is added without a warning: the local origin is the laptop, and
// nothing about it is out of the ordinary.
func TestFleetMachineOnTheLaptopNeedsNoConfirm(t *testing.T) {
	ts, token, _ := newConfigTest(t)

	status, body := postConfig(t, ts, token, "/api/fleet/machine", map[string]any{
		"name":   "new-box",
		"origin": "here",
		"agent":  "pi",
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/machine: got %d, want 200 (%v)", status, body)
	}
	assertProposal(t, body, []string{"stratum plan", "stratum apply new-box"})
	if warning, _ := body["warning"].(string); warning != "" {
		t.Fatalf("a machine on the laptop carries a warning: %q", warning)
	}
}

// TestFleetMachineWithAnUnknownOriginStillFails pins that an origin the
// fleet does not have is still a refusal and not a warning: a warning on
// top of it would hide the real problem.
func TestFleetMachineWithAnUnknownOriginStillFails(t *testing.T) {
	ts, token, _ := newConfigTest(t)

	status, body := postConfig(t, ts, token, "/api/fleet/machine", map[string]any{
		"name":   "new-box",
		"origin": "nowhere",
	})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("POST /api/fleet/machine: got %d, want 422 (%v)", status, body)
	}
}

// TestFleetAppWarnsBeforeAnAppOnAMachineThatIsNotTheLaptop pins the guard
// on an app that goes onto a machine which does not live on the operator's
// own laptop.
//
// The app form composes a change to the fleet config, and a change can
// carry a secret binding. A secret must never land on a cloud VM, so the
// app on a cloud machine asks first, exactly like the machine itself does.
// Nothing is composed, and nothing is written, until the confirm comes.
func TestFleetAppWarnsBeforeAnAppOnAMachineThatIsNotTheLaptop(t *testing.T) {
	ts, token, dir := newConfigTest(t)
	before := fleetText(t, dir)

	status, body := postConfig(t, ts, token, "/api/fleet/app", map[string]any{
		"machine":   "dev-box",
		"component": "codex",
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/app: got %d, want 200 (%v)", status, body)
	}
	if ok, _ := body["ok"].(bool); ok {
		t.Fatal("the app was composed without a confirm")
	}
	warning, _ := body["warning"].(string)
	if warning == "" {
		t.Fatalf("the answer carries no warning: %v", body)
	}
	if text, _ := body["text"].(string); text != "" {
		t.Fatalf("the answer carries composed text before the confirm: %q", text)
	}
	if commands, _ := body["commands"].([]any); len(commands) != 0 {
		t.Fatalf("the answer carries commands before the confirm: %v", commands)
	}
	if after := fleetText(t, dir); after != before {
		t.Fatal("the fleet config changed before the confirm")
	}

	// The confirm composes the change.
	status, body = postConfig(t, ts, token, "/api/fleet/app", map[string]any{
		"machine":   "dev-box",
		"component": "codex",
		"confirm":   true,
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/app with a confirm: got %d, want 200 (%v)", status, body)
	}
	if warning, _ := body["warning"].(string); warning != "" {
		t.Fatalf("the confirmed answer still carries a warning: %q", warning)
	}
	assertProposal(t, body, []string{"stratum plan", "stratum apply dev-box"})
	if after := fleetText(t, dir); after != before {
		t.Fatal("the fleet config changed while a proposal was made")
	}
}

// TestFleetAppOnTheLaptopNeedsNoConfirm pins that the guard is about where
// the machine lives, not about apps in general: an app on the operator's
// own laptop is composed straight away.
func TestFleetAppOnTheLaptopNeedsNoConfirm(t *testing.T) {
	ts, token, _ := newConfigTest(t)

	status, body := postConfig(t, ts, token, "/api/fleet/app", map[string]any{
		"machine":   "laptop",
		"component": "magpie",
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/fleet/app: got %d, want 200 (%v)", status, body)
	}
	if warning, _ := body["warning"].(string); warning != "" {
		t.Fatalf("an app on the laptop carries a warning: %q", warning)
	}
	assertProposal(t, body, []string{"stratum plan", "stratum apply laptop"})
}
