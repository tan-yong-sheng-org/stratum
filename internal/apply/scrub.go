// Keeping the origin's environment out of the text an agent reads.
//
// An origin adapter holds its credential and its settings in its
// environment. When a call fails, the adapter's own words come back in the
// error, and one of those words can be the credential: an adapter that
// prints its environment on a bad request would put the operator's API key
// into the agent transcript. Spec 119 asks for tool errors to carry neither
// a credential value nor the origin environment, so the values the origin
// was handed are replaced before the text leaves this package.
//
// The same rule holds on the path where the call worked. The transcript is
// the durable copy: a value the agent can read on the machine today is a
// value that lives in the transcript forever, and the operator never asked
// for it to be written down. An adapter that prints its environment on
// every call would put a setting there too. So every value of the origin
// environment is replaced wherever it appears.
//
// What differs is how short a value may be before it is replaced. A
// credential is a secret by declaration - a value from auth.json, a setting
// whose name says it holds one, a variable the operator named in
// `[kit].redact_env` - so a short one is still replaced. A plain setting
// is an ordinary word often enough - "auto", "us-iad", "22" - that
// replacing a short one would rewrite the message around it, so a plain
// setting is replaced only when it is long enough to be more than an
// ordinary word.

package apply

import (
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// redactedValue is what a value is replaced with.
const redactedValue = "[redacted]"

// originSettingPrefix marks the environment variables that carry the origin
// settings the operator wrote in config.toml. Every other name in the
// origin environment is a credential from auth.json.
const originSettingPrefix = "STRATUM_ORIGIN_"

// minSecretLength is the shortest secret worth replacing. One or two
// characters would match too much ordinary text to replace safely.
const minSecretLength = 3

// minHeuristicLength is the shortest value replaced on the strength of its
// variable name alone. A variable called MY_KEY can hold "1", and
// replacing every "1" in a message would mangle it.
const minHeuristicLength = 8

// minSettingLength is the shortest plain setting replaced. A setting is an
// ordinary word often enough - "auto", "us-iad", "22" - that replacing a
// short one would mangle the message around it.
const minSettingLength = 8

// secretNameHints are the fragments that make an environment variable name
// say that its value is a secret.
var secretNameHints = []string{"TOKEN", "KEY", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL"}

// scrubSet holds the values that must not reach an agent.
type scrubSet struct {
	// patterns are the env var name patterns from `[kit].redact_env`.
	patterns []string
	// values are replaced wherever they appear.
	values []string
}

// originScrubSet collects the values that must not reach an agent.
//
// The origin environment holds two kinds of value: the credentials the
// operator put in auth.json and the settings the operator wrote in
// config.toml. The origin also inherits the host environment, so a
// credential the operator exported is reachable from the adapter's own
// words too.
func originScrubSet(d *config.Doc, env map[string]string) scrubSet {
	set := scrubSet{}
	if d != nil && d.Config != nil {
		set.patterns = d.Config.Kit.RedactEnv
	}
	for name, value := range env {
		if value == "" {
			continue
		}
		if strings.HasPrefix(name, originSettingPrefix) {
			if set.named(name) || secretShaped(name) {
				set.add(value, minSecretLength)
			} else {
				set.add(value, minSettingLength)
			}
			continue
		}
		set.add(value, minSecretLength)
	}
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || value == "" {
			continue
		}
		switch {
		case set.named(name):
			set.add(value, minSecretLength)
		case secretShaped(name):
			set.add(value, minHeuristicLength)
		}
	}
	return set
}

// named says whether the operator named this variable in
// `[kit].redact_env`.
func (s scrubSet) named(name string) bool {
	for _, pattern := range s.patterns {
		if globMatch(pattern, name) {
			return true
		}
	}
	return false
}

// secretShaped says whether a variable name says that its value is a
// secret.
func secretShaped(name string) bool {
	upper := strings.ToUpper(name)
	for _, hint := range secretNameHints {
		if strings.Contains(upper, hint) {
			return true
		}
	}
	return false
}

// add records a value that must not reach an agent. The encoded forms of the
// value are recorded too: an adapter that prints a URL puts the value back
// in its encoded shape.
func (s *scrubSet) add(value string, min int) {
	if len(value) < min {
		return
	}
	s.values = append(s.values, value)
	for _, form := range []string{url.QueryEscape(value), url.PathEscape(value)} {
		if form != value {
			s.values = append(s.values, form)
		}
	}
}

// scrub replaces the values that must not leave the kit.
func (s scrubSet) scrub(text string) string {
	if text == "" {
		return text
	}
	if len(s.values) == 0 {
		return text
	}
	return replaceValues(text, s.values)
}

// overlap is how many bytes past the cap a capture keeps, so that a value
// which straddles the cap is still whole in the text the scrub sees.
func (s scrubSet) overlap() int {
	longest := 0
	for _, value := range s.values {
		if len(value) > longest {
			longest = len(value)
		}
	}
	if longest == 0 {
		return 0
	}
	return longest - 1
}

// replaceValues replaces every occurrence of one of the values with the
// redaction marker. The longest value goes first, so a value that contains
// another one does not leave a tail behind.
func replaceValues(text string, values []string) string {
	sorted := make([]string, len(values))
	copy(sorted, values)
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i]) > len(sorted[j]) })
	for _, value := range sorted {
		if value == "" {
			continue
		}
		text = strings.ReplaceAll(text, value, redactedValue)
	}
	return text
}
