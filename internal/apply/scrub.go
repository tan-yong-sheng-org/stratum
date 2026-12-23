// Keeping a credential out of the text an agent reads.
//
// An origin adapter holds its credential in its environment. When a call
// fails, the adapter's own words come back in the error, and one of those
// words can be the credential: an adapter that prints its environment on a
// bad request would put the operator's API key into the agent transcript.
// Spec 119 asks for tool errors to carry no credential value, so the values
// the origin was handed are replaced before the text leaves this package.

package apply

import (
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// redactedValue is what a credential is replaced with.
const redactedValue = "[redacted]"

// minRedactLength is the shortest value worth replacing. A secret of one
// or two characters would match too much ordinary text to replace safely.
const minRedactLength = 4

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

// credentialValues returns the credential values one origin instance holds.
//
// The values come from auth.json, which is where the origin's environment
// gets them from, so they are exactly the values that could show up in what
// the origin prints.
func credentialValues(d *config.Doc, instance string) []string {
	auth, err := loadAuth(d.Dir)
	if err != nil {
		return nil
	}
	creds, ok := auth.Origins[instance]
	if !ok {
		return nil
	}
	values := make([]string, 0, len(creds))
	for _, v := range creds {
		if s, ok := v.(string); ok {
			values = append(values, s)
		}
	}
	return values
}
