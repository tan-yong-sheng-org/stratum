package webui

// What the surface says about an origin's credential.
//
// Module under test: internal/webui (credentials.go).
// Existing test files for it: internal/webui/state_test.go (the payloads),
// internal/webui/webui_test.go (the HTTP surface), internal/webui/agent_test.go
// (the agent turn), internal/webui/configedit_test.go (the config editor).
// None of them reads auth.json, so this file is new.
//
// The brief's words: "Security tests: 127.0.0.1 only, per-run token (#131),
// foreign Origin refused (HTTP, WebSocket), viewer links and keys never reach
// page scripts or logs." The values themselves never leave this package: the
// checks below read auth.json to learn whether a value is there, and they
// never put the value into the message.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// credFixture writes an auth.json with the given body and returns a fleet
// document that points at one instabox instance.
func credFixture(t *testing.T, body string) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	if body != "" {
		if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{"work": {Type: "instabox"}},
			Machines: map[string]config.Machine{"laptop": {Origin: strPtr("work")}},
		},
		Origins: map[string]*config.OriginPlugin{
			"instabox": {
				Name: "instabox",
				Auth: &config.Auth{
					Env:   []string{"INSTABOX_API_KEY"},
					Login: "instabox login",
					Keys:  []string{"api_key", "second_key"},
				},
			},
		},
	}
}

// TestCredentialStateTellsTheFourCasesApart checks that the reader says
// which of the four things is true: a real value, no value, the template
// placeholder, or no auth.json at all.
func TestCredentialStateTellsTheFourCasesApart(t *testing.T) {
	cases := []struct {
		name string
		body string
		want credentialState
	}{
		{"a real value", `{"origins":{"work":{"api_key":"real-value"}}}`, credSet},
		{"no value for the key", `{"origins":{"work":{}}}`, credMissing},
		{"a blank value", `{"origins":{"work":{"api_key":"  "}}}`, credMissing},
		{"the template placeholder", `{"origins":{"work":{"api_key":"replace_me"}}}`, credTemplate},
		{"no auth.json at all", "", credNoFile},
	}
	for _, c := range cases {
		d := credFixture(t, c.body)
		f, err := loadAuthFile(d.Dir)
		if err != nil {
			t.Fatal(err)
		}
		got := originCredentialState(f, "work", "api_key")
		if got != c.want {
			t.Errorf("credential state when there is %s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// TestCredentialHintReadsTheAuthFileOnce checks that the file is read
// once for the hint, not once for each key the origin needs. An origin
// with two keys used to read and parse the same file twice.
func TestCredentialHintReadsTheAuthFileOnce(t *testing.T) {
	d := credFixture(t, `{"origins":{"work":{"api_key":"real-value"}}}`)
	old := readAuthFile
	calls := 0
	readAuthFile = func(dir string) (*authFile, error) {
		calls++
		return old(dir)
	}
	t.Cleanup(func() { readAuthFile = old })
	originCredentialHint(d, "work")
	if calls != 1 {
		t.Errorf("the auth file should be read once for the hint, it was read %d times", calls)
	}
}

// TestCredentialHintNeverShowsTheValue checks that the hint names the key
// and the place to put it, but never the value itself. A credential on the
// page would be a credential in the browser history.
func TestCredentialHintNeverShowsTheValue(t *testing.T) {
	d := credFixture(t, `{"origins":{"work":{"api_key":"super-secret-value"}}}`)
	hint := originCredentialHint(d, "work")
	if hint == "" {
		t.Fatal("a credential that is missing should produce a hint")
	}
	if strings.Contains(hint, "super-secret-value") {
		t.Errorf("the hint must not carry the value: got %q", hint)
	}
}

// TestCredentialHintNamesTheKeyAndThePlace checks that the hint says which
// key goes where, because "the origin did not answer" with no place to put
// the value is a dead end.
func TestCredentialHintNamesTheKeyAndThePlace(t *testing.T) {
	d := credFixture(t, `{"origins":{"work":{}}}`)
	hint := originCredentialHint(d, "work")
	for _, want := range []string{"api_key", "origins.work.api_key", "auth.json"} {
		if !strings.Contains(hint, want) {
			t.Errorf("the hint should mention %q: got %q", want, hint)
		}
	}
	if !strings.Contains(hint, "instabox login") {
		t.Errorf("the hint should say how to get the value: got %q", hint)
	}
}

// TestCredentialHintNamesTheTemplate checks that a value that is still the
// template reads as a template, not as a missing value.
func TestCredentialHintNamesTheTemplate(t *testing.T) {
	d := credFixture(t, `{"origins":{"work":{"api_key":"replace_me","second_key":"todo"}}}`)
	hint := originCredentialHint(d, "work")
	if !strings.Contains(hint, "template") {
		t.Errorf("the hint should say the value is still the template: got %q", hint)
	}
}

// TestCredentialHintSaysWhenThereIsNoFile checks that a fleet with no
// auth.json at all says so and says where the file goes.
func TestCredentialHintSaysWhenThereIsNoFile(t *testing.T) {
	d := credFixture(t, "")
	hint := originCredentialHint(d, "work")
	if !strings.Contains(hint, "no auth.json") {
		t.Errorf("the hint should say there is no auth.json: got %q", hint)
	}
	if !strings.Contains(hint, filepath.Join(d.Dir, "auth.json")) {
		t.Errorf("the hint should say where the file goes: got %q", hint)
	}
}

// TestStartFailureNamesTheMissingAuthFile checks that the raw file error
// from the plugin never reaches the operator. It used to read
// "auth.json: open /path/auth.json: no such file or directory", which reads
// like a crash and gives no next step.
func TestStartFailureNamesTheMissingAuthFile(t *testing.T) {
	d := credFixture(t, "")
	raw := errors.New("auth.json: open " + filepath.Join(d.Dir, "auth.json") + ": no such file or directory")
	got := startFailure(raw, d, "laptop")
	if strings.Contains(got, "no such file") || strings.Contains(got, "auth.json: open") {
		t.Errorf("the message must not carry the raw error: got %q", got)
	}
	if !strings.Contains(got, "auth.json") {
		t.Errorf("the message should say which file is missing: got %q", got)
	}
	if !strings.Contains(got, "origins.work.api_key") {
		t.Errorf("the message should say which value goes where: got %q", got)
	}
}
