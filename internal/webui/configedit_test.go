package webui

// The config editor writes to a file the CLI also owns, so the checks below
// are about refusals: text that does not pass the rules never lands, and a
// file that changed since the operator was shown it is never overwritten.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// configFixture writes a fleet config directory whose config.toml is a copy
// of the repo's own, and points the kit at the repo's kit. The copy is what
// the editor is allowed to change; the kit is only read.
func configFixture(t *testing.T) string {
	t.Helper()
	kit, err := filepath.Abs("../../config")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Setenv("STRATUM_KIT_DIR", kit)
	t.Setenv("STRATUM_USER_HOME", t.TempDir())
	raw, err := os.ReadFile(filepath.Join(kit, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// newConfigTest starts the surface over a fleet config directory and
// returns the test server, the token and the directory.
func newConfigTest(t *testing.T) (*httptest.Server, string, string) {
	t.Helper()
	dir := configFixture(t)
	s, err := New(dir, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// The address is set before the server starts serving, because the
	// Origin check reads it while a request is in flight.
	ts := httptest.NewUnstartedServer(s.Handler())
	t.Cleanup(ts.Close)
	s.addr = ts.Listener.Addr().String()
	ts.Start()
	return ts, s.token, dir
}

// postConfig sends a body to the config endpoints and returns the status
// and the decoded answer.
func postConfig(t *testing.T, ts *httptest.Server, token, path string, body any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, ts.URL+path+"?token="+token, strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	if len(payload) > 0 {
		// A refusal answers in plain words, not json. Only a json answer
		// that will not parse is a fault.
		if err := json.Unmarshal(payload, &out); err != nil {
			if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
				t.Fatalf("%s: the answer is not json: %v (%s)", path, err, payload)
			}
			out["error"] = strings.TrimSpace(string(payload))
		}
	}
	return resp.StatusCode, out
}

// shownConfig reads the file the way the editor hands it to the operator.
func shownConfig(t *testing.T, ts *httptest.Server, token string) ConfigPayload {
	t.Helper()
	resp := get(t, ts, "/api/config", map[string]string{"Authorization": "Bearer " + token})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/config: got %d, want 200", resp.StatusCode)
	}
	var payload ConfigPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

// TestConfigShowsTheFileAndItsHash pins that the editor is handed the
// file's own text and the hash of the bytes on disk.
func TestConfigShowsTheFileAndItsHash(t *testing.T) {
	ts, token, dir := newConfigTest(t)

	payload := shownConfig(t, ts, token)
	raw, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if payload.File != "config.toml" {
		t.Errorf("file: got %q, want %q", payload.File, "config.toml")
	}
	if payload.Text != string(raw) {
		t.Errorf("the text is not the file on disk")
	}
	sum := sha256.Sum256(raw)
	if want := hex.EncodeToString(sum[:]); payload.Hash != want {
		t.Errorf("hash: got %q, want %q", payload.Hash, want)
	}
}

// TestConfigSaveKeepsTheCommentsAndTheRules pins the whole round: a text
// that passes the rules lands on disk, its comments survive, and the CLI
// can still read the file.
func TestConfigSaveKeepsTheCommentsAndTheRules(t *testing.T) {
	ts, token, dir := newConfigTest(t)

	shown := shownConfig(t, ts, token)
	edited := shown.Text + "\n# edited by the operator\n"

	code, answer := postConfig(t, ts, token, "/api/config/save", map[string]any{
		"text": edited,
		"hash": shown.Hash,
	})
	if code != http.StatusOK {
		t.Fatalf("save: got %d (%v), want 200", code, answer)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != edited {
		t.Errorf("the file on disk is not the text that was saved")
	}
	if !strings.Contains(string(raw), "# edited by the operator") {
		t.Errorf("the comment did not survive the save")
	}
	if !strings.Contains(string(raw), "# stratum - fleet config") {
		t.Errorf("the comments that were already in the file did not survive the save")
	}
	// The CLI reads the file the same way after the save.
	if _, err := config.Load(dir); err != nil {
		t.Errorf("the saved config does not load: %v", err)
	}
}

// TestInvalidConfigNeverOverwritesTheFile pins that text the rules reject
// never lands, and that the file is left byte for byte as it was.
func TestInvalidConfigNeverOverwritesTheFile(t *testing.T) {
	ts, token, dir := newConfigTest(t)

	before, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}

	code, answer := postConfig(t, ts, token, "/api/config/save", map[string]any{
		"text": "[kit\nversion = 1\n",
		"hash": hashBytes(before),
	})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("save of broken text: got %d (%v), want 422", code, answer)
	}
	if msg, _ := answer["error"].(string); msg == "" {
		t.Errorf("the answer carries no reason: %v", answer)
	}

	after, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("the file changed even though the text was rejected")
	}
}

// TestStaleConfigNeverOverwritesTheFile pins that a file which changed
// since the operator was shown it is never overwritten.
func TestStaleConfigNeverOverwritesTheFile(t *testing.T) {
	ts, token, dir := newConfigTest(t)

	shown := shownConfig(t, ts, token)

	// Somebody else edits the file after the operator opened it.
	path := filepath.Join(dir, "config.toml")
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := string(current) + "\n# changed by someone else\n"
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}

	code, answer := postConfig(t, ts, token, "/api/config/save", map[string]any{
		"text": shown.Text + "\n# edited by the operator\n",
		"hash": shown.Hash,
	})
	if code != http.StatusConflict {
		t.Fatalf("save over a changed file: got %d (%v), want 409", code, answer)
	}
	if stale, _ := answer["stale"].(bool); !stale {
		t.Errorf("the answer does not say the file was stale: %v", answer)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != changed {
		t.Errorf("the changed file was overwritten")
	}
}

// TestConfigValidateShowsTheDifference pins that the check tells the
// operator what changed and what is wrong, and writes nothing.
func TestConfigValidateShowsTheDifference(t *testing.T) {
	ts, token, dir := newConfigTest(t)

	shown := shownConfig(t, ts, token)
	code, answer := postConfig(t, ts, token, "/api/config/validate", map[string]any{
		"text": shown.Text + "\n# a new comment\n",
		"hash": shown.Hash,
	})
	if code != http.StatusOK {
		t.Fatalf("validate: got %d (%v), want 200", code, answer)
	}
	if ok, _ := answer["ok"].(bool); !ok {
		t.Errorf("a text that passes the rules was reported as broken: %v", answer["problems"])
	}
	lines, _ := answer["diff"].([]any)
	if len(lines) == 0 {
		t.Fatalf("the answer carries no difference: %v", answer)
	}
	found := false
	for _, line := range lines {
		entry, _ := line.(map[string]any)
		if entry["kind"] == "add" && entry["text"] == "# a new comment" {
			found = true
		}
	}
	if !found {
		t.Errorf("the difference does not show the added line: %v", lines)
	}

	// The check writes nothing.
	after, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != shown.Text {
		t.Errorf("the check changed the file")
	}
}

// TestConfigValidateReportsBrokenText pins that the check says what is
// wrong, in plain words.
func TestConfigValidateReportsBrokenText(t *testing.T) {
	ts, token, _ := newConfigTest(t)

	code, answer := postConfig(t, ts, token, "/api/config/validate", map[string]any{
		"text": "[kit\nversion = 1\n",
	})
	if code != http.StatusOK {
		t.Fatalf("validate: got %d (%v), want 200", code, answer)
	}
	if ok, _ := answer["ok"].(bool); ok {
		t.Errorf("broken text was reported as good")
	}
	problems, _ := answer["problems"].([]any)
	if len(problems) == 0 {
		t.Fatalf("the answer carries no problem: %v", answer)
	}
	if first, _ := problems[0].(string); first == "" {
		t.Errorf("the problem is empty: %v", problems)
	}
}

// TestConfigIsGuarded pins that the config endpoints are behind the same
// token and Origin checks as everything else.
func TestConfigIsGuarded(t *testing.T) {
	ts, token, _ := newConfigTest(t)

	resp := get(t, ts, "/api/config", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET /api/config without a token: got %d, want 401", resp.StatusCode)
	}

	code, _ := postConfig(t, ts, "", "/api/config/save", map[string]any{"text": "", "hash": ""})
	if code != http.StatusUnauthorized {
		t.Errorf("save without a token: got %d, want 401", code)
	}

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/config/save?token="+token,
		strings.NewReader(`{"text":"","hash":""}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://elsewhere.example")
	resp, err = ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("save from a foreign Origin: got %d, want 403", resp.StatusCode)
	}
}

// TestConfigSaveKeepsTheFileMode pins that the saved file keeps the mode
// it had, so a file that was readable only by its owner stays that way.
func TestConfigSaveKeepsTheFileMode(t *testing.T) {
	ts, token, dir := newConfigTest(t)

	path := filepath.Join(dir, "config.toml")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	shown := shownConfig(t, ts, token)

	code, answer := postConfig(t, ts, token, "/api/config/save", map[string]any{
		"text": shown.Text + "\n# a comment\n",
		"hash": shown.Hash,
	})
	if code != http.StatusOK {
		t.Fatalf("save: got %d (%v), want 200", code, answer)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Errorf("the mode is %v, want 0600", st.Mode().Perm())
	}
}
