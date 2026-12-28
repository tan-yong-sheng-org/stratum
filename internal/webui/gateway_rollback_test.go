package webui

// The gateway save that fails halfway.
//
// A gateway save writes three places: the value into auth.json, the
// address into the provider's own config, and the secret's name into the
// fleet's secrets table. A save that stops in the middle must leave the
// fleet as it was, or the value sits in auth.json with nothing that reads
// it.
//
// The checks below are about that: the value is taken back out when a
// later file cannot be written, and a secret the fleet config already
// declares does not get a second table.

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// TestGatewayPutsBackTheValueWhenTheComponentConfigCannotBeWritten pins
// that a save which cannot write the provider's own config leaves nothing
// behind.
//
// The value goes into auth.json first, so a failure on the next file has
// to take the value back out again.
func TestGatewayPutsBackTheValueWhenTheComponentConfigCannotBeWritten(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)

	// The provider's own config is a link to a file that is not there. The
	// save reads it as a file that is not there yet, so it goes on to
	// write it, and the write fails because the link is in the way.
	overlay := overlayPath(kit, "magpie")
	if err := os.Remove(overlay); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing.toml"), overlay); err != nil {
		t.Fatal(err)
	}

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusInternalServerError {
		t.Fatalf("POST the gateway: got %d, want 500 (%s)", code, out)
	}
	body := string(out)
	if !strings.Contains(body, "the component config could not be saved") {
		t.Errorf("the answer does not name the file that failed: %s", body)
	}
	if !strings.Contains(body, "Nothing was left half done.") {
		t.Errorf("the answer does not say that nothing was left half done: %s", body)
	}
	if strings.Contains(body, gatewayValue) {
		t.Errorf("the answer carries the value: %s", body)
	}

	// The value is gone again: auth.json was not there before the save.
	if _, err := os.Stat(filepath.Join(dir, "auth.json")); !os.IsNotExist(err) {
		t.Errorf("auth.json is still there: %v", err)
	}

	// The fleet config did not move.
	fleet, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(fleet), gatewayValue) {
		t.Errorf("the value landed in the fleet config:\n%s", fleet)
	}

	// The link is still a link: the save did not put a file in its place.
	info, err := os.Lstat(overlay)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the provider's own config is no longer the link the save found")
	}
}

// TestGatewayPutsBackAnAuthFileItChanged pins that the value is taken out
// of an auth.json that was already there, and that the rest of the file
// survives untouched.
func TestGatewayPutsBackAnAuthFileItChanged(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)

	authPath := filepath.Join(dir, "auth.json")
	before := `{"secrets":{"hub-key":"hub-value"}}`
	if err := os.WriteFile(authPath, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}

	overlay := overlayPath(kit, "magpie")
	if err := os.Remove(overlay); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing.toml"), overlay); err != nil {
		t.Fatal(err)
	}

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusInternalServerError {
		t.Fatalf("POST the gateway: got %d, want 500 (%s)", code, out)
	}
	if !strings.Contains(string(out), "Nothing was left half done.") {
		t.Errorf("the answer does not say that nothing was left half done: %s", out)
	}
	if strings.Contains(string(out), gatewayValue) {
		t.Errorf("the answer carries the value: %s", out)
	}

	after, err := os.ReadFile(authPath)
	if err != nil {
		t.Fatalf("auth.json is gone: %v", err)
	}
	if string(after) != before {
		t.Errorf("auth.json is not the file it was:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestTrackedWriterPutsBackWhatItWrote pins the rollback itself: a file
// that was written is put back the way it was when a later write fails.
func TestTrackedWriterPutsBackWhatItWrote(t *testing.T) {
	dir := t.TempDir()
	kept := filepath.Join(dir, "kept.toml")
	if err := os.WriteFile(kept, []byte("before\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "gone.toml")

	var writes trackedWriter
	if err := writes.write(kept, func() error {
		return os.WriteFile(kept, []byte("after\n"), 0o640)
	}); err != nil {
		t.Fatalf("the first write: %v", err)
	}
	if err := writes.write(gone, func() error {
		return os.WriteFile(gone, []byte("new\n"), 0o640)
	}); err != nil {
		t.Fatalf("the second write: %v", err)
	}

	// A write to a directory that is not there fails, whatever it is.
	missing := filepath.Join(dir, "no-such-dir", "file.toml")
	if err := writes.write(missing, func() error {
		return os.WriteFile(missing, []byte("x"), 0o644)
	}); err == nil {
		t.Fatal("the write to a directory that is not there did not fail")
	}

	if left := writes.undo(); len(left) > 0 {
		t.Fatalf("the rollback left these files changed: %v", left)
	}

	raw, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "before\n" {
		t.Errorf("the file was not put back:\n%s", raw)
	}
	info, err := os.Stat(kept)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Errorf("the file's mode is %v, want 0640", info.Mode().Perm())
	}

	// A file that was not there before is taken away again.
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Errorf("the new file is still there: %v", err)
	}
}

// TestComposeSecretTableFindsEveryShapeOfADeclaration pins that a secret
// the fleet config already declares is not declared a second time, whatever
// shape the declaration takes.
func TestComposeSecretTableFindsEveryShapeOfADeclaration(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{
			name: "a table of its own",
			text: "[secrets.gateway-key]\nsource = \"auth.json://secrets.gateway-key\"\n",
		},
		{
			name: "a quoted table",
			text: "[secrets.\"gateway-key\"]\nsource = \"auth.json://secrets.gateway-key\"\n",
		},
		{
			name: "a key inside the secrets table",
			text: "[secrets]\ngateway-key = { source = \"auth.json://secrets.gateway-key\" }\n",
		},
		{
			name: "a dotted key",
			text: "secrets.gateway-key.source = \"auth.json://secrets.gateway-key\"\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !secretDeclared(tc.text, "gateway-key") {
				t.Errorf("the declaration was not found:\n%s", tc.text)
			}
			out, changed := composeSecretTable(tc.text, "gateway-key", "auth.json://secrets.gateway-key")
			if changed {
				t.Errorf("a secret that is already declared was declared again:\n%s", out)
			}
			if out != tc.text {
				t.Errorf("the text changed:\nbefore:\n%s\nafter:\n%s", tc.text, out)
			}
		})
	}
}

// TestComposeSecretTableAddsASecretThatIsNotThere pins that a secret the
// fleet config does not have yet gains a table, and that the tables that
// are already there survive.
func TestComposeSecretTableAddsASecretThatIsNotThere(t *testing.T) {
	text := "[secrets.hub-key]\nsource = \"auth.json://secrets.hub-key\"\n"

	out, changed := composeSecretTable(text, "gateway-key", "auth.json://secrets.gateway-key")
	if !changed {
		t.Fatalf("the table was not added:\n%s", out)
	}
	if !strings.Contains(out, "[secrets.gateway-key]") {
		t.Errorf("the table is not in the text:\n%s", out)
	}
	if !strings.Contains(out, `source = "auth.json://secrets.gateway-key"`) {
		t.Errorf("the source is not in the text:\n%s", out)
	}
	if !strings.Contains(out, "[secrets.hub-key]") {
		t.Errorf("the table that was already there did not survive:\n%s", out)
	}

	// The result still parses, and it holds both secrets.
	var doc struct {
		Secrets map[string]struct {
			Source string
		}
	}
	if err := toml.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("the result is not valid TOML: %v\n%s", err, out)
	}
	if doc.Secrets["gateway-key"].Source != "auth.json://secrets.gateway-key" {
		t.Errorf("the new secret's source is %q", doc.Secrets["gateway-key"].Source)
	}
	if doc.Secrets["hub-key"].Source != "auth.json://secrets.hub-key" {
		t.Errorf("the old secret's source is %q", doc.Secrets["hub-key"].Source)
	}
}

// TestSecretDeclaredFallsBackOnABrokenFile pins that a fleet config which
// does not parse does not get a second table for a secret it already has.
func TestSecretDeclaredFallsBackOnABrokenFile(t *testing.T) {
	broken := "[secrets.gateway-key]\nsource = \"auth.json://secrets.gateway-key\"\nvalues = [\n"

	if !secretDeclared(broken, "gateway-key") {
		t.Errorf("the declaration was not found in a file that does not parse:\n%s", broken)
	}
	if secretDeclared(broken, "hub-key") {
		t.Errorf("a secret that is not there was found in a file that does not parse:\n%s", broken)
	}
}
