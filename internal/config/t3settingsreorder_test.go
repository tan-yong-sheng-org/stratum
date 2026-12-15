package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The ownership record is committed BEFORE the settings are written.
// That is the whole point of the reorder: a crash between the two
// writes must not leave the fleet credential in the settings with no
// ownership evidence at all.
//
// The old order (settings, then record) had exactly that window, and it
// was measured: after a crash, the settings held the fleet credential,
// no record existed, the next converge reported "already converged" and
// wrote nothing, and the removal path found nothing of stratum's to
// take back - so the credential stayed for good.
//
// Every record in these tests is produced by a REAL converge, so the
// digests in it are the ones the script itself computed. A record
// written by hand would have to reproduce Python's json.dumps byte for
// byte, and a digest that differs by one byte names a value the script
// never wrote.

// writeSettings writes a settings file with the given content.
func writeSettings(t *testing.T, dir string, content string) string {
	t.Helper()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// runConverge runs the converge script against the settings in dir. When
// crashOnSettingsWrite is true the process dies at the moment the
// settings are replaced - after the ownership record has landed.
func runConverge(t *testing.T, dir string, declared string, crashOnSettingsWrite bool) (string, int) {
	t.Helper()
	pyPath := stageSettingsConverge(t, dir)
	runner := filepath.Join(dir, "runner.py")
	action := "raise OSError(13, 'Permission denied')"
	if crashOnSettingsWrite {
		action = "os._exit(137)"
	}
	stub := "import os,sys,runpy\n" +
		"_replace = os.replace\n" +
		"def boom(src, dst, *a, **kw):\n" +
		"    if str(dst).endswith('settings.json'):\n" +
		"        " + action + "\n" +
		"    return _replace(src, dst, *a, **kw)\n" +
		"os.replace = boom\n" +
		"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
		"runpy.run_path(sys.argv[0], run_name='__main__')\n"
	if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", runner, pyPath, filepath.Join(dir, "settings.json"))
	cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+declared)
	out, runErr := cmd.CombinedOutput()
	code := 0
	if runErr != nil {
		exitErr, ok := runErr.(*exec.ExitError)
		if !ok {
			t.Fatalf("the script failed in an unexpected way: %v\n%s", runErr, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

// runConvergePlain runs the converge script with no stub at all.
func runConvergePlain(t *testing.T, dir string, declared string) (string, int) {
	t.Helper()
	pyPath := stageSettingsConverge(t, dir)
	cmd := exec.Command("python3", pyPath, filepath.Join(dir, "settings.json"))
	cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+declared)
	out, runErr := cmd.CombinedOutput()
	code := 0
	if runErr != nil {
		exitErr, ok := runErr.(*exec.ExitError)
		if !ok {
			t.Fatalf("the script failed in an unexpected way: %v\n%s", runErr, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

// recordEntry reads one key's entry out of the ownership record.
func recordEntry(t *testing.T, dir string, key string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record is missing: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("the ownership record is not valid JSON: %s", data)
	}
	entry, ok := ownedMarkerEntries(t, parsed)[key].(map[string]any)
	if !ok {
		t.Fatalf("the ownership record does not describe %s: %s", key, data)
	}
	return entry
}

// A first convergence writes the record, then the settings write fails.
// The record must be taken back: it names a value the settings never
// got, and a removal would compare the operator's value against a
// digest it can never match and keep the key forever.
func TestSettingsConvergeTakesTheRecordBackWhenTheSettingsCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	original := `{"defaultModelSelection":{"model":"operator-model"}}`
	writeSettings(t, dir, original)

	out, code := runConverge(t, dir,
		`{"defaultModelSelection":{"model":"gpt-5"}}`, false)
	if code != 12 {
		t.Fatalf("exit code = %d, want 12 for a settings write that failed:\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		t.Fatalf("the ownership record was left behind naming a value the settings never got:\n%s", out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("the settings changed despite the failed write: %s", data)
	}
}

// A LATER convergence has a record already: it holds the operator's
// original value. When the settings write fails, that record must come
// back UNCHANGED - not be replaced by the new one and not be removed.
// It carries the operator's original value, and losing it loses that
// value for good.
func TestSettingsConvergePutsThePriorRecordBackWhenTheSettingsCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	writeSettings(t, dir, `{"defaultModelSelection":{"model":"operator-model"}}`)

	// A first, healthy convergence: the record now holds the operator's
	// original value underneath the fleet value stratum wrote.
	out, code := runConvergePlain(t, dir, `{"defaultModelSelection":{"model":"gpt-5"}}`)
	if code != 0 {
		t.Fatalf("the first converge failed: %d\n%s", code, out)
	}
	recordPath := filepath.Join(dir, ".stratum-owned-settings")
	before, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	entry := recordEntry(t, dir, "defaultModelSelection")
	previous, ok := entry["previous"].(map[string]any)
	if !ok || previous["model"] != "operator-model" {
		t.Fatalf("the record does not carry the operator's original value: %s", before)
	}

	// The second convergence declares a different fleet value, so it
	// has something to write, and the settings write fails.
	out, code = runConverge(t, dir, `{"defaultModelSelection":{"model":"gpt-6"}}`, false)
	if code != 12 {
		t.Fatalf("exit code = %d, want 12 for a settings write that failed:\n%s", code, out)
	}
	after, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("the prior ownership record was removed instead of put back:\n%s", out)
	}
	if string(after) != string(before) {
		t.Fatalf("the prior ownership record was not put back unchanged:\nwant %s\ngot  %s",
			before, after)
	}
	// The operator's original value is still recoverable from it.
	entry = recordEntry(t, dir, "defaultModelSelection")
	previous, ok = entry["previous"].(map[string]any)
	if !ok || previous["model"] != "operator-model" {
		t.Fatalf("the operator's original value was lost from the record: %s", after)
	}
}

// The ORDER has to be observable, not merely plausible. This test
// crashes the process at the moment the settings are replaced: the
// record has already been written by then, so the settings must still
// hold the old value AND the record must be there - so the next run
// can tell that the value in the file is not the one the record names.
func TestSettingsConvergeWritesTheRecordBeforeTheSettings(t *testing.T) {
	dir := t.TempDir()
	writeSettings(t, dir, `{"defaultModelSelection":{"model":"operator-model"}}`)

	// A first, healthy convergence, so the record is a real one.
	out, code := runConvergePlain(t, dir, `{"defaultModelSelection":{"model":"gpt-5"}}`)
	if code != 0 {
		t.Fatalf("the first converge failed: %d\n%s", code, out)
	}
	firstRecord, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatal(err)
	}

	// The second convergence crashes exactly where the settings are
	// replaced - after the record has landed.
	out, code = runConverge(t, dir, `{"defaultModelSelection":{"model":"gpt-6"}}`, true)
	if code != 137 {
		t.Fatalf("exit code = %d, want 137 from the injected crash:\n%s", code, out)
	}

	// The settings were NOT replaced: the value from the first converge
	// is still in place.
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "gpt-5") {
		t.Fatalf("the settings were replaced before the record was written: %s\n%s", data, out)
	}
	// The record IS there, and it names the NEW fleet value: the
	// ownership of what is in the file is now visibly not stratum's.
	record, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("no ownership record was written before the settings: %v\n%s", err, out)
	}
	if string(record) == string(firstRecord) {
		t.Fatalf("the record was not updated before the settings were written: %s", record)
	}
	// The record names the DECLARED value, not just "something
	// different". The bytes changing is not the claim: the claim is
	// that the record's written digest is the digest of the value
	// stratum wrote - here gpt-6, the value the crashed converge
	// declared - so the next run can tell that what is in the file
	// (still gpt-5) is not the value the record names.
	crashed := recordEntry(t, dir, "defaultModelSelection")
	wantDigest := valueDigest(t, map[string]any{"model": "gpt-6"})
	if crashed["written"] != wantDigest {
		t.Fatalf("the record does not name the declared gpt-6 value: written = %v, want %s\n%s",
			crashed["written"], wantDigest, record)
	}
	// And it is NOT the digest of the value still in the file: that is
	// the whole point of the crash test.
	staleDigest := valueDigest(t, map[string]any{"model": "gpt-5"})
	if crashed["written"] == staleDigest {
		t.Fatalf("the record still names the value in the settings file: %s", record)
	}
	entry := recordEntry(t, dir, "defaultModelSelection")
	previous, ok := entry["previous"].(map[string]any)
	if !ok || previous["model"] != "operator-model" {
		t.Fatalf("the record does not carry the operator's original value: %s", record)
	}
}

// The next converge after that crash must NOT overwrite the value in the
// file: the value in the file is not the one the record names, so the
// operator owns it and it stays theirs.
func TestSettingsConvergeAfterTheCrashDoesNotOverwriteTheValueInTheFile(t *testing.T) {
	dir := t.TempDir()
	writeSettings(t, dir, `{"defaultModelSelection":{"model":"operator-model"}}`)

	out, code := runConvergePlain(t, dir, `{"defaultModelSelection":{"model":"gpt-5"}}`)
	if code != 0 {
		t.Fatalf("the first converge failed: %d\n%s", code, out)
	}
	// The crash: the record names gpt-6, the settings still hold gpt-5.
	out, code = runConverge(t, dir, `{"defaultModelSelection":{"model":"gpt-6"}}`, true)
	if code != 137 {
		t.Fatalf("exit code = %d, want 137 from the injected crash:\n%s", code, out)
	}

	// The next converge sees a value in the file that the record does
	// not name, so it is the operator's and it stays.
	out, code = runConvergePlain(t, dir, `{"defaultModelSelection":{"model":"gpt-6"}}`)
	if code != 0 {
		t.Fatalf("the converge after the crash failed: %d\n%s", code, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "gpt-5") {
		t.Fatalf("the value in the file was overwritten after the crash: %s\n%s", data, out)
	}
	if !strings.Contains(out, "operator owns") {
		t.Fatalf("the run did not report that the operator owns the key:\n%s", out)
	}
}

// valueDigest is the digest the ownership record holds, computed the
// same way the Python side computes it: the canonical JSON encoding of
// the value with the keys sorted, hashed with SHA-256.
//
// The Go side has to be able to compute it, because a test that only
// checks "the record changed" cannot tell a record that names the
// declared value from one that names something else. The digest is
// what the record actually claims, so it is what the test compares.
func valueDigest(t *testing.T, value any) string {
	t.Helper()

	// json.Marshal sorts the keys of a map, which is what
	// sort_keys=True does in Python, and both encoders put no space
	// after the separators - but Python's json.dumps DOES put a space
	// after the colon, so the encoding is built by hand here to match
	// it exactly.
	encoded, err := pythonCanonicalJSON(t, value)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(encoded))
	return hex.EncodeToString(sum[:])
}

// pythonCanonicalJSON renders a value the way Python's
// json.dumps(value, sort_keys=True, default=str) does.
func pythonCanonicalJSON(t *testing.T, value any) (string, error) {
	t.Helper()

	switch v := value.(type) {
	case nil:
		return "null", nil
	case bool:
		if v {
			return "true", nil
		}
		return "false", nil
	case string:
		b, err := json.Marshal(v)
		return string(b), err
	case float64:
		// Python prints an integral float without a fractional part.
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10), nil
		}
		return strconv.FormatFloat(v, 'g', -1, 64), nil
	case int:
		return strconv.Itoa(v), nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			part, err := pythonCanonicalJSON(t, v[k])
			if err != nil {
				return "", err
			}
			kb, err := json.Marshal(k)
			if err != nil {
				return "", err
			}
			parts = append(parts, string(kb)+": "+part)
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			part, err := pythonCanonicalJSON(t, item)
			if err != nil {
				return "", err
			}
			parts = append(parts, part)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	default:
		return "", fmt.Errorf("no canonical JSON for %T", value)
	}
}
