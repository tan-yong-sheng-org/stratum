package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSettingsConvergeLeavesAnOperatorOwnedKeyAloneWhenAnotherKey
// Changes: the converge writes only the keys it actually CONVERGED.
//
// A key the operator owns - one stratum wrote before, whose value the
// operator has since changed - is deliberately not converged. It must
// survive a run that converges a DIFFERENT key too.
//
// Applying the whole declaration (`settings.update(wanted)`) instead
// of just the converged keys overwrites the operator's key anyway, so
// the operator's later choice is destroyed with no failure anywhere.
// The record is built only from the converged keys, so it still holds
// the old digest and the ORIGINAL value: the operator's value is lost
// for good, and a later removal puts the ORIGINAL value back rather
// than the one the operator chose.
func TestSettingsConvergeLeavesAnOperatorOwnedKeyAloneWhenAnotherKeyChanges(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	// The operator's own value for `favorites`, and a second key that
	// stratum is about to converge.
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-fav"],"defaultModelSelection":"keep"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)

	// The first converge writes `favorites`, so stratum owns it.
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the first converge failed: %v\n%s", err, out)
	}

	// The operator takes the key over.
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-fav-2"],"defaultModelSelection":"keep"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// The second converge declares BOTH keys. `favorites` is the
	// operator's now, so it must not be written;
	// `defaultModelSelection` is new, so it must be.
	cmd = exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"],"defaultModelSelection":"converged"}`)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the second converge failed: %v\n%s", err, out)
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	parsed := map[string]any{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v\n%s", err, data)
	}
	favs, ok := parsed["favorites"].([]any)
	if !ok || len(favs) != 1 || favs[0] != "operator-fav-2" {
		t.Fatalf("the operator's value was overwritten: %v", parsed["favorites"])
	}
	if parsed["defaultModelSelection"] != "converged" {
		t.Fatalf("the key that should have converged was not written: %v", parsed["defaultModelSelection"])
	}
}

// TestSettingsConvergeRefusesAnUnreadableStagedSecret: a staged secret
// that exists but cannot be read, or that is not UTF-8, must fail with
// the staging failure code and a message naming the secret.
//
// An uncaught OSError or UnicodeDecodeError exits 1, the code reserved
// for an unusable DECLARATION. That hides the real fault behind the
// wrong reason: the run says "the declaration is broken" when in fact
// the secret on disk is unreadable.
func TestSettingsConvergeRefusesAnUnreadableStagedSecret(t *testing.T) {
	dir := t.TempDir()
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// A secret that is not UTF-8. Reading it raises UnicodeDecodeError,
	// which is not an OSError, so an OSError-only guard would miss it.
	if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte{0xff, 0xfe, 0x00, 0x01}, 0o600); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_SECRETS_DIR="+secretsDir,
		`STRATUM_COMPONENT_SETTINGS={"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`)
	out, runErr := cmd.CombinedOutput()

	if runErr == nil {
		t.Fatalf("the converge succeeded with an unreadable secret:\n%s", out)
	}
	exitErr, ok := runErr.(*exec.ExitError)
	if !ok {
		t.Fatalf("the converge failed with %v, not an exit:\n%s", runErr, out)
	}
	code := exitErr.ExitCode()
	if code != 5 {
		t.Fatalf("the converge exited %d with an unreadable secret, want 5:\n%s", code, out)
	}
	if !strings.Contains(string(out), "could not be read") || !strings.Contains(string(out), "tok") {
		t.Fatalf("the refusal did not name the secret and the fault:\n%s", out)
	}
}
