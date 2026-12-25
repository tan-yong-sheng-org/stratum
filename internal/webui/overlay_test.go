package webui

// The component config editor.
//
// The overlay editor writes into the kit, so these tests point the kit at
// a copy of the repo's own kit. The repo's kit is never the file under
// test and it is never written to.
//
// The checks are about refusals, the same way the fleet editor's are:
// text that does not pass the rules never lands, and a file that changed
// since the operator was shown it is never overwritten.

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// kitCopy copies the repo's own kit into a temp directory and points the
// kit at the copy. The overlay editor writes into the kit, so the copy
// is the only kit it may change.
func kitCopy(t *testing.T) string {
	t.Helper()
	src, err := filepath.Abs("../../config")
	if err != nil {
		t.Fatal(err)
	}
	kit := t.TempDir()
	copyTree(t, src, kit)
	t.Setenv("STRATUM_KIT_DIR", kit)
	t.Setenv("STRATUM_USER_HOME", t.TempDir())
	return kit
}

// copyTree copies a directory tree, keeping the file modes.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// newOverlayTest starts the surface over a fleet config directory whose
// kit is a copy of the repo's, and returns the server, the token, the
// fleet directory and the kit directory.
func newOverlayTest(t *testing.T) (*httptest.Server, string, string, string) {
	t.Helper()
	kit := kitCopy(t)
	dir := t.TempDir()
	raw, err := os.ReadFile(filepath.Join(kit, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := New(dir, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewUnstartedServer(s.Handler())
	t.Cleanup(ts.Close)
	s.addr = ts.Listener.Addr().String()
	ts.Start()
	return ts, s.token, dir, kit
}

// overlayPath is where a component's overlay lives in the copied kit.
func overlayPath(kit, key string) string {
	return filepath.Join(kit, "components", key, "config.toml")
}

// shownOverlay reads a component's overlay the way the editor hands it to
// the operator.
func shownOverlay(t *testing.T, ts *httptest.Server, token, key string) OverlayPayload {
	t.Helper()
	resp := get(t, ts, "/api/components/"+key+"/config",
		map[string]string{"Authorization": "Bearer " + token})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET the %s overlay: got %d, want 200", key, resp.StatusCode)
	}
	var payload OverlayPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

// postOverlay sends a body to an overlay endpoint and returns the status
// and the raw answer.
func postOverlay(t *testing.T, ts *httptest.Server, token, path string, body any) (int, []byte) {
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
	return resp.StatusCode, payload
}

// TestOverlayConfigShowsTheFileTheOperatorEdits pins that the editor is
// handed the overlay's own text and the hash of the bytes on disk.
func TestOverlayConfigShowsTheFileTheOperatorEdits(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)

	payload := shownOverlay(t, ts, token, "magpie")
	if payload.Component != "magpie" {
		t.Errorf("component: got %q, want %q", payload.Component, "magpie")
	}
	if payload.File != "config.toml" {
		t.Errorf("file: got %q, want %q", payload.File, "config.toml")
	}
	if payload.Hash == overlayAbsent {
		t.Fatalf("hash: got %q, want the hash of the file on disk", payload.Hash)
	}
	raw, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}
	if payload.Text != string(raw) {
		t.Errorf("text: got %q, want the file's own text", payload.Text)
	}
}

// TestOverlayConfigOffersATemplateWhenThereIsNoFileYet pins that a
// component with no overlay is not the same as one with an empty overlay:
// the editor is given a template and a hash that is not a sha256.
func TestOverlayConfigOffersATemplateWhenThereIsNoFileYet(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	if _, err := os.Stat(overlayPath(kit, "magpie-hub-provider")); !os.IsNotExist(err) {
		t.Fatalf("the fixture must not have the file: %v", err)
	}

	payload := shownOverlay(t, ts, token, "magpie-hub-provider")
	if payload.Hash != overlayAbsent {
		t.Errorf("hash: got %q, want %q", payload.Hash, overlayAbsent)
	}
	if !strings.HasPrefix(payload.Text, "# Your values for the magpie-hub-provider component.") {
		t.Errorf("text: got %q, want a template for the component", payload.Text)
	}
	if !strings.Contains(payload.Text, "# gateway_url = ") {
		t.Errorf("text: got %q, want the manifest's own keys listed", payload.Text)
	}
}

// TestOverlaySaveCreatesTheFileThatWasNotThere pins that a component
// with no overlay gets one.
func TestOverlaySaveCreatesTheFileThatWasNotThere(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)

	text := "[config]\ngateway_url = \"http://127.0.0.1:3425\"\n"
	code, out := postOverlay(t, ts, token, "/api/components/magpie-hub-provider/config/save",
		map[string]string{"text": text, "hash": overlayAbsent})
	if code != http.StatusOK {
		t.Fatalf("save: got %d, want 200 (%s)", code, out)
	}
	raw, err := os.ReadFile(overlayPath(kit, "magpie-hub-provider"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != text {
		t.Errorf("file: got %q, want %q", raw, text)
	}
}

// TestOverlaySaveKeepsTheComments pins that the file is edited in place,
// so the operator's comments survive.
func TestOverlaySaveKeepsTheComments(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	payload := shownOverlay(t, ts, token, "magpie")

	text := "# a note the operator wrote\n" + payload.Text
	code, out := postOverlay(t, ts, token, "/api/components/magpie/config/save",
		map[string]string{"text": text, "hash": payload.Hash})
	if code != http.StatusOK {
		t.Fatalf("save: got %d, want 200 (%s)", code, out)
	}
	raw, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "# a note the operator wrote") {
		t.Errorf("file: got %q, want the comment to survive", raw)
	}
}

// TestOverlaySaveRefusesTextThatIsNotToml pins that text which does not
// parse never lands, and leaves the file exactly as it was.
func TestOverlaySaveRefusesTextThatIsNotToml(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	payload := shownOverlay(t, ts, token, "magpie")
	before, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}

	code, out := postOverlay(t, ts, token, "/api/components/magpie/config/save",
		map[string]string{"text": "[config\ngateway_url = ", "hash": payload.Hash})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("save: got %d, want 422 (%s)", code, out)
	}
	after, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("the file changed: got %q, want %q", after, before)
	}
}

// TestOverlaySaveRefusesATableThatIsNotConfig pins that the overlay holds
// one table, [config], and nothing at the top level.
func TestOverlaySaveRefusesATableThatIsNotConfig(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	payload := shownOverlay(t, ts, token, "magpie")
	before, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}

	code, out := postOverlay(t, ts, token, "/api/components/magpie/config/save",
		map[string]string{"text": "gateway_url = \"http://127.0.0.1:3425\"\n", "hash": payload.Hash})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("save: got %d, want 422 (%s)", code, out)
	}
	after, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("the file changed: got %q, want %q", after, before)
	}
}

// TestOverlaySaveRefusesAFileThatChangedSince pins that a file which
// changed after the operator was shown it is never overwritten.
func TestOverlaySaveRefusesAFileThatChangedSince(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	payload := shownOverlay(t, ts, token, "magpie")
	other := []byte("[config]\nprovider_id = \"someone-else\"\n")
	if err := os.WriteFile(overlayPath(kit, "magpie"), other, 0o644); err != nil {
		t.Fatal(err)
	}

	code, out := postOverlay(t, ts, token, "/api/components/magpie/config/save",
		map[string]string{"text": "[config]\nprovider_id = \"mine\"\n", "hash": payload.Hash})
	if code != http.StatusConflict {
		t.Fatalf("save: got %d, want 409 (%s)", code, out)
	}
	var answer struct {
		Stale bool `json:"stale"`
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		t.Fatal(err)
	}
	if !answer.Stale {
		t.Errorf("answer: got %s, want it to say the file is stale", out)
	}
	raw, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, other) {
		t.Errorf("the file changed: got %q, want %q", raw, other)
	}
}

// TestOverlaySaveRefusesToOverwriteAFileThatAppeared pins that a file
// which showed up after the operator was shown an empty one is a change,
// not something to overwrite.
func TestOverlaySaveRefusesToOverwriteAFileThatAppeared(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	shownOverlay(t, ts, token, "magpie-hub-provider")
	appeared := []byte("[config]\nprovider_id = \"someone-else\"\n")
	if err := os.WriteFile(overlayPath(kit, "magpie-hub-provider"), appeared, 0o644); err != nil {
		t.Fatal(err)
	}

	code, out := postOverlay(t, ts, token, "/api/components/magpie-hub-provider/config/save",
		map[string]string{"text": "[config]\nprovider_id = \"mine\"\n", "hash": overlayAbsent})
	if code != http.StatusConflict {
		t.Fatalf("save: got %d, want 409 (%s)", code, out)
	}
	raw, err := os.ReadFile(overlayPath(kit, "magpie-hub-provider"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, appeared) {
		t.Errorf("the file changed: got %q, want %q", raw, appeared)
	}
}

// TestOverlayCheckShowsTheDifference pins that the check shows what the
// save would change and writes nothing.
func TestOverlayCheckShowsTheDifference(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)
	payload := shownOverlay(t, ts, token, "magpie")
	before, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}

	code, out := postOverlay(t, ts, token, "/api/components/magpie/config/validate",
		map[string]string{"text": payload.Text + "# one more line\n"})
	if code != http.StatusOK {
		t.Fatalf("check: got %d, want 200 (%s)", code, out)
	}
	var answer struct {
		OK       bool       `json:"ok"`
		Problems []string   `json:"problems"`
		Diff     []DiffLine `json:"diff"`
		Hash     string     `json:"hash"`
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		t.Fatal(err)
	}
	if !answer.OK {
		t.Errorf("ok: got false, want true (%v)", answer.Problems)
	}
	if answer.Hash != payload.Hash {
		t.Errorf("hash: got %q, want %q", answer.Hash, payload.Hash)
	}
	var added bool
	for _, line := range answer.Diff {
		if line.Kind == "add" && line.Text == "# one more line" {
			added = true
		}
	}
	if !added {
		t.Errorf("diff: got %v, want the added line in it", answer.Diff)
	}
	after, err := os.ReadFile(overlayPath(kit, "magpie"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("the check wrote to the file: got %q, want %q", after, before)
	}
}

// TestOverlayForAnUnknownComponentIsRefused pins that the component is
// named, not a path: a name the fleet does not have gets nothing.
func TestOverlayForAnUnknownComponentIsRefused(t *testing.T) {
	ts, token, _, _ := newOverlayTest(t)

	resp := get(t, ts, "/api/components/no-such-component/config",
		map[string]string{"Authorization": "Bearer " + token})
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET an unknown component: got %d, want 404", resp.StatusCode)
	}
	code, out := postOverlay(t, ts, token, "/api/components/no-such-component/config/save",
		map[string]string{"text": "[config]\n", "hash": overlayAbsent})
	if code != http.StatusNotFound {
		t.Errorf("save an unknown component: got %d, want 404 (%s)", code, out)
	}
}

// TestOverlayNeedsTheToken pins that the overlay endpoints are behind the
// run's token like every other screen.
func TestOverlayNeedsTheToken(t *testing.T) {
	ts, _, _, _ := newOverlayTest(t)

	resp := get(t, ts, "/api/components/magpie/config", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET without a token: got %d, want 401", resp.StatusCode)
	}
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/components/magpie/config/save",
		strings.NewReader(`{"text":"[config]\n","hash":"absent"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp2, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Errorf("save without a token: got %d, want 401", resp2.StatusCode)
	}
}
