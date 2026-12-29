package webui

// The checks for the machine page: the plan, the checks and the next step,
// and the difference between a machine that is gone and one that did not
// answer.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/status"
)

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
