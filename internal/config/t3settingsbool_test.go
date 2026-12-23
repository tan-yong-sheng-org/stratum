package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A declared boolean is not the same value as the integer it compares
// equal to. Python says True == 1, so a converge that compared with
// != read a key holding 1 as already converged when the declaration
// said true: it reported success and left the operator's 1 in place.
//
// The check is type-sensitive now, so the declared value is written.
func TestSettingsConvergeTreatsABooleanAsDifferentFromAnInteger(t *testing.T) {
	cases := []struct {
		name     string
		stored   string
		declared string
		want     string
	}{
		{"true against 1", "1", `{"favorites":true}`, "true"},
		{"false against 0", "0", `{"favorites":false}`, "false"},
		{"1 against true", "true", `{"favorites":1}`, "1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			settingsPath := filepath.Join(dir, "settings.json")
			if err := os.WriteFile(settingsPath, []byte(`{"favorites":`+tc.stored+`}`), 0o600); err != nil {
				t.Fatal(err)
			}

			pyPath := stageSettingsConverge(t, dir)
			cmd := exec.Command("python3", pyPath, settingsPath)
			cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+tc.declared)
			out, runErr := cmd.CombinedOutput()
			if runErr != nil {
				t.Fatalf("the converge failed: %v\n%s", runErr, out)
			}

			// The file on disk is read as RAW JSON, so the JSON
			// type is visible: "true" is a boolean and 1 is a
			// number, and a Go bool compared with a Go float64
			// would not tell them apart either.
			raw, err := os.ReadFile(settingsPath)
			if err != nil {
				t.Fatal(err)
			}
			var parsed map[string]json.RawMessage
			if err := json.Unmarshal(raw, &parsed); err != nil {
				t.Fatalf("settings.json is not valid JSON after convergence: %v\n%s", err, raw)
			}
			got, present := parsed["favorites"]
			if !present {
				t.Fatalf("the declared key was not written: %s", out)
			}
			if string(got) != tc.want {
				t.Fatalf("the converge left %s in place, but the declaration said %s: %s", got, tc.want, out)
			}
		})
	}
}

// A key that already holds the declared value is reported as already
// converged, and the file is left alone. This is the case the
// type-sensitive comparison must not break: the value is the same
// value, so there is nothing to write.
func TestSettingsConvergeLeavesAnAlreadyConvergedBooleanAlone(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":true}`), 0o600); err != nil {
		t.Fatal(err)
	}

	pyPath := stageSettingsConverge(t, dir)
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+`{"favorites":true}`)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("the converge failed: %v\n%s", runErr, out)
	}
	if !strings.Contains(string(out), "already converged") {
		t.Fatalf("the converge did not report the key as already converged: %s", out)
	}

	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"favorites":true}` {
		t.Fatalf("the already converged file was rewritten: %s", raw)
	}
}

// A deployment that declares no fleet settings is a no-op, and a no-op
// does not touch the operator's files.
//
// The run used to read the settings file and the ownership record
// anyway, so a malformed local settings.json failed the deployment with
// exit 8 and an unreadable ownership record failed it with exit 10 -
// even though the fleet had declared nothing and the deployment was
// supposed to change nothing at all.
func TestSettingsConvergeWithAnEmptyDeclarationTouchesNothing(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{"a malformed settings file", `{"broken":`},
		{"a settings file that is not a table", `["not", "a", "table"]`},
		{"an unreadable ownership record", `not json at all`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			settingsPath := filepath.Join(dir, "settings.json")
			if err := os.WriteFile(settingsPath, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".stratum-owned-settings"),
				[]byte(`not json at all`), 0o600); err != nil {
				t.Fatal(err)
			}

			pyPath := stageSettingsConverge(t, dir)
			cmd := exec.Command("python3", pyPath, settingsPath)
			cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+`{}`)
			out, runErr := cmd.CombinedOutput()
			if runErr != nil {
				t.Fatalf("an empty declaration failed the deployment: %v\n%s", runErr, out)
			}

			// And nothing was written.
			raw, err := os.ReadFile(settingsPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(raw) != tc.content {
				t.Fatalf("the empty declaration rewrote the settings file: %s", raw)
			}
		})
	}
}
