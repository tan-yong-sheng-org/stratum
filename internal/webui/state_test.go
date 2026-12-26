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
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	for _, want := range []string{"one", "two", "three"} {
		if !strings.Contains(got, want) {
			t.Errorf("place should name %s: got %q", want, got)
		}
	}
}

// TestPlainProblemNamesTheProvider checks that an origin that did not
// answer reads as a sentence. Instance names are often plain English
// words, and an unquoted name reads as a broken sentence.
func TestPlainProblemNamesTheProvider(t *testing.T) {
	got := plainProblem(nil, "origin work: list output: list exited 2")
	want := "The origin 'work' did not answer"
	if got.Title != want {
		t.Errorf("title: got %q, want %q", got.Title, want)
	}
}

// TestPlainProblemExplainsTheExitCode checks that the body of a failed
// listing reads as a sentence. A raw "list exited 2" tells a first-time
// operator nothing about what stopped.
func TestPlainProblemExplainsTheExitCode(t *testing.T) {
	got := plainProblem(nil, "origin work: list exited 2")
	want := "Stratum asked that origin which machines it has, and the answer was an error (code 2)."
	if got.Body != want {
		t.Errorf("body: got %q, want %q", got.Body, want)
	}
}

// TestPlainNoteNamesTheOrigin checks that a raw status note is rewritten
// before it reaches the operator. The note names the internal origin key,
// which is not a word the operator uses.
func TestPlainNoteNamesTheOrigin(t *testing.T) {
	got, keep := plainNote("origin work could not be listed")
	want := "The origin 'work' did not answer, so this machine's state is unknown."
	if !keep {
		t.Fatal("the note should be kept")
	}
	if got != want {
		t.Errorf("note: got %q, want %q", got, want)
	}
	raw, keep := plainNote("something else entirely")
	if !keep || raw != "something else entirely" {
		t.Errorf("unrelated note should pass through: got %q", raw)
	}
}

// TestPlainNoteExplainsTheMachineNotes checks that the raw notes of the
// status layer reach the operator as sentences. A line of plumbing next to
// the Checks block reads as a second verdict on the same thing, and it
// contradicts the Checks when it does not.
func TestPlainNoteExplainsTheMachineNotes(t *testing.T) {
	cases := []struct {
		in, want string
		keep     bool
	}{
		{
			in:   "live: unreachable: origin exec exited 2",
			want: "Stratum asked its origin to check the machine, and the answer was an error (code 2).",
			keep: true,
		},
		{
			in:   "live skipped: no origin (ssh machines are not probed)",
			want: "Stratum did not check whether it is live: it is reached directly, so there is no origin to ask.",
			keep: true,
		},
		{
			in:   "agent pi missing: config.json",
			want: "The agent pi is not set up on this machine yet: config.json is missing.",
			keep: true,
		},
		{
			in:   "agent pi drift: config.json",
			want: "The agent pi does not match the rest of the fleet: config.json is different here.",
			keep: true,
		},
		{
			in:   "agent pi match: config.json",
			want: "",
			keep: false,
		},
	}
	for _, c := range cases {
		got, keep := plainNote(c.in)
		if keep != c.keep {
			t.Errorf("%q: kept %v, want %v", c.in, keep, c.keep)
			continue
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

// TestOriginLabelNamesTheInstance checks that a machine says where it lives
// the way the operator says it: by the account, not by the plugin type.
func TestOriginLabelNamesTheInstance(t *testing.T) {
	cases := []struct{ in, want string }{
		{"instabox/work", "origin 'work'"},
		{"ssh/personal", "origin 'personal' (another computer)"},
		{"local/here", "origin 'here' (this computer)"},
		{"none", "no origin"},
	}
	for _, c := range cases {
		got := originLabel(c.in)
		if !strings.Contains(got, c.want) {
			t.Errorf("originLabel(%q): got %q, want it to contain %q", c.in, got, c.want)
		}
	}
}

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

// TestStartFailureNamesTheMissingValue checks that a plugin error about a
// missing value reaches the operator as a sentence, not as a raw log line.
func TestStartFailureNamesTheMissingValue(t *testing.T) {
	got := startFailure(errors.New("[FAIL] INSTABOX_API_KEY is not set (auth.json origins.<instance>.api_key)"), nil, "")
	if !strings.Contains(got, "INSTABOX_API_KEY") {
		t.Errorf("should name the value: got %q", got)
	}
	if strings.Contains(got, "[FAIL]") || strings.Contains(got, "auth.json") {
		t.Errorf("should not show the raw plugin text: got %q", got)
	}
}

// --- The Apps screen and the machine page ---
//
// The brief's words: "Apps is ONE screen with views Apps, Setup, Code",
// "Packages appear under their target agent, not in the Apps list",
// "Per machine: plan, status, doctor", and "unreachable, missing,
// not_probed, probe failed look distinct, with a next step".

// appsFixture builds a kit with one agent, one install, one setting, one
// code source and one package that extends the agent.
func appsFixture() *config.Doc {
	return &config.Doc{
		Config: &config.Config{
			Origins: map[string]config.Origin{"here": {Type: "local"}},
			Machines: map[string]config.Machine{
				"laptop": {Origin: strPtr("here"), Components: []string{"pi", "vim", "shell-setup"}},
			},
		},
		Components: map[string]*config.Component{
			"pi":          {Name: "pi", Kind: config.KindAgent},
			"vim":         {Name: "vim", Kind: config.KindInstall},
			"shell-setup": {Name: "shell-setup", Kind: config.KindConfigure},
			"my-code":     {Name: "my-code", Kind: config.KindSync},
			"pi-packages": {Name: "pi-packages", Kind: config.KindPackage, Targets: "pi"},
		},
	}
}

// TestAppsPayloadSplitsIntoThreeViews checks that the Apps screen sorts
// the kit into its three views, and that a package hangs under the agent
// it extends instead of standing on its own.
func TestAppsPayloadSplitsIntoThreeViews(t *testing.T) {
	p := appsPayload(appsFixture())

	views := map[string]string{}
	for _, a := range p.Apps {
		views[a.Name] = a.View
	}
	want := map[string]string{
		"pi":          "apps",
		"vim":         "apps",
		"shell-setup": "setup",
		"my-code":     "code",
	}
	for name, w := range want {
		if views[name] != w {
			t.Errorf("view of %s: got %q, want %q", name, views[name], w)
		}
	}
	if v, ok := views["pi-packages"]; ok {
		t.Errorf("a package must not stand on its own in the Apps list, got view %q", v)
	}

	var pi *AppItem
	for i := range p.Apps {
		if p.Apps[i].Name == "pi" {
			pi = &p.Apps[i]
		}
	}
	if pi == nil {
		t.Fatal("the agent is missing from the Apps list")
	}
	if len(pi.Packages) != 1 {
		t.Fatalf("packages under the agent: got %d, want 1", len(pi.Packages))
	}
	if pi.Packages[0].Name != "pi-packages" {
		t.Errorf("package under the agent: got %q, want %q", pi.Packages[0].Name, "pi-packages")
	}
	if pi.Packages[0].View != "apps" {
		t.Errorf("view of the package: got %q, want %q", pi.Packages[0].View, "apps")
	}
	if pi.Packages[0].Target != "pi" {
		t.Errorf("the package must name the agent it extends: got %q, want %q", pi.Packages[0].Target, "pi")
	}
}

// TestAppItemShowsWhatItNeedsAndHowItRuns checks the two facts an App
// carries: what it needs, and whether it runs as a daemon.
func TestAppItemShowsWhatItNeedsAndHowItRuns(t *testing.T) {
	item := appItem(&config.Component{
		Name:     "magpie",
		Kind:     config.KindInstall,
		Requires: []string{"tailscale", "zebra"},
	}, nil)
	if len(item.Requires) != 2 || item.Requires[0] != "tailscale" || item.Requires[1] != "zebra" {
		t.Errorf("requires: got %v, want them sorted", item.Requires)
	}
	if item.Execution != "foreground" {
		t.Errorf("execution of a normal component: got %q, want %q", item.Execution, "foreground")
	}
	d := appItem(&config.Component{Name: "herdr-core", Kind: config.KindInstall, Daemon: true}, nil)
	if d.Execution != "daemon" {
		t.Errorf("execution of a daemon component: got %q, want %q", d.Execution, "daemon")
	}
}

// TestMachineNextTellsTheUnhealthyMachinesApart checks that the ways a
// machine can be unwell each get their own sentence, so the operator is
// never left guessing, and that a healthy machine still says what to do.
func TestMachineNextTellsTheUnhealthyMachinesApart(t *testing.T) {
	cases := []struct {
		name string
		d    MachineDetail
		want string
	}{
		{"gone", MachineDetail{MachineItem: MachineItem{Gone: true}}, "stratum apply"},
		{"unreachable", MachineDetail{MachineItem: MachineItem{Observed: status.ObservedUnreachable}}, "did not answer"},
		{"probe failed", MachineDetail{MachineItem: MachineItem{Observed: status.ObservedProbeFailed}}, "stratum doctor"},
		{"not probed", MachineDetail{MachineItem: MachineItem{Observed: status.ObservedNotProbed}}, "stratum status"},
		{"not installed", MachineDetail{MachineItem: MachineItem{State: string(status.StateMissing)}}, "stratum apply"},
		{"behind the config", MachineDetail{MachineItem: MachineItem{State: string(status.StateDrift)}}, "stratum plan"},
		{"in the way", MachineDetail{MachineItem: MachineItem{State: string(status.StateBlocked)}}, "stratum doctor"},
		{"ready", MachineDetail{MachineItem: MachineItem{State: string(status.StateOK), Observed: status.ObservedSeen}}, "Open a session"},
	}
	for _, c := range cases {
		got := machineNext(c.d)
		if !strings.Contains(got, c.want) {
			t.Errorf("next step for a %s machine: got %q, want it to mention %q", c.name, got, c.want)
		}
	}
}

// machineFixture writes a fleet with one local origin and one machine that
// carries an agent from the repo's kit, so the machine page has a plan to
// show. The kit is only read.
func machineFixture(t *testing.T) string {
	t.Helper()
	kit, err := filepath.Abs("../../config")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Setenv("STRATUM_KIT_DIR", kit)
	t.Setenv("STRATUM_USER_HOME", t.TempDir())
	files := map[string]string{
		"config.toml": `[kit]
version = 1

[origins.here]
type = "local"

[machines.laptop]
origin = "here"
components = ["pi"]
default_agent = "pi"
`,
		"auth.json": `{"origins":{}}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestMachinePageAnswersWithThePlanTheChecksAndTheNextStep checks that
// opening a machine answers all three things at once: what the fleet
// would do for it, what the checks said, and what to do next.
func TestMachinePageAnswersWithThePlanTheChecksAndTheNextStep(t *testing.T) {
	dir := machineFixture(t)
	s, err := New(dir, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// The address is set before the server starts serving, because the
	// Origin check reads it while a request is in flight.
	ts := httptest.NewUnstartedServer(s.Handler())
	t.Cleanup(ts.Close)
	s.addr = ts.Listener.Addr().String()
	ts.Start()

	resp := get(t, ts, "/api/machines/laptop", map[string]string{"Authorization": "Bearer " + s.token})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/machines/laptop: got %d, want 200", resp.StatusCode)
	}
	var detail MachineDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	if len(detail.Plan) == 0 {
		t.Error("the machine page must show the plan")
	}
	if len(detail.Doctor) == 0 {
		t.Error("the machine page must show the checks")
	}
	if detail.Next == "" {
		t.Error("the machine page must say what to do next")
	}
}
