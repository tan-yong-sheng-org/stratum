// Package preflight evaluates the read-only checks a client plugin
// declares before it is linked.
//
// A client pairs a machine with an app by running the app's CLI, so the
// link fails late and inside a shell script when the CLI is missing, too
// old, or not the build the plugin expects. The client declares those
// checks in client.toml instead, and both `stratum apply` and
// `stratum doctor` run them here, so the plan and the diagnostic cannot
// disagree about what a client needs.
//
// Every check is read-only: it looks the binary up on PATH and, for a
// version check, asks the binary for its version. Nothing here starts a
// service, mints a token, or writes state, which is what lets doctor run
// the same checks without a live host.
package clientcheck

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Severity of a finding. A blocking finding stops apply; a warning is
// reported and the link continues.
const (
	Blocking = "blocking"
	Warning  = "warning"
)

// Finding is the result of one declared check.
type Finding struct {
	// ID is the check's id from client.toml.
	ID string
	// Kind is the check's kind: binary or min_version.
	Kind string
	// Severity is blocking or warning.
	Severity string
	// OK is false when the check failed.
	OK bool
	// Detail says what was found, in words an operator can act on.
	Detail string
}

// Blocking reports whether the finding stops apply.
func (f Finding) Blocking() bool { return f.Severity == Blocking }

// Check runs every check the client declares and returns one finding per
// check, in declaration order. A client that declares none returns nil,
// which callers read as "nothing to check" rather than "all passed".
func Check(c *config.ClientPlugin) []Finding {
	var out []Finding
	for _, p := range c.Preflight {
		out = append(out, checkOne(p))
	}
	return out
}

func checkOne(p config.ClientPreflight) Finding {
	severity := p.Severity
	if severity == "" {
		severity = Blocking
	}
	f := Finding{ID: p.ID, Kind: p.Kind, Severity: severity, OK: true}

	path, err := exec.LookPath(p.Bin)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not on PATH", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	if p.Kind == "binary" {
		f.Detail = path
		return f
	}

	// min_version: ask the binary and compare.
	version, err := readVersion(path)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read the version of %s: %v", p.Bin, err)
		return f
	}
	cmp, err := compareVersions(version, p.MinVersion)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not compare %s version %q with required %q", p.Bin, version, p.MinVersion)
		return f
	}
	if cmp < 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is %s, older than required %s", p.Bin, version, p.MinVersion)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	f.Detail = fmt.Sprintf("%s is %s (requires >= %s)", p.Bin, version, p.MinVersion)
	return f
}

// versionRE finds the first X.Y.Z in a --version line. The three client
// CLIs print "orca-ide 1.4.277", "t3 v0.1.16-nightly.20261209.5954" and
// "hc 0.1.23", so the leading v and any trailing words are ignored.
var versionRE = regexp.MustCompile(`v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?`)

// readVersion runs `bin --version` and returns the first version it
// prints. The output is read from stdout only: a CLI that prints its
// version on stderr is not one of the three this kit ships.
func readVersion(path string) (string, error) {
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return "", err
	}
	m := versionRE.FindStringSubmatch(string(out))
	if m == nil {
		return "", fmt.Errorf("no X.Y.Z version in %q", strings.TrimSpace(string(out)))
	}
	v := m[1] + "." + m[2] + "." + m[3]
	if m[4] != "" {
		v += "-" + m[4]
	}
	return v, nil
}

// compareVersions compares two X.Y.Z[-prerelease] versions. It returns
// -1, 0 or 1. A version with a prerelease sorts before the same version
// without one, the way semver orders them: a nightly of 0.1.16 is not
// 0.1.16, so a check that requires 0.1.16 does not pass on it.
func compareVersions(a, b string) (int, error) {
	pa, err := parseVersion(a)
	if err != nil {
		return 0, err
	}
	pb, err := parseVersion(b)
	if err != nil {
		return 0, err
	}
	for i := range pa.num {
		if pa.num[i] != pb.num[i] {
			if pa.num[i] < pb.num[i] {
				return -1, nil
			}
			return 1, nil
		}
	}
	switch {
	case pa.pre == "" && pb.pre == "":
		return 0, nil
	case pa.pre == "":
		return 1, nil
	case pb.pre == "":
		return -1, nil
	}
	// Both carry a prerelease: compare the dotted identifiers the way
	// semver does, numerically where both are numeric.
	ai := strings.Split(pa.pre, ".")
	bi := strings.Split(pb.pre, ".")
	for i := 0; i < len(ai) && i < len(bi); i++ {
		an, aerr := strconv.Atoi(ai[i])
		bn, berr := strconv.Atoi(bi[i])
		switch {
		case aerr == nil && berr == nil:
			if an != bn {
				if an < bn {
					return -1, nil
				}
				return 1, nil
			}
		case aerr == nil:
			return -1, nil // numeric identifiers sort before alphanumeric
		case berr == nil:
			return 1, nil
		default:
			if ai[i] != bi[i] {
				if ai[i] < bi[i] {
					return -1, nil
				}
				return 1, nil
			}
		}
	}
	return compareInts(len(ai), len(bi)), nil
}

func compareInts(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

type parsedVersion struct {
	num [3]int
	pre string
}

func parseVersion(s string) (parsedVersion, error) {
	m := versionRE.FindStringSubmatch(s)
	if m == nil {
		return parsedVersion{}, fmt.Errorf("not an X.Y.Z version: %q", s)
	}
	var p parsedVersion
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return parsedVersion{}, fmt.Errorf("not an X.Y.Z version: %q", s)
		}
		p.num[i] = n
	}
	p.pre = m[4]
	return p, nil
}
