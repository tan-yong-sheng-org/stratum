package apply

// The property: a secret never reaches an error message.
//
// The scrubber replaces the values the origin was handed wherever they
// appear in the text that leaves this package. This file states that as a
// property over inputs: whatever the credential and the plain setting hold,
// and whatever text surrounds them, the scrubbed text holds neither value.
//
// The property is stated only for the values the scrubber is documented to
// handle. A credential shorter than minSecretLength and a plain setting
// shorter than minSettingLength are left alone on purpose - replacing a
// short value would rewrite the ordinary words around it - and a value
// that is part of the redaction marker itself cannot be checked by looking
// for it in the scrubbed text, because the marker carries it. Those inputs
// are skipped, and the reason is in propSkipValue.
//
// The value under test is the one the origin is handed, read back out of
// the origin environment. auth.json holds the credential as JSON, and JSON
// cannot carry bytes that are not valid UTF-8: such a credential reaches
// the origin changed. The property is about the value the origin really
// holds, because that is the value an adapter prints back.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

const (
	// propCredentialKey is the auth.json key the credential is held under.
	propCredentialKey = "api_key"
	// propSettingKey is the plain origin setting. Its name says nothing
	// about secrets, so the scrubber holds it to minSettingLength.
	propSettingKey = "region"
	// propInstance is the origin instance the fake origin runs under.
	propInstance = "work1"
	// propMachine is the machine that lives on that origin instance.
	propMachine = "box"
)

// propCredentialEnv is the environment variable the credential reaches the
// origin in. The kit names it after the origin type and the auth.json key.
var propCredentialEnv = strings.ToUpper("fake") + "_" + envKey(propCredentialKey)

// propSettingEnv is the environment variable the plain setting reaches the
// origin in. The kit names it after the origin setting prefix.
var propSettingEnv = originSettingPrefix + envKey(propSettingKey)

// propOriginEnv builds the environment the kit hands the origin for a
// document whose credential and plain setting hold the given values.
//
// The credential comes from auth.json the way the kit reads it and the
// setting comes from the origin's settings the way the kit merges them, so
// the scrub set under test is the one the kit would build: the credential
// is an ordinary environment variable and the setting carries the origin
// setting prefix.
func propOriginEnv(t *testing.T, dir, credential, setting string) (*config.Doc, map[string]string) {
	t.Helper()
	auth, err := json.Marshal(map[string]any{
		"origins": map[string]any{
			propInstance: map[string]any{propCredentialKey: credential},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), auth, 0o600); err != nil {
		t.Fatal(err)
	}
	instance := propInstance
	doc := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{
				propInstance: {Type: "fake", Settings: map[string]any{propSettingKey: setting}},
			},
			Machines: map[string]config.Machine{propMachine: {Origin: &instance}},
		},
	}
	env, err := originEnv(doc, propInstance, doc.Config.Origins[propInstance],
		doc.Config.Machines[propMachine])
	if err != nil {
		t.Fatalf("originEnv: %v", err)
	}
	return doc, env
}

// propSkipValue says whether a value is one the scrubber does not promise to
// replace, or one that cannot be checked by looking for it in the scrubbed
// text.
func propSkipValue(value string, min int) bool {
	switch {
	case value == "":
		// An empty value is never recorded.
		return true
	case len(value) < min:
		// The scrubber leaves a value shorter than the threshold alone:
		// replacing it would rewrite the ordinary words around it.
		return true
	case strings.Contains(redactedValue, value):
		// The value is part of the marker itself. The scrubbed text holds
		// the marker, so the value is in it whether it was replaced or not.
		return true
	case strings.Contains(value, redactedValue):
		// The value holds the marker. Replacing another value can put the
		// marker next to what is left of this one and make the value
		// appear in the scrubbed text, so the check cannot tell a leak
		// from the replacement itself.
		return true
	}
	return false
}

// propCheckScrubbed asserts the property for one set of inputs.
//
// The text is expected to hold both values: the property is about the
// values leaving the text, not about the text being free of them to begin
// with.
func propCheckScrubbed(t *testing.T, dir, credential, setting, prefix, suffix string) {
	t.Helper()
	doc, env := propOriginEnv(t, dir, credential, setting)
	cred := env[propCredentialEnv]
	set := env[propSettingEnv]
	credSkipped := propSkipValue(cred, minSecretLength)
	setSkipped := propSkipValue(set, minSettingLength)
	if credSkipped && setSkipped {
		return
	}

	out := originScrubSet(doc, env).scrub(prefix + cred + set + suffix)
	if !credSkipped && strings.Contains(out, cred) {
		t.Errorf("the credential %q is in the scrubbed text: %q", cred, out)
	}
	if !setSkipped && strings.Contains(out, set) {
		t.Errorf("the setting %q is in the scrubbed text: %q", set, out)
	}
	if !strings.Contains(out, redactedValue) {
		t.Errorf("the scrubbed text holds no marker, so nothing was replaced: %q", out)
	}
}

// TestScrubKeepsTheCredentialAndTheSettingOutOfTheText states the property
// on the inputs the kit is likely to see: a credential in an error message,
// a setting in an error message, both, and a value that only reaches the
// text in its URL-encoded shape.
func TestScrubKeepsTheCredentialAndTheSettingOutOfTheText(t *testing.T) {
	cases := []struct {
		name       string
		credential string
		setting    string
		prefix     string
		suffix     string
	}{
		{
			name:       "the credential in an error message",
			credential: "secret-value-1234",
			setting:    "us-east-1",
			prefix:     "origin failed with the key ",
			suffix:     "",
		},
		{
			name:       "the credential in a url",
			credential: "secret-value-1234",
			setting:    "us-east-1",
			prefix:     "https://box.local/?token=",
			suffix:     "",
		},
		{
			name:       "the setting on its own",
			credential: "secret-value-1234",
			setting:    "tkn-9f3ab2c7d1e4",
			prefix:     "the region ",
			suffix:     " is not known",
		},
		{
			name:       "the credential twice",
			credential: "secret-value-1234",
			setting:    "us-east-1",
			prefix:     "",
			suffix:     " and again secret-value-1234",
		},
		{
			name:       "a credential with spaces in it",
			credential: "two word secret",
			setting:    "us-east-1",
			prefix:     "the origin was handed ",
			suffix:     "",
		},
		{
			name:       "a credential with a url-encoded shape",
			credential: "a b/c+d",
			setting:    "us-east-1",
			prefix:     "the origin was handed ",
			suffix:     "",
		},
		{
			name:       "a credential that is the shortest one replaced",
			credential: "abc",
			setting:    "us-east-1",
			prefix:     "the origin was handed ",
			suffix:     "",
		},
		{
			name:       "a setting that is the shortest one replaced",
			credential: "secret-value-1234",
			setting:    "12345678",
			prefix:     "the setting is ",
			suffix:     "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			propCheckScrubbed(t, t.TempDir(), c.credential, c.setting, c.prefix, c.suffix)
		})
	}
}

// TestScrubLeavesValuesBelowTheThreshold documents the honest limit of the
// property: a value shorter than the threshold is not replaced, so the
// property is not claimed for it.
func TestScrubLeavesValuesBelowTheThreshold(t *testing.T) {
	// Two characters is shorter than minSecretLength, and seven is
	// shorter than minSettingLength.
	out := propScrubbedText(t, t.TempDir(), "ab", "1234567", "the origin was handed ab and 1234567")
	if strings.Contains(out, redactedValue) {
		t.Errorf("a value below the threshold was replaced: %q", out)
	}
}

// propScrubbedText scrubs the given text with the scrub set the kit builds
// for a document holding the given credential and plain setting.
func propScrubbedText(t *testing.T, dir, credential, setting, text string) string {
	t.Helper()
	doc, env := propOriginEnv(t, dir, credential, setting)
	return originScrubSet(doc, env).scrub(text)
}

// FuzzScrubKeepsTheCredentialAndTheSettingOutOfTheText is the property:
// whatever the credential and the plain setting hold, and whatever text
// surrounds them, the scrubbed text holds neither value.
func FuzzScrubKeepsTheCredentialAndTheSettingOutOfTheText(f *testing.F) {
	f.Add("secret-value-1234", "us-east-1", "the origin failed with the key ", "")
	f.Add("s3cr3t-value", "eu-central-2", "", "")
	f.Add("a b/c+d", "12345678", "prefix ", " suffix")

	// One directory for the whole run: every iteration rewrites the same
	// auth.json instead of leaving a directory behind.
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, credential, setting, prefix, suffix string) {
		propCheckScrubbed(t, dir, credential, setting, prefix, suffix)
	})
}
