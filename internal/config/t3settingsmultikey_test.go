package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSettingsConvergeFailsCleanlyOnAnUnreadableSecret: a secret that is
// PRESENT but cannot be read must fail the way a missing secret fails,
// with a documented exit code and no traceback.
//
// A missing secret exits 5 with a message naming it. An unreadable one
// used to end in an uncaught OSError/UnicodeDecodeError and exit 1, so
// the caller could not tell "your secret is not there" from "your
// secret is there and something went wrong reading it".
func TestSettingsConvergeFailsCleanlyOnAnUnreadableSecret(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a mode-000 file, so the unreadable case cannot be staged")
	}
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	secretPath := filepath.Join(secretsDir, "K")
	// Not valid UTF-8: the read raises UnicodeDecodeError.
	if err := os.WriteFile(secretPath, []byte{0xff, 0xfe, 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)

	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		"STRATUM_SECRETS_DIR="+secretsDir,
		`STRATUM_COMPONENT_SETTINGS={"textGenerators":{"g":{"apiKey":{"secret":"K"}}}}`)
	out, err := converge.CombinedOutput()
	text := string(out)
	if strings.Contains(text, "Traceback") {
		t.Fatalf("the converge ended in a traceback instead of a clean failure:\n%s", text)
	}
	if !strings.Contains(text, `secret "K" cannot be read`) {
		t.Fatalf("the failure did not name the secret:\n%s", text)
	}
	// 14 is the documented code for "the secret is staged but could not
	// be read". It must not collide with 5 (not staged) or 7 (the
	// settings file could not be read).
	code := err.(*exec.ExitError).ExitCode()
	if code != 14 {
		t.Fatalf("the converge exited %d, want 14:\n%s", code, text)
	}
}

// TestSettingsConvergeFailsCleanlyOnAnUnreadableSecretFile is the same
// contract for a secret that is unreadable rather than malformed.
func TestSettingsConvergeFailsCleanlyOnAnUnreadableSecretFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a mode-000 file, so the unreadable case cannot be staged")
	}
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	secretPath := filepath.Join(secretsDir, "K")
	if err := os.WriteFile(secretPath, []byte("value\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)

	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		"STRATUM_SECRETS_DIR="+secretsDir,
		`STRATUM_COMPONENT_SETTINGS={"textGenerators":{"g":{"apiKey":{"secret":"K"}}}}`)
	out, err := converge.CombinedOutput()
	text := string(out)
	if strings.Contains(text, "Traceback") {
		t.Fatalf("the converge ended in a traceback instead of a clean failure:\n%s", text)
	}
	if !strings.Contains(text, `secret "K" cannot be read`) {
		t.Fatalf("the failure did not name the secret:\n%s", text)
	}
	code := err.(*exec.ExitError).ExitCode()
	if code != 14 {
		t.Fatalf("the converge exited %d, want 14:\n%s", code, text)
	}
}

// TestSettingsConvergeStillReportsAMissingSecretSeparately: the missing
// case keeps its own code, so the two failures stay distinguishable.
func TestSettingsConvergeStillReportsAMissingSecretSeparately(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)

	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		"STRATUM_SECRETS_DIR="+secretsDir,
		`STRATUM_COMPONENT_SETTINGS={"textGenerators":{"g":{"apiKey":{"secret":"K"}}}}`)
	out, err := converge.CombinedOutput()
	text := string(out)
	if !strings.Contains(text, "not staged") {
		t.Fatalf("the missing secret was not reported as missing:\n%s", text)
	}
	code := err.(*exec.ExitError).ExitCode()
	if code != 5 {
		t.Fatalf("the converge exited %d, want 5:\n%s", code, text)
	}
}

// TestSettingsConvergeUnsetKeepsAnOperatorOwnedKeyWhenAnotherKeyChanges
// is the K4 regression guard: the converge must not put the fleet value
// back over a key the operator has taken over, even when it has another
// key to write in the same run.
func TestSettingsConvergeUnsetKeepsAnOperatorOwnedKeyWhenAnotherKeyChanges(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["original"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)

	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the first converge failed: %v\n%s", err, out)
	}

	// The operator takes the key over.
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-fav"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// The second converge has ANOTHER key to write.
	converge = exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"],"defaultModelSelection":{"x":"y"}}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the second converge failed: %v\n%s", err, out)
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
		t.Fatalf("the operator's value was overwritten by a converge that had another key to write: %v\n%s", parsed, data)
	}

	// And the removal gives the operator's value back.
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	if out, err := unset.CombinedOutput(); err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err = os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok = parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-fav" {
		t.Fatalf("the removal did not give the operator's value back: %v\n%s", parsed, data)
	}
}
