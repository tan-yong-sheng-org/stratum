package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runSettingsConvergeOwned runs settings-converge.py against a settings
// file in a directory the test owns, and returns the settings, the
// output and the sidecar the script wrote.
func runSettingsConvergeOwned(t *testing.T, initial string, env []string) (map[string]any, map[string]any, string) {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), env...)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("settings-converge.py failed: %v\n%s", runErr, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v\n%s", err, data)
	}
	record := map[string]any{}
	ownedData, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err == nil {
		if err := json.Unmarshal(ownedData, &record); err != nil {
			t.Fatalf("the ownership record is not valid JSON: %v\n%s", err, ownedData)
		}
	}
	return parsed, record, string(out)
}

// TestSettingsConvergeTheOwnershipRecordHoldsNoCredential: an owned
// value can be a credential. The settings file already holds the
// resolved token, so a record holding it too would put a SECOND copy of
// the credential on disk - in a file whose job is to sit next to the
// settings and be read by whoever can read them.
//
// The record only has to answer one question: is the value in
// settings.json still the value stratum wrote? A digest answers that
// without keeping the value, so the record must not contain the token.
func TestSettingsConvergeTheOwnershipRecordHoldsNoCredential(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.Mkdir(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	const token = "sk-SIDE-CAR-MUST-NOT-HOLD-THIS"
	if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte(token), 0o600); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`,
		"STRATUM_SECRETS_DIR="+secretsDir)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("settings-converge.py failed: %v\n%s", runErr, out)
	}
	// The settings file does hold the token: that is the point of the
	// converge, and the file is the operator's own file.
	settings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settings), token) {
		t.Fatalf("the settings file does not hold the token: %s", settings)
	}
	// The record must not.
	record, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record is missing: %v", err)
	}
	if strings.Contains(string(record), token) {
		t.Fatalf("the ownership record holds the credential in clear:\n%s", record)
	}
}

// TestSettingsConvergeRecordsWhatItWrote: converging overwrites the
// operator's value for a fleet-owned key. Without a record of what
// stratum wrote, nothing can tell that value from one the operator set,
// and a later removal cannot know what is safe to take back.
func TestSettingsConvergeRecordsWhatItWrote(t *testing.T) {
	_, record, output := runSettingsConvergeOwned(t,
		`{"favorites":["operator-fav"]}`,
		[]string{`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`})
	if len(record) == 0 {
		t.Fatalf("nothing was recorded: %s", output)
	}
	entry, ok := record["favorites"].(map[string]any)
	if !ok {
		t.Fatalf("favorites was not recorded: %v", record)
	}
	if entry["written"] == nil {
		t.Fatalf("the value stratum wrote was not recorded: %v", entry)
	}
	// The operator's value before stratum's first write is what a later
	// removal has to put back.
	previous, ok := entry["previous"].([]any)
	if !ok || len(previous) != 1 || previous[0] != "operator-fav" {
		t.Fatalf("the operator's value was not recorded: %v", entry)
	}
}

// TestSettingsConvergeKeepsTheOriginalOperatorValue: a SECOND converge
// must not overwrite the record of the operator's original value with
// the fleet value stratum itself wrote. The record names the value the
// operator had, so that a removal can give it back.
func TestSettingsConvergeKeepsTheOriginalOperatorValue(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-fav"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, declared := range []string{
		`{"favorites":["fleet-fav-1"]}`,
		`{"favorites":["fleet-fav-2"]}`,
	} {
		cmd := exec.Command("python3", pyPath, settingsPath)
		cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+declared)
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			t.Fatalf("settings-converge.py failed: %v\n%s", runErr, out)
		}
	}
	recordData, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record is missing: %v", err)
	}
	var record map[string]any
	if err := json.Unmarshal(recordData, &record); err != nil {
		t.Fatal(err)
	}
	entry, ok := record["favorites"].(map[string]any)
	if !ok {
		t.Fatalf("favorites was not recorded: %v", record)
	}
	previous, ok := entry["previous"].([]any)
	if !ok || len(previous) != 1 || previous[0] != "operator-fav" {
		t.Fatalf("the record was overwritten by a later converge: %v", entry)
	}
}
