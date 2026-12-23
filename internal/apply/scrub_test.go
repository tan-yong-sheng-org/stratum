package apply

import (
	"fmt"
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
// The url branch hands out a URL that carries the credential, and fails on
// the port "fail" with the credential at the end of its message.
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
  url)
    if [ "$3" = "fail" ]; then
      printf 'the url failed with %s' "$FAKE_API_KEY" >&2
      exit 4
    fi
    printf 'https://box.local/?token=%s\n' "$FAKE_API_KEY"
    exit 0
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

// scrubPlainSetting is an origin setting that is ordinary configuration:
// a region. It is part of the origin environment, so it is replaced wherever
// it appears, but it is long enough to be more than an ordinary word.
const scrubPlainSetting = "us-east-1"

// scrubDocWith builds a document whose fake origin holds the given
// credential and the given settings.
func scrubDocWith(t *testing.T, credential string, settings map[string]any, verbs ...string) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(scrubOriginScript), 0o755); err != nil {
		t.Fatal(err)
	}
	auth := `{"origins":{"work1":{"api_key":"` + credential + `"}}}`
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	instance := "work1"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake", Settings: settings}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: verbs},
		},
	}
}

// scrubDoc builds the document the tests share: one credential and one
// setting whose name says it holds a token.
func scrubDoc(t *testing.T, verbs ...string) *config.Doc {
	t.Helper()
	return scrubDocWith(t, scrubCredential, map[string]any{"api_token": scrubSetting}, verbs...)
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

// TestAPlainSettingIsReplacedInTheOutputOfACommandThatWorked proves the
// transcript is clean on the path where the call worked too. The origin
// environment does not reach the agent, not only in the error.
func TestAPlainSettingIsReplacedInTheOutputOfACommandThatWorked(t *testing.T) {
	d := scrubDocWith(t, scrubCredential, map[string]any{"region": scrubPlainSetting}, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printenv", "STRATUM_ORIGIN_REGION"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, scrubPlainSetting) {
		t.Fatalf("the output carries the origin setting: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestAPlainSettingIsReplacedWhenTheCommandFailed proves the same setting is
// replaced in the error text of a call that failed, where the origin tends
// to dump its environment.
func TestAPlainSettingIsReplacedWhenTheCommandFailed(t *testing.T) {
	d := scrubDocWith(t, scrubCredential, map[string]any{"region": scrubPlainSetting}, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"bash", "-c",
		`printf '%s' "$STRATUM_ORIGIN_REGION" >&2; exit 1`}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if res.ExitCode == 0 {
		t.Fatal("want the command to fail, got a zero exit code")
	}
	if strings.Contains(res.Stderr, scrubPlainSetting) {
		t.Fatalf("the error carries the origin setting: %q", res.Stderr)
	}
	if !strings.Contains(res.Stderr, redactedValue) {
		t.Fatalf("the error does not mark the redaction: %q", res.Stderr)
	}
}

// TestTheNamedSettingIsReplacedEverywhere proves the operator's escape
// hatch: a setting named in `[kit].redact_env` is replaced wherever it
// appears, however short its value is.
func TestTheNamedSettingIsReplacedEverywhere(t *testing.T) {
	d := scrubDocWith(t, scrubCredential, map[string]any{"region": "us-iad"}, "exec")
	d.Config.Kit.RedactEnv = []string{"STRATUM_ORIGIN_REGION"}

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printenv", "STRATUM_ORIGIN_REGION"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, "us-iad") {
		t.Fatalf("the output carries the named setting: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestAShortOrdinarySettingIsLeftAlone proves the floor on a plain setting.
// A short value is an ordinary word often enough - a region code, a port -
// that replacing it would rewrite the text around it. The operator's way out
// is to name it in `[kit].redact_env`.
func TestAShortOrdinarySettingIsLeftAlone(t *testing.T) {
	d := scrubDocWith(t, scrubCredential, map[string]any{"region": "us-iad"}, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printenv", "STRATUM_ORIGIN_REGION"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if !strings.Contains(res.Stdout, "us-iad") {
		t.Fatalf("the output lost the short setting: %q", res.Stdout)
	}
}

// TestTheScrubReplacesAShortCredential proves a credential of three
// characters is replaced too: a credential that short is rare, and a
// credential that leaks is worse.
func TestTheScrubReplacesAShortCredential(t *testing.T) {
	d := scrubDocWith(t, "abc", nil, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printenv", "FAKE_API_KEY"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, "abc") {
		t.Fatalf("the output carries the credential: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestExecKeepsTheHostSecretOutOfTheOutput proves a secret the operator
// exported on the host is replaced too: the origin inherits the host
// environment, so its words can carry a host secret.
func TestExecKeepsTheHostSecretOutOfTheOutput(t *testing.T) {
	t.Setenv("SCRUB_TEST_HOST_TOKEN", "host-secret-value")
	d := scrubDoc(t, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printenv", "SCRUB_TEST_HOST_TOKEN"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, "host-secret-value") {
		t.Fatalf("the output carries the host secret: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestPortURLKeepsTheCredentialOutOfTheURL proves the URL an origin hands
// out is scrubbed like any other text that reaches an agent.
func TestPortURLKeepsTheCredentialOutOfTheURL(t *testing.T) {
	d := scrubDoc(t, "url")

	url, err := PortURL(d, "box", "8080")
	if err != nil {
		t.Fatalf("port url: %v", err)
	}
	if strings.Contains(url, scrubCredential) {
		t.Fatalf("the url carries the credential: %s", url)
	}
	if !strings.Contains(url, redactedValue) {
		t.Fatalf("the url does not mark the redaction: %s", url)
	}
}

// TestTheScrubReplacesAnEncodedCredential proves the encoded form of a
// credential is replaced too: an adapter that prints a URL puts the
// credential back in its encoded shape.
func TestTheScrubReplacesAnEncodedCredential(t *testing.T) {
	d := scrubDocWith(t, "sec/ret+val", nil, "exec")

	res, err := Exec(d, ExecOptions{Host: "box", Command: []string{"printf", "%s", "sec%2Fret%2Bval"}})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, "sec%2Fret%2Bval") {
		t.Fatalf("the output carries the encoded credential: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestTheScrubReplacesAValueSplitByTheCap proves a value that straddles the
// output cap is still whole in the text the scrub sees, so it is replaced
// whole instead of leaking its first half.
func TestTheScrubReplacesAValueSplitByTheCap(t *testing.T) {
	d := scrubDoc(t, "exec")
	cap := 40
	opts := ExecOptions{Host: "box", Command: []string{"bash", "-c",
		`printf '%s%s' ` + strings.Repeat("x", 25) + ` "$FAKE_API_KEY"`}}
	opts.stdoutCap = &cap

	res, err := Exec(d, opts)
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if strings.Contains(res.Stdout, scrubCredential) {
		t.Fatalf("the output carries the credential: %q", res.Stdout)
	}
	if strings.Contains(res.Stdout, "ojihps") {
		t.Fatalf("the output carries part of the credential: %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestTheScrubDoesNotGrowTheAnswerPastTheCap proves replacing a value
// cannot push the answer past the cap: the cap is a bound the agent reads
// as a bound.
func TestTheScrubDoesNotGrowTheAnswerPastTheCap(t *testing.T) {
	d := scrubDocWith(t, "abcd", nil, "exec")
	cap := 64
	opts := ExecOptions{Host: "box", Command: []string{"bash", "-c", "printf 'abcd%.0s' {1..100}"}}
	opts.stdoutCap = &cap

	res, err := Exec(d, opts)
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	marker := fmt.Sprintf("\n[stratum: output truncated at %d bytes]\n", cap)
	if len(res.Stdout) > cap+len(marker) {
		t.Fatalf("the answer is %d bytes, over the cap of %d: %q", len(res.Stdout), cap, res.Stdout)
	}
	if !strings.Contains(res.Stdout, redactedValue) {
		t.Fatalf("the output does not mark the redaction: %q", res.Stdout)
	}
}

// TestTheScrubReplacesAValueAtTheEdgeOfTheError proves the scrub runs
// before the trim: a value at the end of the message carries the spaces
// around it, and a trim first would take them away.
func TestTheScrubReplacesAValueAtTheEdgeOfTheError(t *testing.T) {
	d := scrubDocWith(t, " spaced-secret ", nil, "url")

	_, err := PortURL(d, "box", "fail")
	if err == nil {
		t.Fatal("want a failure from the origin, got none")
	}
	if strings.Contains(err.Error(), "spaced-secret") {
		t.Fatalf("the error carries the credential: %s", err)
	}
	if !strings.Contains(err.Error(), redactedValue) {
		t.Fatalf("the error does not mark the redaction: %s", err)
	}
}

// TestReplaceValuesReplacesTheLongestFirst proves a credential that is the
// prefix of another is replaced whole.
func TestReplaceValuesReplacesTheLongestFirst(t *testing.T) {
	got := replaceValues("the key is secret-value-1234 here",
		[]string{"secret-value-123", "secret-value-1234"})
	if got != "the key is "+redactedValue+" here" {
		t.Fatalf("text: got %q, want the longer value replaced whole", got)
	}
}
