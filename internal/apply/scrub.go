// Keeping a credential out of the text an agent reads.
//
// An origin adapter holds its credential in its environment. When a call
// fails, the adapter's own words come back in the error, and one of those
// words can be the credential: an adapter that prints its environment on a
// bad request would put the operator's API key into the agent transcript.
// Spec 119 asks for tool errors to carry neither a credential value nor the
// origin environment, so the values the origin was handed are replaced
// before the text leaves this package.

package apply

import (
	"sort"
	"strings"
)

// redactedValue is what a credential is replaced with.
const redactedValue = "[redacted]"

// minRedactLength is the shortest credential worth replacing. A secret of
// one or two characters would match too much ordinary text to replace
// safely.
const minRedactLength = 4

// minSettingRedactLength is the shortest origin setting worth replacing.
//
// A setting is configuration, not a secret by declaration: a region is
// "auto" and a location is "us-iad". Replacing a word that short would
// mangle the message around it, so a setting has to be long enough to be
// more than an ordinary word - a path, a token, a template name.
const minSettingRedactLength = 8

// originSecretValues returns the values of the origin environment that must
// not reach an agent.
//
// The environment holds two kinds of value: the credentials the operator
// put in auth.json, and the origin settings the operator wrote in
// config.toml. A credential is a secret by declaration, so it is always
// replaced. A setting is configuration, so it is replaced only when it is
// long enough to be more than an ordinary word.
func originSecretValues(env map[string]string) []string {
	values := make([]string, 0, len(env))
	for name, value := range env {
		if value == "" {
			continue
		}
		if strings.HasPrefix(name, "STRATUM_ORIGIN_") && len(value) < minSettingRedactLength {
			continue
		}
		values = append(values, value)
	}
	return values
}

// scrubCredentials replaces every credential value in text.
//
// The longest value goes first: one credential can be the prefix of
// another, and replacing the shorter one first would leave the tail of the
// longer one behind.
func scrubCredentials(text string, values []string) string {
	if text == "" {
		return text
	}
	ordered := make([]string, 0, len(values))
	for _, v := range values {
		if len(v) >= minRedactLength {
			ordered = append(ordered, v)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool { return len(ordered[i]) > len(ordered[j]) })
	for _, v := range ordered {
		text = strings.ReplaceAll(text, v, redactedValue)
	}
	return text
}
