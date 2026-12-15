package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The credential policy has three answers, and each of them is a
// decision that the tests above do not pin on their own.
//
// The exit 14 refusal: a key whose OPERATOR value holds a credential is
// not taken over.
//
// The exit 13 refusal: an already-converged credential-bearing value
// that NO record names is refused, because nothing says stratum owns
// it.
//
// The exemption: a key stratum ALREADY owns is not refused, because
// the first write could only have happened for a value that held no
// credential.
//
// Each test below fails if the decision it names is inverted.

// A key stratum already owns is exempt from the exit 14 refusal.
//
// The refusal exists because taking over an operator's credential would
// put a second cleartext copy of it in the ownership record. A key
// stratum already owns has no such problem: its value was recorded at
// the first write, and that write could only have happened for a value
// that held no credential.
//
// So an owned key whose value the operator has since replaced with
// their OWN credential is left alone - it is the operator's key now -
// and the converge succeeds.
func TestSettingsConvergeLeavesAnOwnedKeyTheOperatorHasTakenOver(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t,
		`{"textGenerators":{"a":{"apiKey":"","label":"a"}}}`)
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte("FLEETTOKEN"), 0o600); err != nil {
		t.Fatal(err)
	}

	decl := `STRATUM_COMPONENT_SETTINGS={"textGenerators":{"a":{"apiKey":{"secret":"tok"},"label":"a"}}}`
	out, code := t3RecordRun(t, pyPath, settingsPath, decl,
		"STRATUM_SECRETS_DIR="+secretsDir)
	if code != 0 {
		t.Fatalf("the first converge failed with exit %d: %s", code, out)
	}

	// The operator replaces the value with a credential of their own.
	operator := `{"textGenerators":{"a":{"apiKey":"sk-OPERATOR","label":"OPERATOR"}}}`
	if err := os.WriteFile(settingsPath, []byte(operator), 0o600); err != nil {
		t.Fatal(err)
	}

	out, code = t3RecordRun(t, pyPath, settingsPath, decl,
		"STRATUM_SECRETS_DIR="+secretsDir)
	if code != 0 {
		t.Fatalf("the converge refused a key stratum already owns: exit %d: %s", code, out)
	}
	if strings.Contains(out, "stratum does not own that key") {
		t.Fatalf("an owned key was refused by the exit 14 refusal: %s", out)
	}

	// And the operator's credential is still theirs.
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "sk-OPERATOR") {
		t.Fatalf("the operator's credential was overwritten: %s", data)
	}
}

// The exit 13 refusal is per KEY, not per FILE.
//
// A record that names some OTHER key does not make this key owned: the
// question is whether a record names THIS key, and "the record is not
// empty" is not the same answer. Gating the refusal on a non-empty
// record let a machine with a record for one key skip the refusal for a
// credential-bearing key no record named - and the credential then
// survived `stratum delete` for good, while the uninstall reported
// success.
func TestSettingsConvergeRefusesAnUnnamedCredentialEvenWhenTheRecordNamesAnotherKey(t *testing.T) {
	dir, settingsPath, pyPath := t3RecordFixture(t,
		`{"textGenerators":{"a":{"apiKey":"sk-secret","label":"a"}}}`)
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte("sk-secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	// A record that names a DIFFERENT key.
	record := `{"version":2,"base_dir":"` + dir + `","owned":{"favorites":{"written":"x","previous":"","previous_present":false}}}`
	if err := os.WriteFile(filepath.Join(dir, ".stratum-owned-settings"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"textGenerators":{"a":{"apiKey":{"secret":"tok"},"label":"a"}}}`,
		"STRATUM_SECRETS_DIR="+secretsDir)
	if code != 13 {
		t.Fatalf("the converge exited %d, want 13: a credential-bearing key that no record names must be refused: %s", code, out)
	}
	if !strings.Contains(out, "no ownership record names it") {
		t.Fatalf("the converge did not report the unknown-ownership refusal: %s", out)
	}
}

// A value that holds no credential is not refused.
//
// The exit 13 refusal is about a CREDENTIAL that nothing names. There
// is nothing secret to leave behind for an ordinary value, and refusing
// would break the two ordinary cases the already-converged path
// serves: a declared value the operator already had, and a fleet value
// the operator had set to the same thing themselves.
//
// So an already-converged plain value with no record is reported as
// already converged and exits 0.
func TestSettingsConvergeReportsAnAlreadyConvergedPlainValueWithNoRecord(t *testing.T) {
	_, settingsPath, pyPath := t3RecordFixture(t,
		`{"favorites":[{"provider":"codex"}]}`)

	out, code := t3RecordRun(t, pyPath, settingsPath,
		`STRATUM_COMPONENT_SETTINGS={"favorites":[{"provider":"codex"}]}`)
	if code != 0 {
		t.Fatalf("the converge exited %d, want 0: an ordinary value with no record is not refused: %s", code, out)
	}
	if !strings.Contains(out, "already converged") {
		t.Fatalf("the converge did not report an already converged file: %s", out)
	}
}
