// Package version reads and compares the X.Y.Z versions that client CLIs
// report.
//
// One grammar serves both jobs. The client plugin validator refuses a
// min_version this package cannot read, and the preflight check compares
// the version a binary reports against it. When each side held its own
// pattern they could drift, and a config that passed validation could
// still fail at link time with "could not compare", so the grammar
// lives here once.
//
// The three client CLIs print "orca-ide 1.4.277", "t3
// v0.1.16-nightly.20261209.5954" and "hc 0.1.23", so a leading v and
// surrounding words are ignored.
package version

import (
	"fmt"
	"strings"
)

// Parsed is a version split into its parts.
type Parsed struct {
	// Num holds the major, minor and patch numbers, as the DIGIT
	// STRINGS they were written as.
	//
	// The numbers are kept as text rather than as ints so that a part
	// of any length is read correctly. The grammar a client.toml uses
	// accepts any number of digits, and a part that does not fit in an
	// int is not a version the kit should refuse to compare - a
	// timestamp-shaped build number is the usual one. Comparing the
	// text by length and then lexicographically gives the numeric
	// order without an overflow.
	Num [3]string
	// Pre holds the prerelease identifiers, empty when the version
	// carries no prerelease.
	Pre []string
	// Build holds the build metadata, empty when there is none.
	Build string
}

// String renders the version back to text.
func (p Parsed) String() string {
	s := fmt.Sprintf("%s.%s.%s", p.Num[0], p.Num[1], p.Num[2])
	if len(p.Pre) > 0 {
		s += "-" + strings.Join(p.Pre, ".")
	}
	if p.Build != "" {
		s += "+" + p.Build
	}
	return s
}

// Parse reads the first version in s. Text around the version is
// ignored, so the output of a --version line parses the same as the
// version itself.
//
// A string that holds more than a version is refused rather than
// truncated: "1.2.3.4" has no version in it that this package will
// read, because taking its first three parts would silently promote a
// four-part or prerelease build to a release.
func Parse(s string) (Parsed, error) {
	for i := 0; i < len(s); i++ {
		if i > 0 && wordChar(s[i-1]) {
			// The version cannot start in the middle of a word.
			continue
		}
		p, n, ok := parseAt(s[i:])
		if !ok {
			continue
		}
		if i+n < len(s) && wordChar(s[i+n]) {
			// Something is attached to the version, so this is not
			// the whole of it.
			continue
		}
		return p, nil
	}
	return Parsed{}, fmt.Errorf("not an X.Y.Z version: %q", strings.TrimSpace(s))
}

// Valid reports whether s is exactly one version, so a config can be
// checked against the same grammar the comparison uses.
//
// A leading v is not part of a version: it is a label some CLIs print,
// and a min_version in a client.toml is written without one.
func Valid(s string) bool {
	if strings.HasPrefix(s, "v") {
		return false
	}
	_, n, ok := parseAt(s)
	return ok && n == len(s)
}

// parseAt reads a version at the start of t and reports how many bytes
// it used.
func parseAt(t string) (Parsed, int, bool) {
	var p Parsed
	i := 0
	if i < len(t) && t[i] == 'v' {
		i++
	}
	for k := 0; k < 3; k++ {
		j := i
		for j < len(t) && isDigit(t[j]) {
			j++
		}
		if j == i {
			return Parsed{}, 0, false
		}
		// The part is kept as the digits it was written as, so a part
		// of any length is read correctly and compared by value.
		p.Num[k] = t[i:j]
		i = j
		if k < 2 {
			if i >= len(t) || t[i] != '.' {
				return Parsed{}, 0, false
			}
			i++
		}
	}
	if i < len(t) && t[i] == '-' {
		j := i + 1
		for {
			k := j
			for k < len(t) && preChar(t[k]) {
				k++
			}
			if k == j {
				break
			}
			p.Pre = append(p.Pre, t[j:k])
			j = k
			if j < len(t) && t[j] == '.' {
				// A dot continues the prerelease only when another
				// identifier follows it. A trailing dot would make the
				// version one this package accepts and the grammar a
				// client.toml uses rejects.
				if j+1 >= len(t) || !preChar(t[j+1]) {
					return Parsed{}, 0, false
				}
				j++
				continue
			}
			break
		}
		if len(p.Pre) == 0 {
			return Parsed{}, 0, false
		}
		i = j
	}
	if i < len(t) && t[i] == '+' {
		j := i + 1
		for j < len(t) && buildChar(t[j]) {
			j++
		}
		// Build metadata is dotted parts, none of them empty.
		if j == i+1 || strings.HasPrefix(t[i+1:], ".") || strings.HasSuffix(t[i+1:j], ".") ||
			strings.Contains(t[i+1:j], "..") {
			return Parsed{}, 0, false
		}
		p.Build = t[i+1 : j]
		i = j
	}
	return p, i, true
}

// Compare compares two versions. It returns -1, 0 or 1, and an error
// when either version cannot be read.
//
// The ordering is the one semver defines: a version with a prerelease
// sorts before the same version without one, so a nightly of 0.1.16 is
// not 0.1.16 and a check that requires 0.1.16 does not pass on it.
// Prerelease identifiers are compared left to right, numeric
// identifiers by value and before alphanumeric ones, and a longer set of
// identifiers outranks a shorter one when the preceding ones are equal.
// Build metadata does not affect the order.
func Compare(a, b string) (int, error) {
	pa, err := Parse(a)
	if err != nil {
		return 0, err
	}
	pb, err := Parse(b)
	if err != nil {
		return 0, err
	}
	for i := range pa.Num {
		if pa.Num[i] != pb.Num[i] {
			// The parts are digit strings, so the numeric order is
			// the longer one first, and equal lengths compare
			// lexicographically. Leading zeros make the texts differ
			// while the values match, so they are compared as
			// numbers: strip them, and treat an empty part as zero.
			a, b := strings.TrimLeft(pa.Num[i], "0"), strings.TrimLeft(pb.Num[i], "0")
			if len(a) != len(b) {
				if len(a) < len(b) {
					return -1, nil
				}
				return 1, nil
			}
			if a != b {
				if a < b {
					return -1, nil
				}
				return 1, nil
			}
		}
	}
	switch {
	case len(pa.Pre) == 0 && len(pb.Pre) == 0:
		return 0, nil
	case len(pa.Pre) == 0:
		return 1, nil
	case len(pb.Pre) == 0:
		return -1, nil
	}
	for i := 0; i < len(pa.Pre) && i < len(pb.Pre); i++ {
		c := compareIdentifier(pa.Pre[i], pb.Pre[i])
		if c != 0 {
			return c, nil
		}
	}
	// Every identifier compared equal, so the one with more of them
	// outranks the other.
	switch {
	case len(pa.Pre) < len(pb.Pre):
		return -1, nil
	case len(pa.Pre) > len(pb.Pre):
		return 1, nil
	}
	return 0, nil
}

// compareIdentifier compares two prerelease identifiers. A numeric
// identifier sorts before an alphanumeric one, as semver says.
func compareIdentifier(a, b string) int {
	an, bn := numeric(a), numeric(b)
	switch {
	case an && bn:
		return compareNumeric(a, b)
	case an:
		return -1
	case bn:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// numeric reports whether s is made of digits only. A numeric
// identifier is compared by value, so leading zeros do not change it.
func numeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isDigit(byte(r)) {
			return false
		}
	}
	return true
}

// compareNumeric compares two numeric identifiers by value. The value is
// read as text rather than as a number, so an identifier too large for
// an int still compares correctly.
func compareNumeric(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// preChar reports whether c can appear in a prerelease identifier.
func preChar(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '-'
}

// buildChar reports whether c can appear in build metadata.
func buildChar(c byte) bool { return preChar(c) || c == '.' }

// wordChar reports whether c can be part of a version token, so a
// version cannot be read out of the middle of one.
func wordChar(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		c == '.' || c == '-' || c == '+' || c == '_'
}
