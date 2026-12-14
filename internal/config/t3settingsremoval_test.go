package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestSettingsConvergeUnsetGivesTheOperatorValueBack: the removal path
// takes back what stratum wrote and puts the operator's own value back.
func TestSettingsConvergeUnsetGivesTheOperatorValueBack(t *testing.T) {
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
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-fav" {
		t.Fatalf("the operator's value was not given back: %v\n%s", parsed, data)
	}
	// The record is gone with the value it named.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		t.Fatalf("the ownership record survived the removal: %v", err)
	}
}

// TestSettingsConvergeUnsetLeavesTheOperatorsOwnValue: a value the
// operator changed after stratum wrote it is NOT stratum's to take back.
func TestSettingsConvergeUnsetLeavesTheOperatorsOwnValue(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	// The operator edits the value.
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-edited"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-edited" {
		t.Fatalf("the operator's own value was taken back: %v\n%s", parsed, data)
	}
	// The record is kept, so a later removal can still try.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); err != nil {
		t.Fatalf("the ownership record was dropped: %v", err)
	}
}

// TestSettingsConvergeUnsetRemovesADeclaredSecretWithoutASecretsDir: a
// removal is not run with STRATUM_SECRETS_DIR - `stratum delete` builds
// the environment without it (internal/apply/delete.go adds only
// STRATUM_PURGE, unlike component.go). A removal does not use the
// declaration at all: it takes back what the sidecar records. So the
// removal must not resolve the secrets the declaration names, or it
// exits 5 before the removal is reached and every fleet setting
// declared with {secret = NAME} survives `stratum delete`.
func TestSettingsConvergeUnsetRemovesADeclaredSecretWithoutASecretsDir(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.Mkdir(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte("sekret"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	declared := `{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+declared,
		"STRATUM_SECRETS_DIR="+secretsDir)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	// The removal runs the way `stratum delete` runs it: the declaration
	// is still in the environment, but the secrets directory is not.
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+declared,
		"STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if _, ok := parsed["textGenerators"]; ok {
		t.Fatalf("the declared secret survived the removal: %v\n%s", parsed, data)
	}
}

// TestSettingsConvergeUnsetRemovesNothingWithoutARecord: with no record
// there is nothing of stratum's in the file, so nothing is removed.
func TestSettingsConvergeUnsetRemovesNothingWithoutARecord(t *testing.T) {
	parsed, _, output := runSettingsConvergeOwned(t,
		`{"favorites":["someone-elses"]}`,
		[]string{"STRATUM_COMPONENT_SETTINGS_UNSET=1"})
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "someone-elses" {
		t.Fatalf("a value with no record was removed: %v\n%s", parsed, output)
	}
}

// TestSettingsConvergeUnsetKeepsTheRecordForTheKeyItLeft: when the
// removal takes one key back and leaves another (the operator changed
// it), the record must keep the key that was left. Losing it means a
// later removal no longer knows that the value is the operator's, and
// the next install overwrites it as if stratum still owned it.
func TestSettingsConvergeUnsetKeepsTheRecordForTheKeyItLeft(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"],"defaultModelSelection":{"model":"gpt-5"}}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	// The operator edits one of the two keys.
	if err := os.WriteFile(settingsPath,
		[]byte(`{"favorites":["operator-edited"],"defaultModelSelection":{"model":"gpt-5"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	// The key stratum's value still held was taken back.
	if _, ok := parsed["defaultModelSelection"]; ok {
		t.Fatalf("the key stratum set was not removed: %v", parsed)
	}
	// The key the operator owns survived.
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-edited" {
		t.Fatalf("the operator's own value was taken back: %v", parsed)
	}
	// The record still names the key that was left.
	recordData, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record was dropped: %v", err)
	}
	var record map[string]any
	if err := json.Unmarshal(recordData, &record); err != nil {
		t.Fatal(err)
	}
	if _, ok := record["favorites"]; !ok {
		t.Fatalf("the record lost the key that was left: %v", record)
	}
	if _, ok := record["defaultModelSelection"]; ok {
		t.Fatalf("the record kept the key that was removed: %v", record)
	}
}

// TestSettingsConvergeUnsetKeepsTheRecordWhenTheSettingsWriteFails: the
// removal writes the settings file FIRST and clears the ownership record
// only after the rename succeeds.
//
// If the record went first and the settings write then failed, the
// settings would still hold the fleet key and the resolved secret while
// the record was already gone. The uninstall would report that the
// settings and the record were removed, and a later healthy converge
// would see the fleet value still in place, report "already converged"
// and never restore the record - so the ownership of that key was lost
// for good. The record has to survive a failed removal.
func TestSettingsConvergeUnsetKeepsTheRecordWhenTheSettingsWriteFails(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	recordPath := filepath.Join(dir, ".stratum-owned-settings")
	if _, err := os.Stat(recordPath); err != nil {
		t.Fatalf("the converge wrote no ownership record: %v", err)
	}

	// The settings rename fails. In the removal path the settings write
	// is the FIRST os.replace, so the stub fails that one; the ownership
	// record's own rename never runs.
	runner := filepath.Join(dir, "runner.py")
	stub := "import os,sys,runpy\n" +
		"_replace = os.replace\n" +
		"_calls = 0\n" +
		"def boom(*a, **kw):\n" +
		"    global _calls\n" +
		"    _calls += 1\n" +
		"    if _calls == 1:\n" +
		"        raise OSError(28, 'No space left on device')\n" +
		"    return _replace(*a, **kw)\n" +
		"os.replace = boom\n" +
		"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
		"runpy.run_path(sys.argv[0], run_name='__main__')\n"
	if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
		t.Fatal(err)
	}
	unset := exec.Command("python3", runner, pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err == nil {
		t.Fatalf("the removal should have failed:\n%s", out)
	}

	// The record must survive: it is what still names the fleet value
	// that is in the settings file.
	recordData, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("the ownership record was dropped by a failed removal: %v\n%s", err, out)
	}
	var record map[string]any
	if err := json.Unmarshal(recordData, &record); err != nil {
		t.Fatal(err)
	}
	if _, ok := record["favorites"]; !ok {
		t.Fatalf("the record lost the key the failed removal was taking back: %v", record)
	}
	// The settings still hold the fleet value, so a later converge can
	// still see it and take it back.
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "fleet-fav" {
		t.Fatalf("the failed removal changed the settings: %v\n%s", parsed, data)
	}
}
