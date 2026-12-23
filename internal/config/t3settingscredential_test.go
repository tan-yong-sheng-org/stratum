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
// credential, and suggested two fixes: store a digest of `previous`, or
// refuse to record a `previous` value for a `textGenerators` entry that
// carries a non-empty `apiKey`.
//
// Both were measured, and both destroy the operator's credential:
//
//   - A digest of `previous` cannot restore a value. The removal path
//     has to give the operator's original value BACK; a digest
//     identifies it but cannot put it back, so `stratum delete` would
//     leave the operator's key gone while reporting success.
//   - Refusing to RECORD the value does not refuse the TAKEOVER. The
//     converge still overwrites the operator's credential with the
//     fleet one, and the record then names no operator value, so the
//     removal has nothing to give back. The credential is destroyed
//     silently.
//
// So the third option is the one taken: stratum does not take the key
// over at all. A key whose operator value holds a credential is
// REFUSED (exit 14) and nothing is changed. The operator's credential
// stays in the one file meant to hold it, the record never holds a
// credential at all - by construction, not by inspection - and the
// fleet value for that key is applied once the operator clears the
// credential themselves.
//
// The cost is honest and worth naming: an operator who has a credential
// in a fleet-owned key cannot converge that key until they clear it.
// That is a deliberate refusal with a nonzero exit, so the apply layer
// reports a convergence that did not happen rather than reporting one
// that destroyed the operator's credential.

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
	pyPath := stageSettingsConverge(t, dir)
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

// An operator whose credential is already in settings.json is NOT
// taken over: the converge refuses, the credential stays where it is,
// and no record is left holding a copy of it.
//
// This is the case Kody's finding is about. The test pins the whole
// policy, because the two halves pull against each other and only one
// of them can hold:
//
//   - the operator's credential must be recoverable after a removal,
//     which needs the original value and not a digest of it; and
//   - the record must not hold a credential, which means the original
//     value must never be recorded.
//
// Refusing the takeover is what satisfies both. Nothing is taken over,
// so nothing is recorded, so the record cannot hold a credential; and
// the operator's credential is never overwritten, so there is nothing
// to give back afterwards.
func TestSettingsConvergeRefusesToTakeOverAnOperatorCredentialAndLeavesNoCopy(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	const operatorCredential = "sk-OPERATOR-ORIGINAL"
	original := `{"textGenerators":{"g":{"apiKey":"` + operatorCredential + `"}}}`
	if err := os.WriteFile(settingsPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	pyPath := stageSettingsConverge(t, dir)

	// The converge refuses to take the key over.
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`,
		"STRATUM_SECRETS_DIR="+writeSecret(t, dir, "tok", "FLEETTOKEN"))
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("the converge took over a key holding the operator's credential: %s", out)
	}
	// The documented exit code for "the settings file holds a
	// credential in a key stratum does not own" is 14. Asserting it
	// exactly is what makes this the credential refusal: any nonzero
	// exit would also pass if the converge had failed for some other
	// reason, which is what the test could not tell apart before.
	exitErr, ok := runErr.(*exec.ExitError)
	if !ok {
		t.Fatalf("the converge did not exit with a status: %v", runErr)
	}
	if got := exitErr.ExitCode(); got != 14 {
		t.Fatalf("the converge exited %d, not the documented 14: %s", got, out)
	}

	// The refusal is the credential-copy refusal, not some other
	// failure, and it names the key.
	if !strings.Contains(string(out), "holds a credential in textGenerators") {
		t.Fatalf("the converge did not report the credential refusal: %s", out)
	}
	if !strings.Contains(string(out), "stratum does not own that key") {
		t.Fatalf("the refusal does not say why it refused: %s", out)
	}

	// Nothing was changed: the operator's credential is still the one
	// in the settings, and the fleet value was not written.
	settings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settings), operatorCredential) {
		t.Fatalf("the operator's credential was overwritten: %s", settings)
	}
	if strings.Contains(string(settings), "FLEETTOKEN") {
		t.Fatalf("the fleet value was written even though the converge refused: %s", settings)
	}
	if string(settings) != original {
		t.Fatalf("the settings were changed by a refused converge: %s", settings)
	}

	// No record was written at all, so there is no copy of the
	// credential anywhere but the settings file itself.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		record, _ := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
		t.Fatalf("the ownership record was left behind after a refused converge: %s", record)
	}
}
