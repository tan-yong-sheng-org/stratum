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
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/version"
)

// versionTimeout bounds one --version call. A CLI that hangs when
// asked for its version must not hang the link or the doctor with it.
//
// It is a variable so a test can shorten it; nothing else changes it.
var versionTimeout = 30 * time.Second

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
	found, err := readVersion(path)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read the version of %s: %v", p.Bin, err)
		return f
	}
	cmp, err := version.Compare(found, p.MinVersion)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not compare %s version %q with required %q", p.Bin, found, p.MinVersion)
		return f
	}
	if cmp < 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is %s, older than required %s", p.Bin, found, p.MinVersion)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	f.Detail = fmt.Sprintf("%s is %s (requires >= %s)", p.Bin, found, p.MinVersion)
	return f
}

// readVersion runs `bin --version` and returns the first version it
// prints. The output is read from stdout only: a CLI that prints its
// version on stderr is not one of the three this kit ships.
//
// The call is bounded, so a CLI that never answers fails the check
// instead of hanging the link or the doctor.
func readVersion(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), versionTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("%s --version did not answer within %s", path, versionTimeout)
		}
		return "", err
	}
	p, err := version.Parse(string(out))
	if err != nil {
		return "", fmt.Errorf("no X.Y.Z version in %q", strings.TrimSpace(string(out)))
	}
	return p.String(), nil
}
