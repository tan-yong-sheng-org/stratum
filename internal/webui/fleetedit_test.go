package webui

// The tests for the guided edits to the fleet config.
//
// The guided edits compose a change and write nothing. The operator saves
// the composed text through the config save path, which is the only path in
// the surface that writes a file. So the tests here check two things: that
// the composed text is right, and that asking for it changes nothing on
// disk.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// fleetFixture copies the repo's own fleet config into a scratch directory
// and changes it with the given function. The kit is only read.
func fleetFixture(t *testing.T, change func(string) string) string {
	t.Helper()
	dir := configFixture(t)
	if change == nil {
		return dir
	}
	path := filepath.Join(dir, configFileName)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(change(string(raw))), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// withoutComponents takes a machine's list of components and its default
// agent off it, so the file has a machine with neither.
func withoutComponents(machine string) func(string) string {
	return func(text string) string {
		lines := strings.Split(text, "\n")
		out := make([]string, 0, len(lines))
		inside := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			switch {
			case trimmed == "[machines."+machine+"]":
				inside = true
			case inside && strings.HasPrefix(trimmed, "["):
				inside = false
			case inside && (strings.HasPrefix(trimmed, "components") ||
				strings.HasPrefix(trimmed, "default_agent")):
				continue
			}
			out = append(out, line)
		}
		return strings.Join(out, "\n")
	}
}

// withoutItem takes one app off a machine's list of components and leaves
// the rest of the machine alone, so the file has a machine that does not
// have that app but does have a default agent.
func withoutItem(machine, item string) func(string) string {
	return func(text string) string {
		lines := strings.Split(text, "\n")
		head, end, ok := machineTable(lines, machine)
		if !ok {
			return text
		}
		idx := findKey(lines, head+1, end, "components")
		if idx < 0 {
			return text
		}
		line := lines[idx]
		open := strings.Index(line, "[")
		closing := strings.LastIndex(line, "]")
		if open < 0 || closing <= open {
			return text
		}
		kept := []string{}
		for _, it := range splitItems(line[open+1 : closing]) {
			if strings.Trim(strings.TrimSpace(it), "\"") == item {
				continue
			}
			kept = append(kept, it)
		}
		lines[idx] = line[:open+1] + strings.Join(kept, ", ") + line[closing:]
		return strings.Join(lines, "\n")
	}
}

// fleetDoc loads the fleet config of a scratch directory.
func fleetDoc(t *testing.T, dir string) *config.Doc {
	t.Helper()
	doc, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	return doc
}

// fleetText reads the fleet config of a scratch directory.
func fleetText(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, configFileName))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// tableBody returns the lines of the named table: its header and its own
// keys, up to the blank line or the next table that follows it. It reads
// the table as the file has it, so a test does not have to copy the file's
// content into its expectation.
func tableBody(text, name string) string {
	lines := strings.Split(text, "\n")
	want := "[" + name + "]"
	for i, line := range lines {
		if strings.TrimSpace(line) != want {
			continue
		}
		out := []string{line}
		for _, next := range lines[i+1:] {
			trimmed := strings.TrimSpace(next)
			if trimmed == "" || strings.HasPrefix(trimmed, "[") {
				break
			}
			out = append(out, next)
		}
		return strings.Join(out, "\n")
	}
	return ""
}

// TestComposeMachinePutsTheNewTableAtTheEndOfTheMachinesSection pins where
// the new table lands: after the last machine's own keys, and before the
// table that follows the machines.
func TestComposeMachinePutsTheNewTableAtTheEndOfTheMachinesSection(t *testing.T) {
	dir := fleetFixture(t, nil)
	base := fleetText(t, dir)

	edit, err := composeMachine(base, fleetDoc(t, dir), machineRequest{
		Name:   "new-box",
		Origin: "work",
	})
	if err != nil {
		t.Fatalf("composeMachine: %v", err)
	}

	// The laptop's table as the file has it, and what follows it. The new
	// table goes between the two.
	laptop := tableBody(base, "machines.laptop")
	if laptop == "" {
		t.Fatal("the fixture has no laptop table")
	}
	at := strings.Index(base, laptop)
	if at < 0 {
		t.Fatal("the fixture has no laptop table")
	}
	tail := base[at+len(laptop):]

	want := laptop + "\n\n" +
		"[machines.new-box]\n" +
		"origin = \"work\"" +
		tail
	if !strings.Contains(edit.Text, want) {
		t.Fatalf("the new table is not at the end of the machines section:\n%s", edit.Text)
	}
	if strings.Count(edit.Text, "[machines.new-box]") != 1 {
		t.Fatal("the new table is in the file more than once")
	}
}

// TestComposeMachineKeepsTheFileShape pins that the file keeps its trailing
// newline and that nothing else in it moves.
func TestComposeMachineKeepsTheFileShape(t *testing.T) {
	dir := fleetFixture(t, nil)
	base := fleetText(t, dir)

	edit, err := composeMachine(base, fleetDoc(t, dir), machineRequest{
		Name:   "new-box",
		Origin: "work",
	})
	if err != nil {
		t.Fatalf("composeMachine: %v", err)
	}

	if !strings.HasSuffix(base, "\n") {
		t.Fatal("the fixture does not end with a newline")
	}
	if !strings.HasSuffix(edit.Text, "\n") {
		t.Fatal("the composed text lost the file's trailing newline")
	}
	// Everything the file held before is still there.
	for _, line := range []string{
		"[kit]",
		"[origins.work]",
		"[origins.here]",
		"[machines.dev-box]",
		"[machines.build-runner]",
		"[machines.laptop]",
		"[secrets.github-token]",
		"[secrets.gateway-key]",
	} {
		if !strings.Contains(edit.Text, line+"\n") {
			t.Fatalf("%s went missing from the composed text", line)
		}
	}
}

// TestComposeMachineWithAnAgentSetsTheDefaultAgent pins that an agent the
// operator picked becomes the machine's only component and its default
// agent.
func TestComposeMachineWithAnAgentSetsTheDefaultAgent(t *testing.T) {
	dir := fleetFixture(t, nil)

	edit, err := composeMachine(fleetText(t, dir), fleetDoc(t, dir), machineRequest{
		Name:   "new-box",
		Origin: "work",
		Agent:  "pi",
	})
	if err != nil {
		t.Fatalf("composeMachine: %v", err)
	}

	want := "[machines.new-box]\n" +
		"origin = \"work\"\n" +
		"components = [\"pi\"]\n" +
		"default_agent = \"pi\"\n"
	if !strings.Contains(edit.Text, want) {
		t.Fatalf("the machine table is not what was asked for:\n%s", edit.Text)
	}
	if !strings.Contains(edit.Note, "pi") {
		t.Fatalf("the note does not say which agent was picked: %s", edit.Note)
	}
}

// TestComposeMachineRejectsABadRequest pins the answers the operator gets
// for a request that cannot be made into a table.
func TestComposeMachineRejectsABadRequest(t *testing.T) {
	dir := fleetFixture(t, nil)
	doc := fleetDoc(t, dir)
	base := fleetText(t, dir)

	cases := []struct {
		name string
		req  machineRequest
		want string
	}{
		{
			name: "no name",
			req:  machineRequest{Origin: "work"},
			want: "give the machine a name",
		},
		{
			name: "a name with a dot",
			req:  machineRequest{Name: "new.box", Origin: "work"},
			want: "a machine name can use letters, digits, dashes and underscores only",
		},
		{
			name: "a name that differs from an existing machine only in case",
			req:  machineRequest{Name: "DEV-BOX", Origin: "work"},
			want: "this fleet already has a machine called dev-box",
		},
		{
			name: "no origin",
			req:  machineRequest{Name: "new-box"},
			want: "pick the origin the machine lives on",
		},
		{
			name: "an origin the fleet does not have",
			req:  machineRequest{Name: "new-box", Origin: "nowhere"},
			want: "this fleet has no origin called nowhere",
		},
		{
			name: "an app the kit does not have",
			req:  machineRequest{Name: "new-box", Origin: "work", Agent: "nope"},
			want: "this kit has no app called nope",
		},
		{
			name: "an app that is not an agent",
			req:  machineRequest{Name: "new-box", Origin: "work", Agent: "tailscale"},
			want: "tailscale is not an agent, so it cannot be a machine's default agent",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := composeMachine(base, doc, c.req)
			if err == nil {
				t.Fatal("the request was accepted")
			}
			if err.Error() != c.want {
				t.Fatalf("got %q, want %q", err.Error(), c.want)
			}
		})
	}
}

// TestComposeMachineTextPassesTheChecks pins that the text the operator
// would save passes the same checks as any other fleet config text.
func TestComposeMachineTextPassesTheChecks(t *testing.T) {
	dir := fleetFixture(t, nil)
	s, err := New(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	base := fleetText(t, dir)

	edit, err := composeMachine(base, fleetDoc(t, dir), machineRequest{
		Name:   "new-box",
		Origin: "work",
		Agent:  "pi",
	})
	if err != nil {
		t.Fatalf("composeMachine: %v", err)
	}

	check, cerr := s.checkConfigAgainst([]byte(base), edit.Text)
	if cerr != nil {
		t.Fatalf("the composed text could not be checked: %v", cerr)
	}
	if !check.OK {
		t.Fatalf("the composed text does not pass the checks: %v", check.Problems)
	}
	if len(check.Diff) == 0 {
		t.Fatal("the composed text shows no difference against the file")
	}
}

// TestComposeAppAddsToASingleLineList pins the change to a machine whose
// list of components is on one line.
func TestComposeAppAddsToASingleLineList(t *testing.T) {
	dir := fleetFixture(t, nil)

	edit, err := composeApp(fleetText(t, dir), fleetDoc(t, dir), appRequest{
		Machine:   "build-runner",
		Component: "orca",
	})
	if err != nil {
		t.Fatalf("composeApp: %v", err)
	}

	want := "components = [\"tailscale\", \"magpie\", \"magpie-agent-routing\", \"pi\", " +
		"\"codex\", \"t3\", \"t3-transport\", \"herdr-core\", \"orca\"]"
	if !strings.Contains(edit.Text, want) {
		t.Fatalf("the list was not changed as asked:\n%s", edit.Text)
	}
}

// TestComposeAppAddsToAMultiLineList pins the change to a machine whose
// list of components is on several lines.
func TestComposeAppAddsToAMultiLineList(t *testing.T) {
	dir := fleetFixture(t, nil)

	edit, err := composeApp(fleetText(t, dir), fleetDoc(t, dir), appRequest{
		Machine:   "dev-box",
		Component: "orca",
	})
	if err != nil {
		t.Fatalf("composeApp: %v", err)
	}

	want := "  \"agent-browser\",\n  \"orca\",\n]"
	if !strings.Contains(edit.Text, want) {
		t.Fatalf("the list was not changed as asked:\n%s", edit.Text)
	}
}

// TestComposeAppAddsTheComponentsKeyWhenTheMachineHasNone pins the change
// to a machine that has no list of components yet.
func TestComposeAppAddsTheComponentsKeyWhenTheMachineHasNone(t *testing.T) {
	dir := fleetFixture(t, withoutComponents("laptop"))

	edit, err := composeApp(fleetText(t, dir), fleetDoc(t, dir), appRequest{
		Machine:   "laptop",
		Component: "orca",
	})
	if err != nil {
		t.Fatalf("composeApp: %v", err)
	}

	want := "[machines.laptop]\n" +
		"components = [\"orca\"]\n" +
		"origin = \"here\"\n"
	if !strings.Contains(edit.Text, want) {
		t.Fatalf("the list was not added as asked:\n%s", edit.Text)
	}
}

// TestComposeAppSetsTheDefaultAgentOnlyForAnAgent pins that an agent the
// operator picked becomes the machine's default agent, and that an app that
// is not an agent leaves it alone.
func TestComposeAppSetsTheDefaultAgentOnlyForAnAgent(t *testing.T) {
	dir := fleetFixture(t, nil)

	edit, err := composeApp(fleetText(t, dir), fleetDoc(t, dir), appRequest{
		Machine:   "dev-box",
		Component: "codex",
	})
	if err != nil {
		t.Fatalf("composeApp: %v", err)
	}
	if !strings.Contains(edit.Text, "default_agent = \"codex\"") {
		t.Fatalf("the default agent was not set:\n%s", edit.Text)
	}
	if !strings.Contains(edit.Note, "default agent") {
		t.Fatalf("the note does not say the default agent changed: %s", edit.Note)
	}
}

// TestComposeAppLeavesAnExistingDefaultAgentAlone pins that a machine that
// already has a default agent keeps it.
func TestComposeAppLeavesAnExistingDefaultAgentAlone(t *testing.T) {
	dir := fleetFixture(t, withoutItem("laptop", "codex"))

	edit, err := composeApp(fleetText(t, dir), fleetDoc(t, dir), appRequest{
		Machine:   "laptop",
		Component: "codex",
	})
	if err != nil {
		t.Fatalf("composeApp: %v", err)
	}
	if !strings.Contains(edit.Text, "default_agent = \"pi\"") {
		t.Fatalf("the machine's default agent went missing:\n%s", edit.Text)
	}
	if strings.Contains(edit.Text, "default_agent = \"codex\"") {
		t.Fatalf("the default agent was changed:\n%s", edit.Text)
	}
	if !strings.Contains(edit.Note, "already has a default agent") {
		t.Fatalf("the note does not say the default agent stayed: %s", edit.Note)
	}
}

// TestComposeAppRejectsAnAppTheMachineAlreadyHas pins the answer for an app
// that is on the machine already.
func TestComposeAppRejectsAnAppTheMachineAlreadyHas(t *testing.T) {
	dir := fleetFixture(t, nil)
	doc := fleetDoc(t, dir)
	base := fleetText(t, dir)

	cases := []struct {
		name string
		req  appRequest
		want string
	}{
		{
			name: "no machine",
			req:  appRequest{Component: "orca"},
			want: "pick the machine to put the app on",
		},
		{
			name: "no app",
			req:  appRequest{Machine: "dev-box"},
			want: "pick the app to put on the machine",
		},
		{
			name: "an app the kit does not have",
			req:  appRequest{Machine: "dev-box", Component: "nope"},
			want: "this kit has no app called nope",
		},
		{
			name: "a machine the fleet does not have",
			req:  appRequest{Machine: "nowhere", Component: "orca"},
			want: "this fleet has no machine called nowhere. Add it first, or edit the config by hand.",
		},
		{
			name: "an app the machine already has",
			req:  appRequest{Machine: "dev-box", Component: "tailscale"},
			want: "that machine already has tailscale",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := composeApp(base, doc, c.req)
			if err == nil {
				t.Fatal("the request was accepted")
			}
			if err.Error() != c.want {
				t.Fatalf("got %q, want %q", err.Error(), c.want)
			}
		})
	}
}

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
