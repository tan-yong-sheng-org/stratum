package version

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// The schema and the Go validator must agree on what a version is, or
// a config can pass one and be refused by the other.
func TestSchemaPatternAgreesWithTheGrammar(t *testing.T) {
	raw, err := os.ReadFile("../../config/schema/client.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties struct {
			Preflight struct {
				Items struct {
					Properties struct {
						MinVersion struct {
							Pattern string `json:"pattern"`
						} `json:"min_version"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"preflight"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	pat := doc.Properties.Preflight.Items.Properties.MinVersion.Pattern
	if pat == "" {
		t.Fatal("the schema has no pattern for min_version")
	}
	re := regexp.MustCompile(pat)

	cases := []string{
		"1.2.3", "0.0.0", "1.4.277", "0.1.16-nightly.20261209.5954",
		"1.2.3-rc.1", "1.2.3-0", "1.2.3+build.7", "1.2.3-rc.1+build.7",
		"1.2.3.4", "1.2", "banana", "", "v1.2.3", "1.2.3-", "1.2.3 rc",
		"1.2.3-rc..1", "1.2.3+a..b",
		// A number part of any length is a version: a timestamp-shaped
		// build number is the usual one, and the schema accepts it.
		"1.2026120912.0",
		// A prerelease identifier must not be empty, so a trailing dot
		// is not part of the version.
		"1.2.3-rc.",
	}
	for _, c := range cases {
		want := re.MatchString(c)
		if got := Valid(c); got != want {
			t.Errorf("%q: schema says %v, grammar says %v", c, want, got)
		}
	}
}
