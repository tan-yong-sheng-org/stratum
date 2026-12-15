package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The record must never hold a credential, whatever the operator's
// value looks like.
//
// The record holds the operator's value for a key stratum took over,
// because a removal has to put that value back and a digest cannot be
// written back into a settings file. That is only safe because a key
// whose operator value holds a credential is REFUSED: it is never taken
// over, so its operator value never reaches the record.
//
// The guarantee is therefore by construction, and this test is what
// holds it in place: every operator value that carries a credential is
// refused, and the record stays credential-free.
func TestSettingsConvergeNeverRecordsACredentialBearingOperatorValue(t *testing.T) {
	const secret = "sk-OPERATOR-SECRET-XYZZY"

	// Operator values whose apiKey is NOT empty. Each of them holds a
	// credential, so each of them must be refused.
	operatorValues := []string{
		`{"g":{"apiKey":"` + secret + `"}}`,
		`{"g":{"apiKey":"` + secret + `","label":"operator-label"}}`,
		`{"g":{"apiKey":"` + secret + `","token":"` + secret + `"}}`,
		`{"g":{"apiKey":"` + secret + `"},"h":{"apiKey":""}}`,
	}

	for i, operatorValue := range operatorValues {
		t.Run(fmt.Sprintf("value-%d", i), func(t *testing.T) {
			dir := t.TempDir()
			settingsPath := filepath.Join(dir, "settings.json")
			if err := os.WriteFile(settingsPath,
				[]byte(`{"textGenerators":`+operatorValue+`}`), 0o600); err != nil {
				t.Fatal(err)
			}
			secretsDir := filepath.Join(dir, "secrets")
			if err := os.Mkdir(secretsDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(secretsDir, "tok"), []byte("FLEETTOKEN"), 0o600); err != nil {
				t.Fatal(err)
			}

			pyPath := stageSettingsConverge(t, dir)
			cmd := exec.Command("python3", pyPath, settingsPath)
			cmd.Env = append(os.Environ(),
				"STRATUM_COMPONENT_SETTINGS="+`{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`,
				"STRATUM_SECRETS_DIR="+secretsDir)
			out, runErr := cmd.CombinedOutput()
			if runErr == nil {
				t.Fatalf("a credential-bearing operator value was taken over: %s", out)
			}
			// The documented refusal code for a credential in a key
			// stratum does not own.
			exitErr, ok := runErr.(*exec.ExitError)
			if !ok {
				t.Fatalf("the converge did not exit with a status: %v", runErr)
			}
			if code := exitErr.ExitCode(); code != 14 {
				t.Fatalf("exit code = %d, want 14: %s", code, out)
			}

			// Nothing was recorded, so no credential is on disk in a
			// second file. The record must be ABSENT, not merely
			// free of the credential: a record left behind by a
			// refused converge is a record of a value stratum never
			// took over, and the next removal would try to put that
			// value back.
			recordPath := filepath.Join(dir, ".stratum-owned-settings")
			if _, err := os.Stat(recordPath); !os.IsNotExist(err) {
				record, _ := os.ReadFile(recordPath)
				t.Fatalf("the ownership record was left behind after a refused converge: %s", record)
			}
		})
	}
}
