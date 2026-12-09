package clientcheck

import "testing"

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.4.277", "0.2.0", 1},
		{"1.4.277", "1.4.277", 0},
		{"1.4.277", "1.4.278", -1},
		{"0.1.16-nightly.20261209.5954", "0.1.16", -1},
		{"0.1.16-nightly.20261209.5954", "0.1.15", 1},
		{"0.1.16-nightly.1", "0.1.16-nightly.2", -1},
		{"0.1.16-alpha", "0.1.16-beta", -1},
		{"0.1.16-1", "0.1.16-alpha", -1}, // numeric sorts before alphanumeric
		{"2.0.0", "10.0.0", -1},          // numeric, not lexicographic
	}
	for _, c := range cases {
		got, err := compareVersions(c.a, c.b)
		if err != nil {
			t.Fatalf("compareVersions(%q, %q): %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestParseVersionIgnoresSurroundingWords(t *testing.T) {
	for _, in := range []string{
		"orca-ide 1.4.277",
		"t3 v0.1.16-nightly.20261209.5954",
		"hc 0.1.23",
		"version 2.3.4 (build 99)",
	} {
		if _, err := parseVersion(in); err != nil {
			t.Errorf("parseVersion(%q): %v", in, err)
		}
	}
	if _, err := parseVersion("no version here"); err == nil {
		t.Error("parseVersion accepted a string with no version")
	}
}
