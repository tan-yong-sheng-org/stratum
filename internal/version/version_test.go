package version

import "testing"

func TestParseReadsAVersionOutOfSurroundingText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"orca-ide 1.4.277", "1.4.277"},
		{"t3 v0.1.16-nightly.20261209.5954", "0.1.16-nightly.20261209.5954"},
		{"hc 0.1.23", "0.1.23"},
		{"version 2.3.4 (build 99)", "2.3.4"},
		{"1.2.3", "1.2.3"},
		{"1.2.3-rc.1+build.7", "1.2.3-rc.1+build.7"},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.in, err)
		}
		if got.String() != c.want {
			t.Errorf("Parse(%q) = %q, want %q", c.in, got.String(), c.want)
		}
	}
}

// A version with more parts than X.Y.Z has no version this package
// will read. Taking the first three parts would promote
// "1.2.3.4-rc1" to the release 1.2.3, which is the opposite of what a
// prerelease means.
func TestParseRefusesAVersionWithExtraParts(t *testing.T) {
	for _, in := range []string{"1.2.3.4", "1.2.3.4-rc1", "2.0.0.1"} {
		got, err := Parse(in)
		if err == nil {
			t.Errorf("Parse(%q) = %q, want an error", in, got.String())
		}
	}
}

// The same string, read as a whole and as text, must agree.
func TestValidMatchesTheGrammarParseReads(t *testing.T) {
	valid := []string{
		"1.2.3", "0.0.0", "1.4.277", "0.1.16-nightly.20261209.5954",
		"1.2.3-rc.1", "1.2.3-0", "1.2.3+build.7", "1.2.3-rc.1+build.7",
	}
	for _, s := range valid {
		if !Valid(s) {
			t.Errorf("Valid(%q) = false, want true", s)
		}
	}
	invalid := []string{
		"1.2", "1.2.3.4", "1.2.3.4-rc1", "banana", "", "1.2.3-",
		"v1.2.3", "1.2.3+", "-1.2.3", "1.2.3 rc",
		// A prerelease that ends in a dot is not one the grammar
		// accepts, so it must not read as a version either.
		"1.2.3-rc.", "1.2.3-rc..1", "1.2.3-.",
	}
	for _, s := range invalid {
		if Valid(s) {
			t.Errorf("Valid(%q) = true, want false", s)
		}
	}
}

// A number part may be as long as the grammar allows, and it is
// compared by value rather than refused. The grammar a client.toml uses
// accepts any number of digits, so a part that does not fit in an int
// must not be a version the kit refuses to compare.
func TestValidAcceptsANumberPartOfAnyLength(t *testing.T) {
	for _, s := range []string{"1.2026120912.0", "2026120912.1.0", "1.2.123456789012345678"} {
		if !Valid(s) {
			t.Errorf("Valid(%q) = false, want true", s)
		}
	}
}

func TestCompareOrdersNumberPartsByValueNotByText(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		// A longer part is the larger one, even when the text sorts
		// the other way round.
		{"1.2.10", "1.2.9", 1},
		{"1.2.9", "1.2.10", -1},
		{"1.2026120912.0", "1.2026120911.0", 1},
		{"1.2026120911.0", "1.2026120912.0", -1},
		// A part of ten digits is larger than any nine-digit one.
		{"1.1000000000.0", "1.999999999.0", 1},
		// Leading zeros are the same value.
		{"1.2.3", "1.2.03", 0},
		{"1.2.03", "1.2.3", 0},
		{"1.02.3", "1.2.3", 0},
	}
	for _, c := range cases {
		got, err := Compare(c.a, c.b)
		if err != nil {
			t.Fatalf("Compare(%q, %q): %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// A prerelease must never read as the release it precedes.
func TestParseKeepsThePrerelease(t *testing.T) {
	got, err := Parse("t3 v0.1.16-nightly.20261209.5954")
	if err != nil {
		t.Fatal(err)
	}
	if got.String() == "0.1.16" {
		t.Error("a prerelease was read as the release")
	}
	if len(got.Pre) != 3 {
		t.Errorf("Pre = %v, want three identifiers", got.Pre)
	}
}

func TestCompareOrdersVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.4.277", "0.2.0", 1},
		{"1.4.277", "1.4.277", 0},
		{"1.4.277", "1.4.278", -1},
		{"2.0.0", "10.0.0", -1}, // numeric, not lexicographic

		// A prerelease sorts before the release it precedes.
		{"0.1.16-nightly.20261209.5954", "0.1.16", -1},
		{"0.1.16", "0.1.16-nightly.20261209.5954", 1},
		{"0.1.16-nightly.20261209.5954", "0.1.15", 1},

		// Identifiers compare left to right.
		{"0.1.16-nightly.1", "0.1.16-nightly.2", -1},
		{"0.1.16-alpha", "0.1.16-beta", -1},
		{"0.1.16-alpha.1", "0.1.16-alpha.2", -1},

		// A numeric identifier sorts before an alphanumeric one.
		{"0.1.16-1", "0.1.16-alpha", -1},
		{"0.1.16-alpha", "0.1.16-1", 1},

		// A longer set of identifiers outranks a shorter one.
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha", 1},
	}
	for _, c := range cases {
		got, err := Compare(c.a, c.b)
		if err != nil {
			t.Fatalf("Compare(%q, %q): %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// A numeric identifier is compared by value, so leading zeros do not
// change it: 01 and 1 are the same identifier.
func TestCompareReadsNumericIdentifiersByValue(t *testing.T) {
	got, err := Compare("1.0.0-alpha.01", "1.0.0-alpha.1")
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Errorf("Compare = %d, want 0: 01 and 1 are the same value", got)
	}
}

// A numeric identifier too large for an int still compares by value,
// not as text.
func TestCompareReadsVeryLargeNumericIdentifiers(t *testing.T) {
	got, err := Compare("1.0.0-99999999999999999999999", "1.0.0-99999999999999999999998")
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Errorf("Compare = %d, want 1", got)
	}
	got, err = Compare("1.0.0-99999999999999999999999", "1.0.0-100000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	if got != -1 {
		t.Errorf("Compare = %d, want -1", got)
	}
}

// Build metadata does not change the order.
func TestCompareIgnoresBuildMetadata(t *testing.T) {
	got, err := Compare("1.2.3+build.1", "1.2.3+build.2")
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Errorf("Compare = %d, want 0", got)
	}
}

// A version this package cannot read is refused, never guessed.
func TestCompareRefusesUnreadableVersions(t *testing.T) {
	for _, c := range [][2]string{
		{"1.2.3.4", "1.2.3"},
		{"1.2.3", "banana"},
		{"", "1.2.3"},
	} {
		if _, err := Compare(c[0], c[1]); err == nil {
			t.Errorf("Compare(%q, %q) = nil error, want an error", c[0], c[1])
		}
	}
}

// The three client CLIs this kit ships, and the versions they print.
// Their real output was recorded; the test does not need the CLIs
// installed.
func TestTheShippedCLIVersionsParse(t *testing.T) {
	cases := []struct {
		out  string
		want string
	}{
		{"orca-ide 1.4.277\n", "1.4.277"},
		{"t3 v0.1.16-nightly.20261209.5954\n", "0.1.16-nightly.20261209.5954"},
		{"hc 0.1.23\n", "0.1.23"},
	}
	for _, c := range cases {
		p, err := Parse(c.out)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.out, err)
		}
		if p.String() != c.want {
			t.Errorf("Parse(%q) = %q, want %q", c.out, p.String(), c.want)
		}
	}
}
