package config

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These tests cover the ownership record's edge cases: a value the
// operator set to null, a record whose keys are all gone, a record that
// cannot be read, and a settings file that already holds a credential
// but is readable by everyone.

func t3RecordFixture(t *testing.T, settings string) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, settingsPath, pyPath
}

func t3RecordRun(t *testing.T, pyPath, settingsPath string, env ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), env...)
	out, runErr := cmd.CombinedOutput()
	code := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			t.Fatalf("script did not exit normally: %v\n%s", runErr, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

// An operator's value that was EXPLICITLY null must come back as null,
// not be dropped: the key was there, and dropping it is not the same
// thing as putting the operator's value back.
func TestSettingsConvergeUnsetRestoresAnExplicitNull(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{"favorites":null}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}

	out, code = t3RecordRun(t, pyPath, settingsPath, "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	if code != 0 {
		t.Fatalf("the removal failed with exit %d: %s", code, out)
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	value, present := parsed["favorites"]
	if !present {
		t.Fatalf("the operator's null was dropped instead of restored: %s", data)
	}
	if value != nil {
		t.Fatalf("the operator's null came back as %v: %s", value, data)
	}
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		t.Fatalf("the ownership record survived the removal: %v", err)
	}
}

// A record whose keys are all gone from settings.json names nothing
// that is still there. Keeping it makes the uninstaller report on every
// later run that stratum still owns a setting that does not exist.
func TestSettingsConvergeUnsetClearsARecordWhoseKeysAreGone(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{"favorites":["operator-fav"]}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}
	recordPath := filepath.Join(dir, ".stratum-owned-settings")
	if _, err := os.Stat(recordPath); err != nil {
		t.Fatalf("the ownership record was not written: %v", err)
	}
	// The operator removes the key themselves.
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, code = t3RecordRun(t, pyPath, settingsPath, "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	if code != 0 {
		t.Fatalf("the removal failed with exit %d: %s", code, out)
	}
	if _, err := os.Stat(recordPath); !os.IsNotExist(err) {
		t.Fatalf("the ownership record survived a removal whose keys were all gone: %v", err)
	}
	if !strings.Contains(out, "nothing of stratum's is in settings.json") {
		t.Fatalf("the removal did not report the empty state: %s", out)
	}
}

// A record that EXISTS but cannot be parsed must not be treated as "no
// record". Doing so seeds the operator's value with the fleet value the
// converge just found, so a later removal gives the fleet value back -
// and an injected secret survives `stratum delete` while the run
// reports success.
func TestSettingsConvergeRefusesACorruptOwnershipRecord(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)
	recordPath := filepath.Join(dir, ".stratum-owned-settings")
	if err := os.WriteFile(recordPath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 10 {
		t.Fatalf("exit %d, want 10 for a corrupt ownership record: %s", code, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{}` {
		t.Fatalf("the settings were changed despite the corrupt record: %s", data)
	}
}

// The same rule for a record that is a JSON value but not a table.
func TestSettingsConvergeRefusesAnOwnershipRecordThatIsNotATable(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t, `{}`)
	if err := os.WriteFile(filepath.Join(dir, ".stratum-owned-settings"), []byte(`["a"]`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 10 {
		t.Fatalf("exit %d, want 10 for an ownership record that is not a table: %s", code, out)
	}
}

// A settings file that already holds a credential must not stay
// readable by everyone, even when this run has nothing to write.
func TestSettingsConvergeTightensTheModeOfAnAlreadyConvergedSecret(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t,
		`{"textGenerators":{"a":{"apiKey":"sk-secret","label":"a"}}}`)
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte("sk-secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Make sure the file is readable by everyone.
	if err := os.Chmod(settingsPath, 0o644); err != nil {
		t.Fatal(err)
	}

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"textGenerators":{"a":{"apiKey":{"secret":"tok"},"label":"a"}}}`,
		"STRATUM_SECRETS_DIR="+secretsDir)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}
	if !strings.Contains(out, "already converged") {
		t.Fatalf("the converge was expected to report an already converged file: %s", out)
	}

	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 {
		t.Fatalf("the settings file that holds a credential is still readable by everyone: mode %04o", mode)
	}
}

// An operator who edits an owned key AFTER stratum wrote it owns that
// key. A later converge must not overwrite the operator's value: doing
// so destroys it with no failure anywhere, and the record - which still
// names the operator's ORIGINAL value - makes the next removal give
// THAT value back, so the value the operator chose is lost for good.
func TestSettingsConvergeKeepsTheValueTheOperatorChoseAfterStratumWrote(t *testing.T) {
	_, settingsPath, pyPath := t3RecordFixture(t, `{"favorites":["operator-first"]}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}
	// The operator takes the key over.
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-second"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, code = t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the second converge failed with exit %d: %s", code, out)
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
	if !ok || len(fav) != 1 || fav[0] != "operator-second" {
		t.Fatalf("the operator's value was overwritten: %s", data)
	}

	// And the removal gives the operator's value back - the one they
	// chose last, not the one from before stratum's first write.
	out, code = t3RecordRun(t, pyPath, settingsPath, "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	if code != 0 {
		t.Fatalf("the removal failed with exit %d: %s", code, out)
	}
	data, err = os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok = parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-second" {
		t.Fatalf("the removal did not give the operator's value back: %s", data)
	}
}

// An operator who had NO value for a key stratum wrote, and then set
// one, owns that key too. The removal must leave it alone.
func TestSettingsConvergeKeepsAValueTheOperatorAddedAfterStratumWrote(t *testing.T) {
	_, settingsPath, pyPath := t3RecordFixture(t, `{}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the converge failed with exit %d: %s", code, out)
	}
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-added"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, code = t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if code != 0 {
		t.Fatalf("the second converge failed with exit %d: %s", code, out)
	}
	out, code = t3RecordRun(t, pyPath, settingsPath, "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	if code != 0 {
		t.Fatalf("the removal failed with exit %d: %s", code, out)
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
	if !ok || len(fav) != 1 || fav[0] != "operator-added" {
		t.Fatalf("the value the operator added was taken back: %s", data)
	}
}
