package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// scrubOriginScript is an origin that fails and says what it was handed,
// the way an adapter that dumps its environment on a bad request would.
//
// The pull branch is the one the transfer path uses; the exec branch runs
// the command it is given, so a command can print the credential itself.
const scrubOriginScript = `#!/usr/bin/env bash
case "$1" in
  exec)
    shift 2
    [ "$1" = "--" ] && shift
    bash -c "$2"
    exit $?
    ;;
  pull)
    printf 'origin failed with the key %s and the setting %s\n' "$FAKE_API_KEY" "$STRATUM_ORIGIN_API_TOKEN" >&2
    exit 3
    ;;
esac
exit 0
`

// scrubCredential is the secret the fake origin is handed.
const scrubCredential = "secret-value-1234"

// scrubSetting is an origin setting the fake origin is handed. It is
// configuration the operator wrote, not a credential, but it is part of the
// origin environment all the same.
const scrubSetting = "tkn-9f3ab2c7d1e4"

// scrubDoc builds a document whose fake origin holds one credential.
func scrubDoc(t *testing.T, verbs ...string) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(scrubOriginScript), 0o755); err != nil {
		t.Fatal(err)
	}
	auth := `{"origins":{"work1":{"api_key":"` + scrubCredential + `"}}}`
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	instance := "work1"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{instance: {Type: "fake",
				Settings: map[string]any{"api_token": scrubSetting}}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: verbs},
		},
	}
}

// TestPullKeepsTheCredentialOutOfTheError proves a failed transfer does not
// carry the credential the origin was handed.
func TestPullKeepsTheCredentialOutOfTheError(t *testing.T) {
	d := scrubDoc(t, "pull")
	remote := filepath.Join(t.TempDir(), "payload")
	if err := os.WriteFile(remote, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := Pull(d, TransferOptions{Host: "box", Remote: remote, Local: filepath.Join(t.TempDir(), "out")})
	if err == nil {
		t.Fatal("want a failure from the origin, got none")
	}
	if strings.Contains(err.Error(), scrubCredential) {
		t.Fatalf("the error carries the credential: %s", err)
	}
	if !strings.Contains(err.Error(), redactedValue) {
		t.Fatalf("the error does not mark the redaction: %s", err)
	}
}

// TestExecKeepsTheCredentialOutOfTheOutput proves the command's own output
// does not carry the credential either.
func TestExecKeepsTheCredentialOutOfTheOutput(t *testing.T) {
	d := scrubDoc(t, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printenv", "FAKE_API_KEY"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, scrubCredential) {
		t.Fatalf("the output carries the credential: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestPullKeepsTheOriginSettingOutOfTheError proves the origin environment
// is kept out of the error too, not only the credentials from auth.json.
func TestPullKeepsTheOriginSettingOutOfTheError(t *testing.T) {
	d := scrubDoc(t, "pull")
	remote := filepath.Join(t.TempDir(), "payload")
	if err := os.WriteFile(remote, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := Pull(d, TransferOptions{Host: "box", Remote: remote, Local: filepath.Join(t.TempDir(), "out")})
	if err == nil {
		t.Fatal("want a failure from the origin, got none")
	}
	if strings.Contains(err.Error(), scrubSetting) {
		t.Fatalf("the error carries the origin setting: %s", err)
	}
	if !strings.Contains(err.Error(), redactedValue) {
		t.Fatalf("the error does not mark the redaction: %s", err)
	}
}

// TestOriginSecretValuesLeavesAnOrdinarySettingAlone proves a setting that
// is an ordinary word stays readable in the message around it.
func TestOriginSecretValuesLeavesAnOrdinarySettingAlone(t *testing.T) {
	env := map[string]string{
		"FAKE_API_KEY":          scrubCredential,
		"STRATUM_ORIGIN_REGION": "auto",
	}
	got := scrubCredentials("the region auto and the key "+scrubCredential, originSecretValues(env))
	if !strings.Contains(got, "the region auto") {
		t.Fatalf("text: got %q, want the ordinary setting left alone", got)
	}
	if strings.Contains(got, scrubCredential) {
		t.Fatalf("text: got %q, want the credential replaced", got)
	}
}

// TestScrubCredentialsReplacesTheLongestFirst proves a credential that is
// the prefix of another is replaced whole.
func TestScrubCredentialsReplacesTheLongestFirst(t *testing.T) {
	got := scrubCredentials("the key is secret-value-1234 here",
		[]string{"secret-value-123", "secret-value-1234"})
	if got != "the key is "+redactedValue+" here" {
		t.Fatalf("text: got %q, want the longer value replaced whole", got)
	}
}

// TestScrubCredentialsLeavesAShortValueAlone proves a value too short to be
// a secret is left as it is: it would match too much ordinary text.
func TestScrubCredentialsLeavesAShortValueAlone(t *testing.T) {
	got := scrubCredentials("the abc stays", []string{"abc"})
	if got != "the abc stays" {
		t.Fatalf("text: got %q, want it unchanged", got)
	}
}
