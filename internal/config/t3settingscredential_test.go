package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The ownership record holds the operator's ORIGINAL value, and that
// value can be a credential.
//
// Kody flagged this as a second cleartext copy of the operator's
// credential. It is worth being precise about what it is and is not,
// because the choice that follows from it is a product decision, not a
// bug fix.
//
// WHAT IT IS: the record carries the operator's original `textGenerators`
// entry verbatim, so an operator's apiKey that was in settings.json
// before the converge is readable in `.stratum-owned-settings`.
//
// WHAT IT IS NOT: a second copy in the steady state. The converge
// REPLACES the operator's credential in settings.json with the fleet
// one, so at rest there is one copy of each credential - the fleet one
// in settings.json, the operator's one in the record. The record is
// created 0600, in the same directory as the operator's own 0600
// settings.json, so anything that can read the record can already read
// the settings.
//
// WHY A DIGEST CANNOT REPLACE IT: the removal path has to give the
// operator's original value BACK. A digest identifies a value; it
// cannot restore one. Storing only a digest of `previous` means the
// removal path can recognise the operator's value but not put it back,
// so `stratum delete` would leave the operator's key gone rather than
// restored.
//
// So the alternatives are: keep the value at 0600 next to the settings
// (what this does), or refuse the convergence (which changes the
// shipped contract). This test pins the behaviour that makes the first
// one safe, so a future change cannot quietly loosen it.

// writeSecret writes a staged secret and returns the secrets directory.
func writeSecret(t *testing.T, dir string, name string, value string) string {
	t.Helper()
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretsDir, name), []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
	return secretsDir
}

// The record must never be readable by anyone but its owner, whether
// it holds a credential or not.
func TestSettingsConvergeKeepsTheOwnershipRecordOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o644); err != nil {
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
		"STRATUM_SECRETS_DIR="+writeSecret(t, dir, "tok", "FLEETTOKEN"))
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("settings-converge.py failed: %v\n%s", runErr, out)
	}
	info, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record is missing: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("the ownership record has mode %o, want 0600: it can hold the operator's original value",
			got)
	}
}

// An operator whose credential was already in settings.json gets it
// back when stratum takes the key over, and the removal must not leave
// a second copy behind.
//
// This is the case Kody's finding is about: the operator's credential
// ends up in the record. The test pins both halves - the credential is
// recoverable (which is why a digest cannot replace it) and the record
// is gone once it has been given back (so nothing is left lying
// around).
func TestSettingsConvergeGivesTheOperatorsCredentialBackAndLeavesNoCopy(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	const operatorCredential = "sk-OPERATOR-ORIGINAL"
	if err := os.WriteFile(settingsPath,
		[]byte(`{"textGenerators":{"g":{"apiKey":"`+operatorCredential+`"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	// The converge takes the key over with the fleet value.
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`,
		"STRATUM_SECRETS_DIR="+writeSecret(t, dir, "tok", "FLEETTOKEN"))
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("the converge failed: %v\n%s", runErr, out)
	}

	// The settings hold the fleet value, and only the fleet value.
	settings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(settings), operatorCredential) {
		t.Fatalf("the operator's credential is still in the settings after the converge: %s", settings)
	}
	if !strings.Contains(string(settings), "FLEETTOKEN") {
		t.Fatalf("the fleet value was not written: %s", settings)
	}

	// The record holds the operator's original value: this is the
	// copy Kody flagged, and it is what makes the removal able to give
	// the credential back.
	record, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record is missing: %v", err)
	}
	if !strings.Contains(string(record), operatorCredential) {
		t.Fatalf("the record does not carry the operator's original value, so the removal could not give it back: %s", record)
	}

	// The removal gives the credential back and takes the record away,
	// so nothing is left holding the operator's credential.
	cmd = exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, runErr = cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("the removal failed: %v\n%s", runErr, out)
	}
	settings, err = os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settings), operatorCredential) {
		t.Fatalf("the operator's credential was not given back: %s\n%s", settings, out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		t.Fatalf("the ownership record was left behind holding the operator's credential")
	}
}
